// Production can keep the custom homepage mounted while its URL and sidebar
// change, without emitting mintlify:navigate. Use a fresh document whenever a
// route crosses a custom page boundary; ordinary documentation routes stay SPA.
(() => {
  const normalize = (path) => path.replace(/\/+$/, '') || '/';
  const isCollection = path => /^\/(?:zh\/)?(?:gallery|solutions|integrations|blog)$/.test(path);
  const isCustom = path => path === '/' || path === '/zh' || isCollection(path);
  // Use one native history entry for a collection visit. An SPA navigation
  // followed by a forced reload can race Back on the next document.
  document.addEventListener('click', event => {
    const link = event.target.closest?.('a[href]');
    if (!link || event.defaultPrevented || link.origin !== location.origin || link.hasAttribute('download')) return;
    const from = normalize(location.pathname);
    const to = normalize(link.pathname);
    if (from !== to && (isCollection(from) || isCollection(to))) event.stopPropagation();
  }, true);
  let reloading = false;
  const reload = () => {
    if (reloading) return;
    reloading = true;
    window.location.reload();
  };
  for (const method of ['pushState', 'replaceState']) {
    const original = window.history[method];
    window.history[method] = function (...args) {
      const from = normalize(window.location.pathname);
      const result = Reflect.apply(original, this, args);
      const to = normalize(window.location.pathname);
      if (from !== to && (isCustom(from) || isCustom(to))) reload();
      return result;
    };
  }
  const recoverStaleHome = () => {
    const path = normalize(window.location.pathname);
    const home = document.querySelector('[data-home-path]');
    if ((home && normalize(home.getAttribute('data-home-path')) !== path) ||
        (!home && isCustom(path))) reload();
  };
  window.addEventListener('popstate', recoverStaleHome);
  window.addEventListener('mintlify:navigate', recoverStaleHome);
})();
