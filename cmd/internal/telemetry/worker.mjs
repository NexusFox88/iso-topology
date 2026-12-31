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

export default {
  async fetch(request, env, ctx) {
    const url = new URL(request.url)
    if (url.pathname !== '/v1' || url.search) return reply(404)
    if (request.method !== 'POST') return reply(405)
    if (request.headers.get('DNT') === '1' || request.headers.get('Sec-GPC') === '1') return reply(403)
    if (request.headers.get('Content-Type') !== 'application/json' ||
        request.headers.has('Content-Encoding')) return reply(415)
    const size = Number(request.headers.get('Content-Length'))
    if (!(size > 0 && size <= 512)) return reply(413)
    let event
    try {
      event = await request.json()
    } catch {
      return reply(400)
    }
    if (!valid(event)) return reply(400)
    const {id, surface, operation, result, os, arch, version} = event
    try {
      if (!env.POSTHOG_PROJECT_TOKEN) return reply(503)
      if (!(await env.LIMIT.limit({key: id})).success) return reply(429)
      // Bound aggregate traffic per edge location even when IDs rotate.
      if (!(await env.BURST.limit({key: 'v1'})).success) return reply(429)
      const capture = fetch('https://us.i.posthog.com/i/v0/e/', {
        method: 'POST', redirect: 'manual', headers: {'Content-Type':'application/json'},
        body: JSON.stringify({
          api_key: env.POSTHOG_PROJECT_TOKEN, event: 'isotopo_usage_v1',
          properties: {
            distinct_id: 'isotopo-' + id, surface, operation, result, os, arch, version,
            $process_person_profile: false, $geoip_disable: true, $ip: '0.0.0.0'
          }
        })
      })
      // Let a short-lived CLI exit as soon as the edge accepts the event.
      ctx.waitUntil(capture.then(response => response.body?.cancel()).catch(() => {}))
      return reply(202)
    } catch {
      return reply(502)
    }
  }
}
