// These sources are copied from the published examples when the site is built.
const copy = {
  replica: {
    name: 'Read replica',
    title: 'Move reporting reads to the replica.',
    description: 'Follow the green arrow. Orders must still write to Primary.',
    guide: 'open-source-architecture-diagram-tools#move-just-the-reporting-query',
    hint: 'Change the read path below. Undo restores the previous connection.',
  },
  aws: {
    name: 'AWS · ECS',
    title: 'Rename the ECS service.',
    description: 'Change API / ECS to Orders, apply the label, then download the diagram and project.',
    guide: 'agent-isometric-cloud-architecture',
    hint: 'Select API / ECS. Type Orders in the label field and apply it.',
  },
};

export async function loadExercise(name) {
  if (!Object.hasOwn(copy, name)) return null;
  const response = await fetch(new URL(`./${name}.yaml`, import.meta.url));
  if (!response.ok) throw new Error('Exercise unavailable');
  const source = await response.text();
  if (!source.includes('nodes:') || source.trimStart().startsWith('<')) throw new Error('Invalid exercise');
  return {...copy[name], source};
}

// Restrict the shortcut to the exact authored read on this example. Never
// infer an edge from its index, or reset other edits to a stored snapshot.
const primary = 'from: reports.port-back, to: primary.port-front, routing: orthogonal';
const replica = 'from: reports.port-right, to: replica.port-front, waypoints: [{wx: 392, wy: 372}], routing: orthogonal';
export function readEdit(source) {
  const lines = source.split('\n');
  const isRead = line => /^\s*- \{ from: reports\./.test(line);
  if (lines.filter(isRead).length !== 1) return null;
  const index = lines.findIndex(isRead);
  const line = lines[index];
  const original = line.includes(primary);
  const current = original ? primary : replica;
  if (!line.trimStart().startsWith('- { ' + current + ',') ||
      line.includes('waypoints3d:') || (original && line.includes('waypoints:'))) return null;
  lines[index] = line.replace(current, original ? replica : primary);
  return {source: lines.join('\n'), target: original ? 'Replica' : 'Primary'};
}
