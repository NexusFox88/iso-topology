import { readFile } from 'node:fs/promises'
import test from 'node:test'
import assert from 'node:assert/strict'
import { analyze, mergeBy } from '../trace/hops.js'
import { projectEvidence, laneProject } from '../trace/share.js'
import { page } from '../trace/report.js'
import { otel } from '../extensions/applications.js'
import { builder } from '../extensions/graph.js'

const sample = JSON.parse(await readFile(new URL('../trace/example/incident.json', import.meta.url)))
const jaeger = { mode: 'jaeger' }
const spans = (d) => d.resourceSpans[0].scopeSpans[0].spans

test('default cross-service results agree with the legacy adapter without inferred targets', () => {
  const g = builder()
  otel(g, sample)
  const { nodes, edges } = g.finish(),
    name = (id) => nodes.find((n) => n.id === id).sourceId
  const result = edges.map((e) => [name(e.from), name(e.to), e.samples].join()).sort()
  assert.deepEqual(
    analyze(sample)
      .links.map((e) => [e.from, e.to, e.hops].join())
      .sort(),
    result,
  )
  assert.equal(analyze(sample, jaeger).links.length, 5)
})
test('OTLP and Jaeger HTTP v3 give the same timings and inference. Parallel children overlap', () => {
  const model = analyze({ result: sample }, jaeger)
  const data = projectEvidence(model)
  assert.deepEqual(data, projectEvidence(analyze(sample, jaeger)))
  assert.equal(data.starts[0].selfMs, 50)
  assert.equal(data.links.find((l) => l.evidence === 'inferred').events[0].via, 'peer.service')
  assert.equal(data.links.filter((l) => l.events[0].status === 'timeout').length, 1)
  assert.equal(mergeBy(model.nodes, ['service'])[0].durationNanos, 350000000)
})
test('missing parents remain roots and trace boundaries isolate repeated span IDs', () => {
  const copy = structuredClone(sample)
  const branch = copy.resourceSpans[2].scopeSpans[0].spans[0]
  branch.traceId = 'missing'
  const data = projectEvidence(analyze(copy, jaeger))
  assert.equal(data.missingParents, 1)
  assert.equal(data.starts.length, 2)
  const loop = structuredClone(sample)
  spans(loop)[0].parentSpanId = spans(loop)[1].spanId
  assert.throws(() => analyze(loop, jaeger), /cycle/)
  spans(copy).push(spans(copy)[0])
  assert.throws(() => analyze(copy), /Duplicate/)
})
test('public evidence, project and HTML contain no raw endpoint, request, status message or IDs', () => {
  const doc = structuredClone(sample)
  const hidden = 'PRIVATE_INPUT_DO_NOT_SHARE'
  spans(doc)[0].attributes = [{ key: 'db.query.text', value: { stringValue: hidden } }]
  spans(doc)[0].name = hidden
  spans(doc)[0].status = { code: 2, message: hidden }
  doc.resourceSpans[0].resource.attributes[0].value.stringValue = hidden
  const trace = analyze(doc, jaeger)
  const data = projectEvidence(trace)
  for (const output of [page(data, []), JSON.stringify(data), JSON.stringify(laneProject(data.links))]) {
    for (const token of [hidden, spans(doc)[0].spanId, spans(doc)[0].traceId, 'deadline exceeded'])
      assert.ok(!output.includes(token))
  }
  assert.throws(() => projectEvidence(trace, { payment: '<unsafe>' }), /plain/)
})
