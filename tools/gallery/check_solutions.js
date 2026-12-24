// Evaluate on /solutions, /zh/solutions and their walkthroughs after hydration.
(async () => {
  const assert = (ok, message) => { if (!ok) throw new Error(message); };
  const visible = el => !!el.offsetWidth;
  const fits = () => assert(document.documentElement.scrollWidth <= innerWidth + 1, 'Page wider than viewport');
  const index = document.querySelector('.iso-atlas');
  const page = index || document.querySelector('.iso-blueprint');
  assert(page, 'Solutions page missing');
  const drawings = [...page.querySelectorAll('.iso-drawing img')];
  for (const img of drawings) {
    img.loading = 'eager';
    await img.decode();
    assert(img.naturalWidth && img.alt, 'Missing drawing or description');
  }
  await document.fonts.ready;
  fits();
  if (index) {
    const stories = [...index.querySelectorAll('.iso-study')];
    assert(stories.length >= 5 && new Set(stories.map(s => s.href)).size === stories.length, 'Incomplete index');
    for (const s of stories) {
      assert(s.querySelectorAll('.iso-drawing img').length === 2 && s.querySelector('h2'), 'Incomplete pair');
    }
    return stories.map(s => s.pathname);
  }
  const [plan, iso] = drawings;
  const project = page.querySelector('a[download]');
  const swap = page.querySelector('[data-swap]');
  const pair = page.querySelector('[data-pair]');
  assert(project && project.href.endsWith(project.download), 'Missing project');
  assert(visible(swap) && visible(pair) && visible(plan) && !visible(iso), 'Plan should be visible');
  swap.click();
  assert(!visible(plan) && visible(iso), 'Isometric view missing');
  pair.click();
  assert(visible(plan) && visible(iso) && pair.getAttribute('aria-pressed') === 'true', 'Comparison missing');
  fits();
  pair.click();
  assert(!visible(plan) && visible(iso), 'Lost selection after compare');
  iso.click();
  const dialog = document.querySelector('dialog.iso-enlarged[open]');
  assert(dialog, 'Missing enlarged diagram');
  const large = dialog.querySelector('img');
  await large.decode();
  assert(large.src === iso.closest('a').href, 'Wrong diagram in enlarged view');
  const [zoom, close] = dialog.querySelectorAll('button');
  zoom.click();
  assert(large.clientWidth >= large.naturalWidth, 'SVG still constrained');
  close.click();
  await new Promise(resolve => setTimeout(resolve, 350));
  assert(!document.querySelector('[data-ramka-portal] [data-ramka-slide]'), 'Native lightbox intercepted the diagram');
  swap.click();
  assert(visible(plan) && !visible(iso) && !dialog.open, 'Plan was not restored');
  return project.pathname;
})();
