# Edit and hand off the same project

## Read the current truth

Prefer the user's named `.isotopo.json` project. If several unrelated projects
exist and the intended one is unclear, ask which; do not pick by modification
time alone. Read it from disk immediately before editing. Its top-level fields
include `version`, `format`, `source` and `layout_state`. The source is text;
layout state holds resolved positions and presentation intent.

Preserve the original project as the accepted revision while evaluating a
candidate. Keep comments and unrelated source fields with focused edits or the
product's editing operations. Do not parse/reserialize the entire YAML merely to
rename a node. Keep an ID stable when only its visible label changes. Structured
nodes with an explicit `content.header` display that header; changing a hidden
`label` alone may not change the visible title.

## Render a candidate

**MCP:** submit the revised `source` as `dsl`, the existing `format`, and the exact
saved `layout_state` as `previous` to `iso_design`. Choose a separate output
revision. Preserve purpose and display width unless the user changes them.

**CLI:** edit the `source` string in a copy of the project, retaining its other
fields and complete state, then run:

```bash
isotopo design diagrams/candidate.isotopo.json diagrams/revision-02
```

The CLI recognizes `.isotopo.json` and replays its state. When using plain source
instead, explicitly pair it with the saved state:

```bash
isotopo design --state diagrams/architecture/layout-state.json diagrams/revised.yaml diagrams/revision-02
```

Never read a project as if it were the JSON scene DSL. Do not use lower-level
`render` to replay a design project. Avoid default reflow; existing IDs and saved
state favor continuity, but arbitrary additions may still require rearrangement.
Respect locks and authored positions. Explain any material movement.

Check the requested semantic change, unchanged relationships, relevant positions,
and the actual new SVG. If acceptable, make the new project the accepted revision
and return its path. If a stable path must be replaced, reread/check the original
has not changed since your edit began; reconcile newer Studio changes first.
Retain the previous revision for undo. If a candidate regresses, keep the accepted
project and explain what prevented the change.

## Open local Studio when requested

```bash
isotopo studio --background diagrams/architecture/project.isotopo.json
```

Or, without a global/native CLI:

```bash
npx --yes --package=@nexusfox88/iso-topology@latest isotopo studio --background diagrams/architecture/project.isotopo.json
```

Use the printed URL, PID and stop command, not a guessed port. If 8731 is busy,
choose an available port using `ISOTOPO_PORT`; never stop an unrelated listener.
`--background` is the supported detached lifecycle; appending `&` to an attached
terminal command is not an equivalent handoff. If local servers are unavailable,
return the exact command and say it was not started.

The user can move/resize nodes, adjust connections and labels, pan/zoom, and change
views. Refer to current controls rather than hardcoding old mouse gestures. Wait
for the file-save confirmation. Saving a project and exporting an SVG are distinct.
When the user returns, reread the same file and its state before the next change;
never restore the earlier conversation copy. Regenerate the SVG after accepting
the next revision. If they edited an exported copy, establish which file to use.
