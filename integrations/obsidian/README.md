# Architecture diagrams in Obsidian

Open the example vault in **Obsidian Desktop**. In Settings → Community plugins, enable iso-topology in that vault. Start with **Cable schedule**, then follow **Rack view**. Both notes read one local project. **Build 02** focuses on the workstation and **Change record** replays the original patch.

Use **Edit shared project** to change the label, then **Preview change** and **Save**. This writes to the referenced project for every reader. It leaves the Markdown and the recorded video alone. In **Services**, **Edit diagram** changes just one inline block. Use the note editor’s Undo to revert it.

If you close the editor with unsaved changes, **Keep editing** returns to your draft. **Discard changes** closes it without writing. In **Change record**, use **Play recording** to watch the original cable move and **Back to diagram** to inspect the current project.

## Add a diagram to a note

Use a top-level fenced block. Reference a file relative to the note, inside the vault.

````md
```isotopo
{
  "src": "Network/office-network.isotopo.json",
  "projection": "top",
  "alt": "C17 from Access B to the build workstation"
}
```
````

Use `"iso"` for the rack view. Optionally add `"focus": "build"` or `"replay": "Network/c17.mp4"`. The player looks for `c17-en.vtt` next to the recording. For a local logo, bind `"icons": {"team":"team.svg"}` relative to the source file and use `"asset:team"` as the quoted icon value in source. Projects with separate icon bindings are preview-only.

Inline YAML and JSON also work. Put the source directly between the fences. Use **Go to source** to fix an invalid diagram. For duplicate blocks, edit the source directly. A changed note or project prevents overwriting from an old draft.

Move projects in Obsidian while the plugin is running. Use **Update reference** in each note before quitting to keep the new path. On restart, manually update any remaining old paths. No global search and replace runs in the vault.

## Build a local copy

From the repository root with Go, Python 3 and Node.js 22 installed, run

```sh
npm ci --prefix integrations --ignore-scripts
bash integrations/sdk/build-worker.sh
node integrations/obsidian/build.mjs
python3 integrations/obsidian/examples.py dist/Office
mkdir -p dist/Office/.obsidian/plugins
cp -R dist/obsidian/iso-topology dist/Office/.obsidian/plugins/
```

Open `dist/Office` as a new vault. For an existing vault, copy the entire `iso-topology` directory into its plugins folder. Reload Obsidian before enabling it. The plugin bundles a local renderer for diagrams up to 40 nodes and 2 MiB of source. Use the native CLI for larger diagrams. Disabling the plugin leaves the source blocks and project files readable.
