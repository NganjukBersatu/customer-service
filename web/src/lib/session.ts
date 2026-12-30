// Tanda login CS disimpan di sessionStorage: hilang saat tab ditutup.
const TOKEN = 'cs_token'
const EXPIRES = 'cs_expires_at'

export function saveSession(token: string, expiresAt: string): void {
  sessionStorage.setItem(TOKEN, token)
  sessionStorage.setItem(EXPIRES, expiresAt)
}

export function clearSession(): void {
  sessionStorage.removeItem(TOKEN)
  sessionStorage.removeItem(EXPIRES)
  sessionStorage.removeItem('cs_sidebar')
}

function getToken(): string {
  const expires = sessionStorage.getItem(EXPIRES)
  if (expires && Date.now() >= Date.parse(expires)) clearSession()
  return sessionStorage.getItem(TOKEN) ?? ''
}

// fetch biasa, ditambah tanda login di header.
export function authFetch(url: string, init: RequestInit = {}): Promise<Response> {
  const headers = new Headers(init.headers)
  const token = getToken()
  if (token) headers.set('Authorization', `Bearer ${token}`)
  return fetch(url, { ...init, headers })
}
const channel = new BroadcastChannel('cs_sesi')

// Tab yang sudah login meminjamkan loginnya.
channel.addEventListener('message', (e) => {
  if (e.data !== 'minta') return
  const token = getToken()
  if (token) channel.postMessage({ token, expiresAt: sessionStorage.getItem(EXPIRES) })
})

// Hanya tab yang dibuka dari notifikasi yang meminta.
export function borrowSession(): Promise<void> {
  if (location.hash !== '#notif' || getToken()) return Promise.resolve()
  return new Promise((resolve) => {
    channel.addEventListener('message', (e) => {
      if (!e.data?.token) return
      saveSession(e.data.token, e.data.expiresAt)
      resolve()
    })
    setTimeout(resolve, 5000)
    channel.postMessage('minta')
  })
}
