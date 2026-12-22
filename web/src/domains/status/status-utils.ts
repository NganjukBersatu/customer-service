import type { Announcement, Health } from './types'

const TZ = 'Asia/Jakarta'

export const HEALTH_LABEL: Record<Health, string> = {
  ok: 'Semua layanan berjalan normal',
  partial: 'Sebagian fitur terganggu',
  down: 'Layanan tidak bisa dipakai',
}

export const formatDate = (value: string | number) =>
  new Date(value).toLocaleDateString('id-ID', { timeZone: TZ, dateStyle: 'long' })

export const formatDateTime = (value: string) =>
  new Date(value).toLocaleString('id-ID', {
    timeZone: TZ,
    dateStyle: 'long',
    timeStyle: 'short',
  }) + ' WIB'

const dayKey = (value: string | number) =>
  new Date(value).toLocaleDateString('en-CA', { timeZone: TZ })

export function worstHealth(list: Announcement[]): Health {
  const issues = list.filter((a) => a.type === 'gangguan')
  if (issues.some((a) => a.level === 'down')) return 'down'
  return issues.length ? 'partial' : 'ok'
}

export function lastDays(list: Announcement[], count = 31) {
  return Array.from({ length: count }, (_, i) => {
    const time = Date.now() - (count - 1 - i) * 864e5
    const key = dayKey(time)
    const issues = list.filter(
      (a) =>
        a.type === 'gangguan' &&
        dayKey(a.started_at) <= key &&
        key <= dayKey(a.resolved_at ?? Date.now()),
    )
    const ongoing = i === count - 1 ? issues.filter((a) => !a.resolved_at) : []
    const health = worstHealth(ongoing.length ? ongoing : issues)
    return { key, date: formatDate(time), health, issues }
  })
}