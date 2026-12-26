---
title: "Show a migration in three architecture views"
sidebarTitle: "Current and target states"
description: "Use a commerce catalog migration to explain current, canary and target states. Includes editable diagrams, stable component identities, rollout gates and rollback questions."
---

[Use this template with your agent](/guides/start-from-gallery#catalog-migration) · [Download editable source](/assets/gallery/catalog-migration.yaml) · [Gallery](/gallery)


“Current” and “target” tell a reviewer where you are going. The middle drawing explains how you intend to get there. This example moves **catalog reads** out of a commerce application while orders and writes stay with the existing system. [中文](../zh/guides/current-and-target-architecture.md).

A [roadmapping discussion](https://www.reddit.com/r/EnterpriseArchitect/comments/1sq0p2x/templates_for_target_architectures_and_roadmapping/) asked for target-architecture views that management could use without learning a modeling notation. The three-stage teaching case below gives that audience a concrete decision at each step: what stays, what changes, and what evidence permits the next move.

## 1. Current: one path owns the work

![Current teaching baseline: storefront passes all requests through the route policy to the existing commerce core and catalog/orders database](../assets/cases/migration-current.svg)

[Editable JSON](../assets/cases/migration-current.json) · [Full SVG](../assets/cases/migration-current.svg) · [PNG](../assets/cases/migration-current.png)

The storefront sends all requests to the commerce core. The route-policy tile is the logical routing responsibility at the application entry point. In this assumed baseline, it forwards everything to the existing application.

For your own current-state drawing, attach the repository revision, deployment or trace that supports each relationship. Warm brown marks the existing capability throughout all three views.

## 2. Transition: try a small read-only slice

![Canary proposal: five percent of catalog reads use a new catalog read API and snapshot; orders, writes and other catalog reads remain on the existing path](../assets/cases/migration-transition.svg)

[Editable JSON](../assets/cases/migration-transition.json) · [Full SVG](../assets/cases/migration-transition.svg) · [PNG](../assets/cases/migration-transition.png)

The green branch introduces a catalog read API and a catalog snapshot. Route **5% of eligible catalog reads** to this path. The old branch still receives orders, all writes and the remaining catalog reads. Existing components keep their IDs, placement and color, so reviewers can focus on the added capability.

For this exercise, take a verified catalog snapshot and freeze catalog updates during the trial. Order writes continue in the existing system. If the trial needs live catalog updates, add an explicit refresh or change-capture design and freshness checks before rollout. The figure shows request routing, not the snapshot's population mechanism.

Microsoft's [Strangler Fig pattern](https://learn.microsoft.com/en-us/azure/architecture/patterns/strangler-fig) describes incremental replacement through a routing facade. The useful planning question here is narrower: can this read path safely leave the old application?

## 3. Target: move catalog reads, keep write ownership

![Target proposal: all eligible catalog reads use the new read API; orders and catalog writes remain in the commerce core](../assets/cases/migration-target.svg)

[Editable JSON](../assets/cases/migration-target.json) · [Full SVG](../assets/cases/migration-target.svg) · [PNG](../assets/cases/migration-target.png)

The proposed target sends all eligible catalog reads to the new capability. Orders and catalog writes still belong to the commerce core. The legacy platform remains prominent because this migration has not retired it.

The canary and target use the same components and edges; only the traffic-policy labels change. A frozen snapshot can demonstrate this routing transition. An ongoing production target needs an agreed freshness mechanism before catalog updates resume.

## Put a gate between each picture

| Move | Evidence needed | Rollback decision |
| --- | --- | --- |
| Current → 5% canary | Snapshot provenance; agreed update freeze; representative response comparisons; named routing owner | Send reads back to the core if correctness or availability checks fail |
| 5% → all eligible reads | Error and latency results at the intended load; acceptable data freshness; support owner | Retain the old read path until the rollback window closes |
| Resume catalog updates | Validated refresh mechanism, lag limits and reconciliation checks | Pause expansion if the read model becomes stale |

Choose actual thresholds with the team and record them beside the diagram. “5%” is an illustrative policy, not a measured rollout result. During a read-only trial, reverting request routing does not require migrating new writes back from the read API; verify caches, sessions and any side effects before relying on that property.

Use the [change-record template](https://nexusfox88.github.io/iso-topology/files/85fe0977fbc839247441b3620721cb7684b011165027fa3d0a2776385c7dc399/architecture-change-record.txt) to retain the baseline evidence, decision status, rollout owner and test results. Mark the second and third views as proposed until those results exist.

## Adapt the three-stage project

After [agent setup](/quickstart), describe the capability you want to extract:

```text
Use iso-topology to adapt the three commerce migration sources.
Keep shared component IDs, positions and styling across all stages.
Replace the catalog-read example with our actual capability and its owner.
Show current, limited rollout and target as separate views.
Label traffic policies explicitly. Keep writes and data ownership visible.
Export the three SVGs and save editable projects for the review.
List the evidence and rollback decision required between stages.
```

To open the supplied transition locally with the [CLI](../getting-started/01-install.md):

```bash
isotopo validate migration-transition.json
isotopo render migration-transition.json ./out-transition
isotopo serve migration-transition.json
```

Use SVG in documents or PNG in a slide deck. Keep each stage next to its rollout gate, rather than shrinking all three diagrams onto one unreadable slide. For a system still at the proposal stage, start with [designing before Terraform](./design-architecture-before-terraform.md); for maintaining shared identities, use [consistent diagram views](./keep-diagram-views-consistent.md).
