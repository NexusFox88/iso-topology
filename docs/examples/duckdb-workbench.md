---
title: "DuckDB analytical workbench"
description: "Read local files and object storage in one Python process."
sidebarTitle: "DuckDB workbench"
mode: "wide"
---

[Use with your agent](/guides/start-from-gallery#duckdb-workbench) · [Editable template](/assets/gallery/duckdb-workbench.yaml) · [Full SVG](/assets/cases/duckdb-workbench.svg) · [PNG](/assets/cases/duckdb-workbench.png)

![DuckDB analytical workbench: Read local files and object storage in one Python process.](/assets/cases/duckdb-workbench.svg)

## Read the architecture

Start with the files on the left. DuckDB reads them from the Python process in the middle; the blue cylinder is a separate object-storage source. The SQL module represents the query issued by the application. Arrow is the exported result representation, and the report is a downstream consumer on the same results platform.

This example uses an embedded engine. There is no database server between the Python application and DuckDB. Add an actual remote service only if your application uses one.

Source: [DuckDB Python client](https://duckdb.org/docs/current/clients/python/overview). This example was reviewed against the public documentation on December 8, 2026.

## Visual construction

Yellow marks the query workbench; blue marks storage and result surfaces. File stacks have shallow repeated edges, while the engine has a tall body with recessed side details. Opaque label surfaces keep stacked captions from showing through.

The figure is rendered from editable source with iso-topology. See [materials and themes](/reference/dsl-theme) and [node geometry](/reference/shapes-geometry) to adapt the treatment.

## Make the next change

Paste the [case-specific request](/guides/start-from-gallery#duckdb-workbench) into your coding agent. It includes installation, the source download and a concrete edit:

> Replace the input files with our Parquet datasets. Keep DuckDB inside the Python process and preserve result exports. Retain the warm yellow instrument-like body, layered files and blue result modules.

Or [install the CLI](/getting-started/01-install), download the template above and run:

```bash
isotopo validate duckdb-workbench.yaml
isotopo render duckdb-workbench.yaml ./out-duckdb-workbench
isotopo serve duckdb-workbench.yaml
```

Review the SVG, save the edited source and reopen the project before exporting your final image. [Studio editing](/guides/studio) explains how to continue with the saved file.

[Compare the compact file-analysis example](/examples/duckdb-file-analysis).

[Explore all architecture cases](/gallery) · [Start from a template](/guides/start-from-gallery)