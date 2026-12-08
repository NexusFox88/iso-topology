---
title: "DuckDB: files to an analysis result"
sidebarTitle: "DuckDB file analysis"
description: "An editable file-analysis architecture with CSV, Parquet, an embedded DuckDB engine and output consumers. Adapt the inputs and hand the source to your agent."
---

Use this view when a teammate needs to understand where an analysis reads data and where its results go. File inputs, the embedded DuckDB engine and output consumers have separate visual roles.

[Use this with your agent](/guides/start-from-gallery#duckdb-analysis) · [Download template](/assets/gallery/duckdb-analysis.yaml) · [Full SVG](/assets/articles/mermaid-isometric/03-duckdb.svg)

![DuckDB file-analysis architecture with warm paper surfaces and separate source and result groups](/assets/articles/mermaid-isometric/03-duckdb.svg)

The warm paper palette gives this small analytical workflow a different visual language from the cloud deployment cases. Read the arrows as the relationships authored in the example, then replace them with your actual inputs and consumers.

## Choose the process boundary

Record which process embeds DuckDB, which files it can access and how results leave that process. DuckDB documents its [in-process architecture](https://duckdb.org/docs/stable/why_duckdb). Adding a DuckDB tile to a diagram does not specify a separately operated database server.

For an analysis review, ask:

- Which CSV or Parquet files are inputs, and who produces them?
- Are inputs immutable snapshots or files that can change during a run?
- Which transformations run in the analysis process?
- Are outputs files, query results, or inputs to another application?

## Make the next change

Ask your agent to substitute your actual file sources and result consumer, while preserving the separation between inputs, computation and outputs. Add storage locations or scheduling only when they help explain the workflow.

With the [CLI installed](/getting-started/01-install):

```bash
isotopo validate duckdb-analysis.yaml
isotopo serve duckdb-analysis.yaml
```

The [Agent request](/guides/start-from-gallery#duckdb-analysis) supplies installation guidance and the exact source. For a controlled visual comparison of this model, see [Mermaid and isometric diagrams](/articles/mermaid-to-isometric-architecture-diagrams). For a larger data platform, see [lakehouse to model serving](/examples/lakehouse-model-serving). [Back to the Gallery](/gallery).

For a closer view of this workflow, open the [DuckDB analytical workbench](/examples/duckdb-workbench) and its editable template.
