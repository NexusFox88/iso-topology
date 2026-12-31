import { test } from 'node:test'
import assert from 'node:assert/strict'
import worker, {valid} from './worker.mjs'
import operations from './events.json' with {type: 'json'}

const sample = {id:'1'.repeat(32), surface:'cli', operation:'render', result:'ok', version:'0.25.0', os:'darwin', arch:'arm64'}
const allow = {limit:()=>({success:true})}
const env = {POSTHOG_PROJECT_TOKEN:'test', LIMIT:allow, BURST:allow}
function send(body, options={}, bindings=env) {
  const payload = JSON.stringify(body)
  return worker.fetch(new Request('https://example.org/v1', {method:'POST', body:payload, headers:{
    'Content-Length':String(Buffer.byteLength(payload)), 'Content-Type':'application/json',
    'CF-Connecting-IP':'192.0.2.1', Cookie:'session=private', 'User-Agent':'private', ...options
  }}),bindings,{waitUntil() {}})
}
test('only recognized operations can be sent', () => {
  for (const [surface, names] of Object.entries(operations)) {
    for (const operation of names) assert.ok(valid({...sample,surface,operation}))
  }
})
test('rejects unknown, oversized or malformed fields and privacy signals before forwarding', async t => {
  const post = t.mock.method(globalThis, 'fetch', () => { throw Error() })
  for (const bad of [{path:'secret'}, {id:'username'}, {version:'2.3.4-local'}, {surface:'__proto__'},
    {surface:'studio'}, {operation:['render']}, {arch:'host'}, {result:'Error: bad file'}, {os:'Mac OS'}]) {
    assert.equal((await send({...sample,...bad})).status,400)
  }
  assert.equal((await send({...sample,data:'x'.repeat(520)})).status,413)
  for (const key of ['DNT','Sec-GPC']) assert.equal((await send(sample,{[key]:'1'})).status,403)
  assert.equal((await send(sample,{}, {...env,LIMIT:{limit:()=>({success:false})}})).status,429)
  assert.equal((await send(sample,{}, {...env,BURST:{limit:()=>({success:false})}})).status,429)
  assert.equal(post.mock.callCount(),0)
})
test('rebuilds the capture envelope, drops client headers and suppresses profiles and location', async t => {
  const post = t.mock.method(globalThis,'fetch', async () => new Response('ok'))
  assert.equal((await send(sample)).status,202)
  const [url,init] = post.mock.calls[0].arguments
  assert.equal(url,'https://us.i.posthog.com/i/v0/e/')
  assert.equal(init.redirect,'manual')
  assert.deepEqual(init.headers, {'Content-Type':'application/json'})
  const {id,...fields} = sample
  assert.deepEqual(JSON.parse(init.body),{api_key:'test', event:'isotopo_usage_v1', properties:{
    ...fields, distinct_id:'isotopo-'+id, $process_person_profile:false, $geoip_disable:true, $ip:'0.0.0.0'
  }})
})
