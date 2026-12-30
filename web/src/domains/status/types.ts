export type Level = 'partial' | 'down'
export type Health = 'ok' | Level

export interface Announcement {
  id: string
  type: 'gangguan' | 'update'
  type_label: string
  level_label: string
  level: Level | null
  title: string
  body: string
  started_at: string
  resolved_at: string | null
}

export interface PublicStatus {
  product: { name: string; slug: string }
  announcements: Announcement[]
}