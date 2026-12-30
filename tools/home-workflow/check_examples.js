// Run on a freshly loaded English or Chinese landing page after hydration.
(async () => {
  const assert = (ok, why) => { if (!ok) throw Error(why); };
  const home = document.querySelector('.iso-home');
  const route = home.querySelector('.iso-route');
  const zones = home.querySelector('.iso-zones');
  const wait = async element => {
    const limit = performance.now() + 6000;
    while (element.hasAttribute('aria-busy') && performance.now() < limit) {
      await new Promise(resolve => setTimeout(resolve, 20));
    }
    assert(!element.hasAttribute('aria-busy'), 'Project did not finish loading');
  };
  const check = (section, path) => {
    const art = section.querySelector('.iso-sheet');
    const img = art.querySelector('img');
    const project = section.querySelector('a[download$=".isotopo.json"]');
    const svg = section.querySelector('a[download$=".svg"]');
    assert(img.alt && img.src === art.href && art.pathname === path + '.svg', 'Stale preview ' + path);
    assert(project.pathname === path + '.isotopo.json' && project.pathname.endsWith('/' + project.download), 'Stale project ' + path);
    assert(!svg || (svg.href === art.href && svg.pathname.endsWith('/' + svg.download)), 'Stale SVG ' + path);
  };
  const prompt = home.querySelector('.iso-agent-prompt');
  const setup = prompt.querySelector('.iso-manual-link').getBoundingClientRect();
  const summary = prompt.querySelector('summary').getBoundingClientRect();
  assert(setup.width && setup.right < summary.left, 'Installation and prompt controls overlap');
  for (const logo of prompt.querySelectorAll('img')) {
    const r = logo.getBoundingClientRect();
    assert(r.right <= setup.left || r.top >= setup.bottom, 'Installation link covers an agent logo');
  }
  const change = route.querySelector('.iso-route-controls button');
  const lines = route.querySelector('.iso-route-lines');
  check(route, '/assets/read-routing/primary');
  const status = route.querySelector('[aria-live]');
  const start = status.textContent;
  assert(home.querySelector('.iso-agent-prompt-actions a').hash === '#'+route.id, 'First edit anchor missing');
  assert(route.querySelector('.iso-route-controls a').search === '?example=replica', 'Wrong practice project');
  const original = lines.textContent;
  change.click();
  await wait(route);
  check(route, '/assets/read-routing/replica');
  assert(status.textContent !== start && route.hasAttribute('data-edited'), 'Missing read-path confirmation');
  assert(lines.children.length === 2 &&
    lines.firstChild.textContent === '- reports.port-back → primary.port-front' &&
    lines.lastChild.textContent === '+ reports.port-right → replica.port-front', 'Incorrect review output');
  change.click();
  await wait(route);
  check(route, '/assets/read-routing/primary');
  assert(status.textContent === start && !route.hasAttribute('data-edited'), 'Undo left stale confirmation');
  assert(lines.textContent === original, 'Undo lost the original routes');

  const [spread, outage] = zones.querySelectorAll('[role=switch]');
  const placement = async (file, pods, even, down) => {
    await wait(zones);
    check(zones, '/assets/eks/' + file);
    assert(zones.querySelector('strong').textContent === pods + ' / 12', 'Incorrect surviving pod count');
    assert(spread.getAttribute('aria-checked') === String(even) &&
      outage.getAttribute('aria-checked') === String(down), 'Switch state disagrees with diagram');
  };
  await placement('01-concentrated', 12, false, false);
  outage.click();
  await placement('02-zone-a-down', 4, false, true);
  spread.click();
  await placement('04-zone-a-down', 8, true, true);
  outage.click();
  await placement('03-distributed', 12, true, false);
  spread.click();
  await placement('01-concentrated', 12, false, false);
  // A second request can arrive before the first SVG decode finishes.
  spread.click(); outage.click();
  await placement('04-zone-a-down', 8, true, true);
  spread.click(); outage.click();
  await placement('01-concentrated', 12, false, false);

  const projects = home.querySelectorAll('.iso-project-grid a[download]');
  assert(projects.length === 3, 'Missing editable examples');
  for (const project of projects) {
    const image = project.parentElement.querySelector('img');
    assert(new URL(image.src).pathname.replace(/\.svg$/, '.isotopo.json') === project.pathname, 'Mismatched example');
  }
  const descriptor = Object.getOwnPropertyDescriptor(navigator, 'clipboard');
  let copied;
  try {
    Object.defineProperty(navigator, 'clipboard', {configurable:true, value:{writeText: async text => { copied = text; }}});
    home.querySelector('.iso-install button').click();
    assert(copied === 'npm install -g @nexusfox88/iso-topology@latest', 'Wrong installation command');
    home.querySelector('.iso-start-links button').click();
    assert(copied === prompt.querySelector('code').textContent, 'Footer request differs from hero');
  } finally {
    if (descriptor) Object.defineProperty(navigator, 'clipboard', descriptor);
    else delete navigator.clipboard;
  }
  assert(document.documentElement.scrollWidth <= innerWidth + 1, 'Page overflow');
  return {revisions:2, placements:4, examples:projects.length};
})();
