import { ref } from 'vue'
import { ApiError } from '../../lib/api'
import { fetchHelpNotifications } from './bantuan-api'

export const helpUnread = ref(0)
export const helpExpired = ref(false)

export async function refreshHelpUnread(code: string) {
  try {
    helpUnread.value = (await fetchHelpNotifications(code, '')).unread
    helpExpired.value = false
  } catch (e) {
    // 401: sesi belum ada atau habis. Gagal lain: angka lama dibiarkan, dicoba lagi nanti.
    if (e instanceof ApiError && e.status === 401) helpExpired.value = true
  }
}


// Kode produk di alamat tidak dikenali; dipakai untuk judul tab.
export const helpNotFound = ref(false)