(() => {
  if (window.northwindInteractions) return;
  window.northwindInteractions = true;
  const bound = new WeakSet();
  const selector = '.ir-persisted-notifications-trigger';

  document.addEventListener('alpine:init', () => {
    window.Alpine.interceptInit(element => {
      // Pending charts are empty. Ignoring them also skips Alpine's initialisation marker,
      // allowing the chart loader and attribute observer to create separate chart scopes.
      if (element.hasAttribute('data-apex-chart-pending')) element.removeAttribute('x-ignore');
    });
  }, { once: true });

  function bind(root) {
    if (!(root instanceof Element)) return;
    const triggers = [...root.querySelectorAll(selector)];
    if (root.matches(selector)) triggers.push(root);
    for (const trigger of triggers) {
      if (bound.has(trigger)) continue;
      // Opening the inbox must not also dismiss it as an outside click.
      trigger.addEventListener('click', event => event.stopPropagation());
      bound.add(trigger);
    }
  }

  function mount() {
    bind(document.body);
    new MutationObserver(records => {
      for (const record of records) {
        for (const node of record.addedNodes) bind(node);
      }
    }).observe(document.body, { childList: true, subtree: true });
  }

  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', mount, { once: true });
  else mount();
})();
