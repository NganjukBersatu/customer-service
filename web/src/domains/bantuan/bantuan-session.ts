import { ref } from 'vue'
import { api, ApiError } from '../../lib/api'

// Sesi habis atau sudah dipakai pelapor lain: isi halaman disembunyikan.
export const helpExpired = ref(false)

// Pelapor yang untuknya halaman di tab ini dibuka. Cookie sesi dipakai bersama semua tab.
let page = { code: '', reporter: '' }

const channel = new BroadcastChannel('bantuan_sesi')
channel.addEventListener('message', (e: MessageEvent<typeof page>) => {
  if (page.reporter && e.data.code === page.code && e.data.reporter !== page.reporter) {
    helpExpired.value = true
  }
})

// Semua panggilan milik pelapor lewat sini, supaya server bisa menolak tab yang sudah basi.
export async function helpApi<T>(
  method: string,
  path: string,
  body?: unknown,
  headers?: Record<string, string>,
): Promise<T> {
  try {
    return await api<T>(method, path, body, {
      ...headers,
      'X-Bantuan-Reporter': encodeURIComponent(page.reporter),
    })
  } catch (e) {
    if (e instanceof ApiError && (e.status === 401 || e.status === 412)) helpExpired.value = true
    throw e
  }
}

// Mengambil "kartu pengenal" dari alamat (#token=...). Kosong berarti tidak ada.
export function tokenFromHash(hash: string): string {
  return new URLSearchParams(hash.slice(1)).get('token') ?? ''
}

// Menukar kartu pengenal dengan sesi (cookie yang dipasang server).
export async function startHelpSession(code: string, token: string): Promise<void> {
  try {
    await api<void>('POST', `/v1/help/${encodeURIComponent(code)}/session`, { token })
  } catch (e) {
    // Token ditolak: server sudah mencabut sesi lama, draf lama ikut dibuang.
    if (e instanceof ApiError && e.status === 401) {
      dropDraftOfOthers(code, '')
      channel.postMessage({ code, reporter: '' })
    }
    throw e
  }
  const reporter = reporterOf(token)
  usePageReporter(code, reporter)
  channel.postMessage({ code, reporter })
  // Popup perangkat dipindah ke pelapor yang baru masuk; gagal tidak menahan halaman.
  void movePush(code).catch(() => {})
}

// Tab yang dibuka tanpa token memakai pelapor dari sesi yang sedang berlaku.
export async function resumeHelpSession(code: string): Promise<void> {
  try {
    const path = `/v1/help/${encodeURIComponent(code)}/session`
    usePageReporter(code, (await api<{ reporter: string }>('GET', path)).reporter)
  } catch (e) {
    if (!(e instanceof ApiError && e.status === 401)) throw e
    helpExpired.value = true
  }
}

function usePageReporter(code: string, reporter: string): void {
  page = { code, reporter }
  dropDraftOfOthers(code, reporter)
}

function reporterOf(token: string): string {
  const payload = (token.split('.')[0] ?? '').replace(/-/g, '+').replace(/_/g, '/')
  const json = new TextDecoder().decode(Uint8Array.from(atob(payload), (c) => c.charCodeAt(0)))
  return String((JSON.parse(json) as { sub?: string }).sub ?? '')
}

// Draf aduan tersimpan per tab, jadi dibuang bila yang masuk bukan penulisnya.
function dropDraftOfOthers(code: string, reporter: string): void {
  const key = `bantuan-reporter-${code}`
  if (reporter === '' || sessionStorage.getItem(key) !== reporter) {
    sessionStorage.removeItem(`bantuan-draft-${code}`)
  }
  sessionStorage.setItem(key, reporter)
}

// Langganan popup menempel pada browser; menyimpannya ulang memindahkannya ke pelapor yang sedang masuk.
async function movePush(code: string): Promise<void> {
  const registration = await navigator.serviceWorker?.getRegistration()
  const subscription = await registration?.pushManager.getSubscription()
  if (!subscription) return
  await savePushSubscription(code, subscription)
}

export async function savePushSubscription(code: string, subscription: PushSubscription) {
  const { endpoint, keys } = subscription.toJSON()
  await helpApi<void>('POST', `/v1/help/${encodeURIComponent(code)}/push/subscriptions`, {
    endpoint,
    p256dh: keys?.p256dh,
    auth: keys?.auth,
  })
}