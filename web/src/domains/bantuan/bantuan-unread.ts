import { ref } from 'vue'
import { fetchHelpNotifications } from './bantuan-api'

export const helpUnread = ref(0)
export { helpExpired } from './bantuan-session'

export async function refreshHelpUnread(code: string) {
  try {
    helpUnread.value = (await fetchHelpNotifications(code, '')).unread
  } catch {
    // Sesi habis atau berganti ditangani helpApi. Gagal lain: angka lama dibiarkan, dicoba lagi nanti.
  }
}


// Kode produk di alamat tidak dikenali; dipakai untuk judul tab.
export const helpNotFound = ref(false)