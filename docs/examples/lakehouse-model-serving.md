---
title: "From lakehouse ingestion to model serving"
sidebarTitle: "Lakehouse and serving"
description: "An editable data-and-AI architecture separating source ingestion, a lakehouse, model serving and an agent application. Adapt its components and review the data versus inference paths."
---

A data platform diagram can answer where data enters, where it is prepared and how an application uses the resulting models or data. This example uses four platforms to keep those responsibilities visible.

[Use this with your agent](/guides/start-from-gallery#lakehouse-serving) · [Download template](/assets/gallery/lakehouse-serving.yaml) · [Full SVG](/assets/lakehouse-agent.svg) · [PNG](/assets/lakehouse-agent.png)

![Lakehouse architecture with slate ingestion, a coral lakehouse, blue serving and a dark agent-application platform](/assets/lakehouse-agent.svg)

Slate introduces the data sources. Coral makes the lakehouse the center of the composition. The blue serving platform and darker application platform show the next responsibilities without giving every component the same visual weight.

## Read one responsibility at a time

| Platform | Question for your implementation |
| --- | --- |
| Sources and ingestion | What arrives in batches, through change capture, or as a stream? |
| Lakehouse | Where are preparation, storage and model-related artifacts managed? |
| Serving | What is deployed for inference, and how is it invoked? |
| Agent application | Which requests call serving, retrieve data or use another model? |

The source is a teaching composition using named products. Check the roles and edge meanings against your actual stack before presenting it as a deployment view. The figure does not specify every job, credential, freshness constraint or service boundary.

## Make the next change

Use the [Agent request](/guides/start-from-gallery#lakehouse-serving) to replace the source systems and serving components with yours. Label data-transfer edges separately from inference calls. If the question is model release or rollback, create a second view focused on the deployment process rather than adding every transition to this overview.

With the [CLI installed](/getting-started/01-install):

```bash
isotopo validate lakehouse-serving.yaml
isotopo serve lakehouse-serving.yaml
```

Save your edited source and export a project if you also need layout history. For a smaller workflow, use [DuckDB file analysis](/examples/duckdb-file-analysis); for a retrieval-specific system, use [RAG indexing and queries](/examples/rag-pipeline). [Back to the Gallery](/gallery).
