import { defineIsoDiagram } from '../sdk/viewer.js'

// A panel can see only the snapshot it was given. Keep controller and selection local.
export function mount(target, snapshot) {
  if (snapshot?.allowed !== true) {
    target.textContent = 'No resource access.'
    return () => target.replaceChildren()
  }
  const { cluster, namespace, objects, views } = snapshot
  const domain = new Map()
  for (const obj of objects) {
    const { uid, namespace: ns } = obj.metadata
    if (!cluster || !namespace || !uid || ns !== namespace || domain.has(uid))
      throw Error('Invalid resource scope.')
    domain.set(uid, obj.kind + ' / ' + obj.metadata.name + ' · UID ' + uid)
  }
  for (const view of ['top', 'iso']) {
    const ids = views[view].nodes
    if (new Set(ids).size !== domain.size || ids.some((id) => !domain.has(id)))
      throw Error('Missing resource binding.')
  }
  defineIsoDiagram('iso-kro-viewer')
  const title = document.createElement('h3')
  title.textContent = cluster + ' / ' + namespace
  const details = document.createElement('details'),
    summary = document.createElement('summary')
  summary.textContent = 'Resources by kind'
  details.append(summary)
  const viewer = document.createElement('iso-kro-viewer')
  viewer.setAttribute('controlled', '')
  viewer.style.setProperty('--iso-height', 'clamp(200px, 36vw, 410px)')
  const output = document.createElement('output')
  output.style.overflowWrap = 'anywhere'
  const controller = new AbortController()
  const options = { signal: controller.signal }
  for (const [kind, group] of Map.groupBy(objects, (item) => item.kind)) {
    const row = document.createElement('p')
    row.textContent = kind + ' · '
    for (const obj of group) {
      const button = document.createElement('button')
      button.textContent = obj.metadata.name
      button.type = 'button'
      button.addEventListener('click', () => viewer.select(obj.metadata.uid, true), options)
      row.append(button)
    }
    details.append(row)
  }
  viewer.addEventListener(
    'selectionchange',
    (e) => {
      output.textContent = domain.get(e.detail.id) || ''
    },
    options,
  )
  viewer.addEventListener(
    'projectionrequest',
    (e) => {
      e.preventDefault()
      const view = e.detail.view
      if (view === 'iso' || view === 'top') viewer.show(views[view], view)
    },
    options,
  )
  target.replaceChildren(title, viewer, details, output)
  viewer.show(views.iso, 'iso')
  return () => {
    controller.abort()
    target.replaceChildren()
  }
}

export function component(React, snapshots) {
  return function Review() {
    const ref = React.useRef(null)
    React.useEffect(() => {
      const cleanup = []
      try {
        for (const record of snapshots) {
          const element = document.createElement('section')
          ref.current.append(element)
          const dispose = mount(element, record)
          cleanup.push(() => {
            dispose()
            element.remove()
          })
        }
      } catch (err) {
        for (const dispose of cleanup) dispose()
        throw err
      }
      return () => {
        for (const dispose of cleanup) dispose()
      }
    }, [])
    return React.createElement('div', { ref })
  }
}
