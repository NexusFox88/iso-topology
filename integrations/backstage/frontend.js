import { createElement as h } from 'react'
import { useApi, discoveryApiRef, fetchApiRef, identityApiRef } from '@backstage/core-plugin-api'
import { useEntity } from '@backstage/plugin-catalog-react'
import { stringifyEntityRef } from '@backstage/catalog-model'
import { EntityDiagram } from './diagram.js'
import './diagram.css'

export function EntityTopologyCard({ docsUrl }) {
  const { entity } = useEntity()
  const discovery = useApi(discoveryApiRef)
  const transport = useApi(fetchApiRef)
  const identity = useApi(identityApiRef)
  return h(EntityDiagram, {
    entityRef: stringifyEntityRef(entity),
    uid: entity.metadata.uid,
    name: entity.metadata.title || entity.metadata.name,
    discovery, transport, identity, docsUrl,
  })
}
