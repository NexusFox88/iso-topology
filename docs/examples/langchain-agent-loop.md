---
title: "LangChain agent with checkpoints"
description: "Follow the model/tool loop and its saved state."
sidebarTitle: "LangChain agent loop"
mode: "wide"
---

[Use with your agent](/guides/start-from-gallery#langchain-agent-loop) · [Editable template](/assets/gallery/langchain-agent-loop.yaml) · [Full SVG](/assets/cases/langchain-agent-loop.svg) · [PNG](/assets/cases/langchain-agent-loop.png)

![LangChain agent with checkpoints: Follow the model/tool loop and its saved state.](/assets/cases/langchain-agent-loop.svg)

## Read the architecture

The center platform runs a LangChain agent on LangGraph. A request reaches the model, tool calls execute, and their results update thread state. The next-step decision either continues the loop or returns an answer. A direct model answer can also finish without a tool call; this view follows the tool-using turn.

The dashed line connects the runtime to the checkpoint store and human review on the right. Checkpoints support resuming a thread; an interrupt can pause the graph for review. LangSmith tracing can be added as a separate observation path.

Source: [LangGraph overview](https://docs.langchain.com/oss/python/langgraph/overview). This example was reviewed against the public documentation on December 8, 2026.

To see what happens inside the Tools step, trace a [SQL query that counts an order twice](/examples/langchain-sql-agent) or [two specialist agents handling a return](/examples/langchain-multi-agent). The [application overview](/examples/langchain-agent-architecture) places this loop alongside retrieval and tracing.

## Visual construction

Follow the blue loop clockwise from Model to Tools, Thread state and Route. The two light faces mark the decisions that can change the next step. The slate tiles sit outside that loop.

The figure is rendered from editable source with iso-topology. See [materials and themes](/reference/dsl-theme) and [node geometry](/reference/shapes-geometry) to adapt the treatment.

## Make the next change

Paste the [case-specific request](/guides/start-from-gallery#langchain-agent-loop) into your coding agent. It includes installation, the source download and a concrete edit:

> Add a retrieval tool to this LangChain application. Keep the LangGraph execution loop, thread state and persistence boundary. Use ice blue for the active loop and slate for checkpoints.

Or [install the CLI](/getting-started/01-install), download the template above and run:

```bash
isotopo validate langchain-agent-loop.yaml
isotopo render langchain-agent-loop.yaml ./out-langchain-agent-loop
isotopo serve langchain-agent-loop.yaml
```

Review the SVG, save the edited source and reopen the project before exporting your final image. [Studio editing](/guides/studio) explains how to continue with the saved file.

[Follow a host-executed tool call through the DeepSeek API](/examples/deepseek-tool-loop).

[Explore all architecture cases](/gallery) · [Start from a template](/guides/start-from-gallery)