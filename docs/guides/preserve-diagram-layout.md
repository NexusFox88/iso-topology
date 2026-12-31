---
title: "How to edit an AI architecture diagram without losing your layout"
sidebarTitle: "Keep your layout when editing"
description: "Preserve manual diagram placement across AI revisions with stable IDs, saved layout state, Studio project files and a reproducible edit–save–reopen workflow."
---

**Will an AI edit erase my project history?** Commit the Studio save before the edit. The project holds the current drawing and positions. Git keeps the previous versions. [Compare the three saves](https://nexusfox88.github.io/claude-code-architecture-diagrams/) and open the [read replica exercise](https://github.com/NexusFox88/claude-code-architecture-diagrams) to check exactly what moved.

**Save the architecture source and layout state together, then supply both to the next edit.** In iso-topology, a `.isotopo.json` project contains that pair. A YAML file alone preserves the architecture, but does not contain the automatic placement or the locks created by dragging in project mode.

Use this when a diagram is already close to what you want: you have positioned a component, clarified a label, and want an agent to add one service without starting the drawing over.

[Try a stricter edit with 24 existing nodes](/guides/add-cache-without-reflow). The replay adds Redis and rejects an unrelated Web move, even when the new connection is correct.

[Start in local Studio](/quickstart) · [Download its YAML](../assets/readme-starter.yaml) · [Create the first version with an agent](./ai-architecture-diagram-workflow.md)

For a scene with hand-authored positions, try the [service template](../articles/mermaid-to-isometric-architecture-diagrams.md#try-a-second-edit-then-reopen-it); its placement is stored in the source.

## Source and layout have different jobs

| File | What it keeps | When to use it |
| --- | --- | --- |
| `architecture.yaml` | Components, IDs, relationships and authored presentation | Reviewing changes to the architecture |
| `layout-state.json` | Generated positions and manual placement locks | Continuing an existing composition |
| `project.isotopo.json` | Source and matching layout state in one versioned file | Human–agent handoff, reopening and rollback |
| `topology.svg` | The published drawing | READMEs, design reviews and presentations |

Export the SVG again after editing, and keep it with the matching project revision.

## 1. Create a small project

With the [CLI installed](../getting-started/01-install.md), save the starter as `architecture.yaml` and run:

```bash
isotopo design architecture.yaml out/first
isotopo serve out/first/project.isotopo.json
```

Open the local URL printed by `serve`. Starting Studio from the project is significant: it brings the existing placement into the editor, instead of asking a bare source document to reproduce it.

![The editable Client, API and Database starter](/assets/readme-starter.svg)

## 2. Make and save a human change

In Studio, rename **API** to **Public API**, drag that component to a useful position, and save. In project mode, a direct drag creates a layout lock while leaving unrelated architecture source untouched. Undo and redo track source and state together.

Reopen the saved `.isotopo.json` file once. Verify that the label and placement survived before handing it to an agent. The [Studio guide](./studio.md) explains its saving behavior; saving the project and publishing an updated SVG are separate actions.

Use **Export → Project file** to keep a portable copy. Reopen it with `isotopo studio path/to/project.isotopo.json`. Source-only exports are useful for text editing, but retain the project when placement matters.

## 3. Tell the agent what must survive

```text
Read the latest saved out/first/project.isotopo.json, not the original
architecture.yaml or a source snippet from conversation history.
Keep Public API, all existing IDs, comments and connections.
Add a cache component and an API-to-Cache connection to the project's source.
Keep its layout_state unchanged as the input to the next design call.
Save the edited project as out/next-input.isotopo.json; keep the original.
Run isotopo design out/next-input.isotopo.json out/next.
Inspect the report and SVG. Reopen out/next/project.isotopo.json.
Verify that the manually positioned API retains its parent-local position
and lock, and that Cache and its connection are visible.
Return the new project, source and SVG paths, with remaining issues.
```

If your workflow uses separate files instead, save the current project's source as `architecture.yaml` and its state as `layout-state.json`, edit the source, and run:

```bash
isotopo design --state layout-state.json architecture.yaml out/next
```

For MCP, pass the current project source as `dsl` and its `layout_state` as `previous` to `iso_design`. Use the newly returned source/state pair for the next turn. [See the MCP arguments](../agent/MCP.md).

## 4. Verify the round trip

| Check | Expected result |
| --- | --- |
| Read the final source | Public API remains; old IDs and edges remain; Cache is present |
| Compare the API state | Its parent-local x/y/z and lock survive the revision |
| Inspect the SVG | Cache is connected; arrows are attached; labels and routes are readable |
| Reopen the final project | The latest source and placement appear together |
| Try an invalid source edit | Correct or undo it; do not publish an earlier preview as the new result |

Check saved positions **before** rendering. An explicit offset can put a moved node back in place and hide a discrepancy in the saved layout. [Try changing one coordinate in the queue example](/articles/edit-architecture-diagrams-with-ai).

## What preservation means—and its limits

- **Stable IDs identify existing components.** A rename of `label` can preserve identity; replacing `id` breaks that correspondence.
- **Locks preserve parent-local placement.** They do not freeze component dimensions, a parent's position or the entire drawing's screen coordinates. Longer text can need more space.
- **Explicit source placement wins.** If an agent writes new coordinates or layout rules, it may intentionally override saved placement. Ask it to leave those fields alone when preserving the composition.
- **Recompose releases soft preferences, not manual locks.** It is a deliberate layout operation, not a synonym for “render the latest source.”
- **Crowding still needs review.** Adding many nodes while retaining positions can create a worse drawing. Inspect the report and routes, and choose which constraints to change.

See [source and layout](../concepts/source-and-layout.md) for the ownership model. Reproducible comparisons also require the same renderer and resources.

## Can I recover the version from before an AI edit?

If you have an older `.isotopo.json` file, open the current project in [Studio](./studio.md). Click the filename and choose **Compare versions**. Select the older file and inspect **Original**. Choose **Save original as a new project** and enter a new name. Reopen that file and check the node you pinned. The current project stays in place.

The project file saves one snapshot. Git can recover earlier snapshots you committed. If you started with a different board editor, keep its original board for its own revision history. An exported picture cannot carry that history into Studio.

Before you hand off a layout, save a copy in a tracked folder, for example `diagrams/service.isotopo.json`. Commit it or make a dated backup. Give the agent a separate working copy.

**Already saved over the file?** Leave the current file in place. From the repository root, find the last good revision.

```bash
git log --oneline -- diagrams/service.isotopo.json
```

If the unwanted edit is still uncommitted, use `HEAD`. If you already committed it, replace `HEAD` with the earlier commit ID. Use the file’s path at that revision. In a POSIX shell, [read that snapshot](https://git-scm.com/docs/git-show) into a fresh directory and compare it with the current file.

```bash
rescue=$(mktemp -d) &&
git show HEAD:diagrams/service.isotopo.json > "$rescue/before.isotopo.json" &&
isotopo review "$rescue/before.isotopo.json" diagrams/service.isotopo.json
```

If the comparison succeeded, run `isotopo studio "$rescue/before.isotopo.json"`. Inspect the positions, then copy the recovered file to a new name in your project before removing the temporary directory. If the original was never committed, check your editor’s local history or backups.

To rehearse first, [download the exercises](https://raw.githubusercontent.com/NexusFox88/iso-topology/main/docs/assets/labs/field-notes-v1.zip), unzip and run `python3 history/rehearse.py` from the extracted folder with Git, a configured local commit identity and the CLI installed. The script commits a copy of the [SQL agent diagram](/examples/langchain-sql-agent) in a disposable repository. It renames Run SQL to Execute, retrieves the original and checks both files byte for byte. Expect one label change, six preserved connections and zero moved nodes.

## Troubleshooting

### Why did my diagram move after I reopened YAML?

The automatic layout state was saved separately. Reopen the project or provide the matching state with `--state`. Authored coordinates in YAML are retained, but a plain architecture-only YAML export does not include previous automatic placement.

### Why did the agent undo my label edit?

It likely used a stale source revision. Have it read the saved project from disk immediately before editing. Stable layout state cannot recover a label overwritten in the source.

### Can I edit an existing screenshot or arbitrary SVG this way?

This workflow needs iso-topology's source model and layout state. It does not reconstruct arbitrary screenshots or reverse-engineer another tool's SVG into a project.

### Is Studio a shared cloud workspace?

No. Studio runs locally and saves accepted edits to its bound file. Keep that file or export a project before handing the diagram to someone else; it does not provide account storage or collaboration.

[Create and revise with an agent](./ai-architecture-diagram-workflow.md) · [Watch the earlier source-only handoff](./edit-ai-generated-diagrams.mdx) · [Publish a README diagram](../getting-started/05-publishing.md)

Next, [add a queue between API and Worker](/articles/edit-architecture-diagrams-with-ai). Download both projects and compare the source changes.

## Try the project locally

For a smaller exercise, save the [original orders project](/assets/read-routing/primary.isotopo.json) as `primary.isotopo.json`. Move Reports, rename it Insights and save a separate copy as `proposed.isotopo.json`. Compare the two files.

```bash
isotopo review primary.isotopo.json proposed.isotopo.json
```

## Test a change without moving the manually placed node

Start from the saved orders exercise with Reports renamed to Insights. Give the next editor the following task.

```text
Read the latest primary.isotopo.json from disk. Make a copy named proposed.isotopo.json.
Keep IDs, labels and layout. Redirect only the Insights query to Replica.
Compare the files. List moved nodes and changed connections.
```
