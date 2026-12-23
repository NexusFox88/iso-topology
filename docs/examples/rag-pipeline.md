---
title: "RAG: indexing and answering in two glass layers"
sidebarTitle: "RAG: index and answer"
description: "An editable RAG diagram with separate indexing and query paths, translucent gradient surfaces, a preparation ramp and an embedding array."
---

Document updates and user questions take different paths through a RAG system. This view separates those paths into two glass layers, connected by a shared vector index.

[Use with your agent](/guides/start-from-gallery#rag-two-paths) · [Download editable template](/assets/gallery/rag-two-paths.yaml) · [Full SVG](/assets/cases/rag-glass.svg) · [PNG](/assets/cases/rag-glass.png)

![Translucent cyan indexing layer and rose query layer, with a preparation ramp, embedding array and shared vector index](/assets/cases/rag-glass.svg)

## Follow the two paths

The **cyan path** prepares documents, produces embeddings and updates the vector index. The **rose path** carries an application request through the retriever to the language model. The dashed connection shows the retriever querying the index; returned context is included in the subsequent model call.

The preparation ramp and embedding array give the stages different silhouettes. The array represents one embedding component, not eight independently deployed services. The vector index is one cylindrical storage node. Arrows describe the main dependencies; response messages are omitted from this overview.

## Work with the glass material

The source combines translucent face fills, diagonal gradients, bright edge strokes and a soft glow. Labels stay opaque, so reducing a surface's opacity does not fade its name. Each path keeps one accent color across its nodes and connections.

Change the shared visual treatment while keeping the graph intact:

- Adjust the gradient stops in `style.faces` to change the surface color and transparency.
- Use `style.palette` for the array cells and `style.faces.slope` for the preparation ramp.
- Keep the connection strokes and text brighter than the background.
- Check both the diagram thumbnail and full-size export after changing transparency or glow.

The [shape reference](/reference/shapes-geometry) and [theme guide](/reference/dsl-theme) explain the available controls.

## Make it your own

Copy the [Agent request](/guides/start-from-gallery#rag-two-paths) to replace the document source and rename the retriever to **Hybrid Retriever**. Keep the `retriever` ID and its incoming and outgoing connections. Ask the agent to retain the glass material and save the source together with a layout-state project.

With the [CLI installed](/getting-started/01-install), open the downloaded template:

```bash
isotopo validate rag-two-paths.yaml
isotopo render rag-two-paths.yaml ./out-rag
isotopo serve rag-two-paths.yaml
```

Then export a top-down view if the review focuses on dependency directions:

```bash
isotopo render --projection top rag-two-paths.yaml ./out-rag-plan
```

The maintained [JSON source](https://github.com/NexusFox88/iso-topology/blob/main/docs/assets/cases/rag-glass.json) generates the figure and downloadable YAML. The earlier [compact RAG sample](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/rag-pipeline/input.yaml) remains available. For a different visual treatment, explore the [bold service diagram](/examples/microservices) or [return to the Gallery](/gallery).

To check what reaches the model, [trace a policy revision from AlloyDB to Gemini](/examples/google-cloud-rag-evaluation).
