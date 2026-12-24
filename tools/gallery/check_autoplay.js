// Evaluate on a freshly loaded, visible homepage with the pointer outside the hero.
(async () => {
  const hero = document.querySelector('.iso-carousel');
  const play = hero.querySelector('.iso-carousel-play');
  const selected = () => hero.querySelector('.iso-carousel-picker [aria-pressed="true"]');
  const layers = () => [...hero.querySelectorAll('.iso-system-art > svg')];
  const first = selected();
  const shifting = () => selected().getAnimations().some(a => a.id === 'logo-shift');
  const reduced = matchMedia('(prefers-reduced-motion: reduce)').matches;
  const wait = ms => new Promise(resolve => setTimeout(resolve, ms));
  const check = (ok, message) => { if (!ok) throw new Error(message); };
  async function waitFor(test, message) {
    const end = performance.now() + 3400;
    while (!test() && performance.now() < end) await wait(16);
    check(test(), message);
  }
  check(first && !document.hidden, 'Open the homepage in the foreground');
  await waitFor(() => layers().length === 1, 'Missing first SVG');
  if (reduced) {
    await wait(3100);
    check(first === selected(), 'Unexpected autoplay with reduced motion');
    const initial = layers()[0];
    hero.querySelector('.iso-carousel-controls button:last-child').click();
    await waitFor(() => layers()[0] !== initial, 'Manual next failed');
    check(!shifting(), 'Logo motion with reduced motion');
    check(layers().length === 1 && !layers()[0].getAnimations().length, 'Unexpected crossfade with reduced motion');
    return;
  }
  await waitFor(() => layers().length === 2, 'No automatic crossfade');
  const [incoming, outgoing] = layers();
  check(first !== selected(), 'No automatic advance');
  check(shifting(), 'Wordmarks did not move with the automatic transition');
  const ids = [...hero.querySelectorAll('.iso-system-art > svg [id]')].map(node => node.id);
  check(ids.length === new Set(ids).size, 'SVG paint servers collide during fade');
  check(getComputedStyle(outgoing).pointerEvents === 'none', 'Old drawing intercepts clicks');
  check(hero.querySelector('.iso-carousel-edit').download === incoming.dataset.plate + '.isotopo.json', 'Stale project during fade');
  const opacity = node => Number(getComputedStyle(node).opacity);
  await waitFor(() => opacity(incoming) > .1 && opacity(incoming) < .9 && opacity(outgoing) > .1 && opacity(outgoing) < .9,
    'Drawings did not fade together');
  await waitFor(() => !outgoing.isConnected && opacity(incoming) === 1, 'Old artwork left behind');
  first.click();
  await wait(3100);
  check(first === selected(), 'Manual selection did not hold');
  play.click();
  await waitFor(() => first !== selected(), 'Play did not resume');
  play.click();
  const paused = selected();
  await wait(3100);
  check(paused === selected() && layers().length === 1, 'Pause did not hold');
})();
