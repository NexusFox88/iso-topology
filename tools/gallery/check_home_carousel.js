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
  if (innerWidth >= 1000) {
    assert(headline.getBoundingClientRect().height <= parseFloat(getComputedStyle(headline).lineHeight) * 2 + 1,
      'Desktop headline is squeezed into more than two lines');
  }
  assert(hero.getBoundingClientRect().bottom <= viewportHeight, 'Player needs vertical scrolling on first load');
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
  assert(document.documentElement.scrollWidth <= innerWidth, 'Horizontal page overflow');
  return {slides: buttons.length, links: (buttons.length - 1) * 4, stableStage: true, keyboard: true, nativeLinks: true};
})();
