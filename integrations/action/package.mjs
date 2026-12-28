// Assemble a source-only composite action. No npm install or build on the runner.
import { copyFile, mkdir, writeFile } from 'node:fs/promises'
import { join, resolve } from 'node:path'

if (process.argv.length !== 3) throw Error('Supply a new directory for the action.')
const out = resolve(process.argv[2])
await mkdir(out)
for (const name of ['action', 'sdk']) await mkdir(join(out, name))
for (const [source, target] of [
  ['../../LICENSE', 'LICENSE'],
  ['action.yml', 'action.yml'],
  ['package.json', 'package.json'],
  ['README.md', 'README.md'],
  ...['main.js', 'run.js', 'check.js', 'report.js', 'comment.js', 'summary.js'].map((file) => [file, 'action/' + file]),
  ...['node.js', 'project.js', 'index.js', 'targets.js'].map((file) => ['../sdk/' + file, 'sdk/' + file]),
])
  await copyFile(new URL(source, import.meta.url), join(out, target))
await writeFile(join(out, 'main.js'), "import './action/main.js'\n", { flag: 'wx' })
