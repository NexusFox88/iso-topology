# Use an iso-topology project in another app

[Install in VS Code](https://marketplace.visualstudio.com/items?itemName=NexusFox88.iso-topology) · [Desktop walkthrough](https://iso-topology.beauty/integrations/vscode) · [Cursor](https://iso-topology.beauty/integrations/cursor) · [Obsidian](https://iso-topology.beauty/integrations/obsidian)

Take the [office network](../docs/assets/office-network/office-network.isotopo.json). Find Build 02 and follow cable C17 back to Access B. The label is B08. **Plan** makes the wire easy to trace. **Isometric** shows the same devices in space.

[Replay the move from A08 to B08](agent/#one-project-from-the-ticket-to-the-handoff). Open three notes and a VS Code editor on one project, catch a wrong jack, then rebuild both views from the accepted Git commit. You can undo the move offline.

[Download the archived editor, SDK, Obsidian, NetBox and MkDocs previews](https://github.com/NexusFox88/iso-topology-diagrams-example/releases/tag/handoff-preview.1). Verify the files against SHA256SUMS. The Node SDK uses bridge protocol 1. Use the 0.30.0 CLI for rack inventories, named views and resource checks.

| I want to… | Start here | Where edits go |
| --- | --- | --- |
| Trace an injection back to a REST resource | [Quarkus Dev UI](quarkus/) | Inspect CDI metadata in dev mode and save a local project. |
| Animate arrows on a whiteboard | [Excalidraw](excalidraw/) | The original board stays untouched. Save a separate SVG replay. |
| Send a failed request to a teammate | [Jaeger and OpenTelemetry](trace/) | Share an offline report with service aliases and source references. |
| Review changed keys and model inputs | [Drizzle, dbt and SQLite](relations/) | Trace a composite key, follow a test to its fields or inspect a DBeaver export. |
| Check a shared workflow before deletion | [n8n](n8n/) | Find direct and indirect callers and review unresolved references. |
| Publish a Mermaid architecture | [Static cloud views](mermaid/) | Keep the original source and verify the sides of each rendered connection. |
| Check both sides of a cabinet | [Rackula](rackula/) and [NetBox](netbox/) | Review U numbers, a cable move and the two recorded interface IDs. |
| Find subscribers to an event version | [EventCatalog snapshot](eventcatalog/) | Limit the export to the approved resource and depth. |
| Explain a drop or tool retry | [Observed events](replay/) | Replay Hubble, LangGraph, Langfuse, ADK or a SigNoz summary offline. |
| Inspect a graph outside the viewport | [Print and motion](vector/) | Tile a PatternFly graph or animate selected Python Diagrams paths. |
| Check a crossing before moving a pipe | [draw.io and Studio](pipe/) | Compare vertex pairs. Edit the port on a local copy. |
| Review changed dependencies | [Terraform, OpenTofu and GitHub Actions](dependencies/) | Read the change report before opening the full graph. |
| Follow an energy meter | [Home Assistant and Grafana](energy/) | Test both directions using recorded readings. |
| Inspect the same namespace twice | [Headlamp example](headlamp/) | Compare two isolated, read-only snapshots. |
| Replace one cloud diagram | [AFFiNE whiteboard](whiteboard/) | Swap a picture and keep its original project. |
| Keep a map readable without a plugin | [Gitea](gitea/) | Commit the PNG and editable file with the README. |
| Follow one connection on a phone | [Offline diagram studies](design/) | Expand any route. Download the original project for Studio. |
| Present a revision | [Offline handoff](export/) | Editable source, vector artwork, native shapes, slides, video and PDFs. |
| Compare two snapshots in a notebook | [Jupyter](notebook/) | Saves a separate copy. Static PNGs travel with the notebook. |
| Simulate a private attachment preview | [Slack and Discord sandbox](chat/) | Local PNG only. No live bot or messages. |
| Place a diagram in a design | [Figma and FigJam preview](figma/) | Insert an SVG or update a linked drawing in a test file. |
| Inspect a local file | [Chrome extension](chrome/) | Read-only. Opens one file in its own tab. |
| Trace a cable in a browser | [Standalone kit](distribution/README.md) | Read-only. Download the original project. |
| Check a project in a virtual workspace | [VS Code for the Web](vscode-web/) | Read-only preview of the text buffer. |
| Inspect a service in the catalog | [Backstage entity page](backstage/) | Read-only. Compare connections and download the project for Studio. |
| Track device health | [Grafana panel](grafana/) | Query data stays on the dashboard. |
| Inspect the office in 3D | [glTF scene](export/#check-the-office-layout-in-3d) | One-way geometry export. |
| Inspect a diagram in PyCharm | [JetBrains plugin](jetbrains/) | Preview, jump to an issue or export SVG on Apple Silicon. |
| Edit in a split view | [VS Code desktop](vscode/) | Apply to the text buffer. Save and undo in VS Code. |
| Publish a private project as a picture | [WordPress block](wordpress/) | Preview locally. Upload only the PNG and optionally link a public copy. |
| Share images on a private page | [Confluence Cloud and Notion](attachments/) | Export two PNGs and verify the previous attachments before replacing them. |
| Refresh one picture | [Google Docs and Slides](attachments/google/) · [PowerPoint and Miro](attachments/panes/) | Development previews with simulated host tests. |
| Take diagrams into a notebook | [Joplin and Logseq](notes/) | Create offline attachments and check references after moving blocks. |
| Embed a diagram in notes | [Obsidian desktop](obsidian/) | Edit an inline block or open the linked project. |
| Follow a cable on a phone | [Obsidian phone reader](obsidian/#read-the-same-note-on-a-phone) | Save both views on desktop. Tap a cable to enlarge it in the synced note. |
| Embed a viewer or editor | [HTML, Node, React, Vue](sdk/) | The host owns the commit and can reject it. |
| Review a proposed change | [GitHub Action](action/), [GitLab CI](gitlab/) or [local MCP exercise](agent/) | Read-only reports and a separate candidate. |
| Keep documentation in sync | [Static site examples](examples/) or [MkDocs](mkdocs/) | Edit the source document, then rebuild. |
| Trace physical cables or VLANs | [NetBox 4.7.8 plugin](netbox/plugin/) or [standalone importer](netbox/) | Download a copy for Studio. No write-back. |

## Which change would you merge?

Run these commands from the repository root with isotopo v0.29.1 or a build from this checkout.

```sh
cd docs/assets/office-network
isotopo verify before.isotopo.json wrong.isotopo.json --expect ticket.json
isotopo verify before.isotopo.json office-network.isotopo.json --expect ticket.json
```

The first command exits with an error by design. Both files have nine links but only the second moves C17 to B08.
[Replay the move with captions](https://iso-topology.beauty/solutions/office-network) or [try the Git workflow](https://github.com/NexusFox88/iso-topology-diagrams-example/tree/main/network-review).

## Build the standalone kit

Use Go as specified in `go.mod`, Node 20 or newer, Python 3 and Bash. From the repository root run

```sh
go build -o ./isotopo ./cmd/isotopo
bash integrations/sdk/build-worker.sh
node integrations/distribution/package.mjs dist/sdk dist/kit
```

Keep the printed SHA-256 with your build record. [Verify an unpacked kit](distribution/README.md#check-a-downloaded-kit) before installing it. Set `ISOTOPO_BINARY` to the absolute path of that executable. Follow [the three examples](distribution/README.md) in `dist/kit`. For bundles using React, Vue or an editor, install build dependencies with `npm ci --prefix integrations --ignore-scripts`. Keep a copy of the previous kit and original files before switching versions.

## What opens and what can change

| Input | Browser viewer | Editor with write access | If you cannot edit |
| --- | --- | --- | --- |
| v1 project, YAML or JSON | Preview both projections | Save a new source and layout together | Download the original bytes |
| Inline YAML or JSON | Preview | Replace just that block | Edit the text in the host |
| Referenced file | Preview | Read-only from the reference | Open the authoritative file |
| Newer project version | Text only | Blocked | Preserve the file and upgrade |
| D2, over 40 nodes or over 2 MiB | Blocked by this bridge | Blocked | Use the full CLI locally |
| No JavaScript or no worker | Static poster if supplied | Blocked | Download the project |
| Untrusted VS Code workspace | Native extension disabled | Blocked | Inspect plain text |

Desktop VS Code has been tested on macOS, Windows and Linux. The Obsidian workflow has been tested on macOS. Browser checks cover Chromium, Firefox, WebKit and Safari on macOS. For mobile readers, share the portable HTML example. Git comparisons need a committed baseline. A successful topology check cannot verify a physical jack label by itself.

## Get help

The kit needs no usage tracking. Keep the CLI, SDK and worker versions together. Preview support is limited to the matching build and protocol. If a version fails, keep the project untouched and reopen a copy with the earlier matching kit.

For an issue, include the host version, OS, SDK or extension version, projection, and the smallest synthetic example that reproduces the failure. For incorrect saves, stop editing and preserve both versions before reopening. Use private channels for security reports. Keep tokens, real inventory, project contents and private screenshots out of public reports.

## Keep a rollback copy

Start in a separate working folder. Save the project and its linked assets before opening it in a preview host. Close any other writer. Keep the ticket with the original file in version control.

| Host | What to check before saving | How to back out |
| --- | --- | --- |
| VS Code desktop | Compare the unsaved buffer with HEAD. Check Auto Save first. | Undo in the text editor. Disable the extension to open project JSON as text. |
| Obsidian desktop | A reference points to the shared file. An inline block belongs to the note. | [Save a copy](obsidian/README.md#keep-a-draft-when-someone-else-saves-first) and reopen the shared project. Disable the plugin to see the source. |
| Agent via MCP | Review `candidate.isotopo.json` against the original and the protected ticket. | Leave the original untouched and set the proposal aside. |
| Pull request and docs | Build both projections from the accepted file. Check the endpoint list and layout changes. | Restore the saved project and rebuild both views. |

The C17 exercise uses a version 1 project and can be rendered again with v0.29.1. Keep the original renderer for older work or custom assets. The preview bridge accepts up to 40 nodes and 2 MiB of source. If a host cannot read a newer version, leave the file closed and upgrade the host before editing.

On macOS arm64, Cursor 3.30.14 opened **Preview with Source** from the local VSIX. Node lookup, both projections, Git review and SVG and PNG exports worked. Devin 3.18.13 (formerly Windsurf) installed the VSIX, but sign-in blocked the editor check. For the full editing workflow, use [VS Code](vscode/README.md) or open a copy with `isotopo studio office.isotopo.json`. Web editors and mobile vaults have not been verified. The generic MCP exercise runs locally. Codex has been tried with the ticket. Other clients may require different permissions and setup.

Maintainers can find the [packaging and publication checks](../distribution/RELEASING.md#publish-an-integration) for each channel in the release guide.
