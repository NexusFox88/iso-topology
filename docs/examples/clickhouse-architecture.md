---
title: "ClickHouse analytics architecture diagram"
description: "A reproducible ClickHouse ecosystem diagram with grouped data sources, a warehouse hub, and query clients."
---

[Use this template with your agent](/guides/start-from-gallery#clickhouse-analytics) · [Download editable source](/assets/gallery/clickhouse-analytics.yaml) · [Gallery](/gallery)


This example draws ClickHouse as a central warehouse with five surrounding
groups: databases, streams/logs, query tools, application clients, and object
storage. The connectors are labeled Ingest, Query, or Ingest / external.
It is an illustrative ecosystem map, not a deployment specification or a claim
that every displayed integration is configured in a real system.

![ClickHouse analytics architecture diagram generated from the linked YAML source](../assets/clickhouse-hub.svg)

[Open the full-size SVG](../assets/clickhouse-hub.svg) · [Download PNG](../assets/clickhouse-hub.png) to inspect the connections and labels. The image is generated from the complete source below.

The group names and warehouse features use larger text on their own surfaces.
The surrounding tiles identify integrations by logo; their names are listed below.

| Group | Components shown |
| --- | --- |
| Databases | PostgreSQL, Snowflake, MariaDB, MySQL, MongoDB, SQLite |
| Streams & logs | Kafka, Pulsar, Spark, Flink, Prometheus, Sentry |
| Query tools | Grafana, Kibana, Jupyter, a generic BI client |
| App clients | Python, Java, .NET, Rust, Go, Node.js |
| Lakes & storage | Databricks, Hadoop, Google Cloud, MinIO |

## Get the complete source

The [complete YAML](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/clickhouse-hub/input.yaml)
is the maintained source for this example. It includes all presets, parts and
connectors. Build from the same checkout to reproduce it.

With Go 1.25 or later and Git installed:

```bash
git clone https://github.com/NexusFox88/iso-topology
cd iso-topology
git rev-parse HEAD   # record this revision if you need to reproduce it later
go build -o isotopo ./cmd/isotopo
./isotopo render samples/topology/clickhouse-hub/input.yaml ./out-clickhouse-hub
```

On Windows, build `isotopo.exe` and use that executable name. Open
`out-clickhouse-hub/topology.html` to inspect the output; embed
`out-clickhouse-hub/topology.svg` in your documentation.
For a pinned build, check out a tested tag or commit before building.

## How the scene is organized

The `hub` group contains the ClickHouse header, integration tiles and database
features. The surrounding groups organize logos by role. Reusable presets set
the dark faces and yellow accent; `place` relationships arrange groups.
The core feature tiles reserve room for their labels. Fixed contour ports keep
the query and storage links attached to the warehouse boundary.

## Adapt it to your system

Work on a copy of the source so you can compare changes:

```bash
cp samples/topology/clickhouse-hub/input.yaml my-architecture.yaml
./isotopo serve my-architecture.yaml
```

Open the local Studio URL printed by the command. Parseable source edits automatically save to the bound file. See [Studio](../guides/studio.md) for supported operations.

1. Change a leaf node's `label` to name your own data source.
2. Change `theme.presets.chYellow` to adjust the accent style consistently.
3. Remove unused parts together with any connectors that reference them.
4. Re-render and inspect the Ingest / Query paths. When moving groups, review
   connector ports and the space reserved for labels.

## Validate and publish

```bash
./isotopo validate my-architecture.yaml
./isotopo render my-architecture.yaml ./out-custom
```

Validation returns 0 for clean input, 2 for warnings and 3 for errors. Review the findings and inspect labels and routes at the size you plan to publish.

If resvg is installed, create a PNG for a presentation or visual review:

```bash
resvg --width 1400 out-custom/topology.svg out-custom/topology.png
```

See the [export guide](../getting-started/05-publishing.md) for rasterizer setup and output formats.

## Continue

- [Generate and refine diagrams through MCP](../agent/MCP.md).
- [Browse other source examples](../agent/SAMPLES.md).
- [Style a scene](../guides/scene-design.md).

## A five-minute editing task

Open your copied YAML in local Studio, select the `pg` node and change its label to **Operational Postgres**. Keep its ID unchanged so existing connectors still reference the same component. Render the saved file again and check that the new label appears in both the isometric and top-down output, with the same incoming and outgoing relationships. Run `isotopo validate my-architecture.yaml` and inspect any warnings before publishing.

New to the editor? Follow the [local quickstart](/quickstart), then use the commands above to open this complete sample in Studio.

The project-authored diagram source is available under [Apache-2.0](https://github.com/NexusFox88/iso-topology/blob/main/LICENSE). When reusing it, retain applicable license and notice requirements. A helpful attribution is “Adapted from iso-topology — clickhouse-architecture”; attribution does not imply endorsement by the depicted products. Third-party logos and names retain their respective rights.
