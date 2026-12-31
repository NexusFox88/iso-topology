// Only this service knows the project token. Never proxy a request or its headers.
import operations from './events.json' with { type: 'json' }

const keys = 'arch,id,operation,os,result,surface,version'
const reply = status => new Response(null, {status, headers: {'Cache-Control':'no-store'}})

export function valid(event) {
  return event && Object.keys(event).sort().join() === keys &&
    Object.values(event).every(value => typeof value === 'string') &&
    Object.hasOwn(operations, event.surface) &&
    operations[event.surface].includes(event.operation) &&
    /^[a-f0-9]{32}$/.test(event.id) &&
    /^(dev|[0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,3})$/.test(event.version) &&
    ['linux','windows','darwin','other'].includes(event.os) &&
    ['amd64','arm64','other'].includes(event.arch) &&
    ['ok','error','findings'].includes(event.result)
}

// A rolling, fixed-size set of counters. Never store incoming requests,
// identifiers, IPs, secrets, operation names or upstream response bodies.
const buckets = ['usage','probe','unclassified']
const outcomes = ['rejected','limited','unavailable','forwarded','upstream_failed']
const hour = () => Math.floor(Date.now() / 3600000)

export class RelayCounters {
  constructor(state) {
    this.sql = state.storage.sql
    this.sql.exec('CREATE TABLE IF NOT EXISTS counts (slot INTEGER, hour INTEGER, bucket TEXT, outcome TEXT, n INTEGER, PRIMARY KEY(slot,bucket,outcome))')
  }

  async fetch(request) {
    const now = hour()
    if (request.method === 'POST') {
      const [bucket, outcome] = await request.json()
      if (!buckets.includes(bucket) || !outcomes.includes(outcome)) return reply(400)
      this.sql.exec(
        'INSERT INTO counts VALUES(?,?,?,?,1) ON CONFLICT(slot,bucket,outcome) DO UPDATE SET n=CASE WHEN hour=excluded.hour THEN n+1 ELSE 1 END, hour=excluded.hour',
        now % 24, now, bucket, outcome
      )
      return reply(204)
    }
    const rows = this.sql.exec('SELECT hour,bucket,outcome,n FROM counts WHERE hour > ? ORDER BY hour DESC', now-24)
    const totals = {}
    for (const bucket of buckets) {
      totals[bucket] = Object.fromEntries(outcomes.map(k => [k, 0]))
    }
    const hourly = Array.from(rows)
    for (const {bucket,outcome,n} of hourly) totals[bucket][outcome] += n
    for (const counters of Object.values(totals)) {
      counters.received = Object.values(counters).reduce((a,b) => a+b,0)
      counters.accepted = counters.forwarded + counters.upstream_failed
    }
    return Response.json({utcHour:now,totals,hourly}, {headers:{'Cache-Control':'no-store'}})
  }
}

function counters(env) {
  return env.COUNTERS.get(env.COUNTERS.idFromName('relay-v1'))
}

// The health binding sees only two finite enums, even for invalid input.
// Counter availability must never change a delivery result.
async function count(env, bucket, outcome) {
  try {
    await counters(env).fetch('https://counter/', {
      method:'POST', body:JSON.stringify([bucket,outcome])
    })
  } catch { /* deliberately fail open for metrics only */ }
}

async function health(request, env) {
  const supplied = request.headers.get('Authorization')
  if (!env.HEALTH_KEY || !supplied) return reply(404)
  const encoder = new TextEncoder()
  const expected = encoder.encode('Bearer ' + env.HEALTH_KEY)
  const actual = encoder.encode(supplied)
  if (actual.length !== expected.length || !crypto.subtle.timingSafeEqual(actual,expected)) return reply(404)
  try {
    return await counters(env).fetch('https://counter/')
  } catch { return reply(503) }
}

const uuidV4 = /^[a-f0-9]{8}-[a-f0-9]{4}-4[a-f0-9]{3}-[89ab][a-f0-9]{3}-[a-f0-9]{12}$/
export default {
  async fetch(request, env, ctx) {
    const url = new URL(request.url)
    if (url.pathname === '/health' && request.method === 'GET' && !url.search) return health(request,env)
    if (url.pathname !== '/v1' || url.search) return reply(404)
    if (request.method !== 'POST') return reply(405)
    // No accounting for requests that explicitly opt out.
    if (request.headers.get('DNT') === '1' || request.headers.get('Sec-GPC') === '1') return reply(403)
    let bucket = 'unclassified'
    function finish(status, outcome='rejected') {
      ctx.waitUntil(count(env, bucket, outcome))
      return reply(status)
    }
    if (request.headers.get('Content-Type') !== 'application/json' ||
        request.headers.has('Content-Encoding')) return finish(415)
    const size = Number(request.headers.get('Content-Length'))
    if (!(size > 0 && size <= 512)) return finish(413)
    const uuid = request.headers.get('X-Isotopo-Event')
    if (uuid !== null && !uuidV4.test(uuid)) return finish(400)
    let event
    try { event = await request.json() } catch { return finish(400) }
    if (!valid(event)) return finish(400)
    const {id, surface, operation, result, os, arch, version} = event
    bucket = id === '00000000000000000000000000000001' ? 'probe' : 'usage'
    try {
      if (!env.POSTHOG_PROJECT_TOKEN) return finish(503,'unavailable')
      if (!(await env.LIMIT.limit({key:id})).success ||
          !(await env.BURST.limit({key:'v1'})).success) return finish(429,'limited')
    } catch { return finish(503,'unavailable') }
    try {
      const response = await fetch('https://us.i.posthog.com/i/v0/e/', {
        method:'POST', redirect:'manual', headers:{'Content-Type':'application/json'},
        signal:AbortSignal.timeout(4000),
        body:JSON.stringify({
          api_key:env.POSTHOG_PROJECT_TOKEN, event:'isotopo_usage_v1',
          ...(uuid ? {uuid} : {}),
          properties:{
            distinct_id:'isotopo-'+id, surface, operation, result, os, arch, version,
            $process_person_profile:false, $geoip_disable:true, $ip:'0.0.0.0'
          }
        })
      })
      await response.body?.cancel()
      if (response.ok) return finish(202,'forwarded')
      return finish(response.status === 429 ? 429 : 502,'upstream_failed')
    } catch { return finish(502,'upstream_failed') }
  }
}
