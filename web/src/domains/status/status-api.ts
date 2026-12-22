import type { PublicStatus } from './types'

/** null berarti produk tidak ditemukan */
export async function getPublicStatus(product: string): Promise<PublicStatus | null> {
  const res = await fetch(`/v1/public/status/${encodeURIComponent(product)}`)
  if (res.status === 404) return null
  if (!res.ok) throw new Error(`Gagal memuat status (${res.status})`)
  return (await res.json()) as PublicStatus
}