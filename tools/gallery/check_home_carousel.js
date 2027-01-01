// Browser acceptance check: evaluate this file on a rendered EN or ZH homepage.
// It intentionally exercises the shipped DOM and listeners, not a mock carousel.
(async () => {
  const assert = (value, message) => { if (!value) throw new Error(message); };
  const hero = document.querySelector('.iso-carousel');
  assert(hero, 'Carousel did not initialize');
  const buttons = [...document.querySelectorAll('.iso-carousel-picker button')];
  const works = new Map([...document.querySelectorAll('.iso-work[data-work]')].map(w => [w.dataset.work, w]));
  assert(buttons.length === 9 && new Set(buttons.map(b => b.dataset.mark)).size === buttons.length, 'Missing artwork');
  const editors = new Map([['aws-dual-az','aws'], ['azure-hub','azure'], ['gcp-regions','gcp'], ['kubernetes-request','kubernetes']]);
  const image = hero.querySelector('.iso-system-art img');
  await document.fonts.ready;
  window.scrollTo({top: 0, behavior: 'instant'});
  await new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve)));
  const viewportHeight = window.visualViewport?.height || innerHeight;
  const headline = document.querySelector('.iso-dev-intro h1');
  const home = document.querySelector('.iso-home');
  const navAnchor = document.querySelector('#navbar a.select-none');
  assert(navAnchor && Math.abs(headline.getBoundingClientRect().left - navAnchor.getBoundingClientRect().left) < 1,
    'Homepage left edge is not aligned with navigation');
  if (innerWidth >= 1024) {
    const nav = document.querySelector('#navbar .nav-tabs').getBoundingClientRect();
    const search = document.querySelector('#search-bar-entry').getBoundingClientRect();
    assert(nav.right <= search.left && nav.bottom >= search.bottom, 'Tabs overlap search or leave the header');
  }
  const homeStyle = getComputedStyle(home);
  const navContainer = document.querySelector('#navbar > .mx-auto');
  const rightInset = innerWidth >= 1024 ? 48 : 16;
  assert(Math.abs(home.getBoundingClientRect().right - parseFloat(homeStyle.paddingRight) - (navContainer.getBoundingClientRect().right - rightInset)) < 1,
    'Homepage right edge is not aligned with navigation');
  assert([...home.querySelectorAll('.iso-stage button:not([data-rmiz-btn-zoom])')].every(el => getComputedStyle(el).borderRadius === '0px'), 'Stage buttons must be square');
  assert(headline.offsetHeight < parseFloat(getComputedStyle(headline).lineHeight) * 3, 'Title wraps excessively');
  const panel = home.querySelector('.iso-agent-prompt');
  const clients = panel.querySelector('.iso-agent-clients');
  const zh = home.lang === 'zh';
  assert(clients?.pathname === (zh ? '/zh/guides/agent-clients' : '/agent/clients'), 'Missing localized agent setup');
  assert(clients.querySelector('.iso-client-label').textContent === (zh ? '支持的编程助手' : 'Works well with'), 'Missing compatibility label');
  const names = [...clients.querySelectorAll('.iso-client')];
  assert(names.map(item => item.textContent).join() === 'Claude Code,Codex,Cursor,Antigravity CLI', 'Missing agent');
  assert(names.at(-1).querySelector('img').src.endsWith('/agents/antigravity-color.svg'), 'Wrong Antigravity mark');
  for (const item of names) {
    const mark = item.querySelector('img');
    await mark.decode();
    assert(mark.naturalWidth && mark.offsetWidth && mark.alt === '', 'Missing or redundant agent icon');
    assert(item.getBoundingClientRect().right <= clients.getBoundingClientRect().right + 1, 'Agent list overflow');
  }
  const film = home.querySelector('.iso-film');
  const video = film.querySelector('video');
  assert(video.controls && !video.autoplay && video.querySelectorAll('track').length === 2, 'Demo controls or captions missing');
  assert([...film.querySelectorAll('[data-seek]')].map(el => el.dataset.seek).join() === '0,9.2,24.9', 'Wrong demo chapters');
  assert(!home.querySelector('.iso-collection').offsetHeight, 'Gallery duplicates the carousel');
  const promptCopy = panel.querySelector('button');
  const request = panel.querySelector('code').textContent;
  assert(panel.querySelector('details a').getAttribute('href') === home.querySelector('.iso-dev-manual').getAttribute('href'), 'Manual setup link lost');
  assert(!request.includes('start-from-gallery') && request.split('\n').includes('npm install -g @nexusfox88/iso-topology@latest') &&
    request.includes('isotopo doctor') && request.includes('isotopo design system.d2 diagram'), 'Prompt not independent or lost install');
  assert(!request.split('\n').some(line => /^[ \t]+/.test(line)), 'Unexpected indentation');
  const details = panel.querySelector('details');
  details.open = false;
  assert(hero.getBoundingClientRect().bottom <= viewportHeight+1,'Diagram controls below fold');
  details.open = true;
  const block = panel.querySelector('pre');
  assert(block.offsetHeight && block.scrollWidth <= block.clientWidth + 1 && block.scrollHeight <= block.clientHeight + 1,'Prompt clipped');
  details.open = false;
  const art = hero.querySelector('.iso-system-art');
  const grid = getComputedStyle(hero, '::before');
  assert(grid.pointerEvents === 'none', 'Background intercepts diagram input');
  if (!matchMedia('(forced-colors:active)').matches) {
    assert(grid.backgroundImage.includes('30deg') && grid.backgroundImage.includes('150deg'), 'Grid axes must match the isometric drawing');
  }
  const project = hero.querySelector('.iso-carousel-edit');
  const picker = hero.querySelector('.iso-carousel-picker');
  assert(picker.offsetWidth && !picker.hidden, 'Example logos must be visible without opening a menu');
  assert(hero.querySelector('.iso-gallery-link').href === home.querySelector('.iso-view-all').href,'Missing gallery');
  const rail = hero.querySelector('.iso-system-bar').getBoundingClientRect();
  assert(Math.abs(rail.left - headline.getBoundingClientRect().left) < 1, 'Logo rail out of alignment');
  assert(!home.querySelector('.iso-change,.iso-workbench'), 'Tutorial controls in the homepage');
  const waitFor = async predicate => {
    for (let n = 0; n < 125; n++) {
      if (predicate()) return;
      await new Promise(r => setTimeout(r,40));
    }
    throw Error('Missing inline artwork: '+art.href);
  };
  const heights = [];
  for (const [i,btn] of buttons.entries()) {
    const prev = art.querySelector(':scope>svg');
    btn.click();
    await waitFor(() => art.querySelector(':scope>svg') && art.querySelector(':scope>svg') !== prev);
    await image.decode();
    const logo = btn.querySelector('.iso-mark');
    const asset = new Image();
    asset.src = logo.src || getComputedStyle(logo).maskImage.slice(5,-2);
    await asset.decode();
    assert(logo.offsetWidth && asset.naturalWidth && btn.tabIndex === 0 && btn.getAttribute('aria-pressed') === 'true','Selection mismatch');
    await waitFor(() => {
      const {left,right} = btn.getBoundingClientRect(), box = picker.getBoundingClientRect();
      return Math.abs((left + right - box.left - box.right) / 2) < 1;
    });
    assert(getComputedStyle(btn, '::after').content === 'none' && !getComputedStyle(btn).textDecorationLine.includes('underline'),
      'Logo must not have a tab indicator');
    // Mintlify serves the fallback img via its CDN. Match its exact asset path
    // and the inline drawing to the full-size URL, regardless of CDN parameters.
    assert(image.naturalWidth && image.naturalHeight && new URL(image.currentSrc).pathname.endsWith(art.pathname)
      && art.pathname === '/assets/plates/' + art.querySelector(':scope>svg').dataset.plate + '.svg', 'Artwork did not load');
    assert(project.pathname === art.pathname.replace(/\.svg$/, '.isotopo.json')
      && project.download === project.pathname.split('/').pop(), 'Incorrect project URL or filename');
    const editor = hero.querySelector('.iso-open-editor');
    const plate = art.querySelector(':scope>svg').dataset.plate;
    const slug = editors.get(plate);
    assert(slug ? editor?.href === 'https://nexusfox88.github.io/iso-topology/' + slug + '/' &&
      editor.offsetWidth > 0 && editor.textContent.includes(btn.title) : !editor, 'Incorrect editor for ' + art.pathname);
    assert(panel.querySelector('code').textContent === request, 'Example changed independent prompt');
    assert(buttons.filter(b => b.getAttribute('aria-pressed') === 'true').length === 1,'Ambiguous selection');
    heights.push(hero.getBoundingClientRect().height);
    if (i) {
      const source = works.get(plate);
      assert(source && source.querySelector('h3').textContent.includes(btn.title), 'Wrong project title');
      assert(hero.querySelector('.iso-plate-caption').textContent === source.querySelector('p').textContent,'Wrong use case');
      assert(hero.querySelector('.iso-carousel-edit').href === source.querySelector('a[download]').href, 'Stale editable project');
      assert(hero.querySelector('.iso-system-art').href === source.querySelector('.iso-work-art').href, 'Stale full-size image');
    } else assert(slug && !works.has(plate), 'Opening project must have a matching editor and unique artwork');
  }
  assert(Math.max(...heights) - Math.min(...heights) < 1, 'Art stage jumps between slides');
  const key = key => hero.dispatchEvent(new KeyboardEvent('keydown', {key, bubbles: true, cancelable: true}));
  key('ArrowRight'); assert(buttons[0].getAttribute('aria-pressed') === 'true', 'Forward wrap failed');
  key('ArrowLeft'); assert(buttons.at(-1).getAttribute('aria-pressed') === 'true', 'Back wrap failed');
  key('Home'); assert(buttons[0].getAttribute('aria-pressed') === 'true', 'Home failed');
  key('End'); assert(buttons.at(-1).getAttribute('aria-pressed') === 'true', 'End failed');
  buttons.at(-1).focus({preventScroll:true});
  buttons.at(-1).dispatchEvent(new KeyboardEvent('keydown', {key:'ArrowRight', bubbles:true}));
  assert(document.activeElement === buttons[0] && buttons.filter(b => b.tabIndex === 0).length === 1, 'Logo keyboard focus lost');
  // React's stale link listener must never receive an enhanced hero link click.
  let bubbled = false;
  const trap = () => { bubbled = true; };
  document.addEventListener('click', trap);
  const link = hero.querySelector('.iso-carousel-edit');
  const event = new MouseEvent('click', {bubbles: true, cancelable: true});
  event.preventDefault(); link.dispatchEvent(event);
  document.removeEventListener('click', trap);
  assert(!bubbled, 'Current link bubbled to stale framework navigation');
  key('Home');
  // Exercise both clipboard outcomes without changing the user's clipboard.
  const descriptor = Object.getOwnPropertyDescriptor(navigator, 'clipboard');
  let copied;
  try {
    Object.defineProperty(navigator, 'clipboard', {configurable: true, value: {writeText: async text => { copied = text; }}});
    promptCopy.click(); await new Promise(resolve => setTimeout(resolve, 0));
    assert(copied === panel.querySelector('code').textContent, 'Copied request lost context or changed the task');
    assert(promptCopy.textContent.includes('✓'), 'Copy completion is missing');
    assert(panel.querySelector('.iso-agent-prompt-status').getBoundingClientRect().height > 0, 'Copy feedback is not visible');
    key('ArrowRight');
    assert(promptCopy.textContent.includes('✓') && panel.querySelector('code').textContent === copied, 'Slide change reset copy feedback or the request');
    navigator.clipboard.writeText = async () => { throw new Error('Clipboard denied'); };
    promptCopy.click(); await new Promise(resolve => setTimeout(resolve, 0));
    const fallback = panel.querySelector('textarea');
    assert(!fallback.hidden && fallback.value === copied, 'Clipboard failure lost the full request');
    assert(!promptCopy.textContent.includes('✓'), 'Clipboard denial still claims successful copying');
    assert(fallback.selectionEnd === copied.length, 'Manual-copy fallback is not selected');
    key('ArrowRight');
    assert(!fallback.hidden && fallback.value === copied, 'Slide change discarded the independent manual-copy request');
    navigator.clipboard.writeText = async text => { copied = text; };
    promptCopy.click(); await new Promise(resolve => setTimeout(resolve, 0));
    assert(fallback.hidden && !fallback.value, 'Successful retry did not clear the manual-copy fallback');
  } finally {
    if (descriptor) Object.defineProperty(navigator, 'clipboard', descriptor);
    else delete navigator.clipboard;
    key('Home');
    document.activeElement?.blur(); window.scrollTo({top: 0, behavior: 'instant'});
  }
  await new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve)));
  assert(document.documentElement.scrollWidth <= innerWidth, 'Horizontal page overflow');
  return {slides: buttons.length, links: buttons.length * 2, stableStage: true, keyboard: true, nativeLinks: true, prompts: true, clipboardFallback: true};
})();
