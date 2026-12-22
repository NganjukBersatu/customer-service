import { api } from '../../lib/api'
import type { Announcement, Level } from './types'

export interface AdminAnnouncement extends Announcement {
  product_name: string
  from_ticket: boolean
  published: boolean
}

export interface AnnouncementContent {
  level?: Level
  title: string
  body: string
}

const BASE = '/v1/cs/announcements'

export async function listAnnouncements(): Promise<AdminAnnouncement[]> {
  return (await api<{ items: AdminAnnouncement[] }>('GET', BASE)).items
}

export const createAnnouncement = (
  data: AnnouncementContent & { type: Announcement['type']; product_id?: string },
) => api<void>('POST', BASE, data)

export const updateAnnouncement = (id: string, data: AnnouncementContent) =>
  api<void>('PATCH', `${BASE}/${id}`, data)

export const resolveAnnouncement = (id: string) => api<void>('POST', `${BASE}/${id}/resolve`)

export const deleteAnnouncement = (id: string) => api<void>('DELETE', `${BASE}/${id}`)