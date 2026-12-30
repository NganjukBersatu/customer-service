import { api } from '../../lib/api'
import type { Announcement, Level } from './types'

export interface AdminAnnouncement extends Announcement {
  product_name: string
  from_ticket: boolean
  published: boolean
}

export interface AnnouncementContent {
  level?: Level
  level_label?: string
  title: string
  body: string
}

const BASE = '/v1/cs/announcements'

export async function listAnnouncements(): Promise<AdminAnnouncement[]> {
  return (await api<{ items: AdminAnnouncement[] }>('GET', BASE)).items
}

export const createAnnouncement = (
  data: AnnouncementContent & { type: Announcement['type']; type_label?: string; product_id?: string },
) => api<void>('POST', BASE, data)

export const updateAnnouncement = (id: string, data: AnnouncementContent) =>
  api<void>('PATCH', `${BASE}/${id}`, data)

export const resolveAnnouncement = (id: string) => api<void>('POST', `${BASE}/${id}/resolve`)

export const deleteAnnouncement = (id: string) => api<void>('DELETE', `${BASE}/${id}`)

export interface AnnouncementOption {
  id: string
  field: 'type' | 'level'
  base: 'gangguan' | 'update' | 'partial' | 'down'
  label: string
}

const OPTIONS = '/v1/cs/announcement-options'

export async function listOptions(): Promise<AnnouncementOption[]> {
  return (await api<{ items: AnnouncementOption[] }>('GET', OPTIONS)).items
}

export const createOption = (data: Omit<AnnouncementOption, 'id'>) => api<void>('POST', OPTIONS, data)

export const renameOption = (id: string, label: string) =>
  api<void>('PATCH', `${OPTIONS}/${id}`, { label })

export const deleteOption = (id: string) => api<void>('DELETE', `${OPTIONS}/${id}`)
