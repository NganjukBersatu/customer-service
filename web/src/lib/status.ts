export type TicketStatus = 'waiting' | 'in_progress' | 'resolved' | 'rejected' | 'closed'

export const STATUS_ORDER: TicketStatus[] = ['waiting', 'in_progress', 'resolved', 'rejected',]

export const STATUS_META: Record<TicketStatus, { label: string; icon: string; css: string }> = {
  waiting: { label: 'Menunggu', icon: 'clock', css: 'waiting' },
  in_progress: { label: 'Diproses', icon: 'loader', css: 'in-progress' },
  resolved: { label: 'Selesai', icon: 'circle-check', css: 'resolved' },
  rejected: { label: 'Ditolak', icon: 'ban', css: 'rejected' },
  closed: { label: 'Ditutup', icon: 'circle-check', css: 'closed' },
}
