const formatter = new Intl.DateTimeFormat('id-ID', { dateStyle: 'medium' })

export const formatDate = (iso: string) => formatter.format(new Date(iso))
