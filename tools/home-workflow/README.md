# Homepage workflow evidence

On a fresh English and Chinese homepage, wait for the carousel to mount.
Evaluate `check_film.js` to play the Kite chapters and `check_examples.js` to
switch the reporting route, undo the change, compare all four EKS states and
check the starter projects and copy controls. Repeat on desktop and mobile.
Check the downloaded files against the matching assets in `docs/assets/`.
The installation prompt stays independent of the selected diagram.

The route comparison uses saved CLI renders. `tools/check_editable_comparison_projects.py`
reopens both files and checks the actual review output. The EKS illustration
compares placements before rescheduling. `tools/gen-doc-images/editorial/eks/check.py`
checks the source projects.

## Queue-edit tutorial

The separate edit, source and Studio walkthrough lives at
`/articles/edit-architecture-diagrams-with-ai`. Evaluate `check_browser.js`
there after the source inspector loads.

- `tools/queue-edit/build.py --write` produces the original and revised projects,
  source diff, renderer report and `verification.json` (including exact node
  excerpts). Its default check reproduces and compares those artifacts. The
  renderer currently reports one unresolved non-convex route-coverage warning;
  the article exposes it and links the full report.
- `docs/assets/home-workflow/studio-project.isotopo.json` is the result of a real
  local Studio session captured on 2026-12-08: open `after.isotopo.json`, drag
  Queue, rename it **Job queue**, let autosave complete, then reload. The queue
  moves from (-180, 250, 8) to (-184, 304, 8). Other nodes and connections remain
  unchanged. `python3 tools/home-workflow/check.py` verifies that contract and
  identical SVG after a further save/reopen cycle.
- `studio-edit.mp4` uses actual 1280×800 browser frame captures. Twelve frames
  sample the drag, with holds on the selected node, completed move, renamed node,
  and reopened project. Playback is slowed/paused for readability; it is not a
  real-time benchmark. No UI or diagram is mocked. `studio-poster.png` is the
  selected Queue before the edit. English/Chinese captions describe the actions.
  Re-record through the current Studio UI when changing the application layout.

Browser acceptance: check source buttons and matching SVG highlights, native
before/after project downloads, visible warning links, video playback/captions,
and no horizontal page overflow in both languages and color schemes.

Mintlify does not reliably serve arbitrary JSON/YAML/VTT files. The generated
`docs/home-workflow-data.js` contains exact artifact text and caption content.
The page uses native Blob downloads and `text/vtt` Blob tracks, while links keep
raw GitHub fallback URLs. Test an actual downloaded file against its repository
source, and load both caption tracks; DOM presence alone is not acceptance.

The edit section replays the saved revisions over ten seconds. Translation
between SVG scene origins keeps the old route attached to the original nodes.
Check the removal, queue placement, both new paths and the final verification
by seeking the timeline. Reduced motion starts at the final revision.
Select a diff line to seek. Open the routing warning to inspect the report.
The YAML inspector follows the selected node or dropdown. The Studio recording
pauses when it leaves the viewport. Without JavaScript, keep the
original documents, project links and recording available.
