---
title: "PostHog event factory"
description: "Separate analytics events, replay storage and feature flags."
sidebarTitle: "PostHog ingestion"
mode: "wide"
---

[Use with your agent](/guides/start-from-gallery#posthog-event-factory) · [Editable template](/assets/gallery/posthog-event-factory.yaml) · [Full SVG](/assets/cases/posthog-event-factory.svg) · [PNG](/assets/cases/posthog-event-factory.png)

![PostHog event factory: Separate analytics events, replay storage and feature flags.](/assets/cases/posthog-event-factory.svg)

## Read the architecture

Coral capture modules feed analytics and replay paths. Analytics events pass through Kafka and processing before landing in ClickHouse. PostHog uses Kafka again between processing and warehouse ingestion; that second topic hop is folded into the processing module here. Replay has a separate blob-storage destination; its buffering and replay workers are omitted from this overview.

The feature-flag strip is independent: evaluation reads configuration from Postgres. It does not wait for a ClickHouse query. This is a compact product-flow view; use the official architecture below when drawing a deployment inventory.

Source: [How PostHog works](https://posthog.com/docs/how-posthog-works). This example was reviewed against the public documentation on December 8, 2026.

## Visual construction

The event factory uses opaque pastel blocks, thick ink outlines and offset hard shadows. A tall six-sided processing module separates compute from the cylindrical stores. Routing colors follow the analytics, replay and flag paths.

The figure is rendered from editable source with iso-topology. See [materials and themes](/reference/dsl-theme) and [node geometry](/reference/shapes-geometry) to adapt the treatment.

## Make the next change

Paste the [case-specific request](/guides/start-from-gallery#posthog-event-factory) into your coding agent. It includes installation, the source download and a concrete edit:

> Adapt the event sources to our application. Keep analytics ingestion, replay storage and feature-flag evaluation as distinct paths. Retain the coral, yellow and lavender blocks, dark outlines and hard shadows.

Or [install the CLI](/getting-started/01-install), download the template above and run:

```bash
isotopo validate posthog-event-factory.yaml
isotopo render posthog-event-factory.yaml ./out-posthog-event-factory
isotopo serve posthog-event-factory.yaml
```

Review the SVG, save the edited source and reopen the project before exporting your final image. [Studio editing](/guides/studio) explains how to continue with the saved file.

[Explore ingestion and query clients around ClickHouse](/examples/clickhouse-architecture).

[Explore all architecture cases](/gallery) · [Start from a template](/guides/start-from-gallery)