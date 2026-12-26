import { builder, draw } from './graph.js'
import { terraform, compose, kubernetes } from './infrastructure.js'
import { openapi, dbt, otel, langgraph } from './applications.js'
import { inventory } from '../netbox/inventory.js'
import { project } from '../netbox/project.js'
import { validate } from './catalog.js'

export function convert(descriptor, input, options = {}) {
  const m = validate(descriptor)
  if (m.resource.adapter !== 'netbox') {
    const parser = { terraform, compose, kubernetes, openapi, dbt, otel, langgraph }[
      m.resource.adapter
    ]
    const target = builder()
    parser(target, input)
    const graph = target.finish()
    return { ...graph, project: draw(graph, m.resource.adapter) }
  }
  const data = inventory(input, options)
  const layer = options.layer ?? 'physical'
  const design = project(data, layer)
  const nodes = [...data.devices, ...(layer === 'logical' ? data.vlans : [])].map((n) => ({
    id: n.key,
    label: n.label,
    sourceId: n.id,
  }))
  const edges = data[layer].map((link) => ({
    ...link,
    kind: layer === 'physical' ? 'cable' : 'membership',
  }))
  return { version: 1, nodes, edges, warnings: data.warnings, project: design }
}
