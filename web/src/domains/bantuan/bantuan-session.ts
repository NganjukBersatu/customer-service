import { api, ApiError } from '../../lib/api'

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
    if (e instanceof ApiError && e.status === 401) dropDraftOfOthers(code, '')
    throw e
  }
  dropDraftOfOthers(code, reporterOf(token))
  // Popup perangkat dipindah ke pelapor yang baru masuk; gagal tidak menahan halaman.
  void movePush(code).catch(() => {})
}

function reporterOf(token: string): string {
  const payload = (token.split('.')[0] ?? '').replace(/-/g, '+').replace(/_/g, '/')
  return String((JSON.parse(atob(payload)) as { sub?: string }).sub ?? '')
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
  const { endpoint, keys } = subscription.toJSON()
  await api<void>('POST', `/v1/help/${encodeURIComponent(code)}/push/subscriptions`, {
    endpoint,
    p256dh: keys?.p256dh,
    auth: keys?.auth,
  })
}