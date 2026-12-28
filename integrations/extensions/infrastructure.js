const names = (value) => (Array.isArray(value) ? value : Object.keys(value ?? {}))
export function compose(g, data) {
  const services = data.services
  if (!services || Array.isArray(services)) throw Error('Expected Compose services.')
  for (const [key, s] of Object.entries(services)) {
    const ports = (s.ports ?? [])
      .map((item) => {
        const raw =
          typeof item === 'object' ? item.target : String(item).split(':').at(-1).split('/')[0]
        const target = Number(raw)
        return Number.isInteger(target) && target > 0 && target <= 65535 ? target : null
      })
      .filter(Boolean)
    g.node('service/' + key, key, 'service', { ports })
  }
  for (const [key, s] of Object.entries(services)) {
    const src = 'service/' + key
    for (const name of names(s.depends_on)) g.edge(src, 'service/' + name, 'depends_on')
    for (const name of names(s.networks)) {
      const dst = 'network/' + name
      if (!g.has(dst)) g.node(dst, name, 'network')
      g.edge(src, dst, 'member')
    }
    for (const volume of s.volumes ?? []) {
      let name
      if (typeof volume === 'string') {
        if (volume.includes(':')) name = volume.split(':')[0]
      } else if (volume.type === 'volume') name = volume.source
      if (!name || !Object.hasOwn(data.volumes ?? {}, name)) {
        g.warn('Anonymous, unlisted or host mount omitted on ' + key)
        continue
      }
      const dst = 'volume/' + name
      if (!g.has(dst)) g.node(dst, name, 'volume')
      g.edge(src, dst, 'mount')
    }
  }
}
export function kubernetes(g, data) {
  const docs = Array.isArray(data) ? data : data.kind === 'List' ? data.items : [data]
  const workloads = new Set(['Pod', 'Deployment', 'StatefulSet', 'DaemonSet', 'ReplicaSet', 'Job'])
  const selected = []
  for (const doc of docs) {
    const kind = doc?.kind
    if (!workloads.has(kind) && !['Service', 'Ingress'].includes(kind)) continue
    const { namespace = 'default', name } = doc.metadata ?? {}
    if (!name) throw Error('Missing Kubernetes object name.')
    const id = namespace + '/' + kind + '/' + name
    const labels = kind === 'Pod' ? doc.metadata.labels : doc.spec?.template?.metadata?.labels
    selected.push({ namespace, id, kind, spec: doc.spec ?? {}, labels })
    g.node(id, namespace + '/' + name, kind, { namespace })
  }
  for (const { kind, spec, id, namespace } of selected) {
    if (kind === 'Service') {
      const selector = Object.entries(spec.selector ?? {})
      if (!selector.length) {
        g.warn(id + ' has no explicit selector.')
        continue
      }
      const matches = selected.filter(
        (w) =>
          workloads.has(w.kind) &&
          w.namespace === namespace &&
          selector.every(([k, v]) => Object.hasOwn(w.labels ?? {}, k) && w.labels[k] === v),
      )
      if (!matches.length) g.warn(id + ' has no matching workload.')
      for (const w of matches) g.edge(id, w.id, 'selects')
    } else if (kind === 'Ingress') {
      const targets = new Set()
      if (spec.defaultBackend?.service) targets.add(spec.defaultBackend.service.name)
      for (const rule of spec.rules ?? [])
        for (const step of rule.http?.paths ?? [])
          if (step.backend?.service) targets.add(step.backend.service.name)
      for (const service of targets) g.edge(id, namespace + '/Service/' + service, 'routes')
    }
  }
}
export function terraform(g, data) {
  // Read configuration references only. Do not inspect values, outputs or variable defaults.
  const pending = []
  function module(mod, prefix = '', depth = 0) {
    if (depth > 16) throw Error('Module nesting exceeds 16.')
    for (const r of mod.resources ?? []) {
      if (!r.address || !r.name || !r.type) throw Error('Missing Terraform resource address.')
      const address = prefix + r.address
      g.node(address, r.name, 'resource', { resourceType: r.type })
      const refs = new Set(r.depends_on ?? [])
      for (const expression of Object.values(r.expressions ?? {}))
        for (const ref of expression?.references ?? []) refs.add(ref)
      for (const ref of refs)
        if (!/^(var|local|path|terraform|each|count)\./.test(ref))
          pending.push([address, prefix + ref])
    }
    for (const [name, call] of Object.entries(mod.module_calls ?? {}))
      if (call.module) module(call.module, prefix + 'module.' + name + '.', depth + 1)
  }
  if (!data.configuration?.root_module)
    throw Error('Supply a sanitized plan with configuration.root_module.')
  module(data.configuration.root_module)
  const ids = g.keys().sort((a, b) => b.length - a.length)
  const unique = new Set()
  for (const [a, ref] of pending) {
    const b = ids.find((id) => ref === id || ref.startsWith(id + '.') || ref.startsWith(id + '['))
    if (!b) {
      g.warn('Unresolved resource reference on ' + a)
      continue
    }
    if (a === b || unique.has(a + ' ' + b)) continue
    g.edge(a, b, 'reference')
    unique.add(a + ' ' + b)
  }
}
