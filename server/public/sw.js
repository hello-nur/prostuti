/* Prostuti service worker: makes the website installable and keeps downloaded subjects ready offline.
   Question packs (/api/v1/packs/...) are kept after each download; built assets are kept as they load; a page that
   cannot load offline falls back to /offline.html, which practises from the kept packs. Signed-in pages are never
   stored, so nothing personal stays on a shared computer. */
const SHELL = 'prostuti-shell-v2';
const PACKS = 'prostuti-packs-v1';
const ASSETS = 'prostuti-assets-v1';
const KEEP = [SHELL, PACKS, ASSETS];

self.addEventListener('install', (event) => {
    event.waitUntil(
        caches.open(SHELL).then((c) => c.addAll(['/offline.html', '/manifest.json', '/icons/icon-192.png'])),
    );
    self.skipWaiting();
});

self.addEventListener('activate', (event) => {
    event.waitUntil(
        caches
            .keys()
            .then((names) => Promise.all(names.filter((n) => !KEEP.includes(n)).map((n) => caches.delete(n))))
            .then(() => self.clients.claim()),
    );
});

self.addEventListener('fetch', (event) => {
    const req = event.request;
    if (req.method !== 'GET') return;
    const url = new URL(req.url);
    if (url.origin !== self.location.origin) return;

    if (url.pathname.startsWith('/api/v1/packs/')) {
        // Network first so new questions arrive; the kept copy when offline. The version query is left out of the key.
        const key = url.origin + url.pathname;
        event.respondWith(
            fetch(req)
                .then((res) => {
                    if (res.ok) {
                        const copy = res.clone();
                        copy.json().then((body) => {
                            if (!body.up_to_date)
                                caches.open(PACKS).then((c) =>
                                    c.put(
                                        key,
                                        new Response(JSON.stringify(body), {
                                            headers: { 'Content-Type': 'application/json' },
                                        }),
                                    ),
                                );
                        });
                    }
                    return res;
                })
                .catch(() =>
                    caches.match(key).then((hit) => hit || Response.json({ message: 'offline' }, { status: 503 })),
                ),
        );
        return;
    }

    if (
        url.pathname.startsWith('/build/') ||
        url.pathname.startsWith('/icons/') ||
        url.pathname.startsWith('/vendor/')
    ) {
        event.respondWith(
            caches.match(req).then(
                (hit) =>
                    hit ||
                    fetch(req).then((res) => {
                        if (res.ok) {
                            const copy = res.clone();
                            caches.open(ASSETS).then((c) => c.put(req, copy));
                        }
                        return res;
                    }),
            ),
        );
        return;
    }

    if (req.mode === 'navigate') {
        event.respondWith(fetch(req).catch(() => caches.match('/offline.html')));
    }
});

// Web push: show the message, and open its page when tapped.
self.addEventListener('push', (event) => {
    let data = {};
    try {
        data = event.data ? event.data.json() : {};
    } catch {
        data = { body: event.data ? event.data.text() : '' };
    }
    event.waitUntil(
        self.registration.showNotification(data.title || 'প্রস্তুতি', {
            body: data.body || '',
            icon: data.icon || '/icons/icon-192.png',
            badge: '/icons/icon-192.png',
            data: { url: data.url || '/inbox' },
        }),
    );
});

self.addEventListener('notificationclick', (event) => {
    event.notification.close();
    const target = new URL(event.notification.data?.url || '/inbox', self.location.origin);
    if (target.origin !== self.location.origin) return;
    event.waitUntil(
        self.clients.matchAll({ type: 'window', includeUncontrolled: true }).then((wins) => {
            const open = wins.find((w) => w.url.startsWith(self.location.origin));
            if (open) return open.navigate(target.href).then((w) => (w || open).focus());
            return self.clients.openWindow(target.href);
        }),
    );
});
