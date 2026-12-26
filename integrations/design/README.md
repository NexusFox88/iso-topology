# Trace one connection on a small screen

Open the extracted folder's `index.html`. Pick a system, then expand a line
under **Connections**. The crop uses the original plan coordinates and hides
other routes. The full plan and the isometric view remain available above it.
Download the project to change the diagram in Studio.

## Build from source

Use Node 22, `npm ci --prefix integrations --ignore-scripts` and a CLI built
from this checkout. Run from the repository root.

```sh
go build -o "$PWD/isotopo" ./cmd/isotopo
export ISOTOPO_BINARY="$PWD/isotopo"
node integrations/design/build.mjs studies
node integrations/design/build.mjs just-azure azure
```

Use a fresh destination every time. Copy a single subfolder to distribute
just that example. Remove its folder and rebuild the index without the entry
to retire it. The exported project embeds the drawing and keeps its layout.
No host registration or global theme installation is required.

| Example | What to look for |
| --- | --- |
| `aws` | Two zones, one load balancer and primary-to-standby replication |
| `azure` | A queue between the web app and function inside a resource group |
| `gcp` | The split from GKE to relational and object storage |
| `clickhouse` | Ingest and query paths around one central cluster |
| `duckdb` | A local file, an embedded engine and a notebook |

Each folder has a `design.json` with its source reference, asset decisions,
font, connection list and output hashes. Cloud service IDs are checked
against the exact archive version and original icon digest. The portable
examples use generic built-in symbols. For a visual comparison, `glass`,
`block`, `blueprint`, `paper` and `rack` keep the same nine office cables,
including C17. The `paint` function in `materials.js` operates on a copy of
the office template with its existing scene IDs and styles.

## Use your own marks

Place a local SVG or PNG beside a JSON file. Name the service using the
listed ID, or map the ID directly to one local alias. For example, to
replace the AWS load balancer mark, use `logos/assets.json` containing

```json
{
  "aliases": { "alb": "ingress" },
  "icons": {
    "ingress": {
      "path": "gateway.svg",
      "sha256": "replace with the lowercase SHA-256 of gateway.svg",
      "source": "Internal identity kit, version 2",
      "license": "Internal presentation use",
      "use": "local",
      "project": false
    }
  }
}
```

Supply the actual source and terms for your file. Run
`node integrations/design/build.mjs company aws logos/assets.json`.
Missing declarations leave a generic symbol. A changed digest stops the build.
Use `project: true` only when the artwork can be transformed. A single
upright-only asset keeps all icons upright in that drawing. Flat views
always retain the original proportions.

The declarations are supplied by the operator. The tool checks the metadata
and bytes, not the grant itself. Keep local results private unless you can share the
original assets, their source notes and the editable project. Rebuild without
the local JSON to get a portable version. No font files are read from your machine.

## Check the direction of a rack uplink

Run `node integrations/design/devices.mjs equipment` with the same CLI. Open
`equipment/index.html`. Both views use the same named ports. The solid
connection goes from Edge to Leaf 01. The dashed connection turns twice
before reaching Rack 07. Open the third study to see two layers separate
and return while their endpoints follow the moving surfaces.

For a custom host, `iso.json` and `top.json` expose the four ports, projected
hit polygons and a suggested centered label area for each device. The polygons
are in projected scene space. Add `data-scene-tx` and `data-scene-ty` from the
corresponding SVG before mapping to the browser viewport. Use the original
world coordinates to project ports. The plane footprint is also the static
fallback if the host lacks a shape renderer.

Keep each `project.isotopo.json` beside its `story.motion.yaml`. Each folder
also has a static drawing and a text walkthrough. The local player starts
paused with reduced motion and supports single stepping.
