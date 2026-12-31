---
title: "Show a request moving through a diagram"
sidebarTitle: "Animate a path"
description: "Pause a SQL agent before execution, follow a sensor reading to two destinations, or compare two ingress routes. Edit the timing in Studio and share a standalone SVG."
---

When does the agent first run the SQL? Open [the SQL walkthrough](https://nexusfox88.github.io/iso-topology/files/45cf85534e395f4ee913a46736923e284aa826f601aa7db545a6f0453d02ddbe/sql.zip), extract it and open `player.html` in a browser. Pause at **4.40 s**. The draft is at **Check**. The edge to **Run SQL** starts at **4.85 s**.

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
| At 4.35 s, which output receives raw readings and which gets rows? Follow the two blocks leaving Dataflow. | [Google Cloud](https://nexusfox88.github.io/iso-topology/files/6d379c39e33e6958fc02539943f9d6aac373bac64347b5631a6e3931f7f40239/gcp.zip) | [6 seconds](/assets/motion/gcp.mp4) |
| At 2 s and 6 s, compare the public addresses and proxies. Both routes lead to the same internal ELB. This shows two alternatives under normal operation. | [AWS](https://nexusfox88.github.io/iso-topology/files/8d75c8ac7684ab0bcbc527149943dc765d18ac12a156d0ca2d0ebd64e699cf98/aws.zip) | [8 seconds](/assets/motion/aws.mp4) |
| At 4.40 s, which operation still has to wait? | [SQL agent](https://nexusfox88.github.io/iso-topology/files/45cf85534e395f4ee913a46736923e284aa826f601aa7db545a6f0453d02ddbe/sql.zip) | [8 seconds](/assets/motion/sql.mp4) |
| Watch the buffer at 2.80 s. Six batches came in and two left. How many are waiting? | [ClickHouse](https://nexusfox88.github.io/iso-topology/files/ea3bc361a4cf260b0a0b5b85a6b17da972be1d61e356c0c0cde3067235e6ff57/clickhouse.zip) | [11.2 seconds](/assets/motion/clickhouse.mp4) |
| Which pod can serve the first request? Pause at 1.75 s, then compare the second request at 5.90 s. | [Kubernetes](https://nexusfox88.github.io/iso-topology/files/de8cd5cfd40ba42dad7a0e3fd85c03d4a00172e2d09d18eaff1f05e29586c1f1/kubernetes.zip) | [9.6 seconds](/assets/motion/kubernetes.mp4) |
| Which till changes switches? Compare the approved move with the [wrong till](https://nexusfox88.github.io/iso-topology/files/10ef3ba9092ac1d85f3cfeeeab2db0dfe63b77e23218886274e21197ab86fe98/store-wrong.zip). | [Store revisions](https://nexusfox88.github.io/iso-topology/files/47c8e617bd6e321b5a4bfb403e390509d5b4c1e64a3e590f95d4e0b3c0f1e632/store.zip) | [5.35 seconds](/assets/motion/store.mp4) |

## Replay a change before approving it

Extract **Store revisions**. The two saved projects define the sequence. Keep `expect.json` from a trusted reviewer. In Studio open `project.isotopo.json`, choose **Compare versions** from the file menu, then load the expectation and `before.isotopo.json`. Compare both projections. **Download change replay** gives you the same comparison offline.

```bash
isotopo verify before.isotopo.json project.isotopo.json --expect expect.json
isotopo motion changes before.isotopo.json project.isotopo.json review --expect expect.json
```

In the approved change, SW-01 gives up Till 2 and SW-02 takes it over. In the wrong version the same number of cables change but Till 1 moves. Ask your agent to run `iso_motion` with `action: changes`, the two projects as `baseline` and `project`, and the trusted `expect` object. Read `review.json` before accepting a change. Successful playback alone says nothing about approval.

For a change that adds a device, try [placing a queue between the API and worker](https://nexusfox88.github.io/iso-topology/files/f74651b6d3c70169af73e4ff5951b11e42920e419e0a3928ab84a0326625a3e3/queue.zip). Omit `--expect` for this comparison. If the identity of a removed and added device is unclear, compare the two drawings side by side.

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

[Follow a tool call back to the model](https://nexusfox88.github.io/iso-topology/files/df91147e087ccd55fc61677336262687e022048d37666890a603c7ff2c14ec0f/tool-loop.zip) or [compare two webhook outcomes](https://nexusfox88.github.io/iso-topology/files/8392bb4a6a6284693ebc310728c523bf9c098bd1e80a9d023e3b3ea6af0c4bdf/webhook.zip). Select **Third delivery succeeds** and **Retry budget exhausted** in the player. The two waits are 500 and 1000 ms in both runs. Use `--scene recovered` or `--scene exhausted` on the command line. The standalone SVG and movie contain only the selected scene.

[Rehearse a regional outage](https://nexusfox88.github.io/iso-topology/files/e73b71e6db7abed4f596c6b9b7e894da6193178efc4b0bfb7b42266dc9c32d9a/regions.zip) to separate detection from traffic cutover. [Wait for both inputs](https://nexusfox88.github.io/iso-topology/files/1088913792db158606ca03f0991f2dfa6baa5b298855f593b7f5a7cfbbf88272/join.zip) before starting Dataflow. [Inspect the cylinder](https://nexusfox88.github.io/iso-topology/files/9426c02f0ee5a90bb277931828ff6839d7cc0360656dd402343da8eb8a2d59b6/level.zip) at 0.50, 2.45, 5.00 and 7.95 seconds to see empty, half full, full and drained. The last state is an unavailable reading. All values and delays are authored examples.

## Follow a connection through space

In [the layer study](https://nexusfox88.github.io/iso-topology/files/abfa8a0e5583894f55d6d60ece98776df82455a5f5a96704083315d1755b0ec6/layers.zip), compare `frame-000000.svg`, `frame-003300.svg` and `frame-005300.svg`. The two ends of each wire follow the parts as their heights change. Use one isometric scene with explicit top-level positions for `lift`. Use a separate score for traffic. In [the build sequence](https://nexusfox88.github.io/iso-topology/files/5fbda607622cc209718515d6bce7cdf5e004fb123ce80634adc18d1d3ded9870/assembly.zip), pause before compute appears and after both wires connect. **Inspect** keeps the application and compute visible, then restores the full drawing.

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
