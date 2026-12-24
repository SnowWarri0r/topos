const CACHE_NAME = "topos-static-v1";
const VENDOR_ASSETS = [
  "/vendor/xterm.js",
  "/vendor/xterm.css",
  "/vendor/addon-fit.js",
  "/vendor/SymbolsNerdFontMono-Regular.ttf",
  "/vendor/NotoSansSymbols-Regular.ttf",
  "/vendor/NotoSansSymbols2-Regular.ttf",
  "/icon.svg",
];

self.addEventListener("install", (event) => {
  event.waitUntil(
    caches.open(CACHE_NAME).then((cache) => cache.addAll(VENDOR_ASSETS)).catch(() => {})
  );
  self.skipWaiting();
});

self.addEventListener("activate", (event) => {
  event.waitUntil(
    caches.keys().then((keys) =>
      Promise.all(keys.filter((k) => k !== CACHE_NAME).map((k) => caches.delete(k)))
    )
  );
  self.clients.claim();
});

self.addEventListener("fetch", (event) => {
  const req = event.request;
  if (req.method !== "GET") return;
  const url = new URL(req.url);
  if (url.origin !== self.location.origin) return;
  // Never intercept API or WebSocket traffic
  if (url.pathname.startsWith("/api/") || url.pathname.startsWith("/ws/")) return;

  // Cache-first for heavy static vendor assets (xterm.js + 3.5MB symbol fonts)
  if (url.pathname.startsWith("/vendor/") || url.pathname === "/icon.svg") {
    event.respondWith(
      caches.match(req).then((cached) => {
        if (cached) return cached;
        return fetch(req).then((resp) => {
          if (resp.ok) {
            const copy = resp.clone();
            caches.open(CACHE_NAME).then((c) => c.put(req, copy));
          }
          return resp;
        });
      })
    );
  }
});
