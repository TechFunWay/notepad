const CACHE_NAME = 'notepad-v1.5.9'
const BASE = new URL('./', self.location.href).pathname
const APP_SHELL = new URL('./', self.location.href).href

self.addEventListener('install', (event) => {
  event.waitUntil(
    caches.open(CACHE_NAME).then((cache) => cache.addAll([APP_SHELL, new URL('manifest.webmanifest', self.location.href).href])).then(() => self.skipWaiting())
  )
})

self.addEventListener('activate', (event) => {
  event.waitUntil(
    caches.keys().then((keys) => Promise.all(keys.filter((key) => key.startsWith('notepad-') && key !== CACHE_NAME).map((key) => caches.delete(key)))).then(() => self.clients.claim())
  )
})

self.addEventListener('fetch', (event) => {
  const request = event.request
  if (request.method !== 'GET') return
  const url = new URL(request.url)
  if (url.origin !== self.location.origin) return
  if (url.pathname.includes('/api/') || url.pathname.startsWith(BASE + 'uploads/')) return

  if (request.mode === 'navigate') {
    event.respondWith(
      fetch(request).then((response) => {
        if (response.ok) {
          const copy = response.clone()
          caches.open(CACHE_NAME).then((cache) => cache.put(APP_SHELL, copy))
        }
        return response
      }).catch(() => caches.match(APP_SHELL).then((cached) => cached || new Response('离线时无法打开记事本', { status: 503, headers: { 'Content-Type': 'text/plain; charset=utf-8' } })))
    )
    return
  }

  const isStatic = url.pathname.startsWith(BASE + 'assets/') ||
    url.pathname === BASE + 'manifest.webmanifest' ||
    url.pathname === BASE + 'favicon.png' ||
    url.pathname.startsWith(BASE + 'icons/')
  if (!isStatic) return

  event.respondWith(
    caches.match(request).then((cached) => {
      const network = fetch(request).then((response) => {
        if (response.ok) {
          const copy = response.clone()
          caches.open(CACHE_NAME).then((cache) => cache.put(request, copy))
        }
        return response
      }).catch(() => cached)
      return cached || network
    })
  )
})
