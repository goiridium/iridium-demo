// Registration and keep-alive are shared by the loader and rendered Go pages.
(() => {
  if (window.iridiumReady) return;
  const renderedInstance = new URL(document.currentScript.src).searchParams.get('instance');
  const root = document.documentElement;
  if (renderedInstance) root.setAttribute('data-iridium-starting', 'Starting Iridium…');
  let controller = navigator.serviceWorker?.controller;
  navigator.serviceWorker?.addEventListener('controllerchange', () => {
    if (controller) location.reload();
    controller = navigator.serviceWorker.controller;
  });
  window.iridiumReady = (async () => {
    if (!('serviceWorker' in navigator)) throw new Error('This demo needs a browser with service worker support.');
    const registration = await navigator.serviceWorker.register('/sw.js', { scope: '/', updateViaCache: 'none' });
    if (registration.active && !registration.installing && !registration.waiting) await registration.update();
    const worker = registration.installing ?? registration.waiting ?? registration.active;
    if (!worker) throw new Error('The demo worker could not be registered.');
    await new Promise((resolve, reject) => {
      if (worker.state === 'activated') return resolve();
      worker.addEventListener('statechange', () => {
        if (worker.state === 'activated') resolve();
        if (worker.state === 'redundant') reject(new Error('The demo worker could not start.'));
      });
    });
    navigator.serviceWorker.startMessages();
    const manifest = await new Promise((resolve, reject) => {
      const timeout = setTimeout(() => { cleanup(); reject(new Error('Iridium took too long to start. Reload to try again.')); }, 90_000);
      const cleanup = () => { clearTimeout(timeout); navigator.serviceWorker.removeEventListener('message', onMessage); };
      const onMessage = event => {
        if (event.source !== worker) return;
        if (event.data?.type === 'iridium-ready') { cleanup(); resolve(event.data); }
        if (event.data?.type === 'iridium-error') { cleanup(); reject(new Error(event.data.message)); }
      };
      navigator.serviceWorker.addEventListener('message', onMessage);
      worker.postMessage('boot');
    });
    // A page served just before a worker restart carries the previous session.
    if (renderedInstance && renderedInstance !== manifest.instance) {
      location.reload();
      return new Promise(() => {});
    }
    root.dataset.iridiumBootMs = String(manifest.totalMs);
    root.dataset.iridiumGoMs = String(manifest.goMs);
    root.removeAttribute('data-iridium-starting');
    // Idle workers can still be stopped by the browser, especially in hidden tabs.
    const ping = () => { if (document.visibilityState === 'visible') navigator.serviceWorker.controller?.postMessage('ping'); };
    setInterval(ping, 20_000);
    document.addEventListener('visibilitychange', ping);
    return manifest;
  })();
  window.iridiumReady.catch(error => {
    const status = document.querySelector('[data-starting]');
    if (status) status.textContent = error.message;
    else root.setAttribute('data-iridium-starting', error.message);
  });
})();
