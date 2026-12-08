// Browser acceptance check: evaluate this file on a rendered EN or ZH homepage.
// It intentionally exercises the shipped DOM and listeners, not a mock carousel.
(async () => {
  const assert = (value, message) => { if (!value) throw new Error(message); };
  const hero = document.querySelector('.iso-carousel');
  assert(hero, 'Carousel did not initialize');
  const buttons = [...hero.querySelectorAll('.iso-carousel-picker button')];
  const works = [...document.querySelectorAll('.iso-work')];
  assert(buttons.length === works.length + 1, 'Missing artwork');
  const image = hero.querySelector('.iso-system-art img');
  await document.fonts.ready;
  window.scrollTo({top: 0, behavior: 'instant'});
  await new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve)));
  const viewportHeight = window.visualViewport?.height || innerHeight;
  const headline = document.querySelector('.iso-dev-intro h1');
  const home = document.querySelector('.iso-home');
  const navAnchor = innerWidth >= 1024 ? document.querySelector('#navbar .nav-tabs-item') : document.querySelector('#navbar a.select-none');
  assert(navAnchor && Math.abs(headline.getBoundingClientRect().left - navAnchor.getBoundingClientRect().left) < 1,
    'Homepage left edge is not aligned with navigation');
  const homeStyle = getComputedStyle(home);
  const navContainer = document.querySelector('#navbar > .mx-auto');
  const rightInset = innerWidth >= 1024 ? 48 : 16;
  assert(Math.abs(home.getBoundingClientRect().right - parseFloat(homeStyle.paddingRight) - (navContainer.getBoundingClientRect().right - rightInset)) < 1,
    'Homepage right edge is not aligned with navigation');
  assert([...home.querySelectorAll('button,.iso-primary')].every(el => getComputedStyle(el).borderRadius === '0px'),
    'Homepage actions must have square corners');

  if (innerWidth >= 1000) {
    assert(headline.getBoundingClientRect().height <= parseFloat(getComputedStyle(headline).lineHeight) * 2 + 1,
      'Desktop headline is squeezed into more than two lines');
  }
  assert(hero.getBoundingClientRect().bottom <= viewportHeight, 'Player needs vertical scrolling on first load');
  const panel = document.querySelector('.iso-agent-prompt');
  const promptCopy = panel.querySelector('button');
  const zh = document.querySelector('.iso-home').lang === 'zh';
  assert(panel && window.isoHomepagePrompts, 'Case prompts did not load');
  if (matchMedia('(min-width:1000px) and (min-height:720px)').matches) {
    assert(panel.closest('.iso-dev-intro'), 'Prompt is missing from the desktop introduction');
    assert(panel.getBoundingClientRect().bottom <= viewportHeight, 'Desktop prompt fell below the first screen');
    const gap = panel.getBoundingClientRect().top - document.querySelector('.iso-dev-intro-right').getBoundingClientRect().bottom;
    assert(gap >= 12 && gap <= 30, 'Prompt is detached from the primary actions');
  } else {
    assert(panel.previousElementSibling === hero, 'Small screens must show artwork before the prompt');
  }
  assert(document.querySelector('.iso-edit-demo').compareDocumentPosition(document.querySelector('#architecture-collection')) & Node.DOCUMENT_POSITION_FOLLOWING, 'Real edit demonstration is buried below the gallery');
  if (matchMedia('(min-width:1000px) and (min-height:720px)').matches) assert(getComputedStyle(document.querySelector('.iso-dev-intro .iso-actions')).display === 'none', 'Duplicate primary action in the introduction');
  const heights = [];
  for (let i = 0; i < buttons.length; i++) {
    buttons[i].click();
    await image.decode();
    assert(hero.querySelectorAll('[aria-pressed="true"]').length === 1, 'Ambiguous selection');
    assert(buttons[i].getAttribute('aria-pressed') === 'true', 'Wrong thumbnail selected');
    assert(hero.querySelector('.iso-carousel-count').textContent.startsWith(String(i + 1).padStart(2, '0')), 'Wrong count');
    assert(hero.querySelector('.iso-carousel-picker').getBoundingClientRect().bottom <= viewportHeight,
      'Slide controls fell below the viewport');
    assert(image.getBoundingClientRect().height > 80, 'Artwork collapsed to make the player fit');
    heights.push(hero.querySelector('.iso-system-art').getBoundingClientRect().height);
    const id = new URL(hero.querySelector('.iso-carousel-edit').href).hash.slice(1);
    const entry = window.isoHomepagePrompts[id];
    assert(entry && !promptCopy.disabled && panel.dataset.case === id, 'Prompt does not follow selected artwork');
    assert(panel.querySelector('.iso-agent-prompt-text').textContent === (zh ? entry.prompt_zh : entry.prompt), 'Wrong localized task');
    assert(entry.prompt.includes(`/guides/start-from-gallery#${id}`), 'Prompt links the wrong template');
    assert(panel.querySelector('pre > code'), 'Prompt lost its code block');
    const code = panel.querySelector('code');
    assert(code.textContent.startsWith(zh ? entry.summary_zh : entry.summary), 'Setup displaced the edit task');
    const pre = panel.querySelector('pre');
    assert(pre.clientHeight - code.getBoundingClientRect().height <= 30, 'Fixed-height code block added empty space');
    if (panel.closest('.iso-dev-intro')) {
      assert(panel.getBoundingClientRect().bottom <= viewportHeight, 'Current prompt fell below the first screen');
      assert(pre.scrollHeight <= pre.clientHeight + 1, 'Desktop prompt needs internal scrolling');
    }
    assert(panel.querySelector('code').textContent.includes(zh ? '安装' : 'Install iso-topology'), 'Visible prompt omits installation');
    if (i) {
      const source = works[i - 1];
      assert(image.src === source.querySelector('img').src, 'Image does not match selected case');
      assert(hero.querySelector('.iso-carousel-edit').href === source.querySelector('.iso-work-actions a:nth-child(3)').href, 'Stale Agent entry');
      const links = hero.querySelectorAll('.iso-system-caption > div > a');
      assert(links[0].href === source.querySelector('h3 a').href, 'Stale article');
      assert(links[1].href === source.querySelector('.iso-work-art').href, 'Stale image link');
      assert(links[2].href === source.querySelector('.iso-work-actions a:nth-child(2)').href, 'Stale editable source');
    }
  }
  assert(Math.max(...heights) - Math.min(...heights) < 1, 'Art stage jumps between slides');
  const key = key => hero.dispatchEvent(new KeyboardEvent('keydown', {key, bubbles: true, cancelable: true}));
  key('ArrowRight'); assert(buttons[0].getAttribute('aria-pressed') === 'true', 'Forward wrap failed');
  key('ArrowLeft'); assert(buttons.at(-1).getAttribute('aria-pressed') === 'true', 'Back wrap failed');
  key('Home'); assert(buttons[0].getAttribute('aria-pressed') === 'true', 'Home failed');
  key('End'); assert(buttons.at(-1).getAttribute('aria-pressed') === 'true', 'End failed');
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
    const entry = window.isoHomepagePrompts[panel.dataset.case];
    assert(copied === panel.querySelector('code').textContent, 'Copied request lost context or changed the task');
    assert(promptCopy.textContent.includes('✓'), 'Copy completion is missing');
    assert(panel.querySelector('.iso-agent-prompt-status').getBoundingClientRect().height > 0, 'Copy feedback is not visible');
    assert(hero.querySelector('.iso-carousel-play').textContent === '▷', 'Copying did not pause the slideshow');
    navigator.clipboard.writeText = async () => { throw new Error('Clipboard denied'); };
    promptCopy.click(); await new Promise(resolve => setTimeout(resolve, 0));
    const fallback = panel.querySelector('textarea');
    assert(!fallback.hidden && fallback.value === copied, 'Clipboard failure lost the full request');
    assert(!promptCopy.textContent.includes('✓'), 'Clipboard denial still claims successful copying');
    assert(fallback.selectionEnd === copied.length, 'Manual-copy fallback is not selected');
    key('ArrowRight');
    assert(fallback.hidden && !fallback.value, 'Stale fallback survived a slide change');
  } finally {
    if (descriptor) Object.defineProperty(navigator, 'clipboard', descriptor);
    else delete navigator.clipboard;
    key('Home');
    document.activeElement?.blur(); window.scrollTo({top: 0, behavior: 'instant'});
  }
  const start = document.querySelector('.iso-dev-intro .iso-primary');
  if (getComputedStyle(document.querySelector('.iso-dev-intro .iso-actions')).display !== 'none') {
    start.click();
    assert(document.activeElement === panel.querySelector('pre'), 'Start action does not reach the current prompt');
    document.activeElement.blur(); window.scrollTo({top: 0, behavior: 'instant'});
  }
  const bundle = window.isoHomepagePrompts;
  try {
    window.isoHomepagePrompts = {};
    window.dispatchEvent(new Event('iso-home-prompts-ready'));
    assert(promptCopy.disabled, 'Missing prompt data leaves a broken copy action enabled');
    assert(getComputedStyle(document.querySelector('.iso-dev-intro .iso-actions')).display !== 'none', 'Missing prompt data hides the fallback start action');
  } finally {
    window.isoHomepagePrompts = bundle;
    window.dispatchEvent(new Event('iso-home-prompts-ready'));
  }
  await new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve)));
  assert(document.documentElement.scrollWidth <= innerWidth, 'Horizontal page overflow');
  return {slides: buttons.length, links: (buttons.length - 1) * 4, stableStage: true, keyboard: true, nativeLinks: true, prompts: true, clipboardFallback: true};
})();
