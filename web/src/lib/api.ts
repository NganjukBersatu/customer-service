import { authFetch } from './session'

export class ApiError extends Error {
  status: number
  code: string
  retryAfter: number

  constructor(status: number, message: string, code = '', retryAfter = 0) {
    super(message)
    this.status = status
    this.code = code
    this.retryAfter = retryAfter
  }
}

interface ErrorEnvelope {
  error?: { code?: string }
}

const GENERIC_ERROR = 'Terjadi kesalahan. Coba lagi.'

// Satu-satunya tempat menerjemahkan code error server menjadi kalimat Indonesia.
const ERROR_TEXT: Record<string, string> = {
  unauthorized: 'Sesi Anda berakhir. Silakan masuk lagi.',
  forbidden: 'Anda tidak punya akses untuk ini.',
  not_found: 'Data tidak ditemukan.',
  conflict: 'Data sudah berubah. Muat ulang lalu coba lagi.',
  payload_too_large: 'Berkas terlalu besar.',
  rate_limited: 'Terlalu banyak percobaan. Coba lagi nanti.',
  invalid_request: 'Data yang dikirim belum benar. Periksa lalu coba lagi.',
}

let onUnauthorized: (() => void) | undefined

export function setUnauthorizedHandler(handler: () => void): void {
  onUnauthorized = handler
}

export async function api<T>(
  method: string,
  path: string,
  body?: unknown,
  headers?: Record<string, string>,
): Promise<T> {
  const finalHeaders: Record<string, string> = { ...headers }
  if (body !== undefined && !(body instanceof FormData)) {
    finalHeaders['Content-Type'] = 'application/json'
  }
  const payload: BodyInit | undefined =
    body === undefined ? undefined : body instanceof FormData ? body : JSON.stringify(body)

  let res: Response
  try {
    res = await authFetch(path, {
      method,
      headers: finalHeaders,
      body: payload,
      credentials: 'same-origin',
    })
  } catch {
    throw new ApiError(0, 'Tidak dapat terhubung ke server. Periksa koneksi Anda.')
  }

  if (!res.ok) {
    let code = ''
    try {
      const envelope = (await res.json()) as ErrorEnvelope
      code = envelope.error?.code ?? ''
    } catch {
      // isi respons bukan JSON, pakai pesan umum
    }
    const retryAfter = Number(res.headers.get('Retry-After')) || 0
    if (res.status === 401 && code === 'unauthorized') onUnauthorized?.()
        // Batas permintaan menjawab dengan teks biasa, jadi kodenya diisi dari status.
    if (res.status === 429) code = 'rate_limited'
        if (!code && res.status >= 500) {
      throw new ApiError(res.status, 'Tidak dapat terhubung ke server. Periksa koneksi Anda.')
    }
    throw new ApiError(res.status, ERROR_TEXT[code] ?? GENERIC_ERROR, code, retryAfter)
  }

  if (res.status === 204) return undefined as T
  return (await res.json()) as T
}

export function errorMessage(e: unknown): string {
  return e instanceof ApiError ? e.message : GENERIC_ERROR
}