---
title: "DeepSeek host-executed tool loop"
description: "Keep tool execution in the host and return its results to the model."
sidebarTitle: "DeepSeek tool calls"
mode: "wide"
---

[Use with your agent](/guides/start-from-gallery#deepseek-tool-loop) · [Editable template](/assets/gallery/deepseek-tool-loop.yaml) · [Full SVG](/assets/cases/deepseek-tool-loop.svg) · [PNG](/assets/cases/deepseek-tool-loop.png)

![DeepSeek host-executed tool loop: Keep tool execution in the host and return its results to the model.](/assets/cases/deepseek-tool-loop.svg)

## Read the architecture

The user talks to your application. Its orchestrator sends messages to the DeepSeek API, receives a tool call or a reply, and updates the conversation. When a tool call is returned, the host executes the requested tool and adds its result to the next model request.

The dashed return follows the database branch; search results re-enter the same message history. Search and database access belong to the host-executed tool platform. They are not model internals. With thinking-mode tool calls, preserve the response fields required by the API, including reasoning content where specified. The model version and tool permissions belong in the implementation, not in a decorative architecture label.

Source: [DeepSeek thinking mode and tool calls](https://api-docs.deepseek.com/guides/thinking_mode/). This example was reviewed against the public documentation on December 8, 2026.

## Visual construction

Two cobalt platforms separate the application from the model API; a lower violet platform holds tools. Distinct outbound and return routes keep the tool loop readable. The model is a regular-footprint six-sided prism with enough height to read as a volume.

The figure is rendered from editable source with iso-topology. See [materials and themes](/reference/dsl-theme) and [node geometry](/reference/shapes-geometry) to adapt the treatment.

## Make the next change

Paste the [case-specific request](/guides/start-from-gallery#deepseek-tool-loop) into your coding agent. It includes installation, the source download and a concrete edit:

> Replace the Search tool with our retrieval service. Keep DeepSeek API calls separate from host-executed tools and preserve the messages that carry tool results into the next call. Retain the cobalt glass and violet tool platform.

Or [install the CLI](/getting-started/01-install), download the template above and run:

```bash
isotopo validate deepseek-tool-loop.yaml
isotopo render deepseek-tool-loop.yaml ./out-deepseek-tool-loop
isotopo serve deepseek-tool-loop.yaml
```

Review the SVG, save the edited source and reopen the project before exporting your final image. [Studio editing](/guides/studio) explains how to continue with the saved file.

[Add runtime state and checkpoints with LangGraph](/examples/langchain-agent-loop).

[Explore all architecture cases](/gallery) · [Start from a template](/guides/start-from-gallery)