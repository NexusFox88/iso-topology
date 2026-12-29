// These sources are copied from the published examples when the site is built.
const copy = {
  queue: {
    name: 'Background jobs',
    title: 'Put a queue between API and Worker.',
    description: 'Split one connection. Check that all five services stay in place.',
    guide: 'articles/edit-architecture-diagrams-with-ai',
    action: 'Insert queue',
  },
  store: {
    name: 'Store network',
    title: 'Move Till 2 to SW-02.',
    description: 'Leave Till 1 on SW-01. Follow the orange cable to the second till.',
    guide: 'articles/switch-migration-wiring-diagram',
    action: 'Move cable',
  },
  sql: {
    name: 'SQL agent',
    title: 'Where does the query get checked?',
    description: 'Rename Check to Compile. Keep the step between Draft SQL and Run SQL.',
    guide: 'examples/langchain-sql-agent',
    action: 'Rename Check to Compile',
  },
  team: {
    name: 'Support team',
    title: 'Who handles a return?',
    description: 'Rename Orders to Delivery and Returns to Policy FAQ. Keep both handoffs intact.',
    guide: 'examples/langchain-multi-agent',
    action: 'Rename both specialists',
  },
  replica: {
    name: 'Read replica',
    title: 'Move reporting reads to the replica.',
    description: 'Follow the green arrow. Orders must still write to Primary.',
    guide: 'guides/open-source-architecture-diagram-tools#move-just-the-reporting-query',
    hint: 'Change the read path below. Undo restores the previous connection.',
  },
  aws: {
    name: 'AWS · ECS',
    title: 'Rename the ECS service.',
    description: 'Change API / ECS to Orders, apply the label, then download the diagram and project.',
    guide: 'guides/agent-isometric-cloud-architecture',
    hint: 'Select API / ECS. Type Orders in the label field and apply it.',
  },
};

export const isExercise = name => Object.hasOwn(copy, name);

async function jsonFile(path) {
  const response = await fetch(new URL(path, import.meta.url));
  if (!response.ok) throw new Error('Exercise unavailable');
  return response.json();
}

export async function loadExercise(name) {
  if (copy[name]?.action) {
    const [before, expect] = await Promise.all([
      jsonFile(`./` + name + '.isotopo.json'), jsonFile('./' + name + '.rule.json'),
    ]);
    return {...copy[name], source: before.source, check: {name, before, expect}};
  }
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
