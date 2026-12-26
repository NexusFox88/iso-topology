# Turn an offline export into an editable project

To make an extension, [start with an input and a rule](author/). The exercise runs offline and removes its test installation.

The adapter reads a snapshot from disk and writes a new v1 project. The separate graph report lists the source IDs behind that drawing. Open the project in Studio, keep it with your source export, and check both projections before sharing.

From the repository root use Node 20 or newer. Run `npm ci --prefix integrations --ignore-scripts` for YAML input. The standalone distribution bundles the YAML reader. In that distribution, skip the cd command and use office.json as the input file.

```sh
cd integrations/extensions
node cli.js check netbox.json
node cli.js convert netbox.json ../netbox/example/office.json office.isotopo.json
node cli.js example compose > compose.json
node cli.js convert compose.json /path/to/compose.yaml services.isotopo.json
```

`example` prints a descriptor. Replace `compose` with any input name below. `convert` runs a local descriptor directly for development. Existing projects are never overwritten. For NetBox, add `logical` after the output filename for VLAN membership. The [dedicated importer](../netbox/) supports incremental updates and an offline index.

| Input | Snapshot fields | What a line means |
| --- | --- | --- |
| `netbox` | Complete 4.x export with devices, interfaces and terminations | Physical cable or explicit VLAN assignment |
| `terraform` | Sanitized plan JSON with `configuration.root_module` and its child modules | Explicit resource reference or dependency, with no traffic inference |
| `kubernetes` | Pod, Deployment, StatefulSet, ReplicaSet, DaemonSet, Job, Service and Ingress objects, including YAML streams | Service selection within one namespace or an Ingress backend |
| `compose` | Service names, declared networks, named volumes, target ports and `depends_on` | Network membership, mount or startup dependency |
| `openapi` | OpenAPI 3 paths, operations and response links | Declared operation or link. External references are skipped |
| `otel` | OTLP JSON `resourceSpans` and `scopeSpans` | Observed parent and child across services, with counts and a time range when available |
| `dbt` | Manifest sources, seeds, models, snapshots and `depends_on.nodes` | Upstream input to a downstream transformation |
| `langgraph` | Exported nodes and edges with stable IDs, optional `metadata.review` and conditional edge data | Control flow, including a return to an earlier step |

Use a small, redacted export. Keep identifiers and labels free of secrets. Resource names, API paths, service names and branch labels appear in the output. Secret objects, environment values, span payloads, plan values and SQL bodies are outside the mapping. Unknown references yield warnings. Missing spans cannot establish that a connection never exists. The input limit is 16 MiB. Keep each graph within 40 nodes and 256 edges. Conversion alone does not validate an arbitrary drawing's readability.

## Review and pin a descriptor offline

The [manifest](manifest.schema.json) selects a built-in reader. It contains no script or executable entry point. The resource hash covers the compact JSON resource. The [output contract](graph.schema.json) describes the result of `convert` in `adapter.js`. The CLI saves the project separately and prints the remaining evidence to stdout.

For managed installations, keep the trust file and release approvals outside the project. Use a trusted release process to review the exact descriptor bytes, license and reader. The trust file contains `keys`, a map of signer IDs to Ed25519 public keys in PEM format, and `revoked`, an array of blocked signer IDs and descriptor hashes. Each approval supplies `id`, `version`, `signer`, the complete descriptor's SHA-256 `pin` in lowercase hex, and its base64 detached `signature` over those same bytes. No signing key belongs in a project.

```sh
node cli.js install cache trust.json approved.json netbox.json
node cli.js inspect cache trust.json approved.json
node cli.js run cache trust.json approved.json snapshot.json reviewed.isotopo.json
node cli.js preview cache trust.json approved.json updated.json next-approval.json
node cli.js remove cache trust.json approved.json
```

`preview` compares the proposed version and contract without installing it. Install a second approved version alongside the original. Select the old approval to roll back. `run` checks the signature, revocation list and exact pin on every load. Remove an installed descriptor without touching any exported project. No public trust root or automatic updates are configured.
