# Keep the paths your editor already drew

Use Python 3.12. Run in this directory. Each export requires a new destination. Removing the output and the optional capture callback undoes the integration. No service is installed. Apache-2.0.

## Print a topology wider than the monitor

Install playwright for Python and its Chromium browser, or pass `chrome` as the last argument for an existing installation. The SVG and PDF stay local. Check coverage.json against the host's filtered inventory before sharing. The final pages of the PDF cross-reference both ends of each cable by sheet.

```sh
node fixture.mjs > wide.json
python3 poster.py wide.json wide
python3 poster.py patternfly.json service-map
python3 poster.py hubble.svg filtered
```

**PatternFly** — pass the authorized, flat graph to `capture(graph, filterLabel, pathForEdge, labelPoint)` from snapshot.mjs. Return actual path data in graph coordinates, plus {x,y} for any edge label. For straight segments through bendpoints use polyline. Write the returned object to JSON. The sample comes from a PatternFly Topology 6.7.0 Visualization with a destination off screen. The print style replaces node decoration with labeled rectangles. The adapter does not access Kiali or reconstruct missing members of a virtualized graph.

**Hubble** — for a static, flattened SVG use aria-label to preserve the filters and direct child groups with data-node or data-edge, data-from and data-to attributes. The small example uses one off-screen endpoint. Only passive primitives with explicit styles and labels are supported. No HTML layers, images, custom fonts or viewport transforms. Do not substitute this method for a filtered export when the host omits objects. For verdicts use the separate replay archive.

## Animate one of two parallel edges

```sh
python3 paths.py payment.svg steps.json live.svg
python3 -B test_vector.py
```

The checked-in original was generated from architecture.py using Python Diagrams 0.24.4 and Graphviz 16.1.3. To rebuild, pipe the trusted example's stdout to `dot -Tsvg`. Declare a unique ID on each Edge. Here charge and hold both go from Orders to Gateway. Receipt returns from Gateway. Only charge and receipt move. Each step names an exact SVG edge group, start delay in seconds and forward or reverse direction relative to the path. No name matching or script execution. Reduced motion leaves the original visible. Unknown or duplicate IDs, multiple paths per edge, active SVG and external assets are rejected.

## 打印完整拓扑，或在原曲线上标记流向

使用 Python 3.12、Playwright 和 Chromium。运行第一组命令，打开 wide/sheets.pdf，用附页核对跨页线路与两端的编号。输入必须包含屏幕外的对象。Hubble 只处理上面列出的扁平 SVG，不能恢复未导出的数据。第二组命令给 Python Diagrams 导出的原图加动效，核对同一对端点的 hold 保持静止。只读取明确的边 ID。保留原图，删除生成的文件即可撤销。
