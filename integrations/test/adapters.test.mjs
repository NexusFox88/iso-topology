import test from 'node:test'
import assert from 'node:assert/strict'
import { writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { descriptor } from '../extensions/catalog.js'
import { convert } from '../extensions/adapter.js'
import { createNativeEngine } from '../sdk/node.js'

const secret = 'EXCLUDE-THIS-VALUE'
const cases = {
  terraform: {
    input: {
      planned_values: { sensitive: secret },
      configuration: {
        root_module: {
          resources: [
            {
              address: 'aws_instance.app',
              type: 'aws_instance',
              name: 'app',
              expressions: {
                network: { references: ['aws_vpc.primary.id', 'aws_vpc.primary'] },
                password: { constant_value: secret },
              },
            },
            { address: 'aws_vpc.primary', type: 'aws_vpc', name: 'primary' },
          ],
        },
      },
    },
    verify(g) {
      assert.deepEqual(
        g.edges.map((e) => e.kind),
        ['reference'],
      )
      assert.equal(g.nodes[1].sourceId, 'aws_vpc.primary')
    },
  },
  compose: {
    input: {
      services: {
        api: {
          environment: { SECRET: secret },
          depends_on: { db: { condition: 'service_healthy' } },
          ports: ['127.0.0.1:3000:80'],
          networks: ['private'],
        },
        db: { networks: ['private'], volumes: ['disk:/data', '/' + secret + ':/ignored'] },
      },
      volumes: { disk: {} },
    },
    verify(g) {
      assert.deepEqual(g.nodes[0].ports, [80])
      assert.deepEqual(
        g.edges.map((e) => e.kind),
        ['depends_on', 'member', 'member', 'mount'],
      )
    },
  },
  kubernetes: {
    input: [
      ...['dev', 'prod'].map((namespace) => ({
        kind: 'Deployment',
        metadata: { namespace, name: 'api' },
        spec: {
          template: {
            metadata: { labels: { tier: 'web' } },
            spec: { containers: [{ env: [secret] }] },
          },
        },
      })),
      {
        kind: 'Service',
        metadata: { namespace: 'prod', name: 'svc' },
        spec: { selector: { tier: 'web' } },
      },
      {
        kind: 'Ingress',
        metadata: { namespace: 'prod', name: 'ingress' },
        spec: { rules: [{ http: { paths: [{ backend: { service: { name: 'svc' } } }] } }] },
      },
      { kind: 'Service', metadata: { name: 'manual' }, spec: { selector: {} } },
      { kind: 'Secret', metadata: { name: secret }, data: { key: secret } },
    ],
    verify(g) {
      assert.equal(g.edges[0].to, g.nodes[1].id)
      assert.equal(g.edges[1].kind, 'routes')
      assert.equal(g.nodes.length, 5)
      assert.match(g.warnings.join(' '), /no explicit selector/)
    },
  },
  openapi: {
    input: {
      openapi: '3.1.0',
      info: { title: 'Catalog' },
      paths: {
        '/items': {
          get: {
            operationId: 'list',
            responses: { 200: { links: { item: { operationId: 'detail' } } } },
          },
        },
        '/items/{id}': { get: { operationId: 'detail', responses: {} } },
        '/external': { $ref: 'https://invalid.example/' + secret },
        '/cycle': { $ref: '#/paths/~1cycle' },
      },
    },
    verify(g) {
      assert.equal(g.edges.at(-1).kind, 'link')
      assert.equal(g.nodes.length, 3)
      assert.equal(g.warnings.length, 2)
    },
  },
  otel: {
    input: {
      resourceSpans: ['edge', 'store'].map((name, i) => ({
        resource: {
          attributes: [
            { key: 'service.name', value: { stringValue: name } },
            { key: 'user.id', value: { stringValue: secret } },
          ],
        },
        scopeSpans: [
          {
            spans: ['a', 'b'].map((traceId, j) => ({
              traceId,
              spanId: String(i),
              parentSpanId: i ? '0' : '',
              name: secret,
              startTimeUnixNano: String(100 + j),
              endTimeUnixNano: String(150 + j),
              attributes: [secret],
            })),
          },
        ],
      })),
    },
    verify(g) {
      assert.equal(g.edges[0].samples, 2)
      assert.equal(g.edges[0].first, '100')
      assert.equal(g.edges[0].last, '151')
      assert.equal(g.edges[0].from, g.nodes[0].id)
    },
  },
  dbt: {
    input: {
      sources: { 'source.shop.raw.orders': { resource_type: 'source', name: 'orders' } },
      nodes: {
        'model.shop.daily': {
          name: 'daily',
          resource_type: 'model',
          raw_code: secret,
          compiled_code: secret,
          depends_on: { nodes: ['source.shop.raw.orders', 'model.shop.missing'] },
          refs: [{ name: 'missing' }],
        },
      },
    },
    verify(g) {
      assert.equal(g.edges[0].kind, 'feeds')
      assert.equal(g.warnings.length, 1)
    },
  },
  langgraph: {
    input: {
      nodes: ['__start__', 'agent', 'review', '__end__'].map((id) => ({
        id,
        type: id === 'agent' ? 'unknown' : 'step',
        metadata: { review: id === 'review', prompt: secret },
      })),
      edges: [
        { source: '__start__', target: 'agent' },
        { source: 'agent', target: 'review', conditional: true, data: 'check' },
        { source: 'review', target: 'agent', conditional: true, data: 'again' },
        { source: 'review', target: '__end__' },
      ],
    },
    verify(g) {
      assert.equal(g.nodes[2].kind, 'review')
      assert.equal(g.edges[2].to, g.nodes[1].id)
      assert.equal(g.edges[1].label, 'check')
      assert.equal(g.nodes[3].kind, 'boundary')
      assert.ok(g.warnings.length)
    },
  },
}
for (const [name, { input, verify }] of Object.entries(cases)) {
  test('Offline adapter: ' + name, async (t) => {
    const g = convert(descriptor(name), input)
    verify(g)
    assert.deepEqual(g, convert(descriptor(name), input))
    assert.ok(!JSON.stringify(g).includes(secret))
    const engine = await createNativeEngine({ binary: process.env.ISOTOPO_BINARY })
    t.after(() => engine.dispose())
    const dir = process.env.ADAPTER_OUTPUT
    if (dir)
      await writeFile(join(dir, name + '.isotopo.json'), JSON.stringify(g.project, null, 2) + '\n')
    for (const projection of ['top', 'iso']) {
      const view = await engine.render(engine.open(JSON.stringify(g.project)), { projection })
      assert.equal(view.nodes.length, g.nodes.length)
      assert.deepEqual(view.issues ?? [], [])
      assert.equal(view.connections.length, g.edges.length)
      if (dir) {
        await writeFile(join(dir, name + '-' + projection + '.svg'), view.svg)
        if (view.issues?.length)
          console.log(
            name,
            projection,
            view.issues.map((i) => i.message),
          )
      }
    }
  })
}
