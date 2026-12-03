---
title: "\u5b89\u88c5\u4e0e\u7248\u672c\u9009\u62e9"
sidebarTitle: "\u5b89\u88c5\u4e0e\u7248\u672c"
description: "\u5b89\u88c5\u672c\u5730 CLI \u548c MCP \u670d\u52a1\uff0c\u914d\u7f6e Go \u4e8c\u8fdb\u5236\u8def\u5f84\uff0c\u7406\u89e3 main \u4e0e\u6807\u7b7e\u7248\u672c\u3002"
---

构建工具需要 Go 1.25 或更高版本。核心 SVG 渲染不需要浏览器；Studio 需要浏览器，PNG 快照需要外部光栅化工具。

## 升级到 v0.17.0

v0.17.0 起，Go 模块路径统一为 `github.com/NexusFox88/iso-topology`。
已有 Go 项目需要更新 import 和 `go.mod` 中的模块前缀，包括 `/iso25d`、
`/yamledit` 等子包，然后执行 `go mod tidy` 和项目测试。CLI 与 MCP 服务
按本页命令重新安装。包名、导出 API、命令名和图源格式保持不变；历史标签
保留各自发布时的模块身份。

## 无 Go 环境：预编译工具

[GitHub Releases](https://github.com/NexusFox88/iso-topology/releases) 提供 macOS、Linux、Windows 的 amd64 / arm64 压缩包，每包包含 CLI `isotopo` 和 MCP 服务 `isotopo-mcp`。下载符合系统与架构的文件，并对照同一版本的 `checksums.txt` 校验 SHA-256 后解压。将解压目录加入 PATH，或在客户端配置中使用可执行文件的绝对路径。

例如已验证的 `v0.16.0` Apple Silicon 文件为 `isotopo_0.16.0_darwin_arm64.tar.gz`。预编译版无需 Go；版本能力对应标签，可能落后于 main 文档。详见[校验与首次渲染命令](/getting-started/01-install#prebuilt-cli-and-mcp-server-no-go-required)。

## 从当前源码安装

```bash
go install github.com/NexusFox88/iso-topology/cmd/isotopo@main
go install github.com/NexusFox88/iso-topology/cmd/isotopo-mcp@main
```

文档对应 main；`@latest` 对应最新标签版本。需要可复现构建时，固定已验证的标签或提交。源码与发行版统一在 [NexusFox88/iso-topology](https://github.com/NexusFox88/iso-topology) 维护。

## 查找命令安装位置

```bash
go env GOBIN GOPATH
```

GOBIN 非空时使用它；否则使用 GOPATH 下的 `bin`。将该目录加入系统 PATH。macOS/Linux 使用对应 shell 配置；Windows 在环境变量设置中加入目录，并重新打开终端。

```bash
isotopo capabilities
```

命令输出 JSON 即说明 CLI 可启动。capabilities 的 version 是能力契约版本，不等于发行标签。

## 从源码构建

```bash
git clone https://github.com/NexusFox88/iso-topology
cd iso-topology
git rev-parse HEAD
go build -o isotopo ./cmd/isotopo
```

Windows 可使用 `go build -o isotopo.exe ./cmd/isotopo`。记录提交以复现后续结果。

[AI 快速开始](/zh/getting-started/00-onboarding) · [CLI 快速开始](/zh/quickstart) · [完整安装参考（英文）](/getting-started/01-install)

[English](/getting-started/01-install)

<link rel="alternate" hrefLang="en" href="https://iso-topology.mintlify.site/getting-started/01-install" />
<link rel="alternate" hrefLang="zh" href="https://iso-topology.mintlify.site/zh/getting-started/01-install" />
