---
title: "Draw an Azure web app from Front Door to background jobs"
sidebarTitle: "Azure · Web app and queue"
description: "Trace a request, a queued export and a stale search result in three editable isometric diagrams. Duplicate the job workers without connecting them to production."
---

The export button returns **202 Accepted**. A minute later, there is still no report. Start with the queue. In this application the web app acknowledges a job after enqueueing it, before the function writes a result.

![Web App sends a job through Queue to Function. Function writes to Azure SQL. Dashed telemetry links run separately.](/assets/field-notes/azure-jobs.png)

[Editable project](/assets/field-notes/azure-jobs.isotopo.json) · [Full SVG](/assets/field-notes/azure-jobs.svg) · [YAML source](/assets/field-notes/azure-jobs.yaml)

Follow the solid blue path to find the last successful step. Was the message enqueued? Did the function run? Was the result committed? The dashed black links lead to the evidence in Monitor and Log Analytics. They carry diagnostics, not job payloads. See Microsoft's [asynchronous request-reply pattern](https://learn.microsoft.com/en-us/azure/architecture/patterns/asynchronous-request-reply).

## Did the request reach the app?

![The browser uses DNS and identity services separately. Front Door routes application requests to Web App and static requests to Blob Storage.](/assets/field-notes/azure-front-door.png)

[Editable project](/assets/field-notes/azure-front-door.isotopo.json) · [Full SVG](/assets/field-notes/azure-front-door.svg) · [YAML source](/assets/field-notes/azure-front-door.yaml)

A successful image load proves little about the export endpoint. In this setup, Front Door can serve a cached image or fetch it from Blob Storage while the Web App origin is unavailable. The dashed branches show DNS lookup and sign-in. **Web App** in all three views is the same service.

## Did the read side catch up?

![Web App reads from Redis and AI Search. Dashed lines trace the data behind each read model to Azure SQL or Cosmos DB.](/assets/field-notes/azure-reads.png)

[Editable project](/assets/field-notes/azure-reads.isotopo.json) · [Full SVG](/assets/field-notes/azure-reads.svg) · [YAML source](/assets/field-notes/azure-reads.yaml)

A completed export can still look pending in a cached status panel. Check the SQL row, then the value and expiration of the corresponding Redis key. A missing search result calls for a different check, the last indexed Cosmos DB update. Dashed lines here show data provenance. The app refreshes the cache and an indexer updates search. Those processes are omitted from the drawing.

## Reuse the worker group in staging

The [draw.io Azure tutorial](https://www.drawio.com/docs/diagram-types/azure-diagrams/) builds diagrams in logical blocks and saves repeated sections in the scratchpad. For this isometric version, copy **Jobs** as a unit. Keep its internal arrows and leave the production database and telemetry outside the copy.

Download **azure-jobs.yaml** from the first figure. Run both designs at the same width so the review can compare routes.

```sh
isotopo design --width 1920 azure-jobs.yaml production
isotopo design --width 1920 --reading-views --clone app azure-jobs.yaml staging
isotopo review production/project.isotopo.json staging/project.isotopo.json --json
```

Expect **two new connections** and **six unchanged routes**. In `staging/clone.json`, check the three excluded links. The extra function has no SQL destination yet. Choose a staging database before drawing that arrow.

In [Studio](/guides/studio), right-click **Jobs** and choose **Duplicate**. Leave the external links unchecked. Use **Save component** if you want to insert the group into another project.

[Run this edit with an agent](/guides/start-from-gallery#azure-jobs) · [Copy a recovery region with one external link](/guides/cloud-services#copy-a-region)

[中文](/zh/examples/azure-jobs) · [Install iso-topology](/getting-started/01-install) · [Gallery](/gallery)

If one private service works and another times out, [check the DNS answer and TCP destination separately](/examples/azure-private-link-dns).

## Try a change on a copy

<a id="edit-azure-jobs"></a>

**Azure · Functions** · [`azure-jobs.isotopo.json`](/assets/plates/azure-jobs.isotopo.json)

Mark the queue as the handoff to the function.

<a id="edit-azure-web"></a>

**Azure · App Service** · [`azure-web.isotopo.json`](/assets/plates/azure-web.isotopo.json)

Emphasize the asynchronous path after the web response.

<a id="edit-azure-reads"></a>

**Azure · Read paths** · [`azure-reads.isotopo.json`](/assets/plates/azure-reads.isotopo.json)

Distinguish a Redis hit from an index lookup.

<a id="edit-azure-front-door"></a>

**Azure · Front Door** · [`azure-front-door.isotopo.json`](/assets/plates/azure-front-door.isotopo.json)

Mark the DNS lookup separately from authentication.
