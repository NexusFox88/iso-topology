---
title: "Studio HTTP 接口"
sidebarTitle: "Studio HTTP"
description: "在本地读取文件、预览改动并在保存时检查冲突。"
---

在可信的本机运行 `isotopo serve scene.d2`。默认地址为 `http://localhost:8731`。编辑器可以写入文件，请保留本地访问限制。[运行只读示例](/zh/reference/examples)。

`?` 后是查询参数。`source` 表示直接发送图源内容。`format` 可选 `yaml`、`json` 或 `d2`，`projection` 可选 `iso` 或 `top`。JSON 请求设置 `Content-Type: application/json`。上传 ZIP 需同时设置 `Content-Type: application/zip` 和 `X-Isotopo-Import: pack`。

打开 `.isotopo.json` 工程时，所有标为 `source` 的原始图源请求都要改用 JSON，携带 `source` 和 `previous`（上一次的 `layout_state`）。可选 `purpose`、`width`、`reflow`，图源格式须保持不变。网络清单使用独立服务，只提供网络接口。

## 图源与预览

| 接口 | 输入 | 返回与行为 |
|---|---|---|
| `POST /api/privacy` | `X-Isotopo-Privacy` | 仅限本地 Studio 同源请求。用 `status`、`open`、`enable` 或 `disable` 查看设置、登记首次打开或更改[使用统计](/zh/privacy)。不传工程和标识。 |
| `GET /api/ping` | — | 检查进程是否可用。 |
| `GET /api/source` | — | 读取磁盘文件和 ETag。 |
| `POST /api/render` | `source · ?format, projection` | 在内存中生成 SVG 和诊断结果。 |
| `POST /api/save` | `source · ?format` | 写回当前文件，返回 ok、path 以及 bytes 或 layout_state。 |

## 编辑

| 接口 | 输入 | 返回与行为 |
|---|---|---|
| `POST /api/fields` | `source · ?kind, id, ci, uilang` | 获取本地化字段及外观，kind=scopes 时返回分组。 |
| `POST /api/edit` | `source · ?kind, id, ci, f` | 用 f 传递经 URL 编码的 JSON 字段变更。 |
| `POST /api/move` | `source · ?kind, id, ids, ci, dwx, dwy, snap, wp, segment` | 按世界坐标移动节点、途经点或线段。 |
| `POST /api/op` | `source · ?op, kind, id, ci` | 执行结构编辑，参数见下表。 |
| `GET /api/appearances` | — | 列出内置节点外观。 |
| `POST /api/appearance` | `JSON source, appearance, previous` | 结合当前布局预览节点外观。 |

## 云服务与组件

| 接口 | 输入 | 返回与行为 |
|---|---|---|
| `GET /api/services` | `?q, provider, category, official, offset` | 每页 12 项，用 official=1 筛选官方服务。 |
| `GET /api/cloud-templates` | — | 列出模板及 ID。 |
| `POST /api/cloud-templates` | `source · ?id` | 插入模板，返回 source 和 ids。 |
| `POST /api/service-audit` | `source` | 核查图中的服务引用。 |
| `POST /api/service-pack` | `ZIP · ?install` | 检查包元数据。只有 install=1 才会安装。 |
| `POST /api/component` | `JSON source, group, component, label` | 提取分组或插入组件，可指定标签。 |

## 仅限工程文件

| 接口 | 输入 | 返回与行为 |
|---|---|---|
| `POST /api/requirements` | `source, previous, X-Requirements` | 按工程清单核对本次图源，预览可安全补齐的连线，不写盘。 |
| `POST /api/project-delivery` | `If-Match` | 核验已保存的工程并将版本导出到同级目录。 |
| `POST /api/project-copy` | `JSON project, name` | 在同目录创建副本，编辑器仍指向原工程。 |
| `POST /api/review` | `JSON before, after, expect · ?download` | 对比两个内联工程，返回 result 和 views。用 download=changes 获取变更包。 |
| `POST /api/bundle` | `JSON project, views, selection, note, approved` | 下载所选视图的交付压缩包。 |
| `POST /api/motion` | `JSON project, score, options, add, change, organize, revision, download` | 预览场景、时间轴和 SVG，或下载导出文件。 |

## 仅限网络清单

| 接口 | 输入 | 返回与行为 |
|---|---|---|
| `POST /api/network` | `JSON source, focus, failure, move` | 打开 .network.yaml 清单后可请求网络绘图数据。 |

## 编辑操作参数

节点使用 `kind=node` 和 `id`，连线使用 `kind=edge` 和连接序号 `ci`。多选时重复传入 `part`。拖动线段时同时传入 `ci`、`segment`、`dwx`、`dwy`，省略 `wp` 和 `ids`。

| `op` 的值 | 额外查询参数 |
|---|---|
| `add, delete, duplicate` | `kind, id, ci` |
| `add-edge` | `from, to, fanchor, tanchor, arrow` |
| `reparent` | `target` |
| `clone` | `part, reconnect` |
| `scope, arrange` | `part, action, label, color, scale` |
| `service` | `ref, centerX, centerY, parent, view` |

## 读取响应

预览包含 `svg`、`issues`、`model`、`routes`、`screenLabels`、`planLabels`、`layout_state` 和 `report`。成功编辑后还会返回 `yaml`，检查新图源后再保存。`appearance` 对象可传 `node`、`preset`、`reset`、`fields`、`assembly`、`glb` 和 `name`。

保存时将最新的 `ETag` 作为 `If-Match` 发送。遇到 `412` 表示磁盘文件已变化，请保留草稿并重新读取图源。错误正文按文本读取。访问 `/` 打开编辑器，`/topology.svg` 查看图纸，`/nodes/` 浏览节点。
