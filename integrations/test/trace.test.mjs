import { mkdtemp, readFile, readdir, rm, writeFile } from 'node:fs/promises'
import { execFileSync } from 'node:child_process'
import { tmpdir } from 'node:os'
import { join, resolve } from 'node:path'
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

test('Jaeger UI downloads match their original OTLP and reject legacy or empty exports', () => {
  assert.deepEqual(
    projectEvidence(analyze({ data: [sample] }, jaeger)),
    projectEvidence(analyze(sample, jaeger)),
  )
  assert.throws(() => analyze({ data: [] }, jaeger), /No spans/)
  assert.throws(() => analyze({ data: [{ processes: {}, spans: [] }] }, jaeger), /OTLP/)
  assert.throws(() => analyze({ data: [sample, sample] }, jaeger), /2 traces/)
  for (const trace of [0, '01', -1, 3, '2.0', 'undefined'])
    assert.throws(() => analyze({ data: [sample, sample] }, { ...jaeger, trace }), /trace number/)
})

test('selecting one request retains original span offsets and never mixes sibling requests', () => {
  const batch = structuredClone(sample)
  const branch = spans(batch)
  branch.unshift({ ...branch[0], traceId: 'another-request' })
  const wrapped = { data: [sample, batch] }
  assert.throws(() => analyze(wrapped, jaeger), /3 traces/)
  const single = analyze(wrapped, { ...jaeger, trace: 2 })
  assert.equal(single.spanCount, 1)
  assert.equal(single.links.length, 0)
  const selected = analyze(wrapped, { ...jaeger, trace: '3' })
  assert.deepEqual(selected.links, analyze(sample, jaeger).links)
  assert.equal(selected.nodes[0].time.ref, 'r0.s0.p1')
  assert.equal(selected.spanCount, analyze(sample, jaeger).spanCount)
})

test(
  'installed CLI exports one request and never replaces a report',
  { skip: !process.env.ISOTOPO_BINARY },
  async (t) => {
    const dir = await mkdtemp(join(tmpdir(), 'trace import-'))
    t.after(() => rm(dir, { recursive: true, force: true }))
    const input = 'two requests.json'
    const raw = JSON.stringify({ data: [sample, sample] })
    await writeFile(join(dir, input), raw)
    const run = (...args) =>
      JSON.parse(
        execFileSync(resolve(process.env.ISOTOPO_BINARY), ['import', 'jaeger', input, ...args], {
          cwd: dir,
          encoding: 'utf8',
          stdio: 'pipe',
        }),
      )
    assert.deepEqual(
      run('--list'),
      [1, 2].map((trace) => ({ trace, spans: 10, errors: 2 })),
    )
    assert.throws(() => run('--out', 'review'), /2 traces/)
    assert.deepEqual(await readdir(dir), [input])
    const options = ['--trace', '2', '--out', 'review']
    const report = run(...options)
    assert.equal(report.sheets, 2)
    const read = (name) => readFile(join(dir, 'review', name), 'utf8')
    const data = JSON.parse(await read('evidence.json'))
    assert.equal(data.trace, 2)
    assert.equal(data.entry, 1)
    assert.deepEqual(
      data.links,
      JSON.parse(JSON.stringify(projectEvidence(analyze(sample, jaeger)).links)),
    )
    for (const sheet of ['sheet-01', 'sheet-02']) {
      assert.equal(JSON.parse(await read(sheet + '.isotopo.json')).format, 'json')
      for (const projection of ['top', 'iso'])
        assert.match(await read(sheet + '-' + projection + '.svg'), /<svg/)
    }
    const html = await read('index.html')
    assert.ok(!html.includes(spans(sample)[0].traceId))
    assert.throws(() => run(...options), /new output directory/)
    assert.equal(await read('index.html'), html)
    assert.equal(await readFile(join(dir, input), 'utf8'), raw)
  },
)
