# Review a connection change

Read the selected saved project and its current revision. Check for unsaved host edits before starting. If the requested endpoint and label are already present, show the existing result and stop. If the starting connection differs from the request, surface the discrepancy.

Match operations against the server's `tools/list` response. Use a documented CLI alternative when a tool is unavailable. Do not invent a save tool.

| Task | MCP | CLI |
| --- | --- | --- |
| Check the available format | `iso_capabilities` with `section: quickstart` | `isotopo capabilities` |
| Prepare a new project | `iso_design` with the edited source and original layout as `previous` | `isotopo design` |
| Inspect the difference | `iso_review` with complete before and after projects | `isotopo review` |
| Verify the ticket | `iso_review` with the original `expect` rules | `isotopo verify` with `--expect` |
| Replay the patch | `iso_motion` with `action: changes`, `baseline`, `project`, `expect` and `artifact: player.html` | `isotopo motion changes` |

Use a new candidate directory. Compare the edited source against the requested patch, including labels, layout and unrelated connections. For example, cable C17 moving from Access A to Access B at jack 08 requires the exact B08 label. The graphical attachment point on a switch does not establish the physical jack number. A topology check can pass even when the label is B07.

If a check fails or has insufficient evidence, keep the original intact and explain what did not match. Show the candidate in plan and isometric views, and offer the replay. A proposal remains a draft until the host saves it. Recheck the original revision immediately before saving. If the file or editor buffer has changed, keep both versions and reconcile the changes with the user.
