import { json, text, fail } from '../plates/io.mjs'
import { tofu, plan } from './plan.mjs'
import { report } from './report.mjs'
try {
  const [mode, a, b, c] = process.argv.slice(2)
  if (mode === 'tofu' && a && b && !c) {
    const dot = await text(a)
    await report(
      b,
      'OpenTofu dependencies',
      'The arrow points from a dependent to its prerequisite. The full DOT source accompanies the graph.',
      tofu(dot),
      null,
      new Map([['source.dot', dot]]),
    )
  } else if (mode === 'plan' && c) {
    await report(
      c,
      'Terraform change review',
      'Resource instances are counted separately from their configuration. Only explicit references are shown. Check unresolved entries before review.',
      plan(await json(b)),
      plan(await json(a)),
    )
  } else throw Error('Use tofu GRAPH.dot NEW_DIR or plan BASE.json CANDIDATE.json NEW_DIR.')
} catch (err) {
  fail(err)
}
