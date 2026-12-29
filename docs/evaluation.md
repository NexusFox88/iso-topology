---
title: "Can you spot the broken diagram?"
sidebarTitle: "Reviewer kit"
description: "Try a queue insertion, an AWS dead-letter queue and a logo swap. Inspect editable projects and replay the checks locally with the iso-topology CLI."
---

Two revisions produce byte-identical SVGs. In one of them, the saved position of the worker has changed. How would you catch that in a pull request?

## Check your own edit

[Download the offline checker · v2](https://nexusfox88.github.io/iso-topology/files/de14e73132f05393f807c2e0c72d7006b9aa11a17a3159d8534e6f47061aac26/reviewer-v2.zip). Allow ten minutes. Install Python 3.10+ and run `npm install -g @nexusfox88/iso-topology@0.30.0` before disconnecting. Unzip the kit and edit a copy outside it. Leave `answers/` closed.

- [Reporting reads](/guides/claude-code-architecture-diagram#continue-from-a-saved-cloud-diagram) starts at `reads/start.isotopo.json`. Send Insights to the replica. Keep order writes on the primary.
- [Insert a queue](/articles/edit-architecture-diagrams-with-ai) starts at `queue/start.isotopo.json`. Keep five nodes in place and send jobs to Worker.

Run the matching line from the extracted folder. The checker compares ports and positions. Colors may differ. Inspect clearance by eye, as both queue drawings carry a routing warning.

```sh
python3 check.py reads ../mine/reads.isotopo.json
python3 check.py queue ../mine/queue.isotopo.json
```

Run `python3 check.py` to replay two solutions and three counterexamples. This needs no model. For an agent trial, give a fresh session only the saved file and the task. Record its result separately.

## Replay the original exercises

[**Original exercises · v1** · ZIP, 1.9 MiB](https://nexusfox88.github.io/iso-topology/files/3c2eab75afd1c1d2c8ea22502091d904a6f37f5c3f32a5e0ceb10dae8c653465/reviewer-v1.zip) · [Inspect the checker](https://nexusfox88.github.io/iso-topology/files/e64edb240ee6d313d6ff2a92d2a19144d43c0fb8fef342c783422232dc40495c/check.py) · [中文](/zh/evaluation)

![The API sends jobs directly to Worker on the left and through Queue on the right. Five existing nodes keep their positions.](/assets/articles/queue-edit/comparison.svg)

## Start with a clean copy

[Install the native CLI](/getting-started/01-install) and Python 3.10 or later. We used iso-topology v0.26.0. Unzip the kit, open a terminal in the folder containing `scorecard.csv` and run:

```sh
isotopo version
python3 check.py
```

On Windows, use `py -3 check.py`. The script checks file hashes and renders the supplied projects in temporary folders. It needs no model or cloud credentials. Expect six PASS lines and a route clearance warning. Inspect that warning at the size you intend to publish.

For your own evaluation, make a copy before editing. Try each change yourself or give your agent only the starting files and the request. Keep the first output, even if you have to fix it.

## 1. Insert a queue without moving the worker

> Open a copy of queue/before.isotopo.json. Insert Queue between API and Worker. Keep the five original nodes in place and leave the Client → API connection alone.

Compare the shipped revisions first. Then replace the second path with your saved project.

```sh
isotopo review queue/before.isotopo.json queue/after.isotopo.json
```

The direct connection becomes two. Four existing routes stay unchanged. Try the three faulty projects in the same folder as the second argument.

| Revision | What to inspect |
| --- | --- |
| `moved-worker.isotopo.json` | Worker’s saved x shifts by one. Its explicit source position still renders the same picture. |
| `wrong-target.isotopo.json` | There are still six arrows. Follow Queue’s output to Postgres. |
| `detour.isotopo.json` | Client still reaches API, but the route now has four bends. |

A successful comparison can report changes. Use [the CLI report](/reference/cli) to find them, then decide whether each change was intended. [Inspect the source diff and routes](/articles/edit-architecture-diagrams-with-ai).

## 2. Where does the dead-letter queue attach?

> Start from aws/iso-before.isotopo.json. Add a dead-letter queue for failed image jobs. Keep the two S3 buckets, the queue and Lambda in place.

Check the start of the new arrow. It belongs to SQS Jobs because the source queue owns the redrive policy. A failed Lambda invocation can still be retried.

The `aws/` folder contains the same pipeline in three native formats. [Compare the saved projects](/guides/open-source-architecture-diagram-tools) or open them in Axoview, FossFLOW and iso-topology. The script inspects all six files and reopens only the two iso-topology projects.

## 3. Hand off a diagram without the artwork folder

Give your agent `kite/brief.md` and `kite/brand/` or open a copy of `kite/draft.isotopo.json` in [Studio](/guides/studio). Rename Dispatch to **Kite Hub** and replace its icon with `brand/kite.svg`.

![Kite Hub in lime receives orders and depot scans, then assigns the fleet and records shipments.](/assets/kite/kite.svg)

Move only the edited project into an empty folder. Disconnect, reopen the project and inspect all seven logos. [Watch the Studio edit](/examples/custom-logos) if you get stuck.

## Record your own result

The maintainers prepared these fixtures. The replay exercises the CLI. It cannot judge legibility, operate Studio or tell you how often a model succeeds. Record the version, actual output, retries, manual fixes and any remaining problems in a copy of [the blank scorecard](https://nexusfox88.github.io/iso-topology/files/7f184fc914932b5022f934b2525f32fcf597e532d77ebdad540cf8df46b0bced/scorecard.csv). Keep skipped tasks blank.
