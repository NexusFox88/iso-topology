# Review a proposed cable move

Use the [office network](https://iso-topology.beauty/solutions/office-network) and a local `isotopo-mcp` server. With Node.js 20 or newer, run this from the repository root.

```sh
node integrations/agent/c17.mjs docs/assets/office-network/before.isotopo.json ./proposal
```

The example starts a private stdio session and asks the server which tools it supports. It changes the endpoint pair and label in a scratch directory, checks the candidate and writes a replay. The path you supply must be the clean example project. The output directory must be new.

Open `proposal/review.html` offline. Trace the orange C17 cable from Access B to Build 02 in the plan, check the rack positions in the isometric view, then choose **Replay the move**.

To edit the proposal with the desktop extension, open `proposal/Office.code-workspace` and click `candidate.isotopo.json`. The workspace opens just this candidate as a diagram. Choose **Review changes** and select `before.isotopo.json` when asked for the original. The comparison shows the removed connection and its replacement. Editing the candidate leaves the original untouched. The exported views are snapshots.

Check `proposal.json` for `pending-review`, and `review.json` for the checked endpoints. The example verifies the diagram and the exact B08 label. Confirm cabling, VLAN settings and connectivity on site.

## Try the same operation in a coding agent

Connect the local stdio server in your client. Open the example project and give the agent this work order.

> Move Build 02’s C17 cable from Access A, jack 08 to Access B, jack 08. Use the endpoint pair in ticket.json. Keep every other cable and all saved positions. Update the visible jack label. Show me the diff and replay, leave my original alone, and wait for me to save.

For the negative case, review `wrong.isotopo.json` against the same starting project and ticket. The candidate connects to the NAS. The agent should identify the wrong destination and stop. See the [tool mapping](../../skills/draw-iso-diagram/references/change-review.md) for the full review procedure.

## Practice in an isolated MCP client

The optional `lab.mjs` adapter restricts the exercise to the selected C17 project. In your MCP client register `node` as the command with three absolute arguments, the path to `integrations/agent/lab.mjs`, an unchanged copy of `before.isotopo.json` and an unused directory for the proposal. Put `isotopo-mcp` on PATH or set `ISOTOPO_MCP_BINARY` to its absolute path. Restart the client with a fresh directory to start over.

Give the agent this request in the isolated exercise.

> Read the Office ticket. If it moves Build 02 to Access B jack 08, preview it and show me the drawings, the replay and what changed. Leave the original alone. Stop if the ticket differs.

The client calls `read_ticket`, then `preview_ticket` with `{"ticket":"C17"}`. The server gets the two ports and the label from the approved exercise. No paths or endpoint overrides are accepted. A successful call creates the same files as the command above. Return the path to `review.html` and let the reviewer decide what to save.

To test a specific patch, use `preview_patch` instead. Pass one new source port in `from`, one new destination port in `to` and the visible jack label in `label`. This lower-level tool returns the candidate, replay and verification files without the extra views.

Try asking the client to check a mistaken suggestion from `nas.port-front` first. The review should reject it. It can then use the same ticket to correct the endpoint, preserving the other eight routes. Ask for the result of each attempt.

### Read the ticket in GitHub Copilot for VS Code

Open a checkout you trust. With Node on PATH, add this server to the `servers` object in `.vscode/mcp.json`. Preserve any existing entries. See the [VS Code MCP configuration guide](https://code.visualstudio.com/docs/copilot/customization/mcp-servers) for server trust and availability.

```json
{
  "servers": {
    "office-ticket": {
      "type": "stdio",
      "command": "node",
      "args": ["${workspaceFolder}/integrations/agent/lab.mjs", "--ticket-only"]
    }
  }
}
```

Use **MCP: List Servers** to start the server after reviewing the command. Select `read_ticket` in the chat tools picker and ask “Which ports change for C17? Name the device that must remain connected. Do not edit files.” Look for Access B jack 08, Build 02 and the separate NAS connection. The server exposes only the bundled example ticket. It refuses both preview tools and accepts no paths. Other enabled tools in your client have independent permissions.

To try edits separately, use the two-path practice server above. If the server is unavailable or the organization disables MCP, read [the ticket](../../docs/assets/office-network/ticket.json) and [compare the wiring diagrams](https://iso-topology.beauty/solutions/office-network) without an agent. This configuration does not enable GitHub's hosted coding agent.
