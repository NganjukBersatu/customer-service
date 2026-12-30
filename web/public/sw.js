self.addEventListener('install', () => self.skipWaiting())

self.addEventListener('push', (event) => {
  event.waitUntil(showPush(event.data.json()))
})

async function showPush(data) {
  const tabs = await self.clients.matchAll({ type: 'window', includeUncontrolled: true })
  const forCs = new URL(data.url, self.location.origin).pathname.startsWith('/cs/')
  // tab panel CS yang sedang terbuka (bukan halaman login)
  const csTabs = forCs
    ? tabs.filter((tab) => {
        const path = new URL(tab.url).pathname
        return path.startsWith('/cs/') && !path.includes('login')
      })
    : []

  await self.registration.showNotification(data.title, {
    body: data.body,
    data: { url: data.url },
    silent: csTabs.length > 0,
  })
  // suruh panel CS mengecek sekarang, supaya Bel lembut tidak menunggu 15 detik
  csTabs.forEach((tab) => tab.postMessage('notifikasi-baru'))
}

self.addEventListener('notificationclick', (event) => {
  event.notification.close()
  const target = new URL(event.notification.data.url, self.location.origin)
  if (target.pathname.startsWith('/cs/')) target.hash = 'notif'
  event.waitUntil(self.clients.openWindow(target.href))
})
