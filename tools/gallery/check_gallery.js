// Evaluate on /gallery after document load. Exercise actual image loading,
// including the lazy rows outside the initial viewport.
(async () => {
  const assert = (ok, message) => { if (!ok) throw new Error(message); };
  await document.fonts.ready;
  const gallery = document.querySelector('.iso-gallery');
  assert(gallery && gallery.querySelectorAll('h1').length === 1, 'Missing gallery heading');
  const featured = [...gallery.querySelectorAll('.iso-spotlights .iso-case-art')];
  assert(featured.length === 3, 'Missing featured examples');
  const rects = featured.map(art => art.getBoundingClientRect());
  if (innerWidth >= 1024) {
    assert(rects.every(r => Math.abs(r.bottom - rects[0].bottom) < 1), 'Artwork edges do not align');
    assert(rects[0].width >= Math.min(innerWidth, 1440) * .27, 'Artwork compressed into the reading column');
  }
  if (innerWidth >= 375 && innerWidth <= 430) {
    assert(rects[0].top + scrollY <= 280, 'Artwork starts too far down the page');
  }
  for (const link of gallery.querySelectorAll('.iso-collection-nav a[href^="#"]')) {
    assert(document.getElementById(link.hash.slice(1)), 'Broken section ' + link.hash);
  }
  const cases = [...gallery.querySelectorAll('[data-case]')];
  assert(cases.length && new Set(cases.map(c => c.dataset.case)).size === cases.length, 'Empty or duplicate cases');
  for (const item of cases) {
    const image = item.querySelector('img');
    image.loading = 'eager';
    assert(item.scrollWidth <= item.clientWidth + 1, 'Overflow in ' + item.dataset.case);
    assert(item.querySelector('h3 a').href === item.querySelector('.iso-case-art').href, 'Wrong example');
    assert(item.querySelector('a[download]') && item.querySelector('a[href$="#' + item.dataset.case + '"]'), 'Missing edit path');
  }
  await Promise.all(cases.map(item => item.querySelector('img').decode()));
  assert(document.documentElement.scrollWidth <= innerWidth, 'Horizontal overflow');
  return {examples: cases.length, firstArtwork: Math.round(rects[0].top + scrollY)};
})();
