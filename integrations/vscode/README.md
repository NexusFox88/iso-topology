# iso-topology for VS Code

Open a diagram beside its source, edit the connections and review the change before you save. The desktop preview includes the renderer and an office network you can edit offline.

## Install the desktop preview

In **Extensions**, search for `@id:NexusFox88.iso-topology`. Select **Install Pre-Release Version** if offered. Choose **Create a diagram** in the walkthrough to start with the built-in network. No separate CLI is required.

### Install the earlier 0.1.1 preview offline

Use this fallback if your editor cannot access its extension registry.

1. Download the VSIX for [Apple silicon](https://github.com/NexusFox88/iso-topology-diagrams-example/releases/download/office-c17-preview.1/iso-topology-darwin-arm64.vsix), [Windows x64](https://github.com/NexusFox88/iso-topology-diagrams-example/releases/download/office-c17-preview.1/iso-topology-win32-x64.vsix) or [Linux x64](https://github.com/NexusFox88/iso-topology-diagrams-example/releases/download/office-c17-preview.1/iso-topology-linux-x64.vsix). For Intel Macs or another supported desktop target, [build locally](#build-for-this-computer).
2. Compare the downloaded file with [SHA256SUMS](https://github.com/NexusFox88/iso-topology-diagrams-example/releases/download/office-c17-preview.1/SHA256SUMS). Run `Get-FileHash *.vsix` in PowerShell, `shasum -a 256 *.vsix` on macOS or `sha256sum *.vsix` on Linux.
3. In VS Code, run **Extensions: Install from VSIX…** and select the file for this computer. Check the installed version under **Extensions → iso-topology**. Reload the window if prompted.

The Apple silicon preview is cross-compiled on Linux and is not notarized. If your Mac blocks it, [build the extension locally](#build-for-this-computer).

## Make your first edit

In a trusted local folder, run **Welcome: Open Walkthrough…** and choose **Edit an office network diagram**. Click **Create a diagram** and keep the suggested filename. You can also choose **File → New File… → New Diagram from Example…**.

Follow the orange cable to **Build 02**. Rename it to **Build 03** and click **Apply edit**. Choose **Compare with example**. The two views should show a single rename with C17 still on B08. Return to the editor and save. This comparison works without Git while the new editor stays open. Reopened projects use the usual Git review.

## Open your own project

Right-click its `.isotopo.json` file in Explorer and choose **Open as Diagram**. If you opened the file as text, choose **Open as Diagram** above line 1 to work on the canvas. Choose **Preview with Source** above line 1 or in the editor toolbar to read the embedded YAML or JSON beside the diagram. If CodeLens is hidden, run **iso-topology: Preview with Source** from the Command Palette. Save any pending project edits first. [Try a cable change](https://iso-topology.beauty/solutions/office-network) to compare two revisions.

Use **Export → Export SVG** or **Export PNG** directly above the diagram. The image includes applied edits in the current view. The project stays unsaved until you save it in VS Code. If you are still typing, apply or cancel those fields first.

To keep the raw project file in view, choose **Open Preview to the Side** from the editor’s **…** menu. Click a device or use **Find in source…** to jump to its definition. Move the text cursor to another device to highlight it in the diagram. The highlight stays out of exported images. For YAML and JSON source, run **iso-topology: Open Preview to the Side** from the command palette.

Switch between **Plan** and **Isometric**. Edit the source and inspect the result before saving. The preview reads unsaved text, leaves the project untouched and cancels stale requests. Use **Export** to save the current view as SVG or PNG. In a project preview, **Edit diagram** opens the visual editor in the same group. Save any changes in the separate YAML or JSON source tab first.

The desktop extension accepts version 1 projects containing YAML or JSON, up to 2 MiB and 40 nodes. Keep linked assets and larger projects in the local CLI.

**No preview command?** Check whether the editor shows **Restricted Mode**. The extension stays disabled when the editor reports an untrusted workspace. To try it without trusting an unfamiliar repository, open a copy of the Office sample in a separate local folder you control.

In Cursor, search Settings for `@id:security.workspace.trust.enabled`. If it is off, opening a folder may skip the trust prompt. The extension relies on the editor for this decision.

For a saved project, click **Edit YAML** or **Edit JSON** to open just the source. **Go to node** lists device names and jumps to the corresponding source. Duplicate names include the node ID. Changes appear immediately. Saving this tab updates the source inside the parent project. Keep the parent open. If the project changes elsewhere, save the draft separately and compare it before retrying.

## Review a change before saving

Select **Review changes** to see the connections added or removed by the current draft and the number of nodes that moved. The extension reads Git locally. Commit the starting project first. For a file named `office-network.isotopo.json`, commit an adjacent `office-network.policy.json` with your CLI verification rules in an `expect` object and optional `keepLayout` and `keepMetadata` booleans. The extension checks the policy stored in HEAD. A working-tree edit cannot weaken it. Without a policy, the panel only reports the changes.

**Export PNG** rasterizes the current view in the editor. If rasterization fails, **Export SVG** stays available. **Open Studio** asks before handing a saved project to the local editor. Studio writes directly to that file. Stop the process with Ctrl+C in its terminal when you return to VS Code.

## Compare a downloaded proposal

Open the proposed `.isotopo.json` with **Open as Diagram**, then choose **Review changes**. If the project has no Git baseline, pick the original saved `.isotopo.json`. Select a change to highlight it in both views. **Return to editor** takes you back to the proposal. Neither file is saved by the comparison.

A file comparison uses a snapshot of the chosen original. Reopen the comparison if that file changes. Only a review against a committed policy can show **Checks passed**.

For the Office exercise, open `Office.code-workspace` and select `candidate.isotopo.json`. This opens the diagram directly, without changing how other projects open.

## Edit a cable in a split view

In a trusted, local `.isotopo.json` text editor, run **iso-topology: Edit Diagram to the Side**. The original tab stays open as text. In the visual pane, select a cable, change its ends and label, then click **Apply edit**. Dragging a device applies the move on drop. Each action makes one undoable change in the VS Code document. Save and undo from the text pane. VS Code's Auto Save setting still applies.

**Review changes** shows both diagrams and any policy results for the unsaved buffer. Git must have a committed copy of this project. Switch projections or step through the changes, then choose **Return to editor**. To share both revisions, choose **Export SVG** for a side-by-side image or **Animated SVG** for a replay. Both use the VS Code file picker and keep the project unchanged.

If someone changes the text while you are typing, copy your pending fields before choosing **Discard fields and reload**. Only applied changes belong to the text buffer. Unapplied fields disappear when you close the visual pane.

## Build for this computer

From the [preview checkout](https://github.com/NexusFox88/iso-topology/tree/52bc1ea79192dea1e7656b16fd21c616903dbc3d) with Go 1.26.2, Python 3, Bash and Node.js 22 installed, run the following commands. Building requires access to the package dependencies.

```sh
npm ci --prefix integrations --ignore-scripts --no-audit --no-fund
bash integrations/vscode/package.sh
cd dist/vscode
shasum -a 256 -c *.vsix.sha256
```

The last command uses macOS `shasum`. On Linux use `sha256sum -c *.vsix.sha256`. Install the resulting `.vsix` as described above.

## Return to an earlier preview

Keep the previous VSIX and its checksum in a separate directory before updating. Save open work and back up your project. To downgrade, run `code --install-extension "/path/to/previous.vsix" --force` with your verified copy. Without `--force` the newer extension can stay installed. Reload the window and check the version using `code --list-extensions --show-versions`. Open the saved project with **Preview with Source** and verify the device name and cable before making further edits.
