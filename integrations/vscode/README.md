# Draw architecture diagrams in VS Code

Start with two services and a line. As the system grows, keep the diagram in Git beside the code. The same editable project gives you a wiring plan for troubleshooting and a 2.5D view for a design review.

[![In VS Code, create Orders API and Cache, draw a connection and move the API](https://iso-topology.beauty/assets/editor/first-diagram.gif)](https://iso-topology.beauty/integrations/vscode)

[Watch the 29-second demo](https://iso-topology.beauty/assets/editor/orders-cache.mp4) · [Download the editable project](https://iso-topology.beauty/assets/editor/orders-cache.isotopo.json) · [中文教程](https://iso-topology.beauty/zh/integrations/vscode)

## Draw your first connection

Open a trusted local folder. The extension includes the renderer, so you can draw offline without a terminal, a Git repository or an AI account.

1. Choose **File → New File… → Start a Diagram**. Choose **New diagram** and name the first node `Orders API`.
2. Choose **Add node**, type `Cache` and press Enter. Select **Orders API**, choose **Connect** and click **Cache**.
3. Drag a node to move it. Double-click to rename it. Choose **Save as…** to keep the `.isotopo.json` project for your next edit.

Prefer an example? Choose **Office network**, **AI agent**, **Data pipeline** or **AWS ingress**. Try an edit before saving a file. Use **Home → Resume draft** to return to the latest draft in this workspace.

## Did the cable move, or did the name change?

In **Office network**, rename **Build 02** to **Build 03**. Choose **Compare with example**. You should see one new name and nine unchanged connections.

Now look at an actual cable move. C17 switched from Access A to Access B. The eight other routes stayed put.

[![The Git review in VS Code shows C17 moving from port A08 to B08](https://iso-topology.beauty/assets/editor/c17.png)](https://iso-topology.beauty/solutions/office-network)

[Try the work order](https://iso-topology.beauty/solutions/office-network) · [Download the original](https://iso-topology.beauty/assets/office-network/before.isotopo.json) · [Download the proposal](https://iso-topology.beauty/assets/office-network/office-network.isotopo.json)

Open the proposal and choose **Review changes**. For a tracked project the extension compares against Git HEAD. Outside Git, pick the saved original. Export the comparison as a side-by-side SVG or an animated replay.

## Work with your coding agent

Choose **Use my agent** to start from a description. For a saved diagram, choose **Agent → Copy prompt**. Paste the instructions into your coding agent and ask it to edit a copy. Review the proposal on the canvas before you accept it.

[Add an alert branch in Cursor](https://iso-topology.beauty/integrations/cursor) and check which routes stayed in place. [Set up the CLI or MCP](https://iso-topology.beauty/agent/clients) if your agent needs access to the renderer.

## Keep the diagram with the code

Open a saved project and choose **Source** for its YAML or JSON. To jump from a node to its definition, use **Preview with Source** in the project text editor. [Trace a Service to its Pods](https://iso-topology.beauty/articles/kubernetes-diagram-vscode).

Switch to **Plan** for the runbook or **Isometric** for the design review. **Export** saves SVG or PNG of the active view. Commit the editable project with the change and regenerate the exports you share.

[See both views of ClickHouse](https://iso-topology.beauty/articles/clickhouse-two-views) · [VS Code guide](https://iso-topology.beauty/integrations/vscode) · [Project repository](https://github.com/NexusFox88/iso-topology)

## Desktop support

VS Code 1.99 or newer on macOS Apple silicon, Linux x64 and Windows x64. The extension works in trusted local workspaces with version 1 projects up to 2 MiB and 40 nodes. For larger diagrams or linked assets, use [Studio](https://iso-topology.beauty/guides/studio).
