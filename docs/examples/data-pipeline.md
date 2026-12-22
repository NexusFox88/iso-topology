---
title: "A data pipeline with a quality gate and two consumers"
sidebarTitle: "Data pipeline"
description: "An editable order-event pipeline with replayable raw input, validation, quarantine, curated data and separate BI and feature consumers."
---

An order event should not reach a revenue dashboard or risk feature job until it passes the checks both consumers rely on. Preserve the raw input, put the quality gate before the shared curated dataset, and give rejected records a visible destination.

[Use with your agent](/guides/start-from-gallery#data-pipeline) · [Editable template](/assets/gallery/data-pipeline.yaml) · [Full SVG](/assets/cases/data-pipeline.svg) · [PNG](/assets/cases/data-pipeline.png)

![Order events flow through a replayable raw log and quality gate; passing records feed curated orders, BI and risk features while rejected records enter quarantine](/assets/cases/data-pipeline.svg)

## Read it from input to consumers

Follow the path from left to right, from Order events through Raw log and Quality gate to Curated orders. The quality gate's red branch exits to quarantine. The far end splits into two consumers with different outputs. Arrows mean data transfer; unlike a [schema diagram](/examples/star-schema), they do not mean foreign-key references.

| Stage | What it keeps or produces |
| --- | --- |
| Raw log | Original event, event ID, source and schema version; retained long enough for the intended replay window |
| Quality gate | Schema, required fields and domain checks, with an explicit rejection reason |
| Quarantine | Original record reference, failed check and correction or replay decision |
| Curated orders | Validated records with a defined grain and duplicate-handling rule |
| Revenue BI | Aggregates appropriate for reporting |
| Risk features | Derived features with their own freshness and correctness requirements |

The two consumers branch after shared validation. They may still need additional checks specific to their use. Retaining raw input enables replay; it does not make downstream writes idempotent by itself.

## Recover without bypassing validation

Corrected records re-enter the quality gate using their stable event identity. The replay path is a deliberate operator action, omitted from this intake overview. It should not write directly from quarantine into a dashboard or the curated dataset. Record whether a replay replaces, corrects or duplicates an existing output.

If a consumer is unavailable, decide how much lag it may accumulate and where its replay position is stored. These operational decisions belong beside the pipeline rather than in an unexplained extra arrow.

## Make the next change

Ask your agent to replace the order source and add a schema-version check. Keep the reject branch separate from successful processing, preserve both consumers, and add a second view for the operator's replay procedure if needed.

With the [CLI installed](/getting-started/01-install):

```bash
isotopo validate data-pipeline.yaml
isotopo render data-pipeline.yaml ./out-pipeline
isotopo serve data-pipeline.yaml
```

Use the [star schema](/examples/star-schema) or [snowflake schema](/examples/snowflake-schema) to describe a downstream analytical model. For an HTTP receipt boundary, see [webhook failure handling](/examples/webhook-failure-handling). [Back to Gallery](/gallery).
