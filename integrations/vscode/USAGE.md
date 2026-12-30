# Desktop editor reference

[Install the extension](https://marketplace.visualstudio.com/items?itemName=NexusFox88.iso-topology) · [First edit](https://iso-topology.beauty/integrations/vscode)

## Start with a drawing

Run **iso-topology: Start a Diagram** in a trusted local window. Choose **New diagram** and enter the first node name, or open one of the four examples. **Use my agent** copies instructions for a coding agent when you choose the copy button. It does not start an AI session.

![Start a diagram with a blank canvas, a project or four editable examples](../../docs/assets/editor/start.png)

| Task | On the canvas |
| --- | --- |
| Add a service | Select a neighbor, choose **Add node**, type the name and press Enter. |
| Rename | Double-click a node or press F2 on the selected node. Enter confirms and Esc cancels. |
| Connect | Select the source, choose **Connect**, then click the destination. You can also drag between the nodes in Connect mode. |
| Change a connection | Select the line. Edit **From**, **To** or **Label**, then choose **Apply edit**. |
| Move or copy | Drag the node or select it and choose **Duplicate**. Use **Position & snapping** to adjust the move. |
| Remove a device | Choose **Delete**. If the node has connections, check how many would be removed before confirming. |
| Undo a change | Use the toolbar arrows. A saved project also uses the editor’s document history. |

**Save as…** creates an editable `.isotopo.json` project in a local folder. A plain name is enough. Choose another name if the file already exists. **Home → Resume draft** restores the most recent draft in this workspace. Save it before replacing it. A recovered draft retains its contents, not the entire undo history.

**Compare with example** uses the original template. For a new drawing, **Review changes** compares the draft with the first node. Reopen a saved project independently for a Git or file comparison.

## Open your own project

Open a local `.isotopo.json` file on the canvas. If your editor opens it as text, choose **Open as Diagram** in Explorer or above line 1. Choose **Agent → Copy prompt** to continue with a coding agent. Review what the prompt asks the agent to do before sending it.

| What you want to see | Where to go |
| --- | --- |
| Just the diagram's YAML or JSON | Save the project and choose **Source**. Saving this tab writes the source back to the parent project. Keep the parent open. |
| The whole file, including layout | Choose **Reopen Editor With… → Text Editor**. |
| A service beside its source | In the project text editor, choose **Preview with Source** above line 1 or in the toolbar. If CodeLens is hidden, run **iso-topology: Preview with Source**. |
| A preview beside raw YAML or JSON | Run **iso-topology: Open Preview to the Side**. The preview follows unsaved text. |

In the source preview, click a device or search for it in the node picker. The editor distinguishes duplicate names by ID. Moving the text cursor to another device changes the highlight. The highlight stays out of the export.

Save any pending source edits before choosing **Edit diagram** to open the canvas in the same group. If the parent project changed elsewhere, save your draft separately and compare it before retrying.

## Edit a cable in a split view

In a project text tab, run **iso-topology: Edit Diagram to the Side**. In the visual pane, select the cable, change its endpoints or label and choose **Apply edit**. Dragging a device applies the move on drop. Each action makes one undoable change in the document. You can save and undo from the text pane. VS Code's Auto Save setting applies.

If someone changes the text while you are typing, copy your pending fields before choosing **Discard fields and reload**. Unapplied fields disappear when you close the visual pane.

## Review a change

Choose **Review changes** to see both versions and inspect added or removed connections and moved nodes. Switch projections or select a change to highlight it. **Return to editor** reopens the proposal. Comparing files does not save them.

- **Tracked project**. The extension reads Git locally and compares the working copy with HEAD. To check requirements as well, commit a policy next to the project. For `office-network.isotopo.json` use `office-network.policy.json` with CLI rules in `expect` and optional `keepLayout` and `keepMetadata` booleans. Review uses the committed policy, so edits to the local policy cannot weaken the check.
- **Downloaded proposal**. If there is no Git baseline, choose a saved original when prompted. The comparison uses a snapshot. Reopen it if the original changes. Only a review with a committed policy can show **Checks passed**.

[Try a cable change](https://iso-topology.beauty/solutions/office-network). In the Office exercise, open `Office.code-workspace` and select `candidate.isotopo.json`.

## Export a view or a comparison

Switch to **Plan** or **Isometric**. Apply or cancel unfinished fields, then use **Export** for SVG or PNG of the current view. If PNG rasterization fails, SVG stays available. In a comparison, **Export SVG** saves both revisions side by side and **Animated SVG** saves a replay. Exporting an image does not save the editable project.

## Local access and limits

Use a trusted local folder. In Restricted Mode, try a separate folder you control and leave unfamiliar repositories untrusted. In Cursor check `@id:security.workspace.trust.enabled` in Settings. If it's off, the editor may skip the folder trust prompt.

The extension accepts version 1 projects containing YAML or JSON, up to 2 MiB and 40 nodes. Use the CLI for larger projects and linked assets. **Open Studio** asks before handing off a saved project. Studio writes directly to that file. Stop the process with Ctrl+C in the terminal when you return to VS Code.

## Build for this computer

From the [repository root](https://github.com/NexusFox88/iso-topology) with Go 1.26.2, Python 3, Bash and Node.js 22 installed, run the following commands. Building requires access to the package dependencies.

```sh
npm ci --prefix integrations --ignore-scripts --no-audit --no-fund
bash integrations/vscode/package.sh
cd dist/vscode
shasum -a 256 -c *.vsix.sha256
```

The last command uses macOS `shasum`. On Linux use `sha256sum -c *.vsix.sha256`. Install the resulting `.vsix` with **Extensions: Install from VSIX…** in the Command Palette.

## Return to an earlier version

Keep the previous VSIX and its checksum in a separate directory before updating. Save open work and back up your project. To downgrade, run `code --install-extension "/path/to/previous.vsix" --force` with your verified copy. Without `--force` the newer extension can stay installed. Reload the window and check the version using `code --list-extensions --show-versions`. Open the saved project with **Preview with Source** and verify the device name and cable before making further edits.
