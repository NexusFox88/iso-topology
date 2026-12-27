# iso-topology for VS Code

Open a local [.isotopo.json project](https://iso-topology.beauty/solutions/office-network) in a trusted folder. Select **Open as Diagram** above the first line or right-click the file in Explorer and choose the same command. Click a device to rename it or a line to reconnect it. Choose **Apply edit**, then save with VS Code.

To preview beside the source, click the preview icon in the editor toolbar. For YAML and JSON source, run **iso-topology: Open Preview to the Side** from the command palette.

Switch between **Plan** and **Isometric**. Edit the source and inspect the result before saving. The preview reads unsaved text, leaves the project untouched and cancels stale requests. Use **Export** to save the current view as SVG or PNG. In a project preview, **Edit diagram** opens the visual editor in the same group. Save any changes in the separate YAML or JSON source tab first.

This preview includes the native renderer for the selected platform. It does not download a CLI or contact a server. It accepts version 1 projects containing YAML or JSON, up to 2 MiB and 40 nodes. Keep linked assets and larger projects in the local CLI. Preview is disabled in untrusted workspaces.

For a saved project, click **Edit YAML** or **Edit JSON** to open just the source. **Go to node** lists device names and jumps to the corresponding source. Duplicate names include the node ID. Changes appear immediately. Saving this tab updates the source inside the parent project. Keep the parent open. If the project changes elsewhere, save the draft separately and compare it before retrying.

## Review a change before saving

Select **Review changes** to see the connections added or removed by the current draft and the number of nodes that moved. The extension reads Git locally. Commit the starting project first. For a file named `office-network.isotopo.json`, commit an adjacent `office-network.policy.json` with your CLI verification rules in an `expect` object and optional `keepLayout` and `keepMetadata` booleans. The extension checks the policy stored in HEAD. A working-tree edit cannot weaken it. Without a policy, the panel only reports the changes.

**Export PNG** rasterizes the current view in the editor. If rasterization fails, **Export SVG** stays available. **Open Studio** asks before handing a saved project to the local editor. Studio writes directly to that file. Stop the process with Ctrl+C in its terminal when you return to VS Code.

## Edit a cable in a split view

In a trusted, local `.isotopo.json` text editor, run **iso-topology: Edit Diagram to the Side**. The default editor stays as text. In the visual pane, select a cable, change its ends and label, then click **Apply edit**. Dragging a device applies the move on drop. Each action makes one undoable change in the VS Code document. Save and undo from the text pane. VS Code's Auto Save setting still applies.

**Review changes** shows both diagrams and any policy results for the unsaved buffer. Git must have a committed copy of this project. Switch projections or step through the changes, then choose **Return to editor**. Comparison never writes the file.

If someone changes the text while you are typing, copy your pending fields before choosing **Discard fields and reload**. Only applied changes belong to the text buffer. Unapplied fields disappear when you close the visual pane.
