import { stable } from '../plates/io.mjs'
export { stable }
export function name(value) {
  if (typeof value !== 'string' || !value.trim() || value.length > 512 || /[\x00-\x1f\x7f]/.test(value))
    throw Error('Invalid schema identifier.')
  return value
}
function dict(value) {
  if (!value || typeof value !== 'object' || Array.isArray(value))
    throw Error('Incomplete schema snapshot.')
  return value
}
function columnList(values) {
  if (!Array.isArray(values) || !values.length) throw Error('Missing foreign key columns.')
  return values.map(name)
}
function action(value) {
  const x = (value ?? 'no action').trim().toLowerCase()
  if (!['restrict', 'cascade', 'no action', 'set null', 'set default'].includes(x))
    throw Error('Unrecognized constraint action.')
  return x
}
const supported = ({ dialect, version }) =>
  (dialect === 'postgresql' && String(version) === '7') ||
  (dialect === 'sqlite' && String(version) === '6')
export function snapshot(raw) {
  const { dialect, version } = raw
  const pg = dialect === 'postgresql'
  if (!supported(raw)) throw Error('Expected SQLite v6 or PostgreSQL v7. Cannot infer a migration.')
  const key = (schema, table) => stable(dialect, schema, name(table))
  const tables = new Map(),
    edges = new Map()
  const sources = Object.values(dict(raw.tables))
  for (const t of sources) {
    const schema = pg ? name(t.schema || 'public') : ''
    const id = key(schema, t.name)
    if (tables.has(id)) throw Error('Duplicate table in schema.')
    const columns = Object.values(dict(t.columns))
      .map((c) => name(c.name))
      .sort()
    if (new Set(columns).size !== columns.length) throw Error('Duplicate column name.')
    tables.set(id, { id, schema, name: t.name, columns })
  }
  for (const t of sources) {
    const schema = pg ? t.schema || 'public' : ''
    const from = key(schema, t.name)
    for (const fk of Object.values(dict(t.foreignKeys))) {
      if (fk.tableFrom !== t.name || (fk.schemaFrom && fk.schemaFrom !== schema))
        throw Error('Foreign key source does not match its table.')
      const to = key(pg ? fk.schemaTo || 'public' : '', fk.tableTo)
      const left = columnList(fk.columnsFrom),
        right = columnList(fk.columnsTo)
      if (left.length !== right.length) throw Error('Mismatched foreign key column counts.')
      const origin = name(fk.name),
        onDelete = action(fk.onDelete),
        onUpdate = action(fk.onUpdate)
      const id = stable(from, left, to, right, onDelete, onUpdate, origin)
      if (edges.has(id)) throw Error('Duplicate foreign key identity.')
      if (
        !tables.has(to) ||
        left.some((c) => !tables.get(from).columns.includes(c)) ||
        right.some((c) => !tables.get(to).columns.includes(c))
      )
        throw Error('Missing referenced table or column for ' + origin)
      edges.set(id, { id, from, to, left, right, origin, onDelete, onUpdate, kind: 'foreign key' })
    }
  }
  return { dialect, version: String(version), id: raw.id, prevId: raw.prevId, tables, edges }
}

const count = (s) => ({
  tables: s.tables.size,
  columns: [...s.tables.values()].reduce((n, t) => n + t.columns.length, 0),
  foreignKeys: s.edges.size,
})
export const inventory = (s) => ({
  counts: count(s),
  tables: [...s.tables.values()],
  relations: [...s.edges.values()],
})
function subtract(a, b) {
  return [...a.values()].filter((row) => !b.has(row.id)).sort((x, y) => x.id.localeCompare(y.id))
}
function isolated(raw) {
  if (supported(raw)) return inventory(snapshot(raw))
  const tables = Object.values(dict(raw.tables)).map((t, i) => ({
    id: stable(i, name(t.name)),
    name: t.name,
    schema: t.schema ? name(t.schema) : '',
    columns: Object.values(dict(t.columns)).map((c) => name(c.name)),
  }))
  return { counts: { tables: tables.length }, tables, relations: [], unknownVersion: true }
}
export function compare(a, b) {
  if (!supported(a) || !supported(b))
    return {
      version: 1,
      kind: 'independent',
      reason: 'Unrecognized dialect or version. Only the explicit names are listed for this input.',
      before: isolated(a),
      after: isolated(b),
    }

  const before = snapshot(a),
    after = snapshot(b)
  const direct =
    typeof before.id === 'string' &&
    before.id.trim() &&
    typeof after.id === 'string' &&
    after.id.trim() &&
    before.id !== after.id &&
    before.id === after.prevId &&
    before.dialect === after.dialect &&
    before.version === after.version
  if (!direct)
    return {
      version: 1,
      kind: 'independent',
      reason: 'Migration chain or dialect mismatch. Compare each snapshot independently.',
      before: inventory(before),
      after: inventory(after),
    }
  const removed = subtract(before.edges, after.edges),
    added = subtract(after.edges, before.edges)
  const relations = [
    ...removed.map((e) => ({ ...e, change: 'removed' })),
    ...added.map((e) => ({ ...e, change: 'added' })),
  ]
  const changes = []
  for (const [source, other, change] of [
    [before, after, 'removed'],
    [after, before, 'added'],
  ]) {
    for (const t of source.tables.values()) {
      const otherColumns = new Set(other.tables.get(t.id)?.columns)
      for (const col of t.columns)
        if (!otherColumns.has(col))
          changes.push({ schema: t.schema, table: t.name, column: col, change })
    }
  }
  const touched = new Set(relations.flatMap((e) => [e.from, e.to]))
  const tables = [...new Map([...before.tables, ...after.tables]).values()].filter((t) =>
    touched.has(t.id),
  )
  const pairs = new Set(relations.map((e) => e.from + '-' + e.to))
  return {
    version: 1,
    kind: 'migration',
    dialect: after.dialect,
    snapshotVersion: after.version,
    before: count(before),
    after: count(after),
    tablesAdded: subtract(after.tables, before.tables),
    tablesRemoved: subtract(before.tables, after.tables),
    columns: changes,
    netColumns: count(after).columns - count(before).columns,
    foreignKeysAdded: added.length,
    foreignKeysRemoved: removed.length,
    tables,
    relations,
    pairs: pairs.size,
  }
}
