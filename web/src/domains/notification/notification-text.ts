import type { NotificationKind } from './notification-api'

const titles: Record<NotificationKind, string> = {
  new_ticket: 'Aduan baru diterima',
  reopened: 'Klien: masalah belum selesai',
  client_reply: 'Klien mengirim balasan',
}

export function notificationTitle(kind: NotificationKind): string {
  return titles[kind] ?? titles.new_ticket
}
