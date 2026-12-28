# Check a proposed network change

On cable C17, replacing the connection to Access A with the approved Access B attachment is allowed. Connecting it to NAS or moving Build 02 is not. From a checkout with Node 20+ and a compatible native CLI on PATH, try this review step locally or in CI.

```sh
set -eu
office=docs/assets/office-network
node integrations/rules/run.js integrations/rules/office.json \
  "$office/office-network.isotopo.json" "$office/before.isotopo.json" > checks.json
```

The arguments are policy, candidate, baseline. Keep the policy, baseline, program and CLI in a trusted checkout. Provide only the candidate file as untrusted data. The runner reads local project files and writes a JSON report to stdout. For a PR, use the [read-only Action](../action/) to check the exact ticket and label as well.

| Status | Meaning | Required rule |
| --- | --- | --- |
| `pass` | Checked evidence satisfies the rule | Continue |
| `violation` | A specific observation disagrees | Block unless covered by a current waiver |
| `unknown` | Evidence is incomplete | Block |
| `error` | Invalid policy or runtime failure | Block even for warning rules |

Inspect `blocked` and each rule's evidence array. Exit codes are 0 to continue, 1 for a blocked decision and 2 for an error. Set `severity` to `warning` for an advisory rule. Waivers require an exact evidence `path`, matching `values`, a `reason` and a UTC `expires` timestamp such as `2027-01-15T12:00:00Z`. Expiry is exclusive. The original violation remains visible. A waiver cannot resolve missing evidence.

## Check declared properties

Use explicit inventory facts keyed by node ID. The example below expects directed edges from outside to the gateway and from the gateway to storage. It checks the authored direction, regardless of how the line is painted. Use it only if those directions mean reachability in your drawing.

```json
{
  "version": 1,
  "facts": {
    "wan": {"zone":"outside"},
    "proxy": {"zone":"dmz"},
    "db": {"zone":"private","exposure":"private"}
  },
  "rules": [
    {"id":"no-public-database","databases":["db"],"publicSources":["wan"],
     "via":[{"from":"proxy","to":"db"}]},
    {"id":"enforce-network-segmentation","allow":[
      {"from":"outside","to":"dmz"},{"from":"dmz","to":"private"}]}
  ]
}
```

- `no-public-database` checks the supplied database IDs and exposure declarations. If `publicSources` is set, it searches for a route that bypasses the approved directed boundaries in `via`.
- `require-redundant-uplink` takes `devices`, `direction` (`in` or `out`), `distinct` (`device` or `domain`) and an optional `min` of at least two. Set `facts[id].domain` for independent failure domains.
- `enforce-network-segmentation` checks allowed zone pairs. Optional `exceptions` list directed device pairs. Missing zones are unknown.
- `no-unapproved-connection` compares directed attachment pairs with multiplicity. It checks additions. Use the separate ticket check to require particular removals.
- `preserve-existing-layout` compares saved XYZ positions of shared devices in world units. Set `tolerance` or list explicitly approved device IDs in `approved`. This rule does not test the cable path.

These rules evaluate the supplied drawing and declarations. Inspect live controls separately before treating a system as isolated.
