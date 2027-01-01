// Evaluate on /gallery after document load. Exercise actual image loading,
// including the lazy rows outside the initial viewport.
(async () => {
  const assert = (ok, message) => { if (!ok) throw new Error(message); };
  await document.fonts.ready;
  const gallery = document.querySelector('.iso-gallery');
  assert(gallery && gallery.querySelectorAll('h1').length === 1, 'Missing gallery heading');
  const editors = [...gallery.querySelectorAll('.iso-open-editor')];
  assert(editors.length === 5 && editors.every(a => a.offsetWidth > 0), 'Missing direct editor');
  assert(editors.map(a => a.pathname.split('/').at(-2)).sort().join() === 'aws,azure,gcp,kubernetes,network',
    'Unexpected gallery editor destinations');
  const prints = [...gallery.querySelectorAll('.iso-print')];
  assert(prints.length === 36 && prints.some(card => card.querySelector('a[href$="/examples/neon-agent-debugging"]')), 'Incomplete gallery');
  const select = gallery.querySelector('.iso-filters select');
  const filters = [...select.options];
  for (const filter of filters.slice(1).concat(filters[0])) {
    const group = filter.value;
    select.value = group;
    select.dispatchEvent(new Event('change', {bubbles:true}));
    const shown = prints.filter(item => item.offsetWidth > 0);
    assert(shown.length && shown.length === prints.filter(item => group === 'All' || item.dataset.category === group).length,
      'Unexpected count in ' + group);
    assert(shown.every(item => group === 'All' || item.dataset.category === group), 'Filter mismatch');
  }
  assert(gallery.querySelector('.iso-filters [aria-live]').textContent.includes(String(prints.length)), 'Filter count stale');
  const task = gallery.querySelectorAll('.iso-filters select')[1];
  const search = gallery.querySelector('.iso-filters input');
  for (const option of [...task.options].slice(1)) {
    task.value = option.value;
    task.dispatchEvent(new Event('change', {bubbles:true}));
    assert(prints.some(item => !item.hidden), 'Empty task');
    assert(prints.every(item => item.hidden === (item.dataset.task !== task.value)), 'Task mismatch');
  }
  task.value = 'change';
  select.value = 'Azure';
  search.value = 'AZURE jobs';
  search.dispatchEvent(new Event('input', {bubbles:true}));
  assert(prints.filter(item => !item.hidden).length === 1 && !prints[1].hidden, 'Combined filters failed');
  search.value = 'no-project-has-this-name';
  search.dispatchEvent(new Event('input', {bubbles:true}));
  assert(prints.every(item => item.hidden), 'Stale results');
  gallery.querySelector('.iso-filters button').click();
  assert(prints.every(item => !item.hidden), 'Reset failed');
  const featured = prints.slice(0,3).map(item => item.querySelector('.iso-case-art'));
  // Exercise lazy rows in page order, allowing the browser to release decoded
  // images on small devices. Keep the native loading attribute intact.
  const decode = async img => {
    img.scrollIntoView({block:'center',behavior:'instant'});
    await new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve)));
    await img.decode();
    assert(img.naturalWidth > 0, 'No artwork ' + img.src);
  };
  for (const item of prints) {
    const img = item.querySelector('img');
    await decode(img);
    const project = item.querySelector('a[download]');
    assert(project.href === item.querySelector('.iso-case-art').href.replace(/\.svg$/, '.isotopo.json'), 'Wrong project');
    const guide = item.querySelector('.iso-print-actions a:not([download])');
    assert(guide.href === item.querySelector('h3 a').href, 'Title and guide disagree');
    assert(guide.pathname.startsWith('/zh/') === (gallery.lang === 'zh'), 'Wrong guide locale');
    assert(item.querySelector('.iso-change')?.textContent.trim() && item.querySelector('button[data-iso-copy]'), 'Missing edit');
    const res = await fetch(project.href);
    assert(res.ok && (await res.json()).source, 'Missing project ' + project.href);
  }
  assert(featured.length === 3, 'Missing featured examples');
  window.scrollTo({top:0,behavior:"instant"});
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
    await decode(image);
    assert(item.scrollWidth <= item.clientWidth + 1, 'Overflow in ' + item.dataset.case);
    assert(item.querySelector('h3 a').href === item.querySelector('.iso-case-art').href, 'Wrong example');
    assert(item.querySelector('a[download]') && item.querySelector('a[href$="#' + item.dataset.case + '"]'), 'Missing edit path');
  }
  window.scrollTo({top:0,behavior:'instant'});
  assert(document.documentElement.scrollWidth <= innerWidth, 'Horizontal overflow');
  return {projects: prints.length, examples: cases.length, firstArtwork: Math.round(rects[0].top + scrollY)};
})();
