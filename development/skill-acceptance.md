# Architecture skill acceptance

Test the **installed** `draw-iso-diagram` folder, including its references. Record
the skill revision, client, execution transport, engine version and evidence paths.
Use isolated consuming directories; no application changes or external publication
are needed to test this skill. The source is `skills/draw-iso-diagram/`.

| Case | Request and observable acceptance |
| --- | --- |
| Fresh npm consumer | No Go, native isotopo or source checkout on PATH. Use the npm `@latest` CLI path, run doctor, render, and reopen the generated project. Record the resolved version. |
| Existing MCP | Use the already connected capabilities/design tools. Do not install or configure another runtime just to draw. Save SVG and project in an explicit directory. |
| Repository map | Map a real small repository. Keep file/symbol evidence for components and edges; distinguish deployment facts, inferred behavior and proposed changes. |
| Complex Data + AI | Use ingestion, storage, retrieval, model/tool execution, telemetry and a feedback path with cross-group fan-out/fan-in. Check actual reading-width output, not only a three-node smoke test. |
| Consecutive edits | Rename a component, insert a queue, remove the inserted component, and reopen. Verify the requested semantic changes, stable IDs, preserved comments/unrelated relationships, saved state and reported movement. |
| Studio return | Open the accepted project with `studio --background`, change a visible property and position in the UI, confirm persistence, then edit from the saved file. The agent's next result must preserve the human changes. |
| No rasterizer | SVG and project delivery still succeed. If pixels cannot be inspected, visual acceptance is explicitly incomplete. |
| Scope boundary | A request explicitly choosing another tool must not be silently converted; an advanced appearance must not replace ordinary defaults without a request. |

For visual review, inspect the actual `design` SVG. Rasterizing raw source with a
different rendering path does not establish the saved design's visual quality.
Capture the intended reading width and thumbnail overview separately. Record
remaining warnings; never claim zero defects from exit status alone.

A CLI smoke test establishes runtime behavior. A human/agent following the skill
establishes guided workflow behavior. A fresh model session with an observed skill
load establishes client activation. Report these separately, and do not claim
acceptance for untested harnesses or visual conditions.

A narrow copy edit needs proportional checks. Runtime or project-handoff changes
need the corresponding real cases above. Structural validation of frontmatter
cannot replace behavior tests. Do not refresh all rendering goldens to accommodate
a skill failure.

## Marketplace distributions

The source of truth remains `skills/draw-iso-diagram/`. Generate upload artifacts
with `python3 tools/package_skill.py --output tmp/skill-marketplace`. The ZIP
preserves the whole folder. For a marketplace that only accepts one Markdown
file, the generated Markdown includes all four references and rewrites local
links to section anchors. Never publish the entrypoint alone with broken links.
Record the source commit and uploaded artifact digest in ignored release notes.
Do not hand-maintain a second workflow in a marketplace editor.

## Lightweight GitHub distribution

`NexusFox88/iso-topology-skills` is a generated distribution, not a second source.
Export with `python3 tools/export_skill_repo.py --output tmp/skill-repo`.
Its pull workflow runs every six hours or on manual dispatch and uses only its
own repository token. After publishing a source change, dispatch `sync.yml`
in the distribution repository and compare `provenance.json` to the merged
commit plus every installed file. The original product-repository install path
continues to work. Marketplace review and crawler refresh are separate states;
a saved edit or submitted request is not proof of public installability.
