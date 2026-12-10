# Review the actual drawing

Review the exact accepted design output. Its report describes geometry and
measurements; it cannot establish aesthetic quality or font rendering by itself.
Do not call `iso_snapshot` on raw source to review a `design` result: without the
same design state that may produce a different drawing. Open or rasterize the
returned SVG directly. A rasterizer may ignore embedded font CSS or substitute
fonts. Check its warnings; when font fidelity is uncertain, use a browser that
loads the embedded fonts, or explicitly supply the same font resources. Do not
accept substituted typography as evidence of the original SVG.

## Three passes

1. **Architecture:** all requested components, groups and directed relationships
   remain; no invented runtime facts; labels and uncertainty are accurate.
2. **Readability:** inspect at the intended reading width, not only a huge export.
   Labels fit and have contrast, arrows attach visibly, paths do not pass through
   unrelated nodes, bends have a purpose, and nearby parallel routes are distinct.
   A 320px thumbnail is an overview; provide access to a full-size diagram.
3. **Composition:** related components form readable groups; peers have consistent
   visual weight; shapes, color and elevation convey meaning. Preserve the user's
   style. Avoid gratuitous glow, gradients, decorative platforms and arbitrary
   per-node colors. A larger node should express information or importance.

Inspect report fields for readability, display coverage, located defects and
movement. Partial measurements remain partial. Transformed font size does not
prove actual glyph legibility. Do not call a diagram warning-free if its report
retains warnings, even when the visible result is acceptable.

## Make a focused correction

- **Small or fragmented text:** shorten only without losing meaning, use readable
  content layout, change the intended display budget, or give the component more
  room. Do not just inflate font size until it clips. Preserve the resolved theme
  when changing typography: a partial explicit theme can replace automatic
  presentation choices. Inspect label contrast, placement and node styling again;
  reject a font-size fix that makes labels invisible or changes the whole style.
- **Unnecessary bends / obscured arrows:** inspect the source and target sides,
  blockers and group boundaries. Let design routing work first; add a justified
  side anchor or spacing constraint when necessary. Keep isometric orthogonal
  routes unless the user's requested visual language calls for another type.
- **Crossings / crowding:** adjust grouping and spacing without deleting edges.
  Separate scoped views only if their purpose is explicit and all required
  information is retained. A high score is not justification for omitted content.
- **Unstable edits:** verify the latest project and exact previous state were used
  before changing the scene. Reflow only when recomposition is warranted.

For an ordinary task, stop after two focused attempts and report remaining
issues. Preserve the last accepted project. Do not repeat identical inputs and
expect a different result. More iterations require an actual optimization task
and a changed, diagnosed constraint.

## Styling and advanced appearances

Default to the engine's ordinary node presentation and content-aware layout.
Respect an existing authored theme. A sample is inspiration, not a requirement to
clone the source repository or copy an unrelated scene's entire theme. Discover
supported roles, icons and content fields from the installed capabilities.
Use semantic icons; a label-only node is preferable to a wrong brand or broken
external asset. Do not automatically install an icon-search package.

Advanced node appearances are an explicit opt-in. If requested, discover
`iso_node_appearance` or CLI help, then create/apply a suitable appearance for the
current task; do not replace every ordinary node with a stock model. Validate
local assets and keep the project portable. Call the option "node appearance" in
user-facing explanations; its backing technology need not become a prerequisite.

## Explain the result honestly

Show the diagram and identify significant remaining limitations in plain product
language. If you cannot inspect pixels, say what structural checks were performed
and that visual acceptance is incomplete. No screenshot tool or rasterizer is a
reason to withhold an otherwise valid SVG. Do not promise every edit preserves
all coordinates or every diagram fits at thumbnail width.
