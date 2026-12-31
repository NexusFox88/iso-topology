import { name, stable } from './schema.mjs'
export function lineage(manifest, erd) {
  const build = manifest.metadata
  if (
    !build?.project_name ||
    !build.generated_at ||
    build.project_name !== erd.metadata?.dbt_project_name ||
    build.generated_at !== erd.metadata.generated_at
  )
    throw Error('Regenerate dbterd output from this manifest. Build or project mismatch.')
  const byId = new Map(),
    relations = [],
    warnings = []
  for (const table of [
    ...Object.values(manifest.sources ?? {}),
    ...Object.values(manifest.nodes ?? {}),
  ]) {
    if (!['model', 'source', 'seed'].includes(table.resource_type)) continue
    const id = name(table.unique_id)
    if (byId.has(id)) throw Error('Duplicate dbt resource ID.')
    byId.set(id, { id, name: name(table.name), kind: table.resource_type })
  }
  const erdIds = new Set()
  for (const n of erd.nodes) {
    if (!byId.has(n.id) || erdIds.has(n.id)) throw Error('Unknown or duplicate dbterd resource.')
    erdIds.add(n.id)
  }
  for (const t of byId.values()) {
    if (t.kind !== 'model') continue
    const n = manifest.nodes[t.id]
    for (const from of n.depends_on.nodes) {
      if (!byId.has(from)) {
        warnings.push({ id: t.id, ref: name(from), reason: 'Unsupported lineage source' })
        continue
      }
      relations.push({ id: stable(from, t.id, 'feeds'), from, to: t.id, kind: 'feeds', origin: t.id })
    }
    for (const constraint of n.constraints || []) {
      if (constraint.type !== 'foreign_key') continue
      if (
        !byId.has(constraint.to) ||
        !constraint.columns?.length ||
        constraint.columns.length !== constraint.to_columns?.length
      ) {
        warnings.push({
          id: t.id,
          reason: 'Constraint does not declare both endpoints as resource and column IDs',
        })
        continue
      }
      relations.push({
        id: stable(t.id, constraint.columns, constraint.to, constraint.to_columns, 'constraint'),
        from: t.id,
        to: constraint.to,
        left: constraint.columns.map(name),
        right: constraint.to_columns.map(name),
        kind: 'declared constraint',
        origin: t.id,
      })
    }
  }
  const seen = new Set()
  for (const e of erd.edges) {
    const id = name(e.id),
      test = manifest.nodes[id]
    if (
      !test ||
      test.resource_type !== 'test' ||
      !['relationships', 'relationships_where'].includes(test.test_metadata?.name) ||
      !test.depends_on.nodes.includes(e.from_id) ||
      !test.depends_on.nodes.includes(e.to_id) ||
      !erdIds.has(e.from_id) ||
      !erdIds.has(e.to_id) ||
      seen.has(id) ||
      !e.from_columns?.length ||
      e.from_columns.length !== e.to_columns?.length ||
      (test.column_name && test.column_name !== e.from_columns[0]) ||
      (test.test_metadata.kwargs?.field && test.test_metadata.kwargs.field !== e.to_columns[0])
    )
      throw Error('Relationship test does not match the selected manifest.')
    seen.add(id)
    relations.push({
      id: stable(id),
      origin: id,
      from: e.from_id,
      to: e.to_id,
      left: e.from_columns.map(name),
      right: e.to_columns.map(name),
      kind: 'relationship test',
    })
  }
  for (const n of Object.values(manifest.nodes)) {
    if (
      n.resource_type === 'test' &&
      n.test_metadata?.name === 'relationships' &&
      !seen.has(n.unique_id)
    )
      warnings.push({ id: n.unique_id, reason: 'Test not present in dbterd output' })
  }
  return { version: 1, kind: 'dbt', tables: [...byId.values()], relations, warnings }
}
