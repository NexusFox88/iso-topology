# Review a proposed cable move

To use the bundled MCP server, [download the desktop exercise](#one-project-from-the-ticket-to-the-handoff) and run `node office.mjs start` followed by `node office.mjs propose` in **Office C17**. The original project stays at A08.

If you already have a source checkout, use Node.js 20 or newer and a local `isotopo-mcp` server with `iso_review`. Run this from the repository root.

```sh
node integrations/agent/c17.mjs docs/assets/office-network/before.isotopo.json ./proposal
```

If you see `Required MCP tool unavailable: iso_review`, point `ISOTOPO_MCP_BINARY` at the absolute path to `Office C17/bin/isotopo-mcp` (`isotopo-mcp.exe` on Windows). Retry with a new output directory. This keeps your globally installed server unchanged.

The example starts a private stdio session and asks the server which tools it supports. It changes the endpoint pair and label in a scratch directory, checks the candidate and writes a replay. The path you supply must be the clean example project. The output directory must be new.

Open `proposal/review.html` offline. Trace the orange C17 cable from Access B to Build 02 in the plan, check the rack positions in the isometric view, then choose **Replay the move**.

To edit the proposal with the desktop extension, open `proposal/Office.code-workspace` and click `candidate.isotopo.json`. The workspace opens just this candidate as a diagram. Choose **Review changes** and select `before.isotopo.json` when asked for the original. The comparison shows the removed connection and its replacement. Editing the candidate leaves the original untouched. The exported views are snapshots.

Check `proposal.json` for `pending-review`, and `review.json` for the checked endpoints. The example verifies the diagram and the exact B08 label. Confirm cabling, VLAN settings and connectivity on site.

## Try a ticket in Cursor

**With the desktop download** · Get the `desktop-macOS-arm64` (Apple silicon), `desktop-Linux` or `desktop-Windows` (x64) artifact from a successful [Integration contracts run](https://github.com/NexusFox88/iso-topology/actions/workflows/integrations.yml). Extract the **office-cursor** ZIP inside it. Run `node start.mjs` there with Node.js 20 or newer, then go to step 1. The ZIP includes the MCP executable. It contains no completed proposal.

**From source** · On macOS or any supported desktop, use Go and Node.js 20 or newer from the repository root. On Windows use `dist/isotopo-mcp.exe` in both commands.

```sh
go build -o dist/isotopo-mcp ./cmd/isotopo-mcp
node integrations/agent/setup-cursor.mjs ../Office-C17 dist/isotopo-mcp
```

1. Open **Office-C17** alone in Cursor. Check `.cursor/mcp.json`. It starts Node with `lab.mjs --guided` and local absolute paths. Keep the checkout in place and keep that configuration private.
2. Run **Open Customize** from the Command Palette. Choose **MCPs** and enable **office-c17** for this folder. Check that it lists `read_ticket` and `preview_ticket`. Use only those two tools for this exercise. The server does not control other client tools. Disable any you do not want the agent to use.
3. Start an Agent chat with the following request.

> Use only office-c17. Do not search, read files or run commands. Read the ticket. If it moves Build 02 from Access A jack 08 to Access B jack 08, preview the move. Show me which ports changed, how many routes stayed put and where to open the review and replay. Leave the original alone.

Open `proposal/review.html` in a browser. Follow the orange cable to **Build 02**, then play `proposal/player.html`. With the [desktop extension](../vscode/) you can also open `proposal/candidate.isotopo.json`, choose **Preview with Source → Plan** and click **Build 02** to select its YAML definition.

The server accepts only C17 after the client reads the ticket in the same session. It resolves both endpoints and the label. The candidate stays separate from `office.isotopo.json`. To repeat, run the setup command with a new folder name. To share the result, send just the `proposal` folder. If MCP is unavailable, run the command at the top of this page.

To build and check a redistributable kit for your own platform, run `python3 integrations/agent/package.py` at the repository root. The archive in `dist/` includes the source for the exercise, the native server and license notices.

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

### Inspect C17 without an editor

Download `office-ticket.zip` from the desktop artifacts of an [integration run](https://github.com/NexusFox88/iso-topology/actions/workflows/integrations.yml), or run `python3 integrations/agent/package.py --ticket-only` to build it in `dist/`. Unzip it and open **START.html**. Compare both projections offline. The archive contains no native executable or editing module.

The commands below work from the extracted folder or the repository root. With Node.js 20 or newer, read the same ticket without signing in.

```sh
node integrations/agent/ticket.mjs
```

### Check the configuration in GitHub Copilot CLI

Review [copilot.json](copilot.json) first. The [additional configuration](https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-command-reference) applies to a single invocation. Keep the flag before `mcp`.

```sh
copilot --additional-mcp-config=@integrations/agent/copilot.json mcp get office-ticket --json
```

Look for `read_ticket` and `--ticket-only`. This command reads configuration without starting the server. To use it in a signed-in session, launch `copilot --additional-mcp-config=@integrations/agent/copilot.json` from the same folder. Select only the ticket reader and ask which links to storage stay in place. Check for Core A and Core B. Other client tools have independent permissions.

### Read the ticket in GitHub Copilot for VS Code

Open the extracted folder or a checkout you trust. With Node on PATH, add this server to the `servers` object in `.vscode/mcp.json`. Preserve any existing entries. See the [VS Code MCP configuration guide](https://code.visualstudio.com/docs/copilot/customization/mcp-servers) for server trust and availability.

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

Use **MCP: List Servers** to start the server after reviewing the command. Select `read_ticket` in the chat tools picker and ask “Use only office-ticket. Which cable moves and which two storage links stay in place?” Look for Access B jack 08, Build 02 and both links from Core A and Core B to the NAS. The server exposes only the bundled example ticket. It refuses both preview tools and accepts no paths. Other enabled tools in your client have independent permissions.

To try edits separately, use the two-path practice server above. If the server is unavailable or the organization disables MCP, read [the ticket](../../docs/assets/office-network/ticket.json) and [compare the wiring diagrams](https://iso-topology.beauty/solutions/office-network) without an agent. This configuration does not enable GitHub's hosted coding agent.
## One project from the ticket to the handoff

Download one desktop preview. Compare its SHA-256 with the [published checksums](https://github.com/NexusFox88/iso-topology-diagrams-example/releases/download/office-c17-preview.1/SHA256SUMS) and extract it into a new folder.

[Mac (Apple silicon)](https://github.com/NexusFox88/iso-topology-diagrams-example/releases/download/office-c17-preview.1/office-workflow-darwin-arm64.zip) · [Windows x64](https://github.com/NexusFox88/iso-topology-diagrams-example/releases/download/office-c17-preview.1/office-workflow-windows-amd64.zip) · [Linux x64](https://github.com/NexusFox88/iso-topology-diagrams-example/releases/download/office-c17-preview.1/office-workflow-linux-amd64.zip)

On a Mac, check `node -p process.arch`. Use the Apple silicon download with `arm64` Node.js. These previews are built on Linux and are not notarized. If your Mac requires notarized apps or you have an Intel Mac, use the local build steps below.

Open **Office C17/START.html**. With Node.js 22+ and Git 2.28+, run each command from the same **Office C17** folder. The local exercise works offline. It creates its own Git repository without a remote. It leaves your global Git configuration, editor settings and other vaults alone.

| Command | What to check |
| --- | --- |
| `node office.mjs start` | Open `Current.html`. The orange cable runs to Access A, jack 08. |
| `node office.mjs propose` | The bundled MCP server writes a separate B08 proposal. The three notes still show A08. |
| `node office.mjs mistake` | Expect exit 1. B07 reaches the right switch but fails the ticket. The candidate stays intact. |
| `node office.mjs review` | Inspect the report. Eight routes and every saved position should stay fixed. |
| `node office.mjs accept` | The checks run again before a local fast-forward. Reopen `Current.html` and the notes to see B08. |
| `node office.mjs rollback` | Reopen the page to see A08 in a new commit. The earlier snapshots remain available. |

Open **Office** as an Obsidian vault and enable the included desktop plugin only if you trust it. In VS Code, install the bundled VSIX and open **Office/Network/office.isotopo.json**. Save any separate work and close file editors before accepting or reverting. For an interactive Cursor session, follow the optional instructions in **START.html** in place of `propose`. The agent may contact its service.

If a local edit blocks a step, keep your changes and start from a fresh extraction. If the commit succeeded but the page failed to refresh, preserve any modified page and run `node office.mjs publish`. Each snapshot includes an editable copy of that revision.

### Build the workflow on this computer

Use a fresh checkout of the preview branch with Bash, Go 1.26.2, Node.js 22 and Python 3.12. From the repository root on macOS or Linux, run

```sh
set -eu
npm ci --prefix integrations --ignore-scripts --no-audit --no-fund
mkdir -p dist
go build -o dist/isotopo ./cmd/isotopo
ISOTOPO_BINARY="$PWD/dist/isotopo" ISOTOPO_EVIDENCE="$PWD/dist/review" node --test integrations/test/workflow.test.mjs
python3 integrations/agent/package.py
bash integrations/vscode/package.sh
bash integrations/sdk/build-worker.sh
OBSIDIAN_INSTALL_DIR=dist/obsidian-install node integrations/obsidian/build.mjs
python3 integrations/agent/workflow/build.py dist
```

The last command tests the extracted ZIP in a temporary folder before writing `dist/office-workflow-*.zip` and its checksum. The platform, plugin versions and source revision are in `versions.json`.
