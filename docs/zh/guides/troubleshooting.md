---
title: "\u5e38\u89c1\u95ee\u9898\u4e0e\u6392\u9519"
sidebarTitle: "\u5e38\u89c1\u95ee\u9898"
description: "\u89e3\u51b3\u547d\u4ee4\u627e\u4e0d\u5230\u3001\u7248\u672c\u4e0d\u4e00\u81f4\u3001\u5e03\u5c40\u906e\u6321\u3001\u81ea\u52a8\u4fdd\u5b58\u548c\u5bfc\u51fa\u5931\u8d25\u3002"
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

## 仍然失败时

提供工具构建版本或提交、输入格式、最小可复现源码、完整错误和操作步骤。去除敏感信息后再提交问题。

[完整排错（英文）](/guides/troubleshooting) · [Studio 行为](/zh/guides/studio) · [CLI 参考（英文）](/reference/cli)

[English](/guides/troubleshooting)

<link rel="alternate" hrefLang="en" href="https://iso-topology.mintlify.site/guides/troubleshooting" />
<link rel="alternate" hrefLang="zh" href="https://iso-topology.mintlify.site/zh/guides/troubleshooting" />
