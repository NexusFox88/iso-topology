import { createElement as h, useEffect, useLayoutEffect, useRef, useState } from 'react'

function button(label, onClick, disabled = false) {
  return h('button', { type: 'button', onClick, disabled }, label)
}

function Changes({ changes }) {
  if (!changes.length) return h('p', null, 'No nodes or links added or removed.')
  return h('div', { className: 'iso-changes' },
    h('strong', null, 'Latest changes'),
    changes.map(({ action, title, detail }, i) => h('details', { key: i },
      h('summary', null, h('span', null, action), ' ', title),
      h('code', null, detail))))
}

function Drawing({ url, alt }) {
  const [zoom, setZoom] = useState(false)
  const frame = useRef(null)
  const point = useRef([0.5, 0.5])
  function toggle(event) {
    const box = event.currentTarget.getBoundingClientRect()
    point.current = event.detail
      ? [(event.clientX - box.x) / box.width, (event.clientY - box.y) / box.height]
      : [0.5, 0.5]
    setZoom(!zoom)
  }
  useLayoutEffect(() => {
    const el = frame.current
    el.scrollLeft = point.current[0] * el.scrollWidth - el.clientWidth / 2
    el.scrollTop = point.current[1] * el.scrollHeight - el.clientHeight / 2
  }, [zoom])
  return h('div', { className: 'iso-drawing' },
    h('div', { ref: frame, className: 'iso-scroll', tabIndex: zoom ? 0 : -1 },
      h('button', { type: 'button', onClick: toggle,
        'aria-label': zoom ? 'Fit diagram' : 'Enlarge diagram', 'aria-pressed': zoom },
        h('img', { src: url, alt }))),
    h('span', { 'aria-hidden': true }, zoom ? '−' : '+'))
}

function download(text, ref) {
  const url = URL.createObjectURL(new Blob([text], { type: 'application/json' }))
  const link = document.createElement('a')
  link.download = ref.split('/').pop() + '.isotopo.json'
  link.href = url
  link.click()
  setTimeout(() => URL.revokeObjectURL(url), 1000)
}

// Remount synchronously on entity changes, before any effects or network calls.
export function EntityDiagram(props) {
  return h('section', { className: 'iso-catalog', 'aria-label': 'Architecture' },
    h(Diagram, { ...props, key: JSON.stringify([props.entityRef, props.uid]) }))
}

function Diagram({ entityRef, uid, name, discovery, transport, identity, docsUrl }) {
  const [data, setData] = useState(null)
  const [source, setSource] = useState(null)
  const [busy, setBusy] = useState(false)
  const [plan, setPlan] = useState(true)
  const [attempt, retry] = useState(0)
  const session = useRef(null)
  useEffect(() => {
    function reset() {
      session.current?.controller.abort()
      session.current = null
      setSource(null)
      setBusy(false)
      setData(null)
    }
    async function refresh() {
      reset()
      if (document.hidden) return
      const controller = new AbortController()
      const { signal } = controller
      session.current = { controller }
      try {
        if (!uid) throw Error()
        const base = await discovery.getBaseUrl('iso-topology')
        const { userEntityRef } = await identity.getBackstageIdentity()
        if (!userEntityRef || signal.aborted) return setUnavailable()
        async function get(path, revision) {
          const query = new URLSearchParams({ ref: entityRef, uid })
          if (revision) query.set('revision', revision)
          const res = await transport.fetch(base + '/' + path + '?' + query, { cache: 'no-store', signal })
          if (!res.ok || (await identity.getBackstageIdentity()).userEntityRef !== userEntityRef) throw Error()
          return res
        }
        const res = await get('views')
        const views = res.status === 204 ? 'missing' : await res.json()
        if (signal.aborted) return
        if (views !== 'missing' && (views.ref !== entityRef || views.uid !== uid ||
            !views.revision || !views.plan || !views.iso || !Array.isArray(views.changes))) throw Error()
        session.current.get = get
        setData(views)
      } catch {
        setUnavailable()
      }
      function setUnavailable() {
        if (!signal.aborted) setData('unavailable')
      }
    }
    const restore = event => { if (event.persisted) refresh() }
    refresh()
    document.addEventListener('visibilitychange', refresh)
    window.addEventListener('pagehide', reset)
    window.addEventListener('pageshow', restore)
    return () => {
      document.removeEventListener('visibilitychange', refresh)
      window.removeEventListener('pagehide', reset)
      window.removeEventListener('pageshow', restore)
      session.current?.controller.abort()
    }
  }, [entityRef, uid, discovery, identity, transport, attempt])

  async function project(save) {
    const active = session.current
    if (busy || !active?.get) return
    setBusy(true)
    try {
      const res = await active.get('project', data.revision)
      const text = await res.text()
      const { source } = JSON.parse(text)
      if (typeof source !== 'string') throw Error()
      if (active !== session.current) return
      if (save) download(text, entityRef)
      else setSource(source)
    } catch {
      if (active !== session.current) return
      setSource(null)
      setData('unavailable')
    } finally {
      if (active === session.current) setBusy(false)
    }
  }

  if (!data) return h('p', { role: 'status' }, 'Loading diagram…')
  if (data === 'unavailable') return h('div', { role: 'alert' },
    'Diagram unavailable. ', button('Try again', () => retry(n => n + 1)))
  if (data === 'missing') return h('p', null, 'No diagram attached. ',
    docsUrl && h('a', { href: docsUrl }, 'Open documentation'))
  const view = plan ? 'Plan' : 'Isometric'
  return h('article', null,
    h('header', null, h('strong', null, name + ' · ' + view),
      button(plan ? 'Show isometric view' : 'Show plan', () => setPlan(!plan))),
    h(Drawing, { key: view, url: 'data:image/svg+xml;base64,' + (plan ? data.plan : data.iso),
      alt: name + ' architecture, ' + view.toLowerCase() }),
    h('footer', null,
      button(source === null ? 'View source' : 'Hide source',
        () => source === null ? project(false) : setSource(null), busy),
      button('Download project', () => project(true), busy)),
    source !== null && h('pre', { tabIndex: 0 }, source),
    h(Changes, { changes: data.changes }))
}
