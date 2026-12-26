---
title: "Show a request moving through a diagram"
sidebarTitle: "Animate a path"
description: "Pause a SQL agent before execution, follow a sensor reading to two destinations, or compare two ingress routes. Edit the timing in Studio and share a standalone SVG."
---

When does the agent first run the SQL? Open [the SQL walkthrough](https://nexusfox88.github.io/iso-topology/files/e81c5e9aa2640c7b229768971333201390cb3fba431e3482b53f52da8b384b5f/sql.zip), extract it and open `player.html` in a browser. Pause at **4.40 s**. The draft is at **Check**. The edge to **Run SQL** starts at **4.85 s**.

<video data-sql-walkthrough="true" controls playsInline preload="metadata" poster="/assets/field-notes/langchain-sql-agent.png" src="/assets/motion/sql.mp4" aria-label="The agent checks the draft before running the SQL" />

In the downloaded player, read **Draft SQL → Check** below the drawing. Press **＋** to inspect Check or tap another part to enlarge it. Use **→** to step to Run SQL. Press **Esc** or **−** to fit the whole diagram again.

## Give the reviewer half a second longer

[Install iso-topology 0.29.0 or later](/getting-started/01-install). In the extracted folder, run `isotopo serve project.isotopo.json` to open Studio.

1. Open **Export → Motion** in Studio. Choose **Open score** and select `story.motion.yaml`.
2. On **Check the draft before execution**, change **Hold · ms** from `1000` to `1500`. Press Tab. The next step now starts at **5.35 s**. Undo and redo to compare.
3. Choose **Top view** to inspect the endpoints. Return to **Isometric** and choose **Download ZIP**. Extract the new copy in a separate folder.

When you set a speed instead of a duration, the same connection can take longer in one view. In Studio 0.29.1 or later, pause on a step and switch views. The marker stays at the same fraction of the route. During a hold, the time already spent waiting stays the same. If several tracks are active, the most recently started step sets the clock.

The project holds the source and layout. The score holds the sequence, durations and captions. Studio keeps animation edits in the current tab until you download them. Keep both files together. For a new walkthrough, select a connection, open its motion control and add the next connection. **Remove animation** returns to the static view.

## Pick a question

| What to look for | Editable files | Watch |
| --- | --- | --- |
| At 4.35 s, which output receives raw readings and which gets rows? Follow the two blocks leaving Dataflow. | [Google Cloud](https://nexusfox88.github.io/iso-topology/files/ffea5e3212661af73b4b32d0f82112559c13fd56f353067937dd8b7167118cf6/gcp.zip) | [6 seconds](/assets/motion/gcp.mp4) |
| At 2 s and 6 s, compare the public addresses and proxies. Both routes lead to the same internal ELB. This shows two alternatives under normal operation. | [AWS](https://nexusfox88.github.io/iso-topology/files/a382c3314aafc79a1d2b86e545bfb588a4ba631d2d58318f3bcd3f91113e3ee0/aws.zip) | [8 seconds](/assets/motion/aws.mp4) |
| At 4.40 s, which operation still has to wait? | [SQL agent](https://nexusfox88.github.io/iso-topology/files/e81c5e9aa2640c7b229768971333201390cb3fba431e3482b53f52da8b384b5f/sql.zip) | [8 seconds](/assets/motion/sql.mp4) |
| Watch the buffer at 2.80 s. Six batches came in and two left. How many are waiting? | [ClickHouse](https://nexusfox88.github.io/iso-topology/files/0d845ef4262716d7b11e6caffc52d0d3c11b7d8a1b174e9b8ac3ab7f126a1eca/clickhouse.zip) | [11.2 seconds](/assets/motion/clickhouse.mp4) |
| Which pod can serve the first request? Pause at 1.75 s, then compare the second request at 5.90 s. | [Kubernetes](https://nexusfox88.github.io/iso-topology/files/25eb3c031ec0e7b76de330958fae302456a58a96f3ed5610fefe2732891a5dc5/kubernetes.zip) | [9.6 seconds](/assets/motion/kubernetes.mp4) |
| Which till changes switches? Compare the approved move with the [wrong till](https://nexusfox88.github.io/iso-topology/files/916f0f1095bcefa5e2745a6a730a172c502317a975a74e3f1f1708220f63043d/store-wrong.zip). | [Store revisions](https://nexusfox88.github.io/iso-topology/files/bd5a70b225a4e787ce3f82940103356a4fa3fda781d8a245a10b3218d0a0a057/store.zip) | [5.35 seconds](/assets/motion/store.mp4) |

## Replay a change before approving it

Extract **Store revisions**. The two saved projects define the sequence. Keep `expect.json` from a trusted reviewer. In Studio open `project.isotopo.json`, choose **Compare versions** from the file menu, then load the expectation and `before.isotopo.json`. Compare both projections. **Download change replay** gives you the same comparison offline.

```bash
isotopo verify before.isotopo.json project.isotopo.json --expect expect.json
isotopo motion changes before.isotopo.json project.isotopo.json review --expect expect.json
```

In the approved change, SW-01 gives up Till 2 and SW-02 takes it over. In the wrong version the same number of cables change but Till 1 moves. Ask your agent to run `iso_motion` with `action: changes`, the two projects as `baseline` and `project`, and the trusted `expect` object. Read `review.json` before accepting a change. Successful playback alone says nothing about approval.

For a change that adds a device, try [placing a queue between the API and worker](https://nexusfox88.github.io/iso-topology/files/a66c84e74b741e2c89e40c76ec02cbdcbc3a3e582388a0cfdb9926e57cc6f7d2/queue.zip). Omit `--expect` for this comparison. If the identity of a removed and added device is unclear, compare the two drawings side by side.

## Edit a rehearsal

Each row below describes one change you can ask an agent to make. To do it yourself in Studio, open the score, choose **Edit motion score**, change the named field and apply. Download a fresh ZIP and compare the project hashes. A timing edit should leave the project intact.

| Scene | Try changing just one thing | Check |
| --- | --- | --- |
| SQL | Set the pause before execution to 1500 ms. | Play **Check**. It stops just before **Execute**, even after the edit. |
| Google Cloud | Set `archive.start_ms` to 3500. | The BigQuery branch leaves 100 ms earlier than the archive. |
| AWS | Change the color on the four `b-` tracks to `'#965000'`. | Both zones still reach the same ELB. |
| ClickHouse | Shorten the `throttle` step to 3500 ms. | The intake pause ends sooner. Batch counts stay fixed. |
| Kubernetes | Add 300 ms to the ready step and raise `next.timeout_ms` to 4600. | The second request waits for readiness. |
| Store | Compare the approved and rejected copies against the same policy. | Only the approved copy passes. The replay uses the saved projects directly. |

[Follow a tool call back to the model](https://nexusfox88.github.io/iso-topology/files/929348a36996cb59031cc670b15ec1737b658d350f2959eadf823b0e73f0f0aa/tool-loop.zip) or [compare two webhook outcomes](https://nexusfox88.github.io/iso-topology/files/be8aeaaa2bca9dd09a0e7a06e7c69681bde25f7154e4b4e62cda4184c84874ec/webhook.zip). Select **Third delivery succeeds** and **Retry budget exhausted** in the player. The two waits are 500 and 1000 ms in both runs. Use `--scene recovered` or `--scene exhausted` on the command line. The standalone SVG and movie contain only the selected scene.

[Rehearse a regional outage](https://nexusfox88.github.io/iso-topology/files/027684fcdb019d4f1f6c842bbba2b4480affb4bc99bc9c913136cdc89a9148d1/regions.zip) to separate detection from traffic cutover. [Wait for both inputs](https://nexusfox88.github.io/iso-topology/files/0160337d696a587771fbd2c56417993d43f88f58caf326c504fdd84878b70fbf/join.zip) before starting Dataflow. [Inspect the cylinder](https://nexusfox88.github.io/iso-topology/files/cb7174ea1ef4412ce07b0ab28af276821020b3dec86c973c232c8e44e56ca4c7/level.zip) at 0.50, 2.45, 5.00 and 7.95 seconds to see empty, half full, full and drained. The last state is an unavailable reading. All values and delays are authored examples.

## Follow a connection through space

In [the layer study](https://nexusfox88.github.io/iso-topology/files/11c7caabb01167e298729c969e8f6f3b30db16c9d10601bdbaf98b1a956cecc0/layers.zip), compare `frame-000000.svg`, `frame-003300.svg` and `frame-005300.svg`. The two ends of each wire follow the parts as their heights change. Use one isometric scene with explicit top-level positions for `lift`. Use a separate score for traffic. In [the build sequence](https://nexusfox88.github.io/iso-topology/files/6de7c057223a0795fb2cb1cab1c018f7c6eb93f7b097f5ad4d787fb118fb0bd1/assembly.zip), pause before compute appears and after both wires connect. **Inspect** keeps the application and compute visible, then restores the full drawing.

For the store, [export both views](/guides/keep-diagram-views-consistent) and open `views.html`. Choose Till 2 and press →, then ←. Simple aligned box layouts can turn continuously. Other supported files switch between the original views.

## Rebuild a walkthrough

Run these commands in the SQL folder. Each export needs a new or empty directory.

```bash
isotopo motion validate project.isotopo.json story.motion.yaml --json
isotopo motion export project.isotopo.json story.motion.yaml presentation --frames 1000,4400
isotopo motion export project.isotopo.json story.motion.yaml wiring --projection top
```

Use `diagram.motion.svg` in a browser that plays SVG animation. It needs no script. Use `player.html` to pause, step or zoom offline. For print and viewers that disable animation, include `diagram.svg` and `steps.txt`. With reduced motion enabled the player waits for you to press Play. `manifest.json` lists file digests and the timing of every step.

## Write your own score

This complete example animates one edge of the SQL project. Save it as `check.motion.yaml` and try the same commands. For a JSON equivalent, use the same property names, arrays and integer times.

```yaml
version: 1
scenes:
  - id: review
    title: Check the draft
    summary: Stop before execution.
    duration_ms: 2600
    tracks:
      - id: draft
        effect: trace
        color: '#B84704'
        start_ms: 200
        steps:
          - from: draft.port-front
            to: check.port-back
            duration_ms: 1000
            hold_ms: 1000
            caption: Read the draft before running it.
```

A track visits its steps in order. Start another track at the same time to show parallel paths. Use the exact direction declared by the project. An ID alone works if the match is unique. For parallel edges, specify the ports on both ends. Renaming the visible label keeps the binding intact.

| Field | Meaning |
| --- | --- |
| `projection`, `repeat` | Default to `iso` and one play. Choose `top` or override on export. Use 1–100 plays or `-1` to loop. |
| `start_ms`, `hold_ms` | Default to zero. A hold starts at arrival. Allow enough scene time for every hold. |
| `duration_ms` or `speed` on an edge | Choose one. Duration fixes the schedule across views. Speed is in drawing units per second, so changing the view can change arrival times. |
| `effect`, `size`, `color` | Use `trace`, `dashes`, `dot`, `ring`, `diamond` or `cube`. Size defaults to 16 drawing units. Use a quoted six-digit hex color. A cube becomes a diamond on a short route or in top view. |
| `pulse` | For a node response, use `effect: pulse` and a step with `node`, `duration_ms` and `caption`. Choose `face` from `top`, `left` or `right`. Missing side faces fall back to the top where available. |

For assistance, [ask an agent to extend only Check](/agent/MCP#adjust-a-pause-without-editing-the-diagram). For validation in an editor, use the [score schema](https://github.com/NexusFox88/iso-topology/blob/main/docs/agent/schema/motion.schema.json). The CLI also checks the endpoints and the total running time against the actual drawing.

## Coordinate tracks

Add `chapter: Check` to the first step of a section. Studio and the HTML player play that section through the millisecond before the next chapter. The chapter follows the step if an earlier hold changes. Only one chapter may start at each instant. In a multi-scene file, name the scene when you validate or export. Start with a copy in Studio to try a different outcome.

| Intent | Fields | Constraint |
| --- | --- | --- |
| Wait for two inputs | `wait_for: [sensors, meters]` and `timeout_ms: 3300` on a track | Start after both holds finish. The timeout limits waiting from the track start. A cycle, failed prerequisite or excessive wait stops validation. |
| Send several packets | `batch: 3`, `spacing_ms: 200`, `tail_ms: 160` | Choose a dot, cube, ring or diamond. A batch has 2–12 packets. Trails last at most 500 ms. |
| Retry a delivery | `result: retry` and `hold_ms` on each unsuccessful step, then `result: ok` or `failed` | Repeat the same directed endpoints and increase the delay. Keep the failure path separate. |
| Mark a node | `effect: state` and `state: waiting` on the step | Choose `waiting`, `ready`, `degraded`, `failed`, `recovered`, `draining` or `unknown`. Avoid overlapping states on the same face. |
| Show a reading | `progress`, `level` or `stack` with numeric `from_pct` and `to_pct` on the step | Use whole percentages from 0 to 100. Side readings use top progress in plan view. A missing value needs a separate `unknown` state. Use `sweep` to call attention to a surface without claiming a value. |
| Explain construction | `effect: build`, then `effect: focus` on a separate track | Each step names a `node`. Leave 250 ms after placement for its label. Both endpoints have to be present before a wire can carry traffic. |
| Separate layers | `effect: lift` with a step such as `{node: compute, lift: 112, duration_ms: 850, caption: Raise compute.}` | Set an absolute offset of 0–800 world units. Return to zero to restore the drawing. Use at most six seconds of active movement, sampled at 30 fps. |

Use [the video options](/reference/cli#isotopo-motion) for a movie of the selected scene. For a second opinion on a change, keep the two input projects and the rule beside the presentation.
