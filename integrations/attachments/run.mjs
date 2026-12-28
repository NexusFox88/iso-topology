import { readFile } from 'node:fs/promises'
import { createNativeEngine } from '../sdk/node.js'
import { check, snapshot } from './snapshot.mjs'

const [file, output, prior, ...extra] = process.argv.slice(2)
if (!output || extra.length || (file === '--check' && !prior))
  throw Error(
    'Usage: run.mjs PROJECT NEW_FOLDER [PRIOR_FOLDER] or run.mjs --check PRIOR_FOLDER DOWNLOADS',
  )
if (file === '--check') {
  const result = await check(output, prior)
  console.log('Both PNGs match revision', result.revision)
} else {
  const engine = await createNativeEngine({ binary: process.env.ISOTOPO_BINARY })
  try {
    const result = await snapshot(engine, await readFile(file, 'utf8'), output, { previous: prior })
    console.log('Review', output + '/index.html', 'before sharing. Local revision', result.revision)
  } finally {
    engine.dispose()
  }
}
