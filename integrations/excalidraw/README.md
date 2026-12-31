# Replay the arrows in an Excalidraw board

See when an order is saved, then follow the audit and receipt messages in parallel. The drawing stays editable in Excalidraw. The SVG plays in a browser without JavaScript or a connection.

## Try it

Use Node.js 22 or 24 and npm. In this directory run `npm ci --ignore-scripts` and `npm run build`. Open `preview.html` locally and choose **Use example**. Switch between **Static** and **Replay**. The downloads are separate files. You can also open `example/order.excalidraw` in Excalidraw.

After the build, disconnect from the network. For the command line, install Chrome first or set `CHROME_PATH` to a Chromium executable.

```sh
node cli.mjs example/order.excalidraw example/replay.json output
npm test
```

Use a fresh output directory. Inspect `drawing.svg`, `replay.svg` and `report.json`. The CLI exits with 2 if a requested flow stayed static. An invalid file or a circular trigger fails before writing.

## Animate your own board

Open your drawing first. Download the mapping report to find arrow IDs. Copy `example/replay.json`, replace the IDs and open the resulting JSON. Flows start together unless `after` names a preceding arrow. Use `direction` with `forward`, `reverse` or `both`. Set `durationMs` from 250 to 30000 and `color` to six hex digits with a leading #. The clock leaves a one-second pause at the end of each loop.

In a browser application with a bundler, import the exporter next to your editor.

```js
import { exportReplay } from './export.js'
const { still, animated, report } = await exportReplay(board, {
  version: 1, flows: [{ id: 'submit', direction: 'both' }]
})
```

The offline build resolves the pinned Excalidraw fonts locally. When integrating the module yourself, configure your editor's font assets. The SVG references font families. Receivers without the same fonts can see different text metrics. Review the result before sharing.

## Scope

- Tested with @excalidraw/excalidraw 0.18.1. Shapes, text, arrows, lines and freehand strokes are supported. Export a selection without frames, embeds or images. Files are limited to 16 MiB, 2048 elements and 50000 points. A replay supports 256 flows and a total cycle of five minutes.
- The exporter uses temporary links on an in-memory copy to associate rendered strokes with their source IDs. All links and embedded scene data are omitted. Visible text, arrow IDs and the IDs of responding nodes can appear in the downloads. Check them before sharing.
- Very short, hidden, ambiguous, inline-labelled or unverified arrows stay static. Unbound arrows can move without a node response. Only bound rectangles, ellipses and diamonds respond on arrival. A replay illustrates a chosen sequence. Timings come from the configuration.
- View the SVG directly or in an image element. Reduced motion hides the overlay. Use the static file for tools that discard SVG animations.
- Remove this directory and its generated files to uninstall. No editor extension is installed. This adapter and the checkout example use Apache-2.0. Excalidraw is MIT licensed. Dependencies and fonts keep their own licenses. Build the local preview for your use.

## 中文使用说明

在本目录执行 `npm ci --ignore-scripts` 和 `npm run build`。双击 `preview.html`，选择 **Use example**。订单写入后，审计和回执两条线同时开始。切到 **Static** 对照原图。也可以用 Excalidraw 打开 `example/order.excalidraw` 修改原文件。

换用自己的图时，先打开白板，下载 **Mapping report** 查看箭头 ID，再按 `example/replay.json` 选定箭头和先后顺序。内嵌图片、外部组件和框架需要先从选区移除。过短、多义、线内带标签或无法核对的箭头保留静态，原因见报告。没有绑定的箭头不会触发节点。浏览器减少动态效果时隐藏动效。分享前检查可见文字、元素 ID 和接收方字体。关闭页面并删除工具目录即可卸载。
