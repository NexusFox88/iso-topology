import type { BackendFeature, BackstageCredentials, BackstageUserPrincipal } from '@backstage/backend-plugin-api'
import type { Entity } from '@backstage/catalog-model'

export type Snapshot = {
  ref: string
  uid: string
  revision: string
  project: string
  plan: string
  iso: string
  changes: Array<{ action: string, title: string, detail: string }>
}

export function createTopologyPlugin(options: {
  load(entity: Entity, credentials: BackstageCredentials<BackstageUserPrincipal>): Promise<Snapshot | undefined>
}): BackendFeature
