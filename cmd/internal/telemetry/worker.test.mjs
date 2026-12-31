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

test('tracks only finite outcomes, checks upstream acknowledgements and retains the retry UUID', async t => {
  const counts = []
  const metrics = {
    idFromName: name => name,
    get: () => ({fetch: async (_, init) => {counts.push(JSON.parse(init.body));return new Response(null)}})
  }
  const bindings = {...env, COUNTERS:metrics}
  const event = {...sample,id:'0'.repeat(31)+'1'}
  const uuid='64a8778c-9c07-48b9-9491-1143ee74f2cf'
  const post=t.mock.method(globalThis,'fetch',async()=>new Response(null,{status:502}))
  assert.equal((await send(event,{'X-Isotopo-Event':'user@example.org'},bindings)).status,400)
  assert.equal((await send(event,{'X-Isotopo-Event':uuid},bindings)).status,502)
  assert.equal(JSON.parse(post.mock.calls[0].arguments[1].body).uuid,uuid)
  post.mock.mockImplementation(async()=>{throw new Error('private upstream error')})
  assert.equal((await send(sample,{},bindings)).status,502)
  post.mock.mockImplementation(async()=>new Response(null,{status:200}))
  assert.equal((await send(event,{},bindings)).status,202)
  assert.equal((await send(event,{}, {...bindings,LIMIT:{limit:()=>({success:false})}})).status,429)
  assert.equal((await send(sample,{}, {...bindings,POSTHOG_PROJECT_TOKEN:''})).status,503)
  assert.equal((await send(sample,{DNT:'1'},bindings)).status,403)
  assert.deepEqual(counts,[
    ['unclassified','rejected'], ['probe','upstream_failed'], ['usage','upstream_failed'],
    ['probe','forwarded'], ['probe','limited'], ['usage','unavailable']
  ])
  assert.equal((await worker.fetch(new Request('https://example.org/health'), bindings,{})).status,404)
})

test('counter buckets roll over after 24 hours and keep no identifiers',async t=>{
  const {DatabaseSync}=await import('node:sqlite')
  const {RelayCounters}=await import('./worker.mjs')
  const db=new DatabaseSync(':memory:')
  t.after(()=>db.close())
  const obj=new RelayCounters({storage:{sql:{exec:(sql,...args)=>db.prepare(sql).all(...args)}}})
  const read=async()=> (await obj.fetch(new Request('https://counter/'))).json()
  const write=async outcome=>obj.fetch(new Request('https://counter/',{method:'POST',body:JSON.stringify(['usage',outcome])}))
  await write('forwarded')
  await write('forwarded')
  await write('upstream_failed')
  await write('limited')
  assert.equal((await write('private text')).status,400)
  const first=await read()
  assert.equal(first.totals.usage.received,4)
  assert.equal(first.totals.usage.accepted,3)
  assert.equal(first.totals.usage.forwarded,2)
  t.mock.method(Date,'now',()=> (first.utcHour+24)*3600000)
  assert.equal((await read()).hourly.length,0)
  await write('forwarded')
  assert.equal((await read()).totals.usage.received,1)
})

test('health is private, fails closed and cannot be authorized by URL', async t => {
  const {timingSafeEqual} = await import('node:crypto')
  // Node exposes this operation on node:crypto, Workers on SubtleCrypto.
  Object.defineProperty(crypto.subtle,'timingSafeEqual',{configurable:true,value:timingSafeEqual})
  t.after(()=>{delete crypto.subtle.timingSafeEqual})
  const bindings = {HEALTH_KEY:'example',COUNTERS:{
    idFromName:()=>1,get:()=>({fetch:()=>new Response('ok')})
  }}
  const get=(authorization, env=bindings, suffix='')=>worker.fetch(
    new Request('https://example.org/health'+suffix,{headers:{authorization}}),env,{})
  assert.equal((await get('Bearer example')).status,200)
  assert.equal((await get('Bearer invalid')).status,404)
  assert.equal((await get('Bearer example',{})).status,404)
  assert.equal((await get('Bearer example',bindings,'?key=example')).status,404)
  assert.equal((await get('Bearer example',{HEALTH_KEY:'example'})).status,503)
})
