---
title: "在 Studio 里编辑架构图"
sidebarTitle: "Studio 与保存"
description: "在浏览器里打开本地项目，改名、拖动节点，再确认改动已经写回文件。"
---

工程已经在编辑器里打开了？先[在 VS Code 里检查草稿](/zh/integrations/vscode)，保存后再用 Studio 打开。

下载[运单项目](/assets/claude-code/start.isotopo.json)，在下载目录打开终端。如果装有 Node.js 和 npm，运行下面这条命令即可启动本地编辑器。

```bash
npx --yes --package=@nexusfox88/iso-topology@latest isotopo studio start.isotopo.json
```

打开终端打印的本地网址。选中黄色的 **Renderer**，把显示名称改成 **Label maker**。拖动左边的 **Operator**，等页头显示已保存后刷新，确认两处改动都在。

![Studio 中选中黄色的 Renderer 之前的运单项目，左侧是画布，右侧是检查器](/assets/claude-code/studio.png)

[看 27 秒操作视频](/assets/claude-code/flow.mp4) · [从 Claude Code 开始](/zh/guides/claude-code-architecture-diagram) · [换成 AWS 示例](/zh/guides/agent-isometric-cloud-architecture)

想改一条连线？[把报表从主库切到只读副本](./open-source-architecture-diagram-tools.md#只改报表查询这条线)，对比两个项目里其他箭头的位置。

**打开自己的图**时，已安装 CLI 的用户可以运行 `isotopo studio input.yaml`。Studio 会自动写回打开的文件，想保留原版请先复制一份。运行 `isotopo studio` 会打开当前目录的 `architecture.yaml`，文件不存在时会创建示例。按 Ctrl+C 停止本地服务。

YAML 支持画布操作。普通 JSON 和 D2 文件可在源码面板编辑和预览，部分画布操作受限。

## 先试改，确认后再另存

打开 `.isotopo.json` 工程，点页头文件名，在第一次修改前选择**从副本试改**。页头会显示“副本 · 未自动保存”。改完后可以撤销，也可以从同一菜单选择**另存为新工程**。用新文件名保存，重新打开它，Studio 才会对新文件自动保存。

评审时打开修改稿，选择**比较两个版本**，再选原工程。手头有[预期变更规则](/zh/articles/verify-architecture-diagram-changes)时，可以一起选入。点移除的连线看原图，点新增的连线核对新端点。切到平面图会保留当前选择。

要找回旧版，选择**将基线恢复为新工程**。Studio 会在当前目录创建文件，重名时会要求换名。目录只读时，可以从**导出**菜单下载当前修改稿。

## 报表到底读哪一个库？

客户端调用 API，API 写入主库。报表服务从副本读取数据。我们还没确认数据如何同步，所以先把两条业务路径分开，主库和副本之间留空。

![客户端经过 API 写入深蓝色主库。橙色的报表服务单独读取浅蓝色副本。](/assets/studio-handoff/orders.svg)

[下载未接线的起始工程](/assets/studio-handoff/starter.isotopo.json) · [看手动接线录屏](/assets/studio-handoff/edit.mp4) · [下载完成工程](/assets/studio-handoff/orders.isotopo.json) · [从上方核对箭头](/assets/studio-handoff/orders-plan.svg)

1. 运行 `isotopo studio starter.isotopo.json` 并选择在副本上试改。双击 **Service**，在图标与文字面板把显示名改成 **API**，保留 `api` 这个 ID。选择本地 SVG 或 PNG。找不到文件时，可以重选，或先保留内置图标。
2. 从 **Client** 的右侧端口拖到 **API** 的左侧端口。同样接好 **API → Primary** 和 **Reports → Replica**。选中连线可以调线宽，录屏里用的是 6。接错了就选中连线，按 Delete 删除。
3. 切到平面图。从 Reports 沿箭头走，应该只能到达 Replica。另存为 `orders.isotopo.json`，换个目录重开，确认内嵌的 Logo 还在。

也可以把起始工程和这段指令交给 Agent。

```text
打开 starter.isotopo.json，保留五个节点的 ID 和位置。
把 api 的显示名改为 API。只用我选定的 Logo 文件。
文件缺失时询问我或保留内置图标。不要上传我的文件。
连接 client → api → primary 和 reports → replica。
从 port-right 接到 port-left，使用三角箭头，线宽设为 6。
把复制方向列为待确认事项。添加其他连线前先问我。
另存为 orders.isotopo.json，在两种视图里核对三条箭头。
```

## 换成自己的 Logo

打开[示例项目](/assets/articles/queue-edit/logo.isotopo.json)，双击 **API**，打开 **图标与文字 → 图标 → 浏览…**，选择一张 SVG 或 PNG，点击 **更新**。如果已有内嵌图片，按钮会显示 **替换…**。等到保存完成。

![API 节点使用 iso-topology 标志，新增队列连接 API 和 Worker](/assets/articles/queue-edit/logo-queued.svg)

[打开换好 Logo 的项目](/assets/articles/queue-edit/logo.isotopo.json) · [对照加入队列后的项目](/assets/articles/queue-edit/logo-queued.isotopo.json) · [查看完整 SVG](/assets/articles/queue-edit/logo-queued.svg)

我们给 API 换上了 iso-topology 的标志。你可以换成自己的，再把这句话交给 Agent。

```text
重新读取 Studio 刚保存的项目。在 API 和 Worker 之间加一个队列。
保留 API 的自定义图标和原有节点位置。另存项目，重新打开并导出 SVG。
```

文件选择器把图片嵌入项目。把项目单独复制到空目录，断网后重新打开，仍能看到标志。用 YAML 写 `icon: ./logo.svg` 时，渲染器会把图片嵌入导出的 SVG，今后从图源重新生成仍需保留原图。

[跟着录屏做一次](/zh/examples/custom-logos)，从本地品牌目录开始，给调度中心换上自己的标志，再把单个项目文件交给同事。

## 交给 Agent 之后，节点又跳回去了？

[下载同一张图的三个版本](https://nexusfox88.github.io/iso-topology/files/4b08bcb9ce1fe942b436171a9b2e161ed6559a432ba312a25a04067c0c186c33/handoff-v1.zip)。打开 `studio.isotopo.json`，确认 **Operator** 已移动、**Renderer** 已改成 **Label maker**。然后让 Agent 只把 **Submit** 改成 **Receive**。

对照 `finish.isotopo.json`，检查 **Operator** 的位置和 **Label maker** 的名字。若两项都丢了，检查 Agent 是否又读了 `start.isotopo.json`。使用 [MCP](/zh/guides/agent-clients) 时，图源和布局要从同一个保存版本读取。

## 工作台入口

- 页头显示绑定文件，并分别报告自动保存与渲染状态。点击**文件名菜单 → 立即保存**仍可手动写入；保存失败时显示**重试保存**。
- 顶部工具栏集中放置**添加节点、撤销、重做、检查器和导出**；编辑操作旁的**视角**分组同时显示**2.5D 等距／俯视**两个选项，并标明当前选中项。底栏保留**吸附、适应窗口和缩放**。
- **属性**区区分源码中的**节点 ID**和图上的**显示名称**；**更多设置**保留完整属性与高级节点造型操作。
- **节点**页签按名称或 ID 搜索并定位画布对象；**打开独立节点浏览页**保留原来的独立节点浏览能力。
- **源码**页签保留编辑器、自动渲染、项目用途与重新构图。`⌘/Ctrl+E` 打开源码，已经显示时关闭面板；切换页签保留源码与选择。
- **问题**页签直接列出消息。能够识别对象的问题提供**定位对象**，同时保留**查看源码**；文档级问题不猜测对象位置。底栏的问题数打开同一列表，错误会自动显示列表。
- **导出**保留当前画布 SVG／PNG、源码及项目文件。**原始 SVG**用于打开服务器提供的 SVG，与下载当前画布区分。手势操作说明集中到**快捷键**面板。

窄屏时检查器位于画布下方。页签支持方向键切换；关闭检查器后，其隐藏控件不会继续进入 Tab 焦点顺序。

## 选中后调整对象

单击节点后，检查器显示对象标识，并将控件分为**标签、尺寸、位置**；连线按**标签、线条、连接**分组。面板在选中期间保持显示。修改**宽度、深度、高度**或相对**偏移 X/Y/Z**，
停止输入 300 毫秒后自动更新，按 Enter 或离开已修改的字段可立即提交；直接拖动节点则调整其画布位置。单击连线后可编辑线宽及**起点 → 终点**，
鼠标移开后可用的线段手柄仍会保留，拖动手柄即可调整走线。**更多设置**打开完整属性编辑器。
成功的修改支持撤销／重做，并保留源码注释。更新过程中继续输入不会被旧结果覆盖；失败时保留字段内容，可重试或取消，图形保留上次成功结果。导出会等待属性更新，无效输入不会被静默忽略。

尺寸与偏移使用投影前的**图表单位**，不等于屏幕像素；线宽使用 **SVG px**，随视图缩放。**等比：开**让宽、深、高按比例一起变化，作为一次可撤销操作；默认关闭。完整属性弹窗仍保留**更新**按钮，用于一次提交多个属性或造型。

拖动空白画布即可平移；**Shift＋拖动**框选并追加节点，**Shift＋单击**增删单个选择。
按住**空格**或 **Alt**，或使用鼠标中键，可以从节点或连线上开始平移。
平移会保留当前选择；单击空白处或按 **Escape** 清除选择。滚轮用于缩放。


## 保留自动构图的项目模式

```bash
isotopo design architecture.yaml out
isotopo serve out/project.isotopo.json
```

也可以打开之前导出的 `.isotopo.json`。项目文件同时保存原始架构描述和布局状态；源码编辑器只显示架构，拖动节点把位置和锁写入独立状态，不会把其他节点固化成手写坐标。撤销、重做和重新打开会恢复对应的源码与位置。新增和复制节点继续使用自动排布与统一的节点比例。

“重新构图”会重新安排未锁定节点；明确写在源码里的位置和已有锁仍然有效。俯视/等距切换只改变预览。“项目”下载源码与状态，“Source”只下载架构描述。无效源码或尚未渲染的新修改会暂停 SVG、PNG 和项目导出，避免误交付旧图。

项目自动保存会在渲染成功后将源码和状态一起原子写入；错误源码保留在编辑器中，不覆盖上一份可用项目。YAML 支持完整画布操作；JSON/D2 可编辑源码和预览，不保证每个 YAML 编辑操作都支持它们。

对于已保存、且明确使用模型造型的项目，日常编辑沿用现有构图，并对新增或尺寸变化的节点进行局部排布检查，不会每次都遍历整图布局候选。需要整体调整时使用“重新构图”。每次局部编辑仍会完整渲染并检查结果；没有新增视觉缺陷时保留已有模型构图，否则继续局部排布修复。普通节点的默认布局和样式保持不变。

选择面板显示“更新中…”期间，正在等待通过检查的新图。画布平移和拖动预览直接响应鼠标；更大的项目、新增碰撞和“重新构图”可能比简单属性编辑耗时更长。关闭页面前，确认渲染与保存状态均已完成。

## 节点造型

如果模型无法渲染（例如几何超出渲染计算预算），Studio 会拒绝这次更新，并指出失败节点及原因；不会接受节点缺失的部分图。

在本地 Studio 中双击节点，打开「节点造型」。选择内置造型，或导入不超过 8 MiB 的静态 GLB 模型，再按「更新」。造型与其他属性修改一次提交；无效模型不会覆盖原图。

模型资源嵌入图表源码，随项目一起保存。已保存的模型可离线重开和渲染，撤销、重做会恢复对应造型。「恢复基础形状」保留可复用的资源，避免删除其他节点正在使用的模型。标签和连线仍是独立的图表元素。造型编辑支持 YAML、JSON 和 D2 的实体节点；容器继续使用原有分组外观。D2 的详情面板只提供造型操作，标签和关系仍在源码编辑器中修改。D2 资源保存在文件开头的注释中，原有架构语句保持不变；复制完整源码时应保留该注释。其他 D2 工具会忽略资源并显示基础形状。

需要定制造型时，使用「描述自定义造型」，把要求复制给已连接 iso-topology 的 Agent。Agent 通过 `iso_node_appearance` 处理建模过程；这个文本框本身不会调用 AI 服务。用户无需安装或学习另一个建模工具。

新生成的造型会把建模方案与原始描述一起保存在资源里。Agent 可通过 `iso_node_appearance` 的 `inspect` 操作读取已有方案、当前节点、所属分组和相邻节点，再继续设计。导入的 GLB 和旧项目没有方案也能正常使用。打开、读取和渲染已保存的项目不会重新生成模型；普通节点只有在明确应用模型后才改变外观。

可选的浏览器编辑器可从源码在本地构建，见[本地运行说明](/zh/guides/local-browser-build)。

也可以通过命令行离线应用预设：

```bash
isotopo appearance list
isotopo appearance apply --node api --preset gateway --output styled.yaml architecture.yaml
isotopo design styled.yaml out
```

导入模型必须自带几何和不透明材质；外部资源、纹理、透明材质和动画会被拒绝。模型主体在 SVG 内使用栅格图像，标签和连线仍为矢量。

## 自动保存

直接 serve 普通源码文件时，可解析的非空编辑会自动保存到绑定文件。Auto render 控制自动渲染，不控制保存。源码能解析不代表没有校验问题；图可能显示最后一次成功渲染的结果。

修改前保留副本或 Git 版本。外部 Agent 修改文件后，Studio 会在本地内容已同步时读取更新。避免两个写入者同时修改；这不是实时协同合并系统。

## 拖拽与布局

直接编辑普通源码文件时，拖动自动布局中的节点可能将相关布局固化为显式坐标，以保持手工位置。撤销可恢复前一份源码；也可从 Git 恢复布局声明。后续新增节点不一定继续触发原来的自动排布。

悬停节点可查看端口，从一个端口拖到另一个端口即可创建连接。等距视图支持拖动可辨识的连线段；俯视图暂不支持线段拖动。

## 编辑和导出

双击或右键打开属性；修改标签、图标、颜色或尺寸。渲染失败时检查问题面板，不要把最后一次成功图像误当成当前源码结果。

SVG 是静态交付物，PNG 是浏览器光栅化结果，Source 下载当前格式的源码。直接打开导出的 HTML 是静态预览；需要服务器才能继续实时编辑。

[常见问题](/zh/guides/troubleshooting)

## 通过光标判断接下来会改什么

| 光标 | 操作 |
|---|---|
| 张开的手 `grab` | 拖动画布 |
| 四向箭头 `move` 和轮廓 | 移动所选对象 |
| 握住的手 `grabbing` | 正在拖动 |

## 从图到文件

| 位置 | 作用 |
|---|---|
| 画布 | 选择部件并查看路径 |
| 编辑器 | 检查图源并修改字段 |
| 渲染 | 生成当前预览 |
| 视图切换 | 对照等距图与俯视图 |
| 状态 | 分别确认渲染和保存结果 |
| 问题 | 查看位置与建议 |
| 导出 | 保存图纸或工程 |
| 节点目录 | 查看单独的组件 |

## 在命令行复用节点外观

以下命令使用已有图源。运行前把示例 ID 和输入文件换成目标工程中的值。

```bash
isotopo appearance apply --node api --assembly appearance.json --output styled.yaml architecture.yaml
isotopo design --width 960 styled.yaml out
isotopo studio out/project.isotopo.json
```

## 本地工具如何连接 Studio

| 方法与路径 | 作用 |
|---|---|
| `GET /` | 从磁盘打开工作台 |
| `GET /topology.svg` | 当前图纸 |
| `GET /nodes/_index.html` | 独立节点目录 |
| `POST /api/render` | 预览提交的图源 |
| `POST /api/move` | 修改节点偏移或边的路径 |
| `POST /api/fields` | 读取目标的可编辑字段 |
| `POST /api/edit` | 修改字段 |
| `POST /api/op` | 分组、复制、增删或重新归属 |
| `GET /api/ping` | 确认服务响应 |

查看[完整请求参数、工程模式与版本冲突处理](/zh/reference/http)。

[English](/guides/studio)

<link rel="alternate" hrefLang="en" href="https://iso-topology.beauty/guides/studio" />
<link rel="alternate" hrefLang="zh" href="https://iso-topology.beauty/zh/guides/studio" />

## 识别保存状态

页头把文件保存与渲染结果分开显示。“已保存到本地”表示绑定源码已同步；
“有未保存的修改”和“保存中…”表示写入尚未完成。“未保存”表示写入失败或源码被服务器拒绝，
悬停可查看原因。渲染成功不等于保存成功；静态预览和渲染器离线也有独立提示。

首次在桌面打开时显示检查器，之后记住是否展开；窄屏下检查器位于画布下方。
帮助与属性弹窗支持 Tab、Shift+Tab 和 Escape，关闭后焦点返回原来的操作入口。

## 演示一次请求

选中连线后可以[制作路径动效](/zh/guides/animate-a-path)。试着让某一步多停半秒，切换投影看端口，再把编排和工程一起带走。

[手里只有 D2、Mermaid、draw.io 或一张图片？按文件选编辑方式。](/zh/articles/edit-architecture-diagrams-with-ai#先看看手里的文件)

手里有 Jaeger 导出的文件？[把调用链作为副本打开](/zh/integrations/jaeger)，保留原来的图。
