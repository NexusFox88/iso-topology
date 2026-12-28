# Take architecture diagrams into Joplin or Logseq

Keep a Markdown source note and its diagrams together. Build a separate snapshot
for each handoff. You can read it offline without the renderer.

Save this as `Network.md` beside `office-network.isotopo.json` from the
[office network example](https://iso-topology.beauty/solutions/office-network).

````markdown
# Which switch feeds Build 02?

Follow the orange C17 cable.

```isotopo
{"src":"office-network.isotopo.json","alt":"Isometric view of the office network"}
```

Check the other end in the plan.

```isotopo
{"src":"office-network.isotopo.json","projection":"top","alt":"Access B connects to Build 02"}
```
````

Install resvg and put it on PATH. From the repository root, run

```sh
npm ci --prefix integrations --ignore-scripts --no-audit --no-fund
go build -o "$PWD/isotopo" ./cmd/isotopo
ISOTOPO_BINARY="$PWD/isotopo" node integrations/notes/run.mjs Network.md office-notes
```

Use complete, top-level `isotopo` fences. Diagram files must live under the note's
directory. The export copies rendered pictures, without including the project.
Review the text and visible labels before sharing. Other Markdown links stay
unchanged, so copy any unrelated local attachments separately.

## Joplin

Import `office-notes/joplin/Architecture.md` as a Markdown file. Keep its sibling
`images` folder in place until the import finishes. Joplin then owns the attached
PNGs. Export as JEX to carry both pictures and text together. Reopening the note
does not need another import. A new import creates a separate copy.

## Logseq file graphs

Open `office-notes/logseq` as a Markdown file graph in Logseq OG. Go to
**Diagram index** to see both views together. To put the first view in your
operations notes, move its image block from **Diagrams** with its `id::`
property to the new page under `pages/`. Leave **Diagram index** in place.
Reopen it to see the same picture, then check the saved files with

```sh
node integrations/notes/run.mjs --check office-notes
```

If the check passes but you still see the previous page after editing files
outside Logseq, save your notes and choose **View → Reload**.

For a missing reference, look up its ID in `blocks.json`. Check that
`pages/Diagram index.md` contains `- {{embed ((ID))}}` with that ID.
Older exports using `- ((ID))` still work. A reference on another page alone
cannot restore the index. The read-only check also flags missing or duplicate
blocks, changed image paths and modified attachments. Keep the image line and
its ID together. The export only adds the diagrams to a file graph. Prose stays
in the source note. Database graphs are unsupported.

To revise either snapshot, edit the original project and export to a fresh
directory. Each new Logseq graph gets its own block IDs.
