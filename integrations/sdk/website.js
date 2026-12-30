import { capabilityGraph, hubPorts } from './website-topology.js'
// One render tree for the offline page and the React adapter. Only structured,
// escaped text passes through the static renderer. Links stay on the host.
export function localPath(path) {
  if (
    typeof path !== 'string' ||
    !/^\/(?!\/)/.test(path) ||
    /[\s\\\u0000-\u001f]/.test(path)
  )
    throw Error('Expected a local absolute path')
  const url = new URL(path, 'https://local.invalid')
  if (url.origin !== 'https://local.invalid' || url.pathname.startsWith('//'))
    throw Error('Invalid destination')
  return path
}
export function validateMap(map) {
  if (
    map?.version !== 1 ||
    !Array.isArray(map.items) ||
    !Array.isArray(map.clients)
  )
    throw Error('Expected website map v1')
  const ids = new Set()
  for (const node of [map.hub, ...map.items, ...map.clients]) {
    if (
      !node ||
      typeof node.id !== 'string' ||
      !node.id.trim() ||
      ids.has(node.id) ||
      typeof node.name !== 'string' ||
      !node.name.trim()
    )
      throw Error('Invalid or duplicate node: ' + node?.id)
    ids.add(node.id)
    if (node.icon !== undefined) localPath(node.icon)
  }
  for (const item of map.items) {
    if (typeof item.operation !== 'string' || !item.operation.trim())
      throw Error('Missing operation: ' + item.id)
    localPath(item.href)
  }
  if (typeof map.hub.endpoint !== 'string' || !map.hub.endpoint)
    throw Error('Missing endpoint')
  return map
}

