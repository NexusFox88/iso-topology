// Production can keep the custom homepage mounted while its URL and sidebar
// change, without emitting mintlify:navigate. Use a fresh document whenever a
// route crosses a homepage boundary; ordinary documentation routes stay SPA.
(() => {
  const normalize = (path) => path.replace(/\/+$/, '') || '/';
  const isHome = (path) => path === '/' || path === '/zh';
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
      if (from !== to && (isHome(from) || isHome(to))) reload();
      return result;
    };
  }
  const recoverStaleHome = () => {
    const path = normalize(window.location.pathname);
    const home = document.querySelector('.iso-home[data-home-path]');
    if ((home && normalize(home.getAttribute('data-home-path')) !== path) ||
        (!home && isHome(path))) reload();
  };
  window.addEventListener('popstate', recoverStaleHome);
  window.addEventListener('mintlify:navigate', recoverStaleHome);
})();
