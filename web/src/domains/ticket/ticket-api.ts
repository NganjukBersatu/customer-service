import { authFetch } from '../../lib/session'
import { STATUS_META, type TicketStatus } from '../../lib/status'

export type TicketPriority = 'urgent' | 'medium' | 'low'

export interface Ticket {
  id: string
  ticket_number: string
  title: string
  product_name: string
  priority: TicketPriority
  status: TicketStatus
  created_at: string
  flag: '' | 'new' | 'client'
  last_activity_at: string
}

export interface TicketAttachment {
  id: string
  content_type: string
  size_bytes: number
  reply_id: string
}

export interface TicketDetail extends Ticket {
  category: string
  version: string
  reporter_name: string
  reporter_id: string
  description: string
  replies: { id: string; author: 'cs' | 'client'; body: string; created_at: string; is_follow_up: boolean; cs_name: string }[]
  attachments: TicketAttachment[]
}

export const PRIORITY_META: Record<TicketPriority, { label: string; css: string }> = {
  urgent: { label: 'Tinggi', css: 'rejected' },
  medium: { label: 'Sedang', css: STATUS_META.waiting.css },
  low: { label: 'Rendah', css: '' },
}

async function request(url: string, init?: RequestInit) {
  const response = await authFetch(url, init)
  if (!response.ok) throw new Error(String(response.status))
  return response
}

export async function fetchTickets(
  params: Record<string, string>,
): Promise<{ items: Ticket[]; next_cursor: string; total: number }> {
  const filled = Object.entries(params).filter(([, value]) => value)
  return (await request(`/v1/tickets?${new URLSearchParams(filled)}`)).json()
}

export async function fetchProducts(): Promise<string[]> {
  return (await (await request('/v1/products/names')).json()).items
}

export async function fetchTicket(id: string): Promise<TicketDetail> {
  return (await request(`/v1/tickets/${id}`)).json()
}

export const attachmentUrl = (ticketId: string, attachmentId: string) =>
  `/v1/tickets/${ticketId}/attachments/${attachmentId}`

export async function saveFollowUp(
  id: string,
    body: {
    status: TicketStatus
    reply: string
    version: string
    priority: TicketDetail['priority']
    announce?: { level: string; title: string; body: string }
  },
) {
  await request(`/v1/tickets/${id}`, {
    method: 'PATCH',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  })
}

export async function bulkStatus(
  ids: string[],
  status: 'in_progress' | 'resolved',
  reply: string,
): Promise<{ updated: number }> {
  const response = await request('/v1/tickets:bulkStatus', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ ids, status, reply }),
  })
  return response.json()
}

export async function groupTickets(ids: string[]): Promise<void> {
  const response = await authFetch('/v1/tickets:group', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ ids }),
  })
  if (!response.ok) throw new Error((await response.json()).detail ?? 'Gagal mengelompokkan.')
}

export async function ungroupTicket(id: string): Promise<void> {
  await request(`/v1/tickets/${id}/ungroup`, { method: 'POST' })
}

export async function fetchGroupMembers(
  id: string,
): Promise<{ id: string; ticket_number: string; title: string; reporter_name: string }[]> {
  return (await (await request(`/v1/tickets/${id}/group`)).json()).items
}

export async function fetchGroupMarks(): Promise<{ ticket_id: string; size: number }[]> {
  return (await (await request('/v1/ticket-groups')).json()).items
}
