import type { InjectionKey, Ref } from 'vue'
import { api } from '../../lib/api'
import type { TicketPriority } from '../ticket/ticket-api'
import { helpApi } from './bantuan-session'
import { shrinkImage } from './image-resize'

export type { TicketPriority }
export type ClientStatus = 'waiting' | 'in_progress' | 'reopened' | 'resolved' | 'rejected' | 'closed'

export interface HelpProduct {
  code: string
  name: string
  active: boolean
}

export interface HelpTicket {
  id: string
  ticket_number: string
  title: string
  category: string
  priority: TicketPriority
  status: ClientStatus
  created_at: string
  fixed_at?: string
  auto_close_at?: string
}

export interface HelpTicketPage {
  items: HelpTicket[]
  total: number
  page: number
  per_page: number
}

export interface NewTicketBody {
  category: string
  title: string
  description: string
  priority: TicketPriority
}

export const helpProductKey: InjectionKey<Ref<HelpProduct>> = Symbol('help-product')

export const TITLE_MAX = 80
export const DESC_MAX = 1000
export const MAX_FILES = 5
export const MAX_BYTES = 10 * 1024 * 1024

export const CATEGORIES = ['Bug', 'Tampilan', 'Fitur', 'Akses', 'Lainnya'] as const

// Nama yang tampil di halaman Bantuan. Nilai yang disimpan tetap seperti CATEGORIES.
export const CATEGORY_LABELS: Record<string, string> = {
  Bug: 'Aplikasi error',
  Tampilan: 'Tampilan bermasalah',
  Fitur: 'Minta fitur baru',
  Akses: 'Tidak bisa masuk',
  Lainnya: 'Lainnya',
}

export const PRIORITIES: { value: TicketPriority; label: string; hint: string }[] = [
  { value: 'urgent', label: 'Tinggi', hint: 'Tidak bisa bekerja sama sekali.' },
  { value: 'medium', label: 'Sedang', hint: 'Terganggu, tetapi masih ada jalan lain.' },
  { value: 'low', label: 'Rendah', hint: 'Hanya tampilan atau saran.' },
]

export const STATUS_FILTERS = [
  { value: '', label: 'Semua status' },
  { value: 'waiting', label: 'Menunggu' },
  { value: 'in_progress', label: 'Diproses' },
  { value: 'reopened', label: 'Dibuka kembali' },
  { value: 'resolved', label: 'Perlu konfirmasi Anda' },
  { value: 'rejected', label: 'Ditolak' },
  { value: 'closed', label: 'Ditutup' },
]

export function statusView(t: Pick<HelpTicket, 'status'>) {
  switch (t.status) {
    case 'waiting':
      return { label: 'Menunggu', icon: 'clock', css: 'waiting' }
    case 'in_progress':
      return { label: 'Diproses', icon: 'loader', css: 'in-progress' }
    case 'reopened':
      return { label: 'Dibuka kembali', icon: 'rotate-cw', css: 'reopened' }
    case 'resolved':
      return { label: 'Perlu konfirmasi Anda', icon: 'circle-check', css: 'waiting' }
    case 'rejected':
      return { label: 'Ditolak', icon: 'ban', css: 'rejected' }
    default:
      return { label: 'Ditutup', icon: 'circle-check', css: 'resolved' }
  }
}


export function formatDate(iso: string): string {
  return new Date(iso).toLocaleDateString('id-ID', {
    day: 'numeric',
    month: 'short',
    year: 'numeric',
    timeZone: 'Asia/Jakarta',
  })
}

// Kunci unik per pengiriman form, supaya klik ganda atau kirim ulang tidak membuat aduan dobel.
export function newKey(): string {
  if (typeof crypto !== 'undefined' && 'randomUUID' in crypto) return crypto.randomUUID()
  return `${Date.now()}-${Math.random().toString(16).slice(2)}`
}

const base = (code: string) => `/v1/help/${encodeURIComponent(code)}`

export function fetchHelpProduct(code: string): Promise<HelpProduct> {
  return api<HelpProduct>('GET', base(code))
}

export function createTicket(code: string, key: string, body: NewTicketBody) {
  return helpApi<{ id: string; ticket_number: string }>('POST', `${base(code)}/tickets`, body, {
    'Idempotency-Key': key,
  })
}

export async function uploadAttachment(code: string, ticketId: string, file: File, replyId = '') {
  const form = new FormData()
  form.append('file', await shrinkImage(file, MAX_BYTES))
  const qs = replyId ? `?reply_id=${replyId}` : ''
  return helpApi<{ id: string }>('POST', `${base(code)}/tickets/${ticketId}/attachments${qs}`, form)
}

export function fetchHelpTickets(
  code: string,
  params: { status: string; q: string; page: number; history: boolean },
): Promise<HelpTicketPage> {
  const qs = new URLSearchParams({ page: String(params.page) })
  if (params.status) qs.set('status', params.status)
  if (params.q) qs.set('q', params.q)
  if (params.history) qs.set('history', 'true')
  return helpApi<HelpTicketPage>('GET', `${base(code)}/tickets?${qs}`)
}

export function closeTicket(code: string, id: string): Promise<HelpTicket> {
  return helpApi<HelpTicket>('POST', `${base(code)}/tickets/${id}/close`)
}

export interface HelpReply {
  id: string
  author: 'cs' | 'client'
  body: string
  created_at: string
  is_follow_up: boolean
}

export interface HelpImage {
  id: string
  content_type: string
  reply_id?: string
}

export interface HelpTicketDetail extends HelpTicket {
  description: string
  replies: HelpReply[]
  attachments: HelpImage[]
}

export function attachmentUrl(code: string, ticketId: string, id: string): string {
  return `${base(code)}/tickets/${ticketId}/attachments/${id}`
}

export function fetchHelpTicket(code: string, id: string): Promise<HelpTicketDetail> {
  return helpApi<HelpTicketDetail>('GET', `${base(code)}/tickets/${id}`)
}


export function reopenTicket(code: string, id: string, reason: string) {
  return helpApi<HelpTicketDetail>('POST', `${base(code)}/tickets/${id}/reopen`, { reason })
}


export interface HelpNotification {
  id: string
  ticket_id: string
  ticket_number: string
  ticket_title: string
  kind: 'reply' | 'resolved' | 'rejected' | 'closed'
  is_read: boolean
  created_at: string
}

export interface HelpNotificationPage {
  items: HelpNotification[]
  next_cursor: string
  unread: number
}

export function fetchHelpNotifications(code: string, after: string): Promise<HelpNotificationPage> {
  const qs = after ? `?after=${encodeURIComponent(after)}` : ''
  return helpApi<HelpNotificationPage>('GET', `${base(code)}/notifications${qs}`)
}

export function markHelpNotificationRead(code: string, id: string) {
  return helpApi<{ unread: number }>('POST', `${base(code)}/notifications/${id}/read`)
}

export function markAllHelpNotificationsRead(code: string) {
  return helpApi<{ unread: number }>('POST', `${base(code)}/notifications/read-all`)
}

export function replyTicket(code: string, id: string, body: string) {
  return helpApi<{ id: string }>('POST', `${base(code)}/tickets/${id}/replies`, { body })
}