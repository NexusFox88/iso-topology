// Only the Go verifier decides whether the exercise passes. These captions
// describe observed changes, including edits made in the YAML panel.
const byID = id => document.getElementById(id);
const labels = {old: 'SW-01', new: 'SW-02', lane1: 'Till 1', lane2: 'Till 2'};
const part = ref => ref.split('.')[0];

export function describeChanges(check, result, unchanged) {
  const panel = byID('difference');
  panel.replaceChildren();
  const add = (tag, text, parent = panel) => {
    const element = document.createElement(tag);
    element.textContent = text;
    parent.append(element);
    return element;
  };
  const {verdict, error} = result.comparison;
  if (error || !verdict) {
    add('strong', 'Could not compare these projects.');
    add('p', error || 'Check the source.');
    return;
  }
  panel.dataset.status = unchanged ? 'original' : verdict.status;
  if (unchanged) return;
  const edges = verdict.report.connections;
  const connected = edges.added || [];
  const lead = connected[0];
  const names = ref => Object.hasOwn(labels, part(ref)) ? labels[part(ref)] : part(ref);
  const route = lead ? `${names(lead.from)} → ${names(lead.to)}` : '';
  const heading = verdict.status === 'pass' ? 'Matches the task' :
    verdict.status === 'violation' ? 'Check the change' : 'Could not verify every route';
  add('strong', heading);
  let ports = panel;
  if (check.name === 'queue' && verdict.status === 'pass') {
    add('p', 'API → Worker').className = 'old-path';
    add('b', 'API → Queue → Worker');
    const count = Object.keys(check.before.layout_state.positions).length;
    add('p', `${count} positions and ${verdict.report.routes.unchanged} other routes preserved.`);
    ports = add('details', '');
    add('summary', 'Port changes', ports);
  } else if (route) add('p', route);
  for (const [sign, list] of [['−', edges.removed], ['+', connected]]) {
    for (const edge of list || []) add('code', `${sign} ${edge.from} → ${edge.to}`, ports);
  }
  for (const [id, expected] of Object.entries(check.expect.nodes?.labels || {})) {
    const actual = result.nodes.find(node => node.id === id);
    add('p', `${id} → ${actual?.label || 'missing'}` + (actual?.label === expected ? '' : ` (expected ${expected})`));
  }
  const target = check.expect.connections?.add[0];
  if (target && verdict.status === 'violation') {
    if (check.name === 'queue') add('p', 'Expected API → Queue → Worker and no direct dispatch.');
    else add('p', `Expected only ${names(target.from)} → ${names(target.to)}.`);
  }
  for (const issue of verdict.violations) {
    if (!['connections.add','connections.remove','nodes.labels'].includes(issue.rule)) {
      add('code', `${issue.rule} · ${issue.object}`);
    }
  }
  for (const route of verdict.unverified) add('p', `Unverified · ${route.from} → ${route.to}`);
}

// Match scene origins as well as scale. Never modify the downloadable SVG.
export function alignedViews(before, after, changes) {
  const frames = [before, after].map(source => {
    const svg = new DOMParser().parseFromString(source, 'image/svg+xml').documentElement;
    const [x, y, width, height] = svg.getAttribute('viewBox').trim().split(/[ ,]+/).map(Number);
    const tx = Number(svg.getAttribute('data-scene-tx'));
    const ty = Number(svg.getAttribute('data-scene-ty'));
    return {svg, tx, ty, left:x-tx, top:y-ty, right:x-tx+width, bottom:y-ty+height};
  });
  const left = Math.min(...frames.map(f => f.left));
  const top = Math.min(...frames.map(f => f.top));
  const width = Math.max(...frames.map(f => f.right)) - left;
  const height = Math.max(...frames.map(f => f.bottom)) - top;
  return frames.map(({svg, tx, ty}, index) => {
    // Emphasize only an unambiguous route. Its colour still identifies the
    // device, while the broken stroke belongs to the removed link only.
    for (const edge of changes?.[index ? 'added' : 'removed'] || []) {
      const paths = [...svg.querySelectorAll('path[data-connector]')].filter(p =>
        p.getAttribute('data-from') === part(edge.from) && p.getAttribute('data-to') === part(edge.to));
      if (paths.length !== 1) continue;
      const path = paths[0];
      path.setAttribute('stroke-width', Math.max(10, Number(path.getAttribute('stroke-width'))));
      if (!index) path.setAttribute('stroke-dasharray', '24 14');
    }
    const bounds = [left+tx, top+ty, width, height];
    svg.setAttribute('viewBox', bounds.join(' '));
    svg.setAttribute('width', width);
    svg.setAttribute('height', height);
    const bg = svg.querySelector('[data-layer="canvas-bg"]');
    if (bg) ['x','y','width','height'].forEach((name, i) => bg.setAttribute(name, bounds[i]));
    return new XMLSerializer().serializeToString(svg);
  });
}
