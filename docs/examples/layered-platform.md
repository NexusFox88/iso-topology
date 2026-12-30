---
title: "Layered infrastructure diagram"
description: "A reproducible layered infrastructure diagram with complete source, rendering commands, and practical modifications."
---

This exploded view uses height to show platform layers. Use it to explain containment and responsibilities, not to imply physical scale.

![Layered infrastructure diagram rendered from the linked complete source](../assets/platform-board.svg)

[Open the full-size SVG](../assets/platform-board.svg) · [Download PNG](../assets/platform-board.png) to inspect the connections and labels. The image is generated from the complete source below.

## Reproduce this diagram

You need Go 1.25 or later and Git. The complete source is [`samples/topology/platform-board/input.yaml`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/platform-board/input.yaml).

```bash
git clone https://github.com/NexusFox88/iso-topology
cd iso-topology
git rev-parse HEAD
go build -o isotopo ./cmd/isotopo
./isotopo render samples/topology/platform-board/input.yaml ./out-platform-board
```

On Windows, build `isotopo.exe` and invoke that executable. Open `out-platform-board/topology.html`. Record the revision before adapting the source; the published SVG is regenerated from this source when the renderer or sample changes.

## Make it your own

Copy the source to a separate file before editing. Open the copy with `isotopo serve my-architecture.yaml`. Parseable edits automatically save to that file.

### Rename the layers

Change labels to your platform boundaries without changing identifiers used by connectors.

### Adjust the separation

Inspect the source height and offset fields, then modify one layer at a time.

### Check connections after moving

Authored routes may retain their previous geometry. Inspect connectors and labels in both projections.

## Verify and publish

```bash
./isotopo validate samples/topology/platform-board/input.yaml
./isotopo render --projection top samples/topology/platform-board/input.yaml ./out-plan
```

For your edited copy, substitute its path. Compare the top-down and isometric views, inspect remaining diagnostics, and verify the intended relationship directions. See [quality checks](../guides/quality.md) and [publishing](../getting-started/05-publishing.md).

## Try the project locally

Save the platform scene as `input.yaml`. For a new layout, open a project copy and check one cross-layer arrow after moving a group.

```sh
isotopo design input.yaml draft
isotopo studio draft/project.isotopo.json
```
