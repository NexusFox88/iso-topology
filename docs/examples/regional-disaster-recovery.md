---
title: "Regional recovery: draw the normal and failover states"
sidebarTitle: "Regional recovery"
description: "Compare a primary region and warm standby before and after a fenced failover. Editable diagrams show asynchronous replication, writer promotion and traffic redirection."
---

A recovery diagram should show which region accepts traffic and which database may accept writes. Keep those roles explicit in both the normal and recovery states.

[Use this with your agent](/guides/start-from-gallery#regional-recovery) · [Normal template](/assets/gallery/regional-recovery.yaml) · [Recovery template](/assets/cases/regional-recovery-failover.json)

## Normal: one writer, a replicated standby

![Region A serves traffic and writes; its database asynchronously replicates to a read-only replica in warm standby Region B](/assets/cases/regional-recovery-normal.svg)

[Full SVG](/assets/cases/regional-recovery-normal.svg) · [PNG](/assets/cases/regional-recovery-normal.png)

Region A serves application traffic. Its database is the primary writer and asynchronously replicates to Region B. The standby application is deployed, but no production request path to it is shown. The replication arrow shows direction, not a guarantee that all acknowledged writes have arrived.

AWS's [disaster recovery guide](https://docs.aws.amazon.com/whitepapers/latest/disaster-recovery-workloads-on-aws/disaster-recovery-options-in-the-cloud.html) distinguishes warm standby from backup-and-restore and active/active approaches. This provider-neutral example uses a warm-standby model; it leaves product-specific replication and traffic controls to the implementation.

## Recovery: fence, promote, then redirect

![After fencing Region A, Region B serves traffic with a promoted writer; old production and replication paths are absent](/assets/cases/regional-recovery-failover.svg)

[Full SVG](/assets/cases/regional-recovery-failover.svg) · [PNG](/assets/cases/regional-recovery-failover.png)

The two views preserve component IDs and authored positions. The recovery view marks Region A as fenced, promotes B's replica, and redirects traffic to B. The old traffic and replication edges are removed because they are not active in this modeled state.

This is the state **after** the recovery gates below, not an instruction to perform all steps simultaneously.

| Gate | What must be established |
| --- | --- |
| Fence the old writer | The old region cannot keep accepting writes, including during a network partition |
| Assess the recovery point | Last replicated position and potentially lost writes are understood and accepted |
| Promote and prepare | The new writer is ready; application configuration, dependencies and capacity are sufficient |
| Redirect and observe | Traffic control changes are effective; application and data checks pass |

RPO is the acceptable data-loss window; RTO is the recovery-time objective. Set both from business needs and measure them in exercises. Asynchronous replication alone establishes neither zero data loss nor a tested recovery time.

## Make the next change

Use the [Agent request](/guides/start-from-gallery#regional-recovery) to name your actual regions and dependencies. Add a separate recovery-control view if DNS, health checks or credentials are the review question. Keep the two operational-state diagrams focused on traffic and data roles.

With the [CLI installed](/getting-started/01-install):

```bash
isotopo validate regional-recovery.yaml
isotopo serve regional-recovery.yaml
```

Plan failback separately: establish a new replication direction and recovery point before returning traffic. For a smaller failure boundary, compare the [two-zone AWS example](/concepts/why-isometric). [Back to the Gallery](/gallery).
