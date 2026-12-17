const formatter = new Intl.DateTimeFormat('id-ID', { dateStyle: 'medium' })

export const formatDate = (iso: string) => formatter.format(new Date(iso))

const timeFormatter = new Intl.DateTimeFormat('id-ID', { dateStyle: 'medium', timeStyle: 'short' })
export const formatDateTime = (iso: string) => timeFormatter.format(new Date(iso))