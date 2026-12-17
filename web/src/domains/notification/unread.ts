import { ref } from 'vue'
import { fetchNotifications } from './notification-api'

export const unreadCount = ref(0)

export async function refreshUnread() {
  try {
    unreadCount.value = (await fetchNotifications('')).unread
  } catch {
    // Gagal mengecek: angka lama dibiarkan, dicoba lagi 15 detik kemudian.
  }
}