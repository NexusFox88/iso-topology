import { isAbsolute, join } from 'node:path'
import { mkdir, realpath } from 'node:fs/promises'
import { fileURLToPath } from 'node:url'
import { createNativeEngine } from '../sdk/node.js'
import { blob } from '../action/run.js'
import { checkChange } from '../action/check.js'

export async function mergeRequest(env) {
  const {
    CI_PIPELINE_SOURCE,
    CI_MERGE_REQUEST_EVENT_TYPE,
    CI_PROJECT_DIR,
    CI_MERGE_REQUEST_DIFF_BASE_SHA: base,
    CI_COMMIT_SHA: head,
    PROJECT,
    POLICY,
    BINARY,
    VERSION,
  } = env
  if (
    CI_PIPELINE_SOURCE !== 'merge_request_event' ||
    CI_MERGE_REQUEST_EVENT_TYPE !== 'detached' ||
    !isAbsolute(CI_PROJECT_DIR) ||
    !isAbsolute(BINARY) ||
    !VERSION
  )
    throw Error('Expected a detached MR and a pinned CLI.')
  const root = await realpath(CI_PROJECT_DIR)
  const before = blob(base, PROJECT, root)
  const after = blob(head, PROJECT, root)
  const policy = JSON.parse(blob(base, POLICY, root))
  const output = join(root, 'diagram-artifacts')
  await mkdir(output, { mode: 0o700 })
  const engine = await createNativeEngine({ binary: BINARY, version: VERSION })
  try {
    return await checkChange(
      engine,
      engine.open(before),
      engine.open(after),
      policy,
      join(output, 'review'),
    )
  } finally {
    engine.dispose()
  }
}
if (process.argv[1] === fileURLToPath(import.meta.url)) {
  try {
    const { summary, verdict } = await mergeRequest(process.env)
    console.log(summary)
    process.exitCode = verdict.status === 'pass' ? 0 : 1
  } catch {
    console.error(
      'No complete diagram review. Check both Git objects, policy, checkout and pinned binary.',
    )
    process.exitCode = 2
  }
}
