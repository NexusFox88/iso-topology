# Data + AI visual benchmarks

These are conceptual reference architectures for stressing the renderer, not
claims about a vendor's production implementation. Each has five groups,
19–20 nodes and 25–28 edges. Sources contain no manually placed coordinates,
ports or waypoints. Small demos remain smoke tests, not aesthetic acceptance.

| Case | What it exercises |
| --- | --- |
| Real-time RAG | Online/offline paths, hybrid retrieval fan-in, provenance, ACL and evaluation feedback |
| Streaming lakehouse | CDC and stream processing, governed tables, online/offline features, training and drift feedback |
| Durable agent runtime | Workflow journal, sandboxed tools, scoped credentials, human approval and recovery |
| Disaggregated inference | Prefill/decode pools, KV transfer, prefix cache, model distribution and admission control |
| Multimodal video | Audio/video fan-out, time alignment, temporal evidence and human review |
| Evaluation-driven release | Curated data, parallel evaluation, approval, canary rollout, monitoring and rollback |

## Reproduce

From the repository root, with Go and `resvg` installed:

```sh
go run ./tools/bench-data-ai -out tmp/data-ai-review
go run ./tools/bench-data-ai -only realtime-rag -variant advanced -mutations -out tmp/data-ai-edits
```

For controlled profiling, run one case without raster export or concurrent
benchmark jobs:

```sh
go run ./tools/bench-data-ai -only realtime-rag -variant advanced -raster=false -cpuprofile tmp/data-ai.cpu -out tmp/data-ai-profile
go tool pprof -top tmp/data-ai.cpu
```

Compare SVG bytes and diagnostics before accepting a performance optimization.
The profile covers scene solving, not the optional external PNG renderer.

`-raster=false` skips PNG export. `-variant ordinary` renders only ordinary
shapes. The ordinary YAML is unchanged; only the explicit per-node choices in
`manifest.json` apply the optional advanced appearances. No semantic inference
silently replaces an ordinary node. Preset geometry is embedded and rendering
needs neither a generator runtime nor a network connection.

The `generated` variant exercises live model creation, separately from the
fixed offline catalog. It is explicit and is not included in the default run:

```sh
go run ./tools/bench-data-ai -only disaggregated-inference -variant generated -out tmp/data-ai-generated
```

This run builds the Agent-authored recipes in `recipes/` with the verified,
bounded modeling runtime. Source installations can fetch the pinned runtime on
this explicit creation; `ISOTOPO_NODE_RUNTIME` can supply an existing verified
copy. Repeated nodes reuse the generated asset within the run. Saved projects
contain the resulting geometry and do not require the runtime to reopen.

The inference example uses four different structural ideas: parallel upright
prefill blades, two low decode lanes, an open KV transfer bridge, and indexed
cache pages. These are conceptual visual metaphors, not claims about physical
hardware. Recipes are editable example designs, not new global presets or a
claim that the benchmark itself translates arbitrary natural language. The
Agent is responsible for interpreting a requested architecture and authoring a
suitable recipe. Whole-diagram visual acceptance remains open.

Each result preserves source, portable project, SVG, report and diagnostics.
Observations distinguish authored `edges` from `submitted_edges`. A nonempty
`missing_edges` list is a failed result even if the remaining routes look clean;
missing connections must never improve the apparent crossing/readability score.
The optional mutation sequence adds an audit sink and connector, then removes
it, passing saved layout state between revisions. It records movement and
quality defects; it does not rewrite the fixture to disguise a failure.
Generated artifacts belong in ignored `tmp/`.

## Acceptance is visual, not just green tests

Review ordinary and advanced variants at 1600, 576 and 320 pixels. At 1600,
inspect labels, routing, node silhouettes, material contrast and group captions.
At 576, inspect group hierarchy and main flows. At 320, inspect composition and
recognizable grouping; legibility of every label in a 20-node thumbnail is not a
credible requirement. Check actual node detail at native scale as well.

A result must have a clear primary flow and secondary feedback paths, locally
associated captions, no obscured text, distinct optional node silhouettes and
balanced use of space. Add/remove must preserve unaffected groups without
causing new overlaps. Movement and defect counts are supporting evidence,
not substitutes for inspecting the submitted image.

The initial six-case baseline is deliberately **not accepted**. It exposed a
long diagonal strip composition, tiny text when fitted, feedback routes through
multiple groups, displaced model captions and expensive advanced rendering.
Keep failed evidence. Fix general algorithms rather than hand-tuning each YAML.
Caption fixes are a bounded first step; they do not imply that composition or
routing has passed review. Do not publish these fixtures as polished examples
until the visual gate is met.

## Compatibility boundary

Ordinary styling, layout and routing must retain their established behavior.
Changes required specifically by an explicit model appearance belong in that
opt-in path. Compare the six ordinary SVGs to the pre-integration renderer when
changing shared code. Unreferenced assets alone must not enable advanced layout
preferences. Separate product-wide layout improvements from appearance work.
