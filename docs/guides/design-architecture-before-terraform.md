---
title: "Draw and review an architecture before writing Terraform"
sidebarTitle: "Design before Terraform"
description: "Turn a short report-service brief into two editable proposals, review the tradeoffs, and revise the queue design to show failed work. Includes sources and rendered examples."
---

Start with the decision you need to make. For a report service, that might be whether the API should finish each report during the request or hand it to a worker. You can compare those options before choosing cloud resources or writing Terraform. [中文](../zh/guides/design-architecture-before-terraform.md).

This walkthrough uses a fictional brief and three editable drawings. The diagrams describe proposals; the requirements below are inputs to the exercise.

## Give the agent a brief

If this is your first diagram, follow the [installation and agent setup](/quickstart). Then paste this into your connected coding agent:

```text
Use iso-topology to help review this proposed report service.

Users request a report and retrieve it later. Some reports take several minutes.
Requests can arrive in bursts. Reports must survive a process restart.
Operations needs to find failed jobs and decide whether to retry them.
We have not chosen a cloud provider or written Terraform.

Draw two proposals: A, the API performs the work; B, the API submits work
to a queue and a worker writes the report. Keep shared component IDs and
colors consistent. Show only the forward work path in these first views.
Label both as proposals, not deployed systems.

List unresolved decisions separately: status/result retrieval, storage,
job identity, retries, duplicate execution, and access control.
Save each editable project and export its SVG. Check the diagrams, then
explain what evidence would make us choose one option over the other.
```

The agent authors the diagram source. You review whether it expresses the brief. Save the assumptions beside the project; a diagram renderer can check the drawing, but job durability and retry correctness need implementation evidence.

## Compare the two forward paths

### Option A: execute inside the API

![Proposed synchronous report service: Client sends work to Report API plus job execution, which writes Reports](../assets/proposal-sync.svg)

[Editable source](../assets/proposal-sync.yaml) · [PNG](../assets/proposal-sync.png)

This keeps the execution path small. It also leaves long-running work inside the API process. Discuss request timeouts, cancellation, and what happens if that process restarts. A short diagram does not establish that this option meets the durability requirement.

### Option B: queue the work

![Proposed queued report service: Client, Report API, Queue, Worker and Reports](../assets/proposal-queue.svg)

[Editable source](../assets/proposal-queue.yaml) · [PNG](../assets/proposal-queue.png)

Here the API accepts work separately from its completion. A queue may absorb bursts, subject to capacity and worker throughput. The drawing does not specify a queue product or its delivery guarantees. Its Queue → Worker arrow means work delivery, including a worker polling a broker.

| Review question | Option A | Option B |
| --- | --- | --- |
| Where does a report run? | In the API process | In a worker |
| What does the caller wait for? | Decide whether the request waits for completion | Define an acceptance response and a way to retrieve status/results |
| What happens during a burst? | Check API capacity and admission limits | Check queue limits, backlog age and worker capacity |
| What survives a restart? | Define where accepted work and progress are persisted | Verify the chosen queue, worker and result-store behavior |
| What must the team operate? | API execution and storage | API, queue, worker and storage |

Neither drawing includes status reads or response messages. Add a separate interaction view before agreeing the client contract. Keep those omissions visible in the review notes.

## Apply a concrete review comment

The reviewer says: “We need a place to inspect work that still fails after retries.” Ask the agent to revise **Option B's saved project**:

```text
Read the latest Option B project. Add Failed jobs and a work-delivery edge
from Worker to Failed jobs. Keep existing IDs, colors and placements.
This edge represents the application's exhausted-retry handoff; do not
assume a specific broker's automatic dead-letter behavior.
Record the retry limit, failure metadata, replay owner and idempotency
policy as decisions still to make. Export and reopen the revised project.
```

![Reviewed queue proposal adds a Failed jobs destination next to Worker; existing components keep their positions](../assets/proposal-queue-reviewed.svg)

[Reviewed source](../assets/proposal-queue-reviewed.yaml) · [PNG](../assets/proposal-queue-reviewed.png)

In the downloadable example, the revision adds `failed_jobs` and one Worker → Failed jobs edge. The five existing components retain their IDs, labels, colors and authored positions. The orange branch distinguishes failed-work delivery from the normal path. Its retry condition is recorded in the review text, not encoded as a workflow engine rule.

Reopen the saved project and check both paths. If you moved components by hand, retain the project's layout state as described in [preserving manual placement](./preserve-diagram-layout.md). Record the decision as “proposed” until the reviewer accepts it; acceptance still does not mean it has been implemented.

## Open the supplied examples locally

To inspect these exact drawings, download a source above, then ask your agent to validate it, render it and open it in local Studio. With an [installed CLI](../getting-started/01-install.md), the equivalent commands for the reviewed file are:

```bash
isotopo validate proposal-queue-reviewed.yaml
isotopo render proposal-queue-reviewed.yaml ./out-reviewed
isotopo serve proposal-queue-reviewed.yaml
```

The render directory contains `topology.svg` and an HTML preview. Studio edits the served file. These particular examples store placement in their YAML; use **Export → Project file** when continuing with a project that also needs saved layout state.

When implementation begins, map each accepted component and relationship to code or infrastructure evidence. Keep the proposal in history and publish a separate [current-state diagram](./current-and-target-architecture.md). For choosing how to display the same model, compare [top-down and isometric views](../concepts/why-isometric.md).
