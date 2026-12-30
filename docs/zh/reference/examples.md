---
title: "一张图，四种调用方式"
sidebarTitle: "可运行示例"
description: "从命令行生成图纸，通过 HTTP 预览，用 MCP 验证，再把渲染能力嵌入 Go 程序。"
---

在空目录中打开终端，确认能直接运行 `isotopo`。先按顺序运行前两节，之后可以按需选择接口。示例使用两个 D2 节点和一条有向连接。

## 校验并出图

```bash
printf 'api -> db\n' > scene.d2
isotopo validate scene.d2
isotopo render --projection top scene.d2 out
```

预期 `issues` 为空数组。打开 `out/topology.svg` 检查从 api 指向 db 的连线。打开 `out/topology.html` 查看可交互的图纸。

## 保存可编辑的基线

```bash
isotopo design scene.d2 plan
isotopo review plan/project.isotopo.json plan/project.isotopo.json --json
```

这里将工程与自身比较，`connections.preserved` 应为 1。修改后把第二个路径换成新工程，即可比较前后差异。

## 通过 HTTP 预览

在当前目录启动本地 Studio 服务，保持终端开启。

```bash
ISOTOPO_PORT=8731 isotopo serve scene.d2
```

在同一目录另开终端，使用 curl 发送文件。打开 `preview.json` 检查 `svg` 字段。此调用保留原文件，完成后按 Ctrl+C 停止服务。

```bash
curl -fsS --data-binary @scene.d2 \
  'http://127.0.0.1:8731/api/render?format=d2&projection=top' > preview.json
```

## 调用 MCP 工具

将 `isotopo-mcp` 加入 PATH。通过标准输入发送一条 JSON-RPC 请求，预期返回 `isError: false`。

```bash
printf '%s\n' '{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"iso_validate","arguments":{"format":"d2","dsl":"api -> db"}}}' | isotopo-mcp
```

## 用 Go 直接渲染

在另一个空目录将代码保存为 `main.go`。库会返回 SVG 文本、诊断和错误。诊断写入标准错误，避免混入 SVG 文件。

```go
package main

import (
    "fmt"
    "os"

    isotopo "github.com/NexusFox88/iso-topology"
)

func main() {
    svg, issues, err := isotopo.RenderSource("d2", []byte("api -> db"))
    for _, issue := range issues {
        fmt.Fprintln(os.Stderr, issue.Path, issue.Message)
    }
    if err != nil {
        fmt.Fprintln(os.Stderr, err)
        os.Exit(1)
    }
    fmt.Print(svg)
}
```

```bash
go mod init example.org/diagram
go get github.com/NexusFox88/iso-topology@latest
go run . > diagram.svg
```

打开 `diagram.svg` 查看结果。安装命令会下载最新发行版。在源码仓库内测试时可直接使用本地模块。
