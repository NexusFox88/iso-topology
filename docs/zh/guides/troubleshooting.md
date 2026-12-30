---
title: "常见问题与排错"
sidebarTitle: "常见问题"
description: "解决命令找不到、版本不一致、布局遮挡、自动保存和导出失败。"
---

先确认症状，再检查对应步骤。每次修复后重新运行相关命令，并检查实际输出。

| 问题 | 检查与处理 |
| --- | --- |
| 找不到 isotopo | 用 `go env GOBIN GOPATH` 找到安装目录，加入 PATH。 |
| MCP 找不到服务 | 使用可执行文件绝对路径，重新加载客户端，检查 MCP 日志。 |
| latest 缺少文档功能 | 文档跟随 main，标签可能落后；安装并固定合适版本。 |
| repair 拒绝输入 | 源码修复只支持 YAML。 |
| 图为空或渲染失败 | 检查 nodes/parts，运行 validate，先修复 error。 |
| 节点或文字重叠 | 增大布局间距、缩短标签或改变路径；检查 evaluate 和实际图像。 |
| 拖动后不自动排版 | 相关布局已固化为坐标；撤销或恢复原布局声明。 |
| 文件不经点击就变化 | serve 自动保存非空可解析编辑；修改前保留版本。 |
| SVG 成功而 PNG 失败 | CLI 快照还需要外部光栅化工具；查看错误信息。 |
| 导出图不能继续拖拽 | SVG 是静态图；用源文件启动 Studio。 |

## 哪些结果算成功？

validate 的退出码 0 表示无问题，2 表示警告，3 表示错误。render 的警告不一定导致非零退出码。分别阅读命令契约，不要只根据文件存在判断发布就绪。

## 从终端定位故障

如果用 Go 安装，检查二进制所在目录是否已加入 PATH。下面的设置适用于默认 Go 安装目录的 POSIX 终端。

```bash
go install github.com/NexusFox88/iso-topology/cmd/isotopo@latest
```

```bash
export PATH="$HOME/go/bin:$PATH"
```

### D2 形状和布局

```d2
icon_node: My Service { shape: image; icon: "https://example.com/icon.svg" }
```

```bash
isotopo render --layout elk scene.d2 ./out
```

### 校验结果中的路径

```json
{"path": "nodes.scene.parts[0].shape", "message": "unknown shape \"cilinder\"", "suggest": "cylinder"}
```

先定位报错节点，再查它所在的分组。D2 中的嵌套节点需要完整路径。

```d2
cluster: Cluster { api: API }
edge -> api          # ❌ no top-level `api`
edge -> cluster.api  # ✅
```

| 现象 | 先确认 | 调整方法 |
|---|---|---|
| 同组节点重叠 | 手工偏移过小 | 尝试行布局 |
| 连线没有落在预期的面 | 使用了默认锚点 | 显式指定 `api.right-mid` |
| 只看到一层 | 数量小于等于 1 | 设为 `count: 3, gap: 10` |
| 标注消失 | 锚点 ID 无法解析 | 运行校验并检查建议 |
| 网格消失 | 画布没有网格 | 使用 `canvas: {grid: iso}` |

### 使用 Go 模块

以下内容是 `go.mod` 配置示意，版本号要替换为项目采用的发行版本。

```go.mod
require github.com/NexusFox88/iso-topology v0.17.0
```

## 仍然失败时

提供工具构建版本或提交、输入格式、最小可复现源码、完整错误和操作步骤。去除敏感信息后再提交问题。

[Studio 行为](/zh/guides/studio) · [CLI 参考](/zh/reference/cli)

[English](/guides/troubleshooting)

<link rel="alternate" hrefLang="en" href="https://iso-topology.beauty/guides/troubleshooting" />
<link rel="alternate" hrefLang="zh" href="https://iso-topology.beauty/zh/guides/troubleshooting" />
