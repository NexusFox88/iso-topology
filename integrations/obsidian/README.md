# Architecture diagrams in Obsidian

Follow a cable in a wiring plan, switch to a rack view, or rename a device once for every note that references it. The desktop preview renders inside your vault.

## Try the example

Download [Office.zip](https://github.com/NexusFox88/iso-topology-obsidian/releases/download/0.1.3/Office.zip) for Obsidian Desktop. Verify the [archive checksum](https://github.com/NexusFox88/iso-topology-obsidian/releases/download/0.1.3/SHA256SUMS) and unzip it. The plugin starts disabled.

Open the extracted **Office** folder as a new vault in **Obsidian Desktop**. In Settings → Community plugins, enable iso-topology in that vault. Start with **Cable schedule**, then follow **Rack view**. Both notes read one local project. **Build 02** focuses on the workstation and **Change record** replays the original patch.

Use **Edit shared project** to change the label, then **Preview change** and **Save**. This writes to the referenced project for every reader. It leaves the Markdown and the recorded video alone. In **Services**, **Edit diagram** changes just one inline block. Use the note editor’s Undo to revert it.

If you close the editor with unsaved changes, **Keep editing** returns to your draft. **Discard changes** closes it without writing. In **Change record**, use **Play recording** to watch the original cable move and **Back to diagram** to inspect the current project.

## Keep a draft when someone else saves first

You rename Build 02 while a teammate moves cable C17 in VS Code. When you choose **Save**, Obsidian stops the write. Expand **Compare changes** to see what each of you changed since the last shared version.

| Your draft | Shared project |
| --- | --- |
| Build 02 → Build 03 | C17 now connects to Access B · B08 instead of Access A · A08 |

The comparison covers devices, labels, positions and connections. A change to a comment or a color alone may have no visible entry. Collapse and expand to check the file again.

Choose **Keep editing** to stay in your draft. To use the new wiring, choose **Save a copy** and note the path. Your draft stays beside the original as `office-draft.isotopo.json`, or `office-draft-2.isotopo.json` if the first name is taken. The note keeps its existing link.

Choose **Open latest**. Check for B08, reapply just the rename and save. The draft still contains A08. If the original was moved or replaced, choose **Return to note** and check its path before editing.

## Install in your own vault

1. Download [iso-topology-0.1.3.zip](https://github.com/NexusFox88/iso-topology-obsidian/releases/download/0.1.3/iso-topology-0.1.3.zip). Compare its SHA-256 with the [release checksums](https://github.com/NexusFox88/iso-topology-obsidian/releases/download/0.1.3/SHA256SUMS). Unzip it outside your vault. On macOS, run `shasum -a 256 -c SHA256SUMS` in the extracted folder.
2. Close Obsidian. Copy the entire `iso-topology` folder into `.obsidian/plugins/` under your vault. Create `plugins` if necessary. On macOS, press ⌘⇧. in Finder to show hidden folders.
3. Reopen the vault, enable **iso-topology** under Community plugins, then open a note in Reading view. The desktop preview requires Obsidian 1.8.0 or later.

For an upgrade, keep a backup of the previous plugin outside the vault. Replace only `manifest.json`, `main.js` and `styles.css` together while the app is closed. Restore those three files to roll back. Notes and projects stay in place.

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

## Move a shared project

Move or rename the file in Obsidian with the plugin enabled. Check the new path above the diagram, then choose **Update reference** in each note before quitting. Only the selected block changes.

If you delete the moved file and create another at its destination, the old note won’t follow the replacement. If a link is missing or you’ve restarted Obsidian, choose **Go to source** and set `src` to the project’s current path relative to that note.

## Read the same note on a phone

Open **Cable schedule** on your phone and enable **iso-topology phone reader** in that vault. The sample includes both pictures. Tap **Show isometric** for the rack view, or tap the cable to enlarge it. Drag to follow the line and tap **Fit** to return. The reader is experimental. Test it on a copy before relying on it in the field.

For your own project, use a note like the one above with a single linked project. On desktop, open the note in Reading view and run **iso-topology: Save phone views** from the command palette. Sync the note, project and new `iso-views-…json` file in the project folder. Allow JSON files in your sync settings. If plugins are not synced, copy the entire `iso-topology-reader` folder into the phone vault’s plugins directory and enable it there.

After editing, run the command again. Each project revision has a separate pair of static PNGs. A preview from an older revision cannot stand in for the current one. If a file is missing, wait for sync and tap **Retry**. For a damaged preview, restore its original copy or move the damaged file out of the vault and regenerate it on desktop. Old previews contain visible labels and images. Keep them as private as the project.

The phone reader only reads files in the vault. It loads no renderer and cannot save edits. The size limit is 2 MiB per file. Keep inline diagrams, separate icon bindings, focused views and recordings on desktop. The mobile workflow has been checked in Obsidian’s desktop emulation and browser tests. Physical iOS and Android devices still need verification.

## Build a local copy

From the repository root with Go, Python 3 and Node.js 22 installed, run

```sh
npm ci --prefix integrations --ignore-scripts
bash integrations/sdk/build-worker.sh
OBSIDIAN_INSTALL_DIR=dist/obsidian-install node integrations/obsidian/build.mjs
python3 integrations/obsidian/examples.py dist/Office --phone
mkdir -p dist/Office/.obsidian/plugins
cp -R dist/obsidian/iso-topology dist/Office/.obsidian/plugins/
cp -R dist/obsidian/iso-topology-reader dist/Office/.obsidian/plugins/
```

Use a fresh output folder for `OBSIDIAN_INSTALL_DIR`. Open `dist/Office` as a new vault, or use `dist/obsidian-install` for the existing vault instructions above. The plugin bundles a local renderer for diagrams up to 40 nodes and 2 MiB of source. Use the native CLI for larger diagrams. Disabling the plugin leaves the source blocks and project files readable.
