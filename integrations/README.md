# Use an iso-topology project in another app

Take the [office network](../docs/assets/office-network/office-network.isotopo.json). Find Build 02 and follow cable C17 back to Access B. The label is B08. **Plan** makes the wire easy to trace. **Isometric** shows the same devices in space.

These integrations are previews built from this checkout. Use an artifact for your platform from the same build, or build locally. The SDK tarball is `@nexusfox88/iso-topology-sdk@0.1.0-alpha.2`. Pair it with a CLI or browser worker that supports bridge protocol 1. Do not assume a general CLI release includes these preview commands.

| I want to… | Start here | Where edits go |
| --- | --- | --- |
| Present a revision | [Offline handoff](export/) | Editable source, vector artwork, native shapes, slides, video and PDFs. |
| Compare two snapshots in a notebook | [Jupyter](notebook/) | Saves a separate copy. Static PNGs travel with the notebook. |
| Trace a cable in a browser | [Standalone kit](distribution/README.md) | Read-only. Download the original project. |
| Edit in a split view | [VS Code desktop](vscode/) | Apply to the text buffer. Save and undo in VS Code. |
| Embed a diagram in notes | [Obsidian desktop](obsidian/) | Edit an inline block or open the linked project. |
| Embed a viewer or editor | [HTML, Node, React, Vue](sdk/) | The host owns the commit and can reject it. |
| Review a proposed change | [GitHub Action](action/) or [local MCP exercise](agent/) | Read-only reports and a separate candidate. |
| Keep documentation in sync | [Static site examples](examples/) or [MkDocs](mkdocs/) | Edit the source document, then rebuild. |
| Trace physical cables or VLANs | [NetBox importer](netbox/) | A new folder of editable projects. No write-back. |

## Build the standalone kit

Use Go as specified in `go.mod`, Node 20 or newer, Python 3 and Bash. From the repository root run

```sh
go build -o ./isotopo ./cmd/isotopo
bash integrations/sdk/build-worker.sh
node integrations/distribution/package.mjs dist/sdk dist/kit
```

Set `ISOTOPO_BINARY` to the absolute path of that executable. Follow [the three examples](distribution/README.md) in `dist/kit`. For bundles using React, Vue or an editor, install build dependencies with `npm ci --prefix integrations --ignore-scripts`. Keep a copy of the previous kit and original files before switching versions.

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

The preview targets desktop VS Code and Obsidian on macOS. Other desktop builds need independent host verification. Browser checks cover Chromium, Firefox and WebKit. Safari on hardware, mobile note editing, Cursor and Windsurf are unverified. For these hosts, use the portable HTML example or edit a copy in local Studio. Git comparisons need a committed baseline. A successful topology check cannot verify a physical jack label by itself.

## Get help

The kit needs no usage tracking. Keep the CLI, SDK and worker versions together. Preview support is limited to the matching build and protocol. If a version fails, keep the project untouched and reopen a copy with the earlier matching kit.

For an issue, include the host version, OS, SDK or extension version, projection, and the smallest synthetic example that reproduces the failure. For incorrect saves, stop editing and preserve both versions before reopening. Use private channels for security reports. Keep tokens, real inventory, project contents and private screenshots out of public reports.
