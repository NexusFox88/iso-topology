import { writeBundle } from './bundle.js'
const [src, dir, base] = process.argv.slice(2)
if (!src || !dir) throw Error('Usage: node run.js PROJECT NEW_FOLDER [BASELINE]')
await writeBundle(dir, src, base)
