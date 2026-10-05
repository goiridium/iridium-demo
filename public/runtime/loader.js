(async () => {
  try {
    await window.iridiumReady;
    if (!navigator.serviceWorker.controller) {
      await new Promise(resolve => navigator.serviceWorker.addEventListener('controllerchange', resolve, { once: true }));
    }
    location.replace(location.pathname === '/' || location.pathname === '/index.html' ? '/admin' + location.search + location.hash : location.href);
  } catch (error) {
    document.querySelector('[data-starting]').textContent = error.message;
  }
})();
