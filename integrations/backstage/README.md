# Read an architecture diagram on a Backstage entity page

Start in **Plan** to follow a connection. Choose **Show isometric view** to see the same devices in space. Select the diagram to enlarge it and select again to fit. Expand a change to check its port names. **Download project** saves a copy for Studio. The catalog stays read-only.

## Build the two examples

Use the repository checkout with its matching CLI. Substitute the actual catalog references and metadata UIDs for your two entities. The examples below use test identities. Choose a new private output directory outside the web root.

```sh
mkdir -m 700 ../private-topologies
export ISOTOPO_BINARY=/absolute/path/to/isotopo
node integrations/backstage/build.mjs component:default/office office-uid \
  docs/assets/office-network/before.isotopo.json \
  docs/assets/office-network/office-network.isotopo.json \
  ../private-topologies/office.json
node integrations/backstage/build.mjs component:default/orders orders-uid \
  docs/assets/aws-agent/orders.isotopo.json \
  docs/assets/aws-agent/orders-queued.isotopo.json \
  ../private-topologies/orders.json
cd integrations/backstage
npm pack
```

Office moves C17 from Access A to Access B. Orders adds Amazon SQS between the API and the worker. The summary covers added and removed nodes and links. Download the project for the full source, including layout edits.

## Install the local preview

Add the tarball as a file dependency in both the backend and app workspaces. The backend needs `@backstage/backend-plugin-api` 1.12.1, `@backstage/plugin-catalog-node` 4.0.0 and `@backstage/catalog-model` 1.10.4. The frontend uses the same catalog model, `@backstage/core-plugin-api` 1.13.1, `@backstage/plugin-catalog-react` 4.1.0 and React 18. Use versions aligned with your Backstage installation.

In the backend, register the plugin before `backend.start()`. Map immutable UIDs to trusted files on the server. Keep all snapshots private. They contain source and may include local assets.

```ts
import { readFile } from 'node:fs/promises'
import { createTopologyPlugin } from '@nexusfox88/iso-topology-backstage/backend'

const files = new Map([
  ['office-uid', '/srv/private-topologies/office.json'],
  ['orders-uid', '/srv/private-topologies/orders.json'],
])
backend.add(createTopologyPlugin({
  async load(entity, credentials) {
    const file = files.get(entity.metadata.uid!)
    if (!file) return undefined
    return JSON.parse(await readFile(file, 'utf8'))
  },
}))
```

The backend requests the entity with the signed-in user's credentials on each read. This example grants project access to everyone who can read the entity. Enforce catalog read policies first. If diagrams need stricter access, check `credentials` in `load` before reading the file. Return `undefined` when there is no accessible snapshot. Never resolve paths from an entity annotation or a request.

Mount the card inside an existing entity page. Set `docsUrl` to a trusted documentation route for that entity, or omit it.

```tsx
import { EntityTopologyCard } from '@nexusfox88/iso-topology-backstage/frontend'

<EntityTopologyCard docsUrl="/docs/default/component/office" />
```

The app needs its usual Backstage discovery, identity and fetch providers. Allow `data:` images in the app's image policy. Both views use SVG images. Project downloads and source reads check permissions and the displayed revision again. A stale revision requires a refresh. Replace snapshots atomically and remount the card when the authenticated session changes. Already downloaded files remain with the recipient.
