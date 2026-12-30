---
title: "Your Data Stack Will Change. Keep the Diagram Editable."
sidebarTitle: "Architecture with room to dream"
description: "Explore DuckDB, Databricks, and Snowflake architecture diagrams and a practical workflow to keep editable source and rendered output in sync."
keywords: ["DuckDB architecture", "Databricks architecture", "Snowflake architecture", "diagrams as code", "editable architecture diagrams"]
"og:title": "Editable Data Architecture: DuckDB, Databricks, Snowflake"
"og:image": "https://iso-topology.beauty/assets/articles/room-to-dream/og-cover.png"
"twitter:image": "https://iso-topology.beauty/assets/articles/room-to-dream/og-cover.png"
"twitter:card": "summary_large_image"
---

<div className="iso-post-meta"><a href="/blog">All posts</a><a href="/zh/articles/editable-data-architecture" hrefLang="zh">简体中文</a></div>

Project disclosure: This article is part of iso-topology’s project materials. AI was used to draft and edit the text and author the diagram sources and composition script.

![DuckDB, Databricks, and Snowflake in three distinct diagram styles.](https://iso-topology.beauty/assets/articles/room-to-dream/00-cover.png)

*Three platforms, three architectural questions. All illustrations have editable source files.*

A useful architecture diagram gives an unfinished idea somewhere to live. You draw a database, add a source, connect a consumer—and someone asks what would happen if one of those decisions changed.

“Editable diagrams feel like architecture with room to dream” is a good description of that moment. The drawing is specific enough to discuss, while its assumptions are still open to revision.

Recent DuckDB, Databricks, and Snowflake announcements offer concrete reasons to revisit a data architecture. The following sketches each isolate one question. They are conceptual illustrations, not vendor-certified reference architectures or a platform performance comparison.

## DuckDB: where should the query run?

![A warm paper DuckDB diagram connecting files to local analysis and an alternative Athena preview route.](https://iso-topology.beauty/assets/articles/room-to-dream/01-duckdb.png)

*DuckDB: an exploratory sketch. The dashed path represents an alternative execution option, not an automatic migration or a mandatory deployment step.*

A DuckDB workflow can start with a few files and a useful question. An analyst explores the results in a notebook. The first version may need nothing more. The interesting architectural decisions arrive when someone wants a schedule, a larger dataset, or access for another team.

On December 1, 2026, DuckDB announced its availability in Amazon Athena preview, alongside DuckDB Scales for distributed execution. Scales is initially available through Athena, with an open-source release planned for the first half of 2027. [The announcement](https://duckdb.org/2026/12/01/duckdb-scales) creates another execution option to consider; it does not mean every local workflow needs to move.

The dashed branch makes that choice visible. Where would the data live? Which identity would run the query? How would results reach their consumer? What changes about scheduling and cost? Those questions deserve separate answers before the alternative becomes part of a production design.

## Databricks: how does data become an application?

![A dark Databricks diagram with governed-data and model-lifecycle platforms leading to model serving.](https://iso-topology.beauty/assets/articles/room-to-dream/02-databricks.png)

*Databricks: responsibilities grouped into a data foundation, a model lifecycle, and application delivery. Group membership does not specify every internal execution step.*

The Databricks sketch begins with a broader set of responsibilities. Data needs preparation and ownership. Models need a lifecycle. Serving needs an operational home. Putting all of that inside a single “AI” box hides the handoffs a team has to manage.

Databricks [announced the general availability of AI Runtime on October 21, 2026](https://www.databricks.com/blog/ai-runtime-generally-available), bringing managed GPU infrastructure into the platform for training workloads alongside enterprise data, with Unity Catalog controls and workload isolation.

The illustration separates the governed-data platform, the model lifecycle, and serving. It asks which dataset version enters training, what evaluation evidence is required, and who owns the application boundary. These are design questions, rather than a claim that the sketch specifies a complete production deployment.

The dark platforms and coral modules help distinguish responsibilities. A review can expand the lifecycle platform to show evaluation and release steps, or explore an application that uses an existing model. Keeping those alternatives editable makes the picture useful beyond the first discussion.

## Snowflake: who gets to ask the question?

![A blue Snowflake diagram connecting business data through approved views to BI, a read-only agent, and query history.](https://iso-topology.beauty/assets/articles/room-to-dream/03-snowflake.png)

*Snowflake: a conceptual data-consumption model. Arrows express logical relationships; actual permissions, query execution, and auditing must be implemented separately.*

A dashboard exposes a relatively defined set of metrics and interactions. An agent can receive requests the original designer never anticipated. “Show last quarter’s revenue” immediately raises questions about refunds, dates, business definitions, and the requester’s access.

Snowflake’s [November 3, 2026 announcement](https://www.snowflake.com/en/news/press-releases/expedition-2026-business-ontology-ai-gateway/) put business context and agent controls together. It described Business Ontology for approved definitions and Cortex AI Gateway for controls over model and tool access. Availability varies by capability; the announcement described Business Ontology as heading toward public preview.

In this conceptual design, an approved-view layer makes the access decision visible. BI and a read-only agent appear as distinct consumers, with query history shown as a related responsibility. The implementation still needs to enforce scope and record activity. A diagram helps a team name those obligations and assign ownership.

## The next edit needs a complete build

![Before and after diagrams retain the same data and BI layout while adding a read-only agent branch.](https://iso-topology.beauty/assets/articles/room-to-dream/04-next-edit.png)

*A bounded revision: preserve the reporting path and introduce one new consumer. Stable positions and scale make the change easier to inspect.*

Suppose a teammate asks whether an internal assistant could query the same approved views as the dashboard. The second drawing makes that proposal concrete: the original reporting path stays visible, and the agent gets an explicit branch.

A half-applied revision is a real failure mode. The source may contain the new consumer while the exported SVG still shows the previous version. A successful edit operation alone does not establish that the picture is current.

A reliable workflow rereads the saved source, renders it into a fresh output directory, and checks the resulting artifact before accepting the revision. [The source-and-layout documentation](https://iso-topology.beauty/concepts/source-and-layout) explains why saving and rendering are separate operations: Studio can retain the last good preview while source needs correction, and saving does not refresh an older export directory.

A source file and an SVG are different representations, so a literal text diff between them is not a useful equivalence test. Instead, regenerate the expected artifact from the saved source with a pinned renderer and configuration. Compare that generated result with the artifact being committed. Review a semantic source diff alongside structural and visual output checks.

Use byte comparisons in a fixed build environment to spot unexpected changes, and inspect the rendered image for clipping and lost connectors.

New to diagrams as code? [Start with a small app](/articles/architecture-diagram-from-text) for a short, illustrated introduction.

## Keep the picture—and the source

[iso-topology](https://github.com/NexusFox88/iso-topology) is an open-source tool that turns D2, YAML, or JSON into isometric SVG diagrams. It includes a local Studio editor and MCP tools for compatible agents to generate, inspect, and revise diagrams. The source can live alongside the application code and be reviewed in Git.

For this article, iso-topology rendered the topology geometry from JSON scenes. A separate, linked composition script arranged titles, captions, and the before/after layout; resvg produced the PNGs. Reproducing the final editorial images therefore requires the scenes and that script, along with the renderer and fonts.

The [source directory](https://github.com/NexusFox88/iso-topology/tree/main/tools/gen-doc-images/editorial/room-to-dream) records the renderer, fonts and rebuild commands used for these images.

The three visual languages serve the explanation: warm paper for DuckDB’s exploratory workflow, layered engineering platforms for Databricks, and clear blue consumption paths for Snowflake. The underlying aim is the same: give the next question a shape that other people can review.

A polished diagram can still hold an unfinished idea. Share its source, and someone else can show you their version.

**Room to dream. A diff when you change your mind.**

[Explore iso-topology and its examples →](https://github.com/NexusFox88/iso-topology)

## Get the editable sources

[Download all five illustrations and sources](https://nexusfox88.github.io/iso-topology/files/97705f053ce7693f26a45751f0df4df80354bc5e132f4838f37c8a2bf13e23ca/sources.zip) · [Browse the scene JSON and composition script](https://github.com/NexusFox88/iso-topology/tree/main/tools/gen-doc-images/editorial/room-to-dream) · [Open the local editing workflow](/guides/studio)

The source directory records the renderer revision, font requirements, rebuild command, and the scope of the reproducibility check.

<div role="navigation" className="iso-next-post" aria-label="More from the blog"><a href="/articles/sql-agent-diagram-review"><small>Read next</small>Did the agent rename a SQL check or bypass it? →</a></div>
