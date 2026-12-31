# Put a cloud design on a whiteboard

The archive contains PNG and SVG images with matching editable sources. Start with an image, then attach the matching .isotopo.json next to it. Use that filename as the caption so collaborators can find the source.

| Task | Image | Project |
| --- | --- | --- |
| Review the load balancer and database across AWS subnets | aws-iso.png | aws.isotopo.json |
| Explain a firewall path between Azure spokes | azure-iso.png | azure.isotopo.json |
| Follow a Google Cloud event to analytics and archival storage | gcp-iso.png | gcp.isotopo.json |

Select the existing Azure image and replace it with azure-top.png to switch to the plan. Preserve the original bounds. Open the project in Studio for node and edge edits. Each image is one object on the board. Keep the project attachment when replacing an image. Remove both objects to undo the import.

The local AFFiNE BlockSuite Edgeless editor test used @blocksuite/presets 0.19.5. It created three raster image blocks, replaced one blob, remounted the editor and displayed the Google Cloud SVG as an image. Desktop upload filters and cloud sync may differ. Use PNG if SVG is blocked. The sample glyphs are bundled, generic symbols.

Rebuild with Bash, Python 3, Node 24, isotopo 0.32.0 and resvg. Run `bash cloud.sh "$PWD/new-board"` with the accompanying mermaid and plates folders in place. Keep the original Mermaid sources for future regeneration. Apache-2.0.

## 在 AFFiNE 里更换一张云架构图

在发布包的当前目录找到三组 PNG 和同名工程，插入白板并把对应工程作为附件保留。选择 Azure 的图片，替换成 azure-top.png，检查另外两张图的位置未变。每张图是一个对象。在 Studio 里改节点，再导出替换。宿主禁用 SVG 时用 PNG。删除图片和对应附件即可回退。
