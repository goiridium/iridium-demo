(() => {
  const button = document.querySelector('[data-launch]');
  const label = document.querySelector('[data-launch-label]');
  const download = document.querySelector('[data-download]');
  const status = document.querySelector('[data-starting]');
  const progress = document.querySelector('[data-progress]');
  const percent = document.querySelector('[data-percent]');
  const detail = document.querySelector('[data-download-detail]');
  const size = document.querySelector('[data-download-size]');
  const mib = bytes => (bytes / 1048576).toFixed(1) + ' MiB';

  // The small manifest gives visitors the size before they download the app.
  fetch('/runtime/manifest.json', { cache: 'no-cache' }).then(response => {
    if (!response.ok) throw new Error('Download size unavailable');
    return response.json();
  }).then(manifest => { size.textContent = mib(manifest.gzipBytes) + ' compressed download · runs locally'; }).catch(() => {});

  window.addEventListener('iridium-progress', event => {
    const { phase, loaded, total } = event.detail;
    if (phase === 'download') {
      label.textContent = 'Downloading…';
      status.textContent = 'Downloading demo';
      const value = total > 0 ? Math.min(100, Math.floor(loaded / total * 100)) : 0;
      if (total > 0) progress.value = value;
      else progress.removeAttribute('value');
      percent.textContent = total > 0 ? value + '%' : '';
      detail.textContent = mib(loaded) + (total > 0 ? ' / ' + mib(total) : '') + ' received';
    } else if (phase === 'starting') {
      label.textContent = 'Starting…';
      status.textContent = 'Starting Iridium…';
      progress.value = 100;
      percent.textContent = '100%';
      detail.textContent = 'Preparing your local database and demo account.';
    }
  });

  button.addEventListener('click', async () => {
    button.disabled = true;
    label.textContent = 'Preparing…';
    download.hidden = false;
    download.removeAttribute('data-error');
    status.textContent = 'Preparing your browser…';
    progress.removeAttribute('value');
    percent.textContent = '';
    detail.textContent = 'The demo will open when it is ready.';
    try {
      await window.iridiumStart();
      if (!navigator.serviceWorker.controller) {
        await new Promise(resolve => {
          const controlled = () => {
            if (!navigator.serviceWorker.controller) return;
            navigator.serviceWorker.removeEventListener('controllerchange', controlled);
            resolve();
          };
          navigator.serviceWorker.addEventListener('controllerchange', controlled);
          controlled();
        });
      }
      label.textContent = 'Launching…';
      status.textContent = 'Ready. Opening Iridium…';
      progress.value = 100;
      percent.textContent = '100%';
      // A first visit to a deep link must keep its path, query and fragment.
      location.replace(['/', '/index.html', '/runtime/launch.html'].includes(location.pathname) ? '/admin' + location.search + location.hash : location.href);
    } catch (error) {
      download.setAttribute('data-error', '');
      status.textContent = error.message;
      detail.textContent = 'Check your connection and try again.';
      progress.value = 0;
      percent.textContent = '';
      label.textContent = 'Try again';
      button.disabled = false;
    }
  });
})();
