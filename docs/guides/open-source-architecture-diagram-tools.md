---
title: "Choosing an open-source architecture diagram tool"
sidebarTitle: "Choose a diagram tool"
description: "Compare Axoview, FossFLOW and iso-topology for isometric diagrams. Try a one-connection edit, reopen the file and review what changed in Git."
---

A teammate asks, “Can we run reports against the replica?” The diagram already shows both databases. You need to move one arrow and leave the write path alone.

[Try it in your browser](https://nexusfox88.github.io/iso-topology/?example=replica). Select **Read from Replica** and follow the green arrow. Download the SVG for your document and the project for your next edit.

## Which isometric editor fits your team?

- **I need to choose a compatible physical port.** [Reticulyne’s device catalogue](https://github.com/qant-au/reticulyne/blob/main/docs/catalogue.md) describes device ports and media. Try its [office network](https://github.com/qant-au/reticulyne/tree/main/samples).
- **I want to sketch a cloud system in a browser.** [Axoview](https://axoview.app/) lets you switch one diagram between isometric and flat views. Try its AWS, Azure, Google Cloud or Kubernetes icons. For a handoff, check the [project ZIP and compact format](https://github.com/molikas/axoview) with a teammate.
- **I want a canvas I can use offline.** [FossFLOW](https://www.it-connect.fr/tuto-fossflow-diagrammes-isometriques-3d/) is a browser editor with drag-and-drop placement. Several forks exist. Check JSON export and import on the [build you choose](https://github.com/LuxWise/fossflow) before sharing a file.
- **I want my coding agent to make the edit in a pull request.** With iso-topology, keep the source in Git, use the [CLI](./cli-quickstart.mdx) or [MCP](../agent/MCP.md) for the edit, and open the saved project in [local Studio](./studio.md) to adjust it by hand.

We maintain iso-topology. We tested file handoff in Axoview, FossFLOW and iso-topology on December 21, 2026 and reopened the exports in clean environments the next day. [中文](../zh/guides/open-source-architecture-diagram-tools.md)

## Can a reviewer check the same diagram you present?

With iso-topology, commit one [editable network project](/assets/solutions/fabric.isotopo.json). Ask your agent to change a cable in that file. Render the flat network topology to trace the paths and the 2.5D isometric diagram to locate the cabinets. Both commands read the same nodes and connections.

```sh
npm install -g @nexusfox88/iso-topology@latest
isotopo render --projection top fabric.isotopo.json plan
isotopo render --projection iso fabric.isotopo.json racks
```

Open `plan/topology.svg` and `racks/topology.svg`. In the [leaf-spine walkthrough](/solutions/data-center-network), removing either of two cables leaves five connections. Only one change isolates Rack 01. Run `isotopo review` against the Git baseline to see which ports were disconnected. [Replay the two edits in GitHub Actions](https://github.com/NexusFox88/iso-topology-diagrams-example/tree/main/network-review).

Need a wiring diagram for operations and a slide for management? [Review a switch migration](/articles/switch-migration-wiring-diagram) and generate both from the same revision.

Try the same check on a system you know. Each example includes both views and its project.

| What would you check? | Follow this connection |
|---|---|
| [AWS Multi-AZ](/solutions/aws-multi-az) | Does API B write to the primary across zones? |
| [Azure hub and spoke](/solutions/azure-hub-spoke) | Which branch reaches the private SQL endpoint? |
| [Google Cloud factory telemetry](/solutions/industrial-iot) | Can data reach the archive but miss BigQuery? |
| [Payment processing](/solutions/payment-processing) | Can the browser return before the webhook updates the order? |

Try the [office network cable move](/solutions/office-network) to check an agent’s patch against a ticket. Both proposals preserve the cable count. Only one reaches the requested switch.

## Move just the reporting query

In this example, reports can tolerate replication lag. The Orders service still writes to Primary, and Primary still replicates to Replica. Follow the green line from Reports.

| Reads from Primary | Reads from Replica |
|---|---|
| ![Reports reads from Primary, which also receives order writes](/assets/read-routing/primary.png) | ![Reports reads from Replica while order writes still reach Primary](/assets/read-routing/replica.png) |
| [Starting project](/assets/read-routing/primary.isotopo.json) · [YAML](/assets/read-routing/primary.yaml) | [Revised project](/assets/read-routing/replica.isotopo.json) · [YAML](/assets/read-routing/replica.yaml) |

Download the starting project to an empty folder. With Node.js 20+ and npm, run this there to inspect the drawing.

```bash
npx --yes --package=@nexusfox88/iso-topology@latest isotopo studio primary.isotopo.json
```

Close Studio before handing off the file. Paste this into your coding agent in the same folder.

```text
Use iso-topology. If needed, follow https://iso-topology.beauty/getting-started/01-install
Open primary.isotopo.json and save a copy as replica.isotopo.json.
Move the Reports read from Primary to Replica. Keep all four nodes in place.
Keep the order write and replication arrows unchanged. Route the new read
below the nodes with one bend. Reopen the copy and export its SVG.
Show me the source diff and tell me if anything else moved.
```

In the downloadable result, one YAML line changes the two ports and adds the bend. The [replay check](https://github.com/NexusFox88/iso-topology/blob/main/tools/check_editable_comparison_projects.py) compares all four positions, the paths of both unchanged arrows and each SVG before and after reopening. This example uses explicit coordinates. For automatic layouts, [keep the layout state with the source](./preserve-diagram-layout.md).

[Try the routing exercise](https://nexusfox88.github.io/iso-topology/files/7dafd1f23e5abe40886fa43c7da582a6fc2a897be3ae276feb21caf2b0795e0a/read-routing-v2.zip). Move the order write to Replica by mistake and run the checker. Counting nodes and edges alone would miss this change.

## Add a failure branch to an image pipeline

An image lands in S3. SQS Jobs feeds Lambda, which writes the result to a second bucket. Where should the arrow to a dead-letter queue start?

Start it at **SQS Jobs**. The arrow represents the [source queue’s redrive policy](https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-dead-letter-queues.html). A single Lambda exception does not send a message straight to the dead-letter queue.

We prepared two revisions with matching names, colors and connections. We imported and exported both revisions in each web editor, then reopened the revised JSON. For iso-topology we changed YAML and rendered the saved project again. All three preserved the four existing positions.

| Tool | What to check at handoff |
| --- | --- |
| [Axoview 3.10.4](https://github.com/molikas/axoview/releases/tag/v3.10.4) | We rechecked custom icons in a local build. We saw only connectors until we put our symbols in the imported collection. |
| [FossFLOW 1.10.8](https://grujowmi.github.io/FossFlow/) | Check the version in the main menu. Export JSON, import it in a fresh window and trace all four arrows. If you switch forks, compare the same file against [the deployment we tested](https://github.com/Grujowmi/FossFlow/actions/runs/26289425485). |
| [iso-topology 36005f8](https://nexusfox88.github.io/iso-topology/files/42b3e07b37b07ef52faeb51b991661bad2eb5f27e36ddba47e9233ab1268c560/aws-comparison.txt) | Review the new node and edge in Git. This example pins positions. Check automatic layouts separately. |

[Download all six projects, matched screenshots and the checker](https://nexusfox88.github.io/iso-topology/files/a6c1e5e7edd181c404395cfa7a729ba83ddece91b6d608dca5b485fb7ba63658/aws-v2.zip). Unpack and run `python3 check.py` to check names, icons, directed edges and saved positions. With iso-topology installed, run `python3 check.py --render` to reopen both iso projects and check the new exports. Make your own edits on a copy.

The checker sorts JSON keys before comparing revisions. Diff size depends on file format. We did not time manual drawing.

## Will the SVG survive your docs build?

We maintain iso-topology. We opened the revised queue example in both web editors, switched the loaded tabs offline and chose **Download as SVG**. We ran the local CLI with networking disabled. Chromium showed all five nodes in every export.

| Export tested | PNG from resvg 0.47.0 at 576 px |
| --- | --- |
| [Axoview local build 43b343a](https://github.com/molikas/axoview/commit/43b343aab5874fe2208bb4716d8af1076f0b80dd) | Fully transparent |
| FossFLOW web 1.10.8 | Fully transparent |
| iso-topology CLI 842d899 | Nodes, labels and arrows visible |

Both browser exports contained `foreignObject`. If your docs pipeline rasterizes SVGs, try the exact converter you ship, for example `resvg --width 576 diagram.svg preview.png`. Open the PNG even when the command exits successfully. This test covers export after loading the editors. We did not test a cold offline browser start.

## Other starting points

| Your task | Candidate and editing workflow | What to keep and test |
|---|---|---|
| Create an isometric illustration for a README or design review | **[iso-topology](../concepts/features-and-limits.md)**: your agent uses CLI or MCP; you can refine the result in local Studio. | Save the `.isotopo.json` project and source. Reopen it after a manual edit, then ask the agent for another change. Export SVG for the document. |
| Draw the infrastructure described by Terraform | **[TerraVision](https://github.com/patrickchugh/terravision)**: Terraform-to-diagram CLI and MCP workflows for cloud diagrams. | Use a representative module with your actual network boundaries. Its setup includes Graphviz and Git; the Terraform workflow also needs Terraform. |
| Have an agent write YAML and render cloud-service diagrams locally | **[archdraw](https://github.com/No1Joon/archdraw)**: YAML-to-SVG/PNG CLI, with schema and JSON validation reports. | Keep the YAML. Test service-icon resolution, nested groups and the changed connection; the renderer itself makes no LLM calls. |
| Continue editing in draw.io | **[drawio-skill](https://github.com/Agents365-ai/drawio-skill)**: an agent skill with CLI workflows, incremental sync and an optional MCP server. | Retain the `.drawio` model. Try its documented sync workflow after a manual move; prepare the draw.io desktop CLI for its export workflow. |
| Let a person and an agent edit the same open canvas | **[OpenFlowKit](https://github.com/openflowkit/openflowkit)**: visual canvas, text inputs and live MCP editing. | Test saving and reopening the canvas, then a second agent edit. Check the supported import/export formats for your document destination. |
| Keep text diagrams directly in Markdown documentation | **[Mermaid](https://mermaid.js.org/intro/)**: text definitions rendered by the documentation host or CLI. | Keep the source with the document. Check the host's supported syntax and version before choosing a diagram type. |

For other tasks, [D2](https://d2lang.com/tour/intro/) provides a declarative graph language and CLI; [Diagrams](https://diagrams.mingrammer.com/docs/getting-started/installation) uses Python and Graphviz; [Structurizr DSL](https://docs.structurizr.com/dsl) maintains C4 models. [Excalidraw](https://github.com/excalidraw/excalidraw) is a canvas option for informal design discussions.

## Isometric illustration or movable 3D scene?

An isometric view can give a small architecture diagram depth while keeping a single reading angle. The following iso-topology example uses AWS service icons on neutral bases. Its arrows show application flow; it does not describe subnet placement.

![Isometric AWS application with ALB, ECS API and worker, SQS, RDS and ElastiCache](/assets/aws-agent/after.png)

[Open full-size SVG](/assets/aws-agent/after.svg) · [Download editable project](/assets/aws-agent/after.isotopo.json)

iso-topology exports a fixed isometric or top-down projection. Studio lets you edit the diagram; changing the drawing is separate from rotating a 3D camera.

If the presentation needs freely rotating viewpoints or animated 3D scenes, [iCraft Editor](https://github.com/gantFDT/icraft) documents those capabilities. Check its [current license](https://github.com/gantFDT/icraft/blob/main/LICENSE): it is marked proprietary and commercial, so it does not meet an open-source requirement simply because it has a public GitHub repository.

For a dense dependency map, try a flat view as well. Read the arrows and labels at the size they will occupy in the final document. The [Mermaid and isometric examples](/articles/mermaid-to-isometric-architecture-diagrams) keep components, relationships and colors comparable across both views.

## What if the edit adds a service?

Try the [AWS walkthrough](/guides/agent-isometric-cloud-architecture). Rename the worker, then insert SQS and check that your label survives. The example leaves room for the queue. For a smaller system, [add a queue to a background job](/articles/edit-architecture-diagrams-with-ai). The [maintainer evaluation](../agent/evaluation.md) includes separate runs with Mermaid, D2 and iso-topology.

## When the starting point is code or infrastructure

If you need the drawing to reflect a repository, decide which files establish each component and connection. A tool's Terraform parser and an agent reading Terraform to author a diagram are different workflows. iso-topology's [code-to-diagram guide](./architecture-diagrams-from-code.md) uses the latter: the agent reads the evidence and authors the diagram source. Rechecking that evidence is part of the next architecture change.

[Check the read and write paths in GitHub Actions](/articles/verify-architecture-diagram-changes).
