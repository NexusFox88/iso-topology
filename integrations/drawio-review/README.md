# Review an insertion in a draw.io file

Keep drawing in draw.io. For this example, save one uncompressed page with a single layer. The API sends jobs directly to the worker. Can you put a queue between them without moving anything else?

Open [the original](example/before.drawio) and [the proposal](example/queued.drawio) in draw.io. The identifiers are cell IDs, not the text printed on the nodes. Run from the iso-topology source checkout with Go installed.

```sh
go run ./cmd/isotopo review integrations/drawio-review/example/before.drawio \
  integrations/drawio-review/example/queued.drawio --insert api queue worker
```

Without `--insert` the command reports differences only. With it, only one new node and the specified replacement of one direct edge by two edges can pass. Move Worker by one pixel or change a target to see the check fail. Add `--json` for machine-readable results.

This checks vertex IDs, parents, bounds, labels and styles, and the directed endpoint counts. It does not compare connector IDs, labels, styles, automatic bends, pixels or the meaning of a symbol. A node named Queue is not proof that a queue exists in production. Multi-page, compressed, nested, rotated, waypoint and unsupported XML structures return `unverified`. Both violations and unverified inputs exit nonzero. The two input files remain unchanged.

## Pull requests

Use a Linux runner with Go matching [go.mod](../../go.mod) and a checkout with both commits. Grant only `contents: read`. Pin this action to a reviewed full commit SHA. Use the normal `pull_request` event and protect workflow changes. The action reads the two Git blobs and builds the CLI from the action's own source.

```yaml
- uses: NexusFox88/iso-topology/integrations/drawio-review@REPLACE_WITH_REVIEWED_SHA
  with:
    base: ${{ github.event.pull_request.base.sha }}
    head: ${{ github.event.pull_request.head.sha }}
    diagram: docs/jobs.drawio
    source: api
    insert: queue
    target: worker
```

Use this strict check for a planned insertion. It is not a general gate for unrelated diagram changes.
