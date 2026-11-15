(() => {
  if (window.iridiumSourcePreview) return;
  window.iridiumSourcePreview = true;

  let dialog, title, description, custom, files, path, code, status, copy, controller, opener;
  let currentCode = '';
  const element = (tag, className, text) => {
    const node = document.createElement(tag);
    if (className) node.className = className;
    if (text) node.textContent = text;
    return node;
  };
  const button = (label, className, callback) => {
    const node = element('button', className, label);
    node.type = 'button';
    node.addEventListener('click', callback);
    return node;
  };

  function mount() {
    if (dialog?.isConnected) return;
    dialog = element('dialog', 'demo-source-drawer');
    dialog.id = 'demo-source-drawer';
    dialog.setAttribute('aria-labelledby', 'demo-source-title');
    const header = element('header', 'demo-source-header');
    const heading = element('div');
    heading.append(element('p', 'demo-source-eyebrow', 'IRIDIUM · GO SOURCE'));
    title = element('h2', '', 'How this page is built');
    title.id = 'demo-source-title';
    heading.append(title);
    const close = button('Close', 'ir-btn-outline', () => dialog.close());
    header.append(heading, close);
    description = element('p', 'demo-source-description');
    custom = element('p', 'demo-source-custom');
    files = element('nav', 'demo-source-files');
    files.setAttribute('aria-label', 'Source files');
    const toolbar = element('div', 'demo-source-toolbar');
    path = element('span', 'demo-source-path');
    copy = button('Copy code', 'ir-btn-outline', async () => {
      const value = currentCode;
      try {
        await navigator.clipboard.writeText(value);
        if (value === currentCode && dialog.open) status.textContent = 'Code copied.';
      } catch {
        status.textContent = 'Select the code to copy it. Clipboard access is unavailable.';
      }
    });
    copy.disabled = true;
    toolbar.append(path, copy);
    const pre = element('pre', 'demo-source-code');
    pre.tabIndex = 0;
    pre.setAttribute('aria-label', 'Go source code');
    code = element('code');
    pre.append(code);
    status = element('p', 'demo-source-status');
    status.setAttribute('role', 'status');
    status.setAttribute('aria-live', 'polite');
    dialog.append(header, description, custom, files, toolbar, pre, status);
    dialog.addEventListener('click', event => {
      if (event.target !== dialog) return;
      const rect = dialog.getBoundingClientRect();
      if (event.clientX < rect.left || event.clientX > rect.right || event.clientY < rect.top || event.clientY > rect.bottom) dialog.close();
    });
    dialog.addEventListener('close', () => {
      controller?.abort();
      document.documentElement.classList.remove('demo-source-open');
      if (opener?.isConnected) opener.focus();
    });
    document.body.append(dialog);
  }

  function selectFile(file, selected) {
    currentCode = file.code;
    // Source is displayed as text, so HTML or scripts in an example cannot execute.
    code.replaceChildren();
    const tokens = /\/\/[^\n]*|\/\*[\s\S]*?\*\/|"(?:\\.|[^"\\])*"|`[^`]*`|\b(?:package|import|func|return|if|else|for|range|switch|case|default|var|const|type|struct|map|defer|go|select|chan|nil|true|false)\b/g;
    let cursor = 0;
    for (const match of file.code.matchAll(tokens)) {
      code.append(document.createTextNode(file.code.slice(cursor, match.index)));
      const token = match[0];
      const kind = token.startsWith('/') ? 'comment' : token.startsWith('"') || token.startsWith('`') ? 'string' : 'keyword';
      code.append(element('span', 'demo-source-' + kind, token));
      cursor = match.index + token.length;
    }
    code.append(document.createTextNode(file.code.slice(cursor)));
    path.textContent = file.path;
    for (const item of files.children) item.setAttribute('aria-current', item === selected ? 'true' : 'false');
    code.parentElement.scrollTop = 0;
    code.parentElement.scrollLeft = 0;
    copy.disabled = false;
    status.textContent = '';
  }

  async function open(trigger) {
    mount();
    controller?.abort();
    const pending = new AbortController();
    controller = pending;
    opener = trigger;
    currentCode = '';
    title.textContent = 'How this page is built';
    description.textContent = 'Loading the source included in this demo build…';
    custom.hidden = true;
    files.replaceChildren();
    path.textContent = '';
    code.textContent = '';
    copy.disabled = true;
    status.textContent = '';
    dialog.setAttribute('aria-busy', 'true');
    if (!dialog.open) dialog.showModal();
    // On a phone the whole drawer scrolls; each page's source starts at the top.
    dialog.scrollTop = 0;
    document.documentElement.classList.add('demo-source-open');
    try {
      const response = await fetch('/admin/demo/source/' + encodeURIComponent(trigger.dataset.demoSource), { signal: pending.signal });
      if (!response.ok) throw new Error('Source unavailable');
      const page = await response.json();
      if (pending.signal.aborted || !dialog.open) return;
      title.textContent = page.title;
      description.textContent = page.description;
      custom.textContent = page.custom || '';
      custom.hidden = !page.custom;
      for (const file of page.files) {
        const item = button(file.path.split('/').pop(), 'demo-source-file', () => selectFile(file, item));
        item.title = file.path;
        files.append(item);
        if (files.children.length === 1) selectFile(file, item);
      }
    } catch (error) {
      if (pending.signal.aborted) return;
      description.textContent = 'The source could not be loaded.';
      status.textContent = 'Close this panel and try View code again.';
    } finally {
      if (controller === pending) dialog.setAttribute('aria-busy', 'false');
    }
  }

  document.addEventListener('click', event => {
    const trigger = event.target.closest?.('[data-demo-source]');
    if (!trigger) return;
    event.preventDefault();
    open(trigger);
  });
  // Closing before a page swap keeps the preview attached to the page that opened it.
  // Widgets poll and live tables refresh with swaps of their own; those leave the
  // page in place, so only a swap that replaces the body, the drawer or its
  // opener closes it.
  document.addEventListener('htmx:before:swap', event => {
    if (!dialog?.open) return;
    const detail = event.detail || {};
    let target = detail.ctx?.target || detail.target || event.target;
    if (typeof target === 'string') target = document.querySelector(target);
    if (typeof target?.contains !== 'function') return;
    if (target === document.body || target === document.documentElement || target.contains(dialog) || (opener && target.contains(opener))) dialog.close();
  });
})();
