// Mintlify can retain custom-mode homepage content after a client-side route
// change while the sidebar and URL already show the destination. Repair only
// that observed mismatch, after Mintlify reports that rendering has finished.
// API: https://www.mintlify.com/docs/customize/custom-scripts#run-code-on-every-page
(() => {
  const normalize = (path) => path.replace(/\/+$/, '') || '/';
  window.addEventListener('mintlify:navigate', () => {
    const path = normalize(window.location.pathname);
    const home = document.querySelector('.iso-home[data-home-path]');
    const expectedHome = path === '/' || path === '/zh';
    if ((home && normalize(home.dataset.homePath) !== path) ||
        (!home && expectedHome)) {
      window.location.reload();
    }
  });
})();
