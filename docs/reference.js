// Progressive enhancement. The complete tables and links remain available without JS.
(() => {
  const searchable = /\/(fields|functions|options|mcp-tools|http|ICONS)$/;

  function addFilter(bar, content, zh, path) {
    const tables = Array.from(content.querySelectorAll('table')).map(table => {
      let wrapper = table;
      while (wrapper.parentElement !== content) wrapper = wrapper.parentElement;
      const prev = wrapper.previousElementSibling;
      const heading = prev?.matches('h2,h3') ? prev : null;
      const rows = Array.from(table.querySelectorAll('tbody tr'), row => ({
        row, text: [heading?.textContent, ...Array.from(row.cells, cell => cell.textContent)].join(' ').toLowerCase()
      }));
      return {rows, heading, wrapper};
    });
    const input = document.createElement('input');
    input.type = 'search';
    const label = zh ? '筛选当前页的表格' : 'Filter tables on this page';
    input.setAttribute('aria-label', label);
    input.placeholder = label;
    const count = document.createElement('output');
    count.setAttribute('aria-live', 'polite');
    const example = {fields: 'gridStep', functions: 'RenderScene', 'mcp-tools': 'iso_validate',
      options: '--reflow', ICONS: 'cloud', http: '/api/render'}[path.split('/').pop()];
    input.placeholder += (zh ? '，例如 ' : ', e.g. ') + example;
    bar.prepend(input, count);
    function update() {
      const words = input.value.trim().toLowerCase().split(/\s+/);
      let total = 0;
      for (const {rows, heading, wrapper} of tables) {
        let matches = 0;
        for (const {row, text} of rows) {
          row.hidden = !words.every(word => text.includes(word));
          if (!row.hidden) matches++;
        }
        total += matches;
        wrapper.hidden = !matches;
        if (heading) heading.hidden = !matches;
      }
      count.textContent = zh ? total + ' 项' : total + (total === 1 ? ' row' : ' rows');
    }
    input.addEventListener('input', update);
    input.addEventListener('keydown', event => {
      if (event.key === 'Escape') {
        input.value = '';
        update();
      }
    });
    update();
  }

  document.addEventListener('click', event => {
    const link = event.target.closest?.('a[href]');
    if (link?.hash && link.pathname === location.pathname) {
      const filter = document.querySelector('.iso-reference input');
      if (filter?.value) {
        filter.value = '';
        filter.dispatchEvent(new Event('input'));
      }
    }
  }, true);

  function mount() {
    const content = document.querySelector('div#content.mdx-content');
    if (!content) return;
    const url = location.pathname.replace(/\/+$/, '');
    const path = url.replace(/^\/zh\//, '/');
    if (!path || /^\/(?:zh|index|integrations|gallery|blog|solutions)$/.test(path)) return;
    if (content.dataset.pageHref && !content.dataset.pageHref.endsWith(url)) return;
    if (content.dataset.edition === url) return;
    if (content.querySelector('[data-home-path]')) return;
    if (searchable.test(path) && !content.querySelector('tbody tr')) return;
    const zh = path !== url;
    const post = content.querySelector('.iso-post-meta');
    const bar = document.createElement('div');
    bar.className = 'iso-reference not-prose';
    const alternate = document.createElement('a');
    // These two long-lived integration URLs predate the paired navigation.
    alternate.href = url === '/agent/clients' ? '/zh/guides/agent-clients'
      : url === '/zh/guides/agent-clients' ? '/agent/clients'
      : zh ? path : '/zh' + path;
    alternate.hreflang = alternate.lang = zh ? 'en' : 'zh';
    alternate.textContent = zh ? 'Read in English' : '阅读中文版';
    bar.append(alternate);
    if (searchable.test(path)) addFilter(bar, content, zh, path);
    for (const table of content.querySelectorAll('table')) {
      const labels = Array.from(table.querySelectorAll('thead th'), cell => cell.textContent.trim());
      table.dataset.columns = labels.length;
      for (const cell of table.querySelectorAll('tbody td')) {
        cell.dataset.field = labels[cell.cellIndex] || '';
      }
    }
    content.dataset.edition = url;
    if (!post) content.prepend(bar);
  }

  // Mintlify can swap only the article on client navigation.
  let pending = false;
  const schedule = () => {
    if (pending) return;
    pending = true;
    requestAnimationFrame(() => { pending = false; mount(); });
  };
  new MutationObserver(schedule).observe(document.documentElement, {childList: true, subtree: true});
  schedule();
})();
