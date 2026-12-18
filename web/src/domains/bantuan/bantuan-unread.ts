import { ref } from 'vue'
import { fetchHelpNotifications } from './bantuan-api'

export const helpUnread = ref(0)

export async function refreshHelpUnread(code: string) {
  try {
    helpUnread.value = (await fetchHelpNotifications(code, '')).unread
  } catch {
    // Gagal mengecek: angka lama dibiarkan, dicoba lagi 15 detik kemudian.
  }
}