// Registration and keep-alive are shared by the launcher and rendered Go pages.
(() => {
  if (window.iridiumStart) return;
  // Seed the theme before Iridium's Alpine store initialises.
  try {
    if (localStorage.getItem('theme') === null) localStorage.setItem('theme', 'dark');
  } catch {}
  const renderedInstance = new URL(document.currentScript.src).searchParams.get('instance');
  const root = document.documentElement;
  if (renderedInstance) root.setAttribute('data-iridium-starting', 'Starting Iridium…');
  let controller = navigator.serviceWorker?.controller;
  navigator.serviceWorker?.addEventListener('controllerchange', () => {
    if (controller && renderedInstance) location.reload();
    controller = navigator.serviceWorker.controller;
  });

  window.iridiumStart = () => {
    // The launcher calls this on demand; Go pages reconnect automatically.
    return window.iridiumReady ??= start().catch(error => {
      window.iridiumReady = undefined;
      throw error;
    });
  };

  async function start() {
    if (!('serviceWorker' in navigator)) throw new Error('This demo needs a browser with service worker support.');
    const registration = await navigator.serviceWorker.register('/sw.js', { scope: '/', updateViaCache: 'none' });
    if (registration.active && !registration.installing && !registration.waiting) await registration.update();
    const worker = registration.installing ?? registration.waiting ?? registration.active;
    if (!worker) throw new Error('The demo worker could not be registered.');
    await new Promise((resolve, reject) => {
      const changed = () => {
        if (!['activated', 'redundant'].includes(worker.state)) return;
        worker.removeEventListener('statechange', changed);
        if (worker.state === 'activated') resolve();
        else reject(new Error('The demo worker could not start.'));
      };
      worker.addEventListener('statechange', changed);
      changed();
    });
    navigator.serviceWorker.startMessages();
    const manifest = await new Promise((resolve, reject) => {
      const timeout = setTimeout(() => { cleanup(); reject(new Error('Iridium took too long to start. Try again.')); }, 90_000);
      const cleanup = () => { clearTimeout(timeout); navigator.serviceWorker.removeEventListener('message', onMessage); };
      const onMessage = event => {
        if (event.source !== worker) return;
        if (event.data?.type === 'iridium-progress') window.dispatchEvent(new CustomEvent('iridium-progress', { detail: event.data }));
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
  }

  if (renderedInstance) window.iridiumStart().catch(error => root.setAttribute('data-iridium-starting', error.message));
})();