function escape(text) {
  return String(text).replace(
    /[&<>"']/g,
    (x) =>
      ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[
        x
      ],
  )
}
function html(name, props, ...children) {
  const attrs = Object.entries(props)
    .filter(([k, v]) => k !== 'key' && v !== undefined)
    .map(
      ([k, v]) =>
        ' ' +
        (k === 'className'
          ? 'class'
          : k === 'vectorEffect'
            ? 'vector-effect'
            : k) +
        '="' +
        escape(v) +
        '"',
    )
    .join('')
  return {
    value:
      '<' +
      name +
      attrs +
      '>' +
      (name === 'img'
        ? ''
        : children
            .map((x) => (typeof x === 'string' ? escape(x) : x.value))
            .join('') +
          '</' +
          name +
          '>'),
  }
}
export function renderWebsite(map, options = {}) {
  return websiteTree(html, map, { paths: options.paths }).value
}

export function websiteTree(h, map, options = {}) {
  validateMap(map)
  const { items, clients, hub } = map
  const labels = map.labels ?? {}
  const { Link = 'a', onSelect, selected, renderIcon } = options
  const selectedPath =
    options.selectedPath === undefined ? selected : options.selectedPath
  const icon = (n) =>
    renderIcon?.(n) ??
    (n.icon ? h('img', { src: n.icon, alt: '', width: 24, height: 24 }) : '')
  const text = (x) => String(x ?? '')
  // Each strand's outer endpoint lies at its row center. The inner endpoint
  // shares a center with the server. CSS keeps all rows the same height.
  const ports = hubPorts(capabilityGraph(map)).routes
  function rail(list, right) {
    return h(
      'svg',
      {
        className: 'iso-web-rail',
        'aria-hidden': 'true',
        viewBox: '0 0 100 100',
        preserveAspectRatio: 'none',
      },
      ...list.map((n, i) => {
        const route = ports[(right ? items.length : 0) + i]
        return h('path', {
          key: n.id,
          'data-port': n.id,
          ...(options.paths && selectedPath === n.id
            ? { 'data-preview': '' }
            : {}),
          vectorEffect: 'non-scaling-stroke',
          d: route.d,
        })
      }),
    )
  }
  const long =
    items.some((n) => n.operation.length > 24 || n.name.length > 16) ||
    clients.some((n) => n.name.length > 22) ||
    hub.name.length > 16 ||
    hub.endpoint.length > 18 ||
    [labels.items, labels.clients].some((x) => x?.length > 22)
  return h(
    'section',
    {
      className: 'iso-web',
      'aria-label': text(labels.title ?? hub.name),
      'data-fit': long || !items.length || !clients.length ? 'stack' : 'auto',
    },
    h(
      'div',
      { className: 'iso-web-grid' },
      h(
        'div',
        { className: 'iso-web-group' },
        h('h3', {}, text(labels.items ?? 'Capabilities')),
        h(
          'ul',
          {},
          ...items.map((n) =>
            h(
              'li',
              { key: n.id },
              h(
                Link,
                {
                  href: n.href,
                  'data-node': n.id,
                  'aria-current': selected === n.id ? 'page' : undefined,
                  ...(onSelect
                    ? {
                        onClick: (e) => {
                          if (
                            !e.defaultPrevented &&
                            !e.metaKey &&
                            !e.altKey &&
                            !e.ctrlKey &&
                            !e.shiftKey &&
                            e.button === 0
                          )
                            onSelect(n.id)
                        },
                      }
                    : {}),
                },
                icon(n),
                h('span', { 'data-primary': '' }, n.name),
                h('code', { 'data-operation': '' }, n.operation),
              ),
              ...(options.paths
                ? [
                    h(
                      'button',
                      {
                        type: 'button',
                        className: 'iso-web-path',
                        'aria-label':
                          (labels.inspect ?? 'Show path for') + ' ' + n.name,
                        'data-path': n.id,
                        'aria-pressed':
                          selectedPath === n.id ? 'true' : 'false',
                        ...(options.onPathChange
                          ? {
                              onClick: () =>
                                options.onPathChange(
                                  selectedPath === n.id ? null : n.id,
                                ),
                            }
                          : {}),
                      },
                      h(
                        'svg',
                        {
                          width: 18,
                          height: 18,
                          viewBox: '0 0 20 20',
                          'aria-hidden': 'true',
                          fill: 'none',
                          stroke: 'currentColor',
                        },
                        h('path', {
                          d: 'M4 12V8a3 3 0 0 1 3-3h6M16 8v4a3 3 0 0 1-3 3H7',
                        }),
                        h('circle', { cx: 4, cy: 15, r: 2.5 }),
                        h('circle', { cx: 16, cy: 5, r: 2.5 }),
                      ),
                    ),
                  ]
                : []),
            ),
          ),
        ),
        items.length
          ? ''
          : h('p', {}, text(labels.empty ?? 'No published capabilities')),
      ),
      h(
        'div',
        { className: 'iso-web-center' },
        rail(items, false),
        h(
          'div',
          { className: 'iso-web-hub', 'data-node': hub.id },
          icon(hub),
          h('strong', {}, hub.name),
          h('code', {}, hub.endpoint),
        ),
        rail(clients, true),
      ),
      h(
        'div',
        { className: 'iso-web-group iso-web-clients' },
        h('h3', {}, text(labels.clients ?? 'Clients')),
        h(
          'ul',
          {},
          ...clients.map((n) =>
            h(
              'li',
              { key: n.id, 'data-node': n.id },
              icon(n),
              h('span', {}, n.name),
            ),
          ),
        ),
        clients.length
          ? ''
          : h('p', {}, text(labels.emptyClients ?? 'No clients listed')),
      ),
    ),
  )
}

// A sidecar references the original IDs. Never persist page layout in the project.
export function compileWebsite(outline, spec) {
  if (
    outline?.version !== 1 ||
    spec?.version !== 1 ||
    !outline.model_sha256 ||
    !Array.isArray(outline.nodes) ||
    !Array.isArray(outline.edges)
  )
    throw Error('Invalid outline or binding version')
  const byId = new Map()
  for (const n of outline.nodes) {
    if (!n.id || byId.has(n.id)) throw Error('Ambiguous source ID: ' + n.id)
    byId.set(n.id, n)
  }
  if (spec.requireNodes !== undefined && !Array.isArray(spec.requireNodes))
    throw Error('Expected required node IDs')
  const resolve = (n) => {
    const src = byId.get(n.id)
    if (!src) throw Error('Unknown source ID: ' + n.id)
    return { ...n, name: src.name || n.id }
  }
  const map = validateMap({
    version: 1,
    hub: resolve(spec.hub),
    items: spec.items.map(resolve),
    clients: spec.clients.map(resolve),
    labels: spec.labels,
  })
  const visible = new Set(
    [map.hub, ...map.items, ...map.clients].map((n) => n.id),
  )
  for (const id of spec.requireNodes ?? []) {
    if (!visible.has(id)) throw Error('Missing required node: ' + id)
  }
  const ids = new Set()
  const relations = outline.edges.map(({ index, from, to, label, arrow }) => {
    if (
      !Number.isInteger(index) ||
      index < 0 ||
      ids.has(index) ||
      !byId.has(from) ||
      !byId.has(to)
    )
      throw Error('Invalid connection: ' + index)
    ids.add(index)
    return { index, from, to, label, arrow }
  })
  // Explicit group mappings let the consumer distinguish a projected
  // membership from a direct call and detect changes of direction.
  for (const edge of spec.requireEdges ?? []) {
    if (
      !relations.some(
        (r) =>
          r.index === edge.index &&
          r.from === edge.from &&
          r.to === edge.to &&
          (edge.arrow === undefined || edge.arrow === r.arrow),
      )
    )
      throw Error('Missing or reversed edge: ' + edge.index)
  }
  const membership = [...map.items, ...map.clients].map((n) => {
    const parent = byId.get(n.id).parent
    if (parent && !byId.has(parent)) throw Error('Missing group: ' + parent)
    return { id: n.id, parent }
  })
  return {
    membership,
    ...map,
    source: outline.model_sha256,
    relations,
    outlineOnly: [...byId.keys()].filter((id) => !visible.has(id)),
  }
}
