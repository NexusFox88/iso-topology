import { readFile, writeFile, mkdir } from 'node:fs/promises'
import { join } from 'node:path'
const root = process.argv[2]
if (!root) throw Error('Choose a new directory for the three example snapshots.')
await mkdir(root, { mode: 0o700 })
const snapshot = JSON.parse(await readFile(new URL('office.json', import.meta.url)))
for (const [id, name] of [
  [28, 'A08'],
  [38, 'B08'],
])
  snapshot.interfaces.find((p) => p.id === id).name = name
snapshot.interfaces.push({
  id: 37,
  name: 'B07',
  device: { id: 3 },
  untagged_vlan: null,
  tagged_vlans: [],
})
for (const [name, id] of [
  ['base', 28],
  ['wrong', 37],
  ['requested', 38],
]) {
  snapshot.cables.find((c) => c.id === 17).a_terminations[0].object_id = id
  await writeFile(join(root, name + '.json'), JSON.stringify(snapshot, null, 2) + '\n', { flag: 'wx' })
}
