# iso-topology for VS Code

Click a service to find its YAML. Change a connection and compare the diagram with Git before saving. One local project holds both the wiring plan and the isometric view.

[![Selecting a Kubernetes Pod jumps to its source, then Plan shows the two branches](https://iso-topology.beauty/assets/editor/source.gif)](https://iso-topology.beauty/integrations/vscode)

[Watch the 38-second tour](https://iso-topology.beauty/assets/editor/tour.mp4) · [Download the Kubernetes project](https://iso-topology.beauty/assets/plates/kubernetes-request.isotopo.json) · [中文指南](https://iso-topology.beauty/zh/integrations/vscode)

## Try one edit offline

1. In a trusted local folder, choose **File → New File… → New Diagram from Example…**.
2. Select **Build 02**, rename it **Build 03** and choose **Apply edit**.
3. Choose **Compare with example** before closing this first editor. Check the one rename, return to the editor and save.

The renderer is included. The example works without a Git repository, separate CLI or AI account.

## See exactly what moved

Open a committed `.isotopo.json` project with **Open as Diagram**. Choose **Review changes** after an edit. In this example one cable moves to Access B. No device moves and eight other routes stay put.

[![VS Code compares the two cable endpoints against Git and highlights the changed connection](https://iso-topology.beauty/assets/editor/office-inspect.png)](https://iso-topology.beauty/solutions/office-network)

No Git baseline? Open the proposed file and select the saved original when prompted. [Compare two pipeline revisions](https://iso-topology.beauty/articles/pipeline-diagram-diff).

## Send a plan or a presentation

In a project text tab, choose **Preview with Source**. Switch between **Plan** and **Isometric**. **Export** saves the active view as SVG or PNG. In a comparison, **Animated SVG** replays the change. Save the project itself to keep editing.

[![ClickHouse integrations shown beside their source](https://iso-topology.beauty/assets/editor/clickhouse-hero.png)](https://iso-topology.beauty/articles/clickhouse-two-views)

## Desktop requirements

VS Code 1.99 or newer on macOS Apple silicon, Windows x64 or Linux x64. Open a trusted local workspace. The editor supports version 1 projects up to 2 MiB and 40 nodes. Use [Studio](https://iso-topology.beauty/guides/studio) for linked assets or larger projects.

[Editor guide](https://iso-topology.beauty/integrations/vscode) · [Source and troubleshooting](https://github.com/NexusFox88/iso-topology/blob/main/integrations/vscode/USAGE.md) · [Report a problem](https://github.com/NexusFox88/iso-topology/issues)
