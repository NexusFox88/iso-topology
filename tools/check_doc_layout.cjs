// Run against a Mintlify preview. Measure painted columns, since a zero gutter
// can still fit perfectly inside the document's scrollWidth.
const assert = require('node:assert/strict');

async function measure({dark, scroll}) {
  const rect = selector => document.querySelector(selector)?.getBoundingClientRect();
  const root = document.documentElement;
  root.classList.toggle('dark', dark);
  root.classList.toggle('light', !dark);
  // Mintlify restores the old scroll position on a theme change.
  const painted = () => new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve)));
  await document.fonts.ready;
  await painted();
  const scroller = document.querySelector('#sidebar-content [data-component-part="scroll-area-viewport"]');
  if (scroller) scroller.scrollTop = scroll ? 260 : 0;
  window.scrollTo({top: scroll ? 400 : 0, behavior: 'instant'});
  await painted();

  const sidebar = rect('#sidebar');
  const body = rect('#content');
  const title = rect('#page-title');
  const toc = rect('#table-of-contents-layout');
  const tabs = rect('#navbar .nav-tabs');
  const language = rect('#navbar [aria-expanded]');
  const search = rect('#search-bar-entry');
  return {
    x: body.left, end: root.clientWidth - body.right,
    header: getComputedStyle(document.querySelector('#navbar')).backgroundColor,
    aligned: Math.abs(title.left - body.left) < 1,
    overflow: root.scrollWidth - root.clientWidth,
    inlineOverflow: [...document.querySelectorAll('#content > :is([data-as="p"], h2, h3)')]
      .some(p => p.scrollWidth > p.clientWidth + 1),
    gutter: sidebar?.width ? body.left - sidebar.right : null,
    top: sidebar?.width ? sidebar.top - rect('#navbar').bottom : null,
    right: toc?.width ? toc.left - body.right : null,
    nav: tabs?.width ? Math.min(tabs.left - language.right, search.left - tabs.right) : null,
    pageScroll: window.scrollY, sidebarScroll: scroller?.scrollTop
  };
}

async function checkLayout(page, origin, resize) {
  const paths = ['/start', '/zh/start', '/integrations/vscode', '/zh/reference/fields',
    '/guides/cloud-services', '/reference/shapes-geometry', '/examples/neon-agent-debugging'];
  for (const path of paths) {
    await page.goto(origin + path);
    await page.waitForFunction(() => document.querySelector('#content[data-edition]') &&
      document.querySelector('#page-title'));
    const languages = await page.evaluate(() => ({
      inline: document.querySelectorAll('#content a[hreflang], #content .iso-reference a').length,
      filters: document.querySelectorAll('#content .iso-reference input').length,
    }));
    assert.equal(languages.inline, 0, path + ' repeats the language switch in the article');
    assert.equal(languages.filters, path === '/zh/reference/fields' ? 1 : 0, path + ' table filter');
    for (const width of [320, 390, 1023, 1024, 1279, 1280, 1412]) {
      await resize(width, 799);
      for (const scroll of [false, true]) {
        const dark = scroll !== path.startsWith('/zh/');
        const m = await page.evaluate(measure, {dark, scroll});
        const check = (ok, what) => assert.ok(ok,
          `${path} ${width}px dark=${dark} scroll=${scroll}: ${what} ${JSON.stringify(m)}`);
        check(m.aligned && m.overflow <= 1, 'heading alignment or page overflow');
        check(m.header.startsWith('rgb('), 'transparent sticky header');
        check(!m.inlineOverflow, 'text exceeds its column');
        if (width < 1024) {
          check(m.gutter === null && Math.min(m.x, m.end) >= 16, 'mobile insets');
        } else {
          check(m.gutter >= 32, 'sidebar too close to content');
          check(m.top >= -1 && m.nav >= 8, 'navigation collision');
          if (width >= 1280 && !path.startsWith('/integrations/') && path !== '/examples/neon-agent-debugging') {
            check(m.right >= 24, 'missing or crowded table of contents');
          }
          if (scroll && path.endsWith('/start')) check(m.sidebarScroll > 0, 'sidebar did not scroll');
        }
        if (scroll) check(m.pageScroll > 0, 'page did not scroll');
      }
    }
  }
  await resize(320, 720);
  for (const path of ['/', '/zh']) {
    await page.goto(origin + path);
    await page.waitForFunction(() => document.querySelector('.iso-carousel-controls'));
    const overflow = await page.evaluate(async () => {
      await document.fonts.ready;
      return document.documentElement.scrollWidth - document.documentElement.clientWidth;
    });
    assert.ok(overflow <= 1, `${path} carousel adds ${overflow}px of horizontal scroll`);
  }
}

module.exports = checkLayout;

if (require.main === module) {
  const {chromium} = require('playwright-core');
  (async () => {
    const browser = await chromium.launch({channel: 'chrome'});
    try {
      const page = await browser.newPage();
      await checkLayout(page, 'http://localhost:3173',
        (width, height) => page.setViewportSize({width, height}));
    } finally {
      await browser.close();
    }
  })().catch(error => { console.error(error); process.exitCode = 1; });
}
