---
title: "Generate a report without holding the request open"
sidebarTitle: "Background reports"
description: "An editable asynchronous report workflow: durable job submission, a PDF worker, publication ordering, status polling and signed downloads. Three views with reusable source."
---

A customer requests a monthly report. Generating it takes longer than an HTTP request should stay open. Give the customer a job ID, build the file in the background, and offer a download only when it is ready.

[Use with your agent](/guides/start-from-gallery#microservices) · [Get the worker template](/assets/gallery/microservices.yaml) · [Full SVG](/assets/cases/report-generation.svg) · [PNG](/assets/cases/report-generation.png)

![A central PDF builder consumes a queued job and snapshot rows, writes the report file, then marks the job record ready](/assets/cases/report-generation.svg)

The warm red builder is the focus of the processing view. Yellow brings in work, blue brings in data, white holds the generated files, and green records completion. **Arrows show the main job, data and result transfers.** Numbers on the outputs specify publication order. The stacked sheets represent queue and file collections, not replica counts.

## 01 — Accept the job durably

![Reports API commits a job and outbox event together, then an outbox relay publishes the job ID to the queue](/assets/cases/report-submit.svg)

The Reports API authenticates the request, checks the report scope and creates a job with an idempotency key. It commits the job and an outbox event in the same database transaction, then returns `202 Accepted` with the job ID. The relay publishes pending events to the queue; a temporary broker failure leaves work available for retry.

Publishing can be repeated if the relay crashes before recording success. The worker therefore claims work by job ID and handles duplicate delivery. The outbox closes the database-to-broker handoff gap; it does not make processing exactly once.

[Edit submission view](/assets/cases/report-submit.json) · [Open submission SVG](/assets/cases/report-submit.svg)

## 02 — Build, publish, then mark ready

The worker consumes a job, reads the requested data snapshot and builds the PDF. It writes the completed file to object storage **before** updating the job to `ready` with its object key. A user must never see a ready job whose file has not been published.

Use a stable object key or a controlled version per job. A crash after upload but before the status update can leave an unreferenced object; retry should reconcile that state rather than create another visible report. Acknowledge the queue message after the durable completion update. Bound retry attempts and expose terminal failure as a job state.

The diagram's `rpt_42` row is an example record. The source data, generated files and job records are separate stores with different responsibilities. An application cache is not needed to explain this workflow.

## 03 — Poll status, then download the file

![Reports UI polls the Reports API, which reads job state; when ready, the UI downloads the file using an authorized signed URL](/assets/cases/report-retrieve.svg)

The UI polls the Reports API. The API checks ownership on every status request and reads the job record. While pending, it returns progress or a retry hint. When ready, it returns a short-lived signed download URL for the recorded object key. The browser downloads the PDF directly from object storage. Responses are omitted from the picture; the download path is available only after the ready response.

[Edit retrieval view](/assets/cases/report-retrieve.json) · [Open retrieval SVG](/assets/cases/report-retrieve.svg)

## Make it your report

Paste the [case request](/guides/start-from-gallery#microservices) into your coding agent. Describe the report, data source and completion requirements. Ask it to adapt all three views and retain the job ID across them.

With the [CLI installed](/getting-started/01-install), open the worker template locally:

```bash
isotopo validate microservices.yaml
isotopo render microservices.yaml ./out-report
isotopo serve microservices.yaml
```

The three views deliberately use different compositions: a central builder for processing, a left-to-right handoff for submission, and a split path for status versus file transfer. They describe one example system, not three different deployments.

For incoming events and exhausted retries, see [webhook failure handling](/examples/webhook-failure-handling). For a quality gate with multiple consumers, see the [data pipeline](/examples/data-pipeline). [Back to Gallery](/gallery).
