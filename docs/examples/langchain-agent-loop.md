---
title: "LangChain agent with checkpoints"
description: "Follow the model/tool loop and its saved state."
sidebarTitle: "LangChain agent loop"
mode: "wide"
---

[Use with your agent](/guides/start-from-gallery#langchain-agent-loop) · [Editable template](/assets/gallery/langchain-agent-loop.yaml) · [Full SVG](/assets/cases/langchain-agent-loop.svg) · [PNG](/assets/cases/langchain-agent-loop.png)

![LangChain agent with checkpoints: Follow the model/tool loop and its saved state.](/assets/cases/langchain-agent-loop.svg)

## Read the architecture

The emerald platform is a LangGraph runtime used by a LangChain application. A request reaches the model, tool calls execute, and their results update thread state. The next-step decision either continues the loop or returns an answer. A direct model answer can also finish without a tool call; this view follows the tool-using turn.

The violet platform collects persistence and human review. Its dashed line describes the runtime integration, rather than an extra model-execution stage. Checkpoints support resuming a thread; an interrupt can pause the graph for review. LangSmith tracing can be added as a separate observation path.

Source: [LangGraph overview](https://docs.langchain.com/oss/python/langgraph/overview). This example was reviewed against the public documentation on December 8, 2026.

## Visual construction

A four-corner loop makes control flow visible around an open center. Emerald glass surfaces distinguish execution from the violet persistence rail. The tool module uses a regular-footprint hexagonal prism; the decision ramp has a dark caption for contrast.

The figure is rendered from editable source with iso-topology. See [materials and themes](/reference/dsl-theme) and [node geometry](/reference/shapes-geometry) to adapt the treatment.

## Make the next change

Paste the [case-specific request](/guides/start-from-gallery#langchain-agent-loop) into your coding agent. It includes installation, the source download and a concrete edit:

> Add a retrieval tool to this LangChain application. Keep the LangGraph execution loop, thread state and persistence boundary. Preserve the emerald glass floor and violet external modules.

Or [install the CLI](/getting-started/01-install), download the template above and run:

```bash
isotopo validate langchain-agent-loop.yaml
isotopo render langchain-agent-loop.yaml ./out-langchain-agent-loop
isotopo serve langchain-agent-loop.yaml
```

Review the SVG, save the edited source and reopen the project before exporting your final image. [Studio editing](/guides/studio) explains how to continue with the saved file.

[Follow a host-executed tool call through the DeepSeek API](/examples/deepseek-tool-loop).

[Explore all architecture cases](/gallery) · [Start from a template](/guides/start-from-gallery)