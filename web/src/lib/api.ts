export class ApiError extends Error {
  status: number

  constructor(status: number, message: string) {
    super(message)
    this.status = status
  }
}

interface ProblemBody {
  detail?: string
  errors?: { message?: string }[]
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
    res = await fetch(path, { method, headers: finalHeaders, body: payload })
  } catch {
    throw new ApiError(0, 'Tidak dapat terhubung ke server. Periksa koneksi Anda.')
  }

  if (!res.ok) {
    let message = 'Terjadi kesalahan. Coba lagi.'
    try {
      const problem = (await res.json()) as ProblemBody
      message = problem.errors?.[0]?.message ?? problem.detail ?? message
    } catch {
      // isi respons bukan JSON, pakai pesan umum
    }
    throw new ApiError(res.status, message)
  }
  return (await res.json()) as T
}

export function errorMessage(e: unknown): string {
  return e instanceof ApiError ? e.message : 'Terjadi kesalahan. Coba lagi.'
}