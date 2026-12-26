import { api } from '../../lib/api'

// Mengambil "kartu pengenal" dari alamat (#token=...). Kosong berarti tidak ada.
export function tokenFromHash(hash: string): string {
  return new URLSearchParams(hash.slice(1)).get('token') ?? ''
}

// Menukar kartu pengenal dengan sesi (cookie yang dipasang server).
export function startHelpSession(code: string, token: string): Promise<void> {
  return api<void>('POST', `/v1/help/${encodeURIComponent(code)}/session`, { token })
}