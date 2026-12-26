import { api } from './api'

export interface Product {
  id: string
  code: string
  name: string
  active: boolean
  ticket_total: number
  ticket_open: number
  created_at: string
}

export async function listProducts(): Promise<Product[]> {
  const res = await api<{ products: Product[] }>('GET', '/v1/cs/products')
  return res.products
}

export function createProduct(name: string): Promise<Product> {
  return api<Product>('POST', '/v1/cs/products', { name })
}

export function updateProduct(
  id: string,
  patch: { name?: string; active?: boolean },
): Promise<Product> {
  return api<Product>('PATCH', `/v1/cs/products/${id}`, patch)
}

// Tautan Bantuan yang dipasang di produk klien.
// Alamat dasarnya bisa diatur lewat VITE_HELP_BASE_URL di web/.env, bila kosong memakai alamat web ini.
export function helpUrl(code: string): string {
  const base = String(import.meta.env.VITE_HELP_BASE_URL || window.location.origin)
  return `${base.replace(/\/$/, '')}/bantuan/${code}`
}

export async function rotateProductSecret(id: string): Promise<string> {
  const res = await api<{ secret: string }>('POST', `/v1/cs/products/${id}/secret`)
  return res.secret
}