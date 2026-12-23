// Evaluate on a rendered homepage after .iso-source-demo[data-selected] appears.
(async () => {
  const assert = (ok, message) => { if (!ok) throw Error(message); };
  const root = document.querySelector('.iso-home');
  const data = window.isoWorkflowEvidence;
  assert(root && data, 'Workflow evidence did not load');
  const source = root.querySelector('.iso-source-demo');
  const bench = root.querySelector('.iso-workbench');
  const tabs = [...bench.querySelectorAll('[data-workflow-tab]')];
  const select = name => tabs.find(t => t.dataset.workflowTab === name).click();
  select('source');
  for (const tab of tabs) {
    tab.click();
    assert(bench.querySelectorAll('[role="tabpanel"]:not([hidden])').length === 1, 'Multiple workflow panels visible');
    assert(tab.getAttribute('aria-selected') === 'true', 'Selected workflow tab not announced');
    assert(document.getElementById(tab.getAttribute('aria-controls'))?.hidden === false, 'Tab does not control the visible panel');
  }
  tabs[2].dispatchEvent(new KeyboardEvent('keydown', {key:'ArrowRight',bubbles:true,cancelable:true}));
  assert(document.activeElement === tabs[0] && bench.dataset.panel === 'source', 'Workflow keyboard navigation failed');
  tabs[2].focus();
  tabs[2].dispatchEvent(new KeyboardEvent('keydown', {key:' ',bubbles:true,cancelable:true}));
  assert(bench.dataset.panel === 'studio', 'Space does not activate the focused workflow tab');
  for (const link of root.querySelectorAll('[data-workflow-link]')) {
    link.click();
    assert(bench.dataset.panel === link.dataset.workflowLink, 'Feature link opens the wrong workflow');
  }
  assert(root.querySelector('[data-workflow-link="edit"]'), 'Missing direct link to the edit');
  assert(!root.querySelector('.iso-capabilities'), 'Duplicate feature section above workbench');
  select('source');
  for (const id of ['api','worker','queue']) {
    source.querySelector(`[data-source-id="${id}"]`).click();
    assert(source.querySelector('code').textContent === data.checks.excerpts[id], 'Displayed source differs from actual project');
    assert(source.querySelectorAll('[aria-pressed="true"]').length === 1, 'Ambiguous source selection');
    assert([...source.querySelectorAll(`[data-part-id="${id}"]`)].every(n => n.style.opacity === '1'), 'Selected node not highlighted');
  }
  if (innerWidth <= 760) assert(source.querySelector('.iso-source-canvas').getBoundingClientRect().top < source.querySelector('.iso-source-excerpt').getBoundingClientRect().top, 'Mobile source selection hides its visual result below the code');
  const preview = root.querySelector('.iso-revision-preview');
  select('edit');
  preview.scrollIntoView({block: 'center', behavior: 'instant'});
  const heights = [];
  for (const name of ['before','after']) {
    preview.querySelector(`[data-revision="${name}"]`).click();
    await preview.querySelector('img').decode();
    assert(preview.querySelector('img').src.endsWith(`/${name}.svg`), 'Wrong revision image');
    assert(preview.querySelector('a').href.endsWith(`/${name}.isotopo.json`), 'Wrong revision download');
    heights.push(preview.getBoundingClientRect().height);
  }
  assert(Math.abs(heights[0]-heights[1])<1,'Revision changes make the page jump');
  assert(data.checks.existing_positions_preserved===5 && data.checks.reopened_svg_identical && data.checks.readability.crossings===0, 'Visible checks no longer match measured evidence');
  assert(data.checks.defects.filter(d=>d.severity==='warning').length===1,'Warning disclosure needs updating');
  const video=root.querySelector('video');
  select('studio');
  assert(video.controls && !video.autoplay, 'Video needs explicit user control');
  assert(video.querySelectorAll('track').length === 2, 'Localized captions missing');
  assert([...video.querySelectorAll('track')].every(t=>t.src.startsWith('blob:')), 'Captions depend on unsupported asset MIME types');
  assert([...root.querySelectorAll('.iso-work')].filter(n=>n.getBoundingClientRect().width).length===3, 'Supporting gallery must show three curated examples');
  assert(root.querySelectorAll('.iso-carousel-picker button').length===13, 'Hero lost examples');
  assert(document.documentElement.scrollWidth<=innerWidth,'Horizontal overflow');
  select('source');
  return {tabs: true, keyboard: true, featureLinks: true, source: true, revision: true, evidence: true, captions: true, overflow: false};
})();
