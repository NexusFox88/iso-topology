// Evaluate on a rendered homepage after .iso-source-demo[data-selected] appears.
(async () => {
  const assert = (ok, message) => { if (!ok) throw Error(message); };
  const root = document.querySelector('.iso-home');
  const data = window.isoWorkflowEvidence;
  assert(root && data, 'Workflow evidence did not load');
  const source = root.querySelector('.iso-source-demo');
  const bench = root.querySelector('.iso-workbench');
  const sections = [...bench.querySelectorAll('[data-workflow-panel]')];
  assert(sections.map(s => s.dataset.workflowPanel).join() === 'edit,source,studio' && sections.every(s=>s.offsetHeight), 'Missing workflow section');
  assert(!bench.querySelector('[role=tab]'), 'Workflow hidden behind tabs');
  assert(root.querySelector('[data-workflow-link="edit"]'), 'Missing replay action');
  const choice = source.querySelector('select');
  for (const id of ['api','worker','queue']) {
    if (id === 'worker') source.querySelector('[data-part-id=worker]').dispatchEvent(new MouseEvent('click',{bubbles:true}));
    else { choice.value = id; choice.dispatchEvent(new Event('change')); }
    assert(choice.value === id && source.dataset.selected === id, 'Inspector selection mismatch');
    assert(source.querySelector('code').textContent === data.checks.excerpts[id], 'Displayed source differs from actual project');
    assert(source.querySelector('.in-focus')?.dataset.partId===id, 'Selected node not highlighted');
  }
  if (innerWidth <= 760) assert(source.querySelector('.iso-source-canvas').getBoundingClientRect().top < source.querySelector('.iso-source-excerpt').getBoundingClientRect().top, 'Mobile source selection hides its visual result below the code');
  const preview = root.querySelector('.iso-revision-preview');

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
  const timeline = preview.querySelector('.iso-transport input');
  const visible = q => Number(preview.querySelector('.iso-playback ' + q).style.opacity) > 0;
  for (const [ms, expected] of [[0,'1000'],[2400,'1000'],[2900,'0000'],[4000,'0100'],[5800,'0110'],[7400,'0111'],[10000,'0111']]) {
    timeline.value = ms;
    timeline.dispatchEvent(new Event('input'));
    const state = ['[data-from="api"][data-to="worker"]','[data-part-id="queue"]',
      '[data-from="api"][data-to="queue"]','[data-from="queue"][data-to="worker"]'].map(q => +visible(q)).join('');
    assert(state === expected, 'Unexpected queue edit at ' + ms + 'ms');
  }
  assert(data.checks.existing_positions_preserved===5 && data.checks.reopened_svg_identical && data.checks.readability.crossings===0, 'Visible checks no longer match measured evidence');
  assert(data.checks.defects.filter(d=>d.severity==='warning').length===1,'Warning disclosure needs updating');
  const video=root.querySelector('video');
  const warning = root.querySelector('.iso-warning-label');
  assert(warning?.offsetHeight && getComputedStyle(warning).visibility === 'visible','Missing warning');
  warning.click();
  assert(root.querySelector('#routing-note').offsetHeight,'Warning details lost');
  warning.click();
  for (const line of root.querySelectorAll('.iso-revision-diff [role=button]')) {
    line.click();
    assert(line.classList.contains('is-current'), 'Diff line did not seek to corresponding step');
  }
  assert(video.controls && !video.autoplay, 'Video needs explicit user control');
  assert(video.querySelectorAll('track').length === 2, 'Localized captions missing');
  assert([...video.querySelectorAll('track')].every(t=>t.src.startsWith('blob:')), 'Captions depend on unsupported asset MIME types');
  assert([...root.querySelectorAll('.iso-work')].filter(n=>n.getBoundingClientRect().width).length===3, 'Supporting gallery must show three curated examples');
  assert(root.querySelectorAll('.iso-carousel-picker button').length===10, 'Hero lost examples');
  assert(document.documentElement.scrollWidth<=innerWidth,'Horizontal overflow');
  window.scrollTo({top:0,behavior:'instant'});
  return {sections: true, seek: true, source: true, revision: true, evidence: true, captions: true, overflow: false};
})();
