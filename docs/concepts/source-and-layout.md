---
title: "Source, layout, and manual edits"
sidebarTitle: "Source and layout"
description: "Understand which file owns the diagram, when Studio saves, and what dragging changes."
---


The DSL source is the editable document. Rendering computes a view of that document; Studio connects source edits and visual edits to the same file.

## Automatic layout expresses intent

`layout` describes a pattern and `place` describes relationships. The solver computes positions when rendering, so changing a part can change the arrangement. The renderer resolves layout on a copy rather than replacing the author's layout declarations.

## A drag expresses a chosen position

When editing a plain YAML file, the first drag in an automatically arranged scope replaces the relevant layout with explicit offsets. A nested group can be frozen independently. A `.isotopo.json` project instead stores the drag as a lock in its separate layout state; adding new nodes can still use automatic layout.

For plain YAML, undo restores the preceding source. You can also restore `layout` or `place` declarations from a saved version and remove the conflicting offsets. For projects, use **Recompose** to rearrange unlocked nodes while retaining manual locks. [Try the project workflow](../guides/preserve-diagram-layout.md).

## Saving is separate from rendering

| Surface | Source persistence |
| --- | --- |
| `isotopo render` | Writes output files and a source copy; it does not overwrite the input file. |
| Studio served locally | Automatically saves parseable, nonempty source changes to the bound file. |
| Static `topology.html` | Keeps browser-local draft behavior; live editing needs the server. |
| Stateless render/edit API | Returns a result; saving is a separate `/api/save` operation. |
| `repair --write` | Explicitly writes the repaired YAML to the input file. |

Check both save and render status before exporting. Studio can save a parseable source while showing the last successful preview; fix any rendering errors to refresh the image.

## Working with an agent and Studio

Use one clearly named source file. Studio polls external changes when its local source is synchronized. Avoid simultaneous edits from multiple writers: this is local file synchronization, not conflict-free collaborative editing.

After a human edits in Studio, the agent must reread the saved file before
continuing. An earlier tool argument or chat message can contain stale source.
Render again when publishing: Studio autosave does not refresh an earlier export
directory. Keep the authoring file distinct from the generated `topology.yaml` copy.

[Studio guide](../guides/studio.md) · [Agent workflow](../agent/workflow.md)

Choosing between tools first? See [open-source architecture diagram workflows](../guides/open-source-architecture-diagram-tools.md).
