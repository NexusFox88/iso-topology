---
title: "Draw an architecture diagram from your repository"
sidebarTitle: "From repository to diagram"
description: "Turn repository evidence into an editable architecture diagram. Trace a request, record the relevant files, and keep the drawing up to date."
---

Ask your agent to trace one request through your repository, then turn the components and calls into an editable diagram. Keep a short note of the files it used so you can update the diagram when the code changes.

The agent reads the code and writes diagram source; iso-topology validates and renders that source. Start with a subsystem you know well enough to review. [Read in Chinese](../zh/guides/architecture-diagrams-from-code.md).

## Catch a Service that landed without a diagram change

[Run the Redis exercise](/guides/add-cache-without-reflow). A new Service is present in the Kubernetes manifest, but the saved diagram lacks its node. A single check against the extracted example catches it before review.

```sh
isotopo drift before.isotopo.json bindings.yaml --kubernetes cluster.yaml --terraform values.json
```

Check the proposed project with the same bindings in CI. If an ID disappears, review the rename or removal with the deployment change. Only render a replacement image after the check passes. Keep the [bindings and sample inputs](https://github.com/NexusFox88/iso-topology-diagrams-example/tree/main/cache-change) together.

## Decide which question the diagram answers

Pick one view before collecting evidence:

| Reader's question | Evidence to inspect | Do not assume |
|---|---|---|
| What runs, and where? | Deployment manifests, service entry points, environment configuration | Every source package is a separately deployed service. |
| What handles a request? | Route registration, handlers, calls to storage or downstream clients | Every available client is used on this request path. |
| How is the code organized? | Module boundaries, imports, public interfaces, architecture tests | An import graph is a complete runtime architecture. |
| How does data move? | Producers, consumers, persistence calls and relevant configuration | A connection means both a synchronous call and asynchronous delivery. |

A useful first diagram might cover one request path or a few deployed components. Expanding it to every file usually adds detail without answering the original question.

## Keep an evidence note beside the diagram

Before drawing, record the source revision, the files inspected and the statements each file supports. A small Markdown table is enough:

```text
Revision: <the commit you inspected>
View: request path for <one endpoint or operation>

Component or edge | Evidence path/symbol | Observation | Open question
<API -> store>    | <actual file:line>   | <actual call> | <unresolved config>
```

Replace the placeholders with real observations. Distinguish an implemented path from a configured deployment, and label proposed components as proposed. If the repository does not show an external system's internals, represent the boundary rather than inventing its implementation.

Save this note as a separate Markdown file beside `architecture.yaml`.

## Give an agent a bounded task

With an agent that has authorized access to the repository and the CLI or [MCP tools](../agent/MCP.md), adapt this task:

```text
Create a diagram for this specific question: <question>.
Inspect the current repository and record its revision.
Identify the relevant components and relationships with file/symbol evidence.
List unresolved assumptions separately; do not invent services or edges.
Consult the running renderer's capabilities before authoring YAML.
Save one editable authoring file and a separate evidence note.
Validate the source, render it, and inspect labels and arrow directions.
Report what the code supports and what still needs human confirmation.
For later changes, read the latest authoring file before editing it.
```

Review the proposed components and connections against the files in your note before rendering.

## Render the confirmed model

Start from the [first-scene guide](../getting-started/02-first-scene.md) or an existing [sample](../agent/SAMPLES.md). Give components stable IDs and define what arrows mean in the accompanying document. Once the model is saved as `architecture.yaml`, use:

```bash
isotopo validate architecture.yaml
isotopo render architecture.yaml ./out
isotopo serve architecture.yaml
```

Inspect validation output before continuing: the CLI returns 0 for clean input, 2 for warnings and 3 for errors. Inspect `out/topology.svg` after rendering. The final command starts the local editor; parseable source edits save to the bound file. Render again when you want an updated published SVG.

For a language-independent example of the finished source-to-image workflow, use the [CI reference repository](https://github.com/NexusFox88/iso-topology-diagrams-example). It renders an authored model; it does not automatically extract that model from application code.

<span id="keep-it-current-without-inventing-automatic-synchronization" />

## Update the diagram with the code

When code changes, update the diagram source and its file references in the same review. CI then regenerates the image from that source.

Use a reviewer who understands the changed subsystem to check that relationship. Retain the source revision and unresolved questions so the next contributor can repeat the reasoning.

[Choose a diagram tool](./open-source-architecture-diagram-tools.md) · [Agent handoff](../agent/workflow.md) · [Local rendering and data boundaries](./local-rendering-and-data.md)

Need to distinguish applications from deployment instances? [Choose an architecture view](./choose-architecture-view.md) before asking an agent to draw.
