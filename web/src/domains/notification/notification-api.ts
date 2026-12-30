import { authFetch } from '../../lib/session'
export type NotificationKind = 'new_ticket' | 'reopened' | 'client_reply'

export interface Notification {
  id: string
  ticket_id: string
  ticket_number: string
  title: string
  product_name: string
  priority: string
  kind: NotificationKind
  is_read: boolean
  created_at: string
}

async function request(url: string, method = 'GET') {
  const response = await authFetch(url, { method })
  if (!response.ok) throw new Error(String(response.status))
  return response
}

export async function fetchNotifications(
  after: string,
): Promise<{ items: Notification[]; next_cursor: string; unread: number }> {
  return (await request(`/v1/notifications${after ? `?after=${after}` : ''}`)).json()
}

export const markRead = (id: string) => request(`/v1/notifications/${id}`, 'PATCH')
export const markAllRead = () => request('/v1/notifications:readAll', 'POST')

export const markTicketRead = (ticketId: string) =>
  request(`/v1/notifications/tickets/${ticketId}`, 'PATCH')
