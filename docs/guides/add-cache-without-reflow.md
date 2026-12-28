---
title: "How can I add Redis without moving the rest of my diagram?"
sidebarTitle: "Add Redis without moving other nodes"
description: "Catch a missing Kubernetes Service, ask an agent to add one cache and reject changes to the 24 existing positions and 27 routes in Git."
---

The deployment now includes Redis. The architecture drawing still shows the orders API with no cache. The team has spent time arranging the diagram, so the change request allows one new node and one new connection.

[Download the before and after projects, inputs and replay](https://nexusfox88.github.io/iso-topology/files/359a193ff5e3def82b0f6b69ef3da521c92e1055dd2aa88b55ce396907cae33c/cache-change.zip) · [View the files on GitHub](https://github.com/NexusFox88/iso-topology-diagrams-example/tree/main/cache-change) · [中文](/zh/guides/add-cache-without-reflow)

![The new Redis cache takes the open space next to API. The existing services keep their positions.](/assets/handoffs/cache.png)

## Catch the missing service

[Install iso-topology](/getting-started/01-install) 0.30.0 or later. Extract the archive and run the command in that directory. It deliberately exits with code 1.

```sh
isotopo drift before.isotopo.json bindings.yaml --kubernetes cluster.yaml --terraform values.json
```

Look for `k8s/Service/shop/redis` in the findings. The manifest has a Service called redis in namespace shop. The binding points to an ID that the diagram lacks. A Service alone cannot tell us which component calls it. In this exercise, the approved change in `ticket.json` supplies that information.

```yaml
version: 1
bind:
  k8s/Service/shop/orders: api
  k8s/Service/shop/redis: redis
  tf/aws_db_instance.orders: orders
  tf/aws_db_instance.replica: replica
```

## Make the smallest edit

Open `before.svg` and `proposed.svg` side by side. The example reserves space for the cache. If your own diagram has no room, agree on which nodes may move before relaxing a position check.

Give an agent with [MCP](/agent/MCP) the following task inside the extracted folder.

```text
Read before.isotopo.json, additions.json and ticket.json.
Add the Redis part and the API connection to a copy of the source.
Call iso_design with the saved layout_state as previous and a new output_dir.
Run iso_review with the original, the candidate and the ticket as expect.
Stop if any existing position or route changes. Show me the diff.
```

To replay the tool calls without a model, put `isotopo` and `isotopo-mcp` on PATH and run `python3 replay.py`. It creates the proposal in a temporary directory and compares it with the saved example. It then moves Web in memory to verify that review catches an unrelated edit.

## Check the pull request

```sh
isotopo drift proposed.isotopo.json bindings.yaml --kubernetes cluster.yaml --terraform values.json
isotopo verify before.isotopo.json proposed.isotopo.json --expect ticket.json
isotopo studio proposed.isotopo.json
```

The first check matches four resource IDs. The second allows only the API-to-Redis connection and the cache. It reports **24 existing positions preserved, 27 unchanged routes, zero unverified routes**. To undo the example, reopen the untouched baseline. If using a branch, keep the baseline and ticket on the base commit.

In CI, run both checks on the candidate. An invalid input exits 2 from `drift`, while a mismatch exits 1. Review the skipped count too. This example uses rendered Kubernetes YAML and a small synthetic Terraform JSON file. Real plans can contain secrets. Keep them in a trusted job, outside source control and downloadable artifacts.

See [the pull request that first failed on the missing Redis node, then passed after the edit](https://github.com/NexusFox88/iso-topology-diagrams-example/pull/6).

[Check the resource formats](/reference/cli) · [Recover a previous layout](/guides/preserve-diagram-layout) · [Trace a request in code](/guides/architecture-diagrams-from-code)
