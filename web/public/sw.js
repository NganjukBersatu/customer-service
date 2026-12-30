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
  event.waitUntil(openFromPush(event.notification.data.url))
})

// Login CS hanya ada di tab yang sudah login, jadi tab itu dipakai lagi.
async function openFromPush(url) {
  const target = new URL(url, self.location.origin)
  if (target.pathname.startsWith('/cs/')) {
    const tabs = await self.clients.matchAll({ type: 'window', includeUncontrolled: true })
    const tab = tabs.find((t) => {
      const path = new URL(t.url).pathname
      return path.startsWith('/cs') && !path.includes('login')
    })
    if (tab) {
      tab.postMessage({ type: 'buka', path: target.pathname + target.search })
      return tab.focus()
    }
  }
  return self.clients.openWindow(target.href)
}
