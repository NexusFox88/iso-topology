# Product interface design

The interface should feel like a precise drawing workspace: neutral surfaces,
restrained sage accents, readable typography, and diagrams that carry the visual
identity. Product artifacts deserve more attention than decorative UI.

## Explicit user constraint

The user strictly prohibits designs that look like generic AI-generated UI.
Do not use neon or glowing backgrounds, decorative gradients, repeated pill
badges, fake dashboards, gratuitous numbered cards, or oversized decorative
headlines. Use real product artifacts, intentional typography and clear controls.
A palette change alone does not satisfy the requested redesign. Inspect the
rendered page: document-framework chrome and missing MDX elements count as bugs.

## Surfaces

- `docs/index.mdx` and `docs/zh/index.mdx`: matching product landing pages. Use
  Mintlify mint theme and custom mode, one visible H1, a real rendered diagram, one primary
  action, and the shared native navigation. Do not add a second homepage menu
  or language switcher. Keep Overview separate from Documentation; selected
  navigation must match the rendered page after client-side transitions.
- `docs/gallery.mdx`: consistent artifact frames, compact captions, and clear
  links to editable examples.
- `playground/`: a focused browser workbench. Keep scene selection, editing,
  projection, and export visually distinct. Preserve loading, stale, disabled,
  error, and retry states.
- `studio/`: compact local editing tools, a spacious canvas, and a legible source
  panel. Save state must remain visible. Downloads and saving to disk must retain
  their distinct controls and behavior.
- `studio/node.html` and `studio/nodes-index.html`: reuse the workspace palette
  and typography; make artifact previews and source reuse the focus.

## Composition

Use neutral paper (`#FCFCFB`) and graphite (`#111214`) as the documentation
surfaces, with sage reserved for small orientation cues. Primary actions use graphite or off-white.
Do not tint every surface green. Exported diagram artwork retains its original
colors in both interface themes.

Pair readable product typography with compact monospace labels where the content
is a filename, format, or numbered section. Keep the typography scale deliberate:
large type belongs to the single product heading, not every paragraph or action.
Do not load a remote font into the offline editor merely for visual polish.

On landing pages and the playground, keep explanatory text and actionable
captions at least 12px. Small uppercase
section markers may use 11px, but they must not carry essential instructions.
Let navigation, export controls, and captions wrap when space is limited. Long
node IDs must wrap inside their cards; shrinking the text is not a solution.
On narrow touch layouts, use 16px input text and comfortable control heights.

Use borders to explain structure, quiet corners, and limited shadows. Avoid
repeated marketing cards, redundant introductions, oversized empty title areas,
and multiple equally prominent calls to action. Show a real product artifact
near the primary explanation. Never invent testimonials, usage numbers, or
product evidence for visual effect.

## Acceptance

Check both languages and documentation themes, desktop and mobile widths, long
labels, keyboard focus, and reduced motion. Inspect the actual application, not
just a static mockup. Check that the heading, primary action, and diagram remain
coherent at narrow widths and browser zoom. No horizontal page clipping.

Use the gates in AGENTS.md for the changed surfaces. Passing functional tests is
not visual acceptance. Record pending visual checks explicitly and keep historical
evaluation screenshots unchanged; new UI captures are new evidence.
