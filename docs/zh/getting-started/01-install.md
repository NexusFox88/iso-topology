---
title: "\u5b89\u88c5\u4e0e\u7248\u672c\u9009\u62e9"
sidebarTitle: "\u5b89\u88c5\u4e0e\u7248\u672c"
description: "\u5b89\u88c5\u672c\u5730 CLI \u548c MCP \u670d\u52a1\uff0c\u914d\u7f6e Go \u4e8c\u8fdb\u5236\u8def\u5f84\uff0c\u7406\u89e3 main \u4e0e\u6807\u7b7e\u7248\u672c\u3002"
---

只想在编辑器里画图？[安装 VS Code 扩展](https://marketplace.visualstudio.com/items?itemName=NexusFox88.iso-topology)，[画第一条连线](/zh/integrations/vscode)，或[用 Cursor 打开工程](/zh/integrations/cursor)。扩展自带渲染器。下文介绍终端和 Agent 如何调用本地工具。

{/* distribution:start */}
## 安装稳定版 — v0.31.0

无需 Go 或模型 API Key。选择与你当前工作流匹配的入口。

| 入口 | 方式 |
| --- | --- |
| 本地 Studio / CLI | 使用下面的原生安装器 |
| Node / npx | 使用下面的 latest npm 包 |
| Agent | [MCP + Skill](/zh/agent/MCP) |
| 应用集成 | Go 库见下文，另有 [Node.js、React 和 Vue SDK 预览版](https://github.com/NexusFox88/iso-topology/tree/main/integrations/sdk) |

### macOS / Linux

```bash
curl -fsSL https://github.com/NexusFox88/iso-topology/releases/latest/download/install.sh -o install-isotopo.sh
sh install-isotopo.sh
export PATH="$HOME/.local/bin:$PATH"
isotopo doctor
isotopo studio
```

安装器识别 CPU，校验发行包 SHA-256，将两个可执行文件安装到用户目录；不会执行 sudo 或修改 shell 配置。可用 `--dir` 选择目录、`--version` 固定其他稳定版本。

### Windows PowerShell

```powershell
Invoke-WebRequest https://github.com/NexusFox88/iso-topology/releases/latest/download/install.ps1 -OutFile install-isotopo.ps1
./install-isotopo.ps1
$env:Path = "$env:LOCALAPPDATA\iso-topology\bin;$env:Path"
isotopo doctor
isotopo studio
```

也可使用 `-InstallDir` 和 `-Version`。若本机策略不允许运行下载脚本，请使用下方预编译包手动安装。

### Node / npm

已有 Node 20+ 和系统 tar 时，在终端安装；没有 Node 时使用上方原生安装器即可。

```bash
npm install -g @nexusfox88/iso-topology@latest
isotopo doctor
isotopo studio
```

这会提供 `isotopo` 和 `isotopo-mcp` 命令。若找不到命令，将 npm 全局可执行目录加入 PATH；也可使用下面的 npx 方式，无需全局安装权限。

### Node / npx

需要 Node 20+ 和系统 tar。此 npm 包提供 CLI/MCP 启动器，不是前端渲染 SDK。

```bash
npx --yes --package=@nexusfox88/iso-topology@latest isotopo studio
```

首次运行下载同版本原生引擎，按包内固定的 SHA-256 校验；之后可离线复用缓存。无 postinstall 脚本。

将末尾的 `studio` 换成 `doctor` 可自检，换成 `render input.yaml out` 可出图。

MCP 客户端使用 `npx --yes @nexusfox88/iso-topology@latest`；包名的默认命令启动 MCP，Studio/CLI 使用上方明确的 `isotopo` 入口。

若 npm 注册表不可用，同一版本的发布包仍可安装：

[打开最新发布页下载 npm tarball 或原生安装器](https://github.com/NexusFox88/iso-topology/releases/latest).

### 开始编辑、升级和卸载

`isotopo studio` 只在当前目录不存在 `architecture.yaml` 时创建示例；已有文件不会被覆盖。`isotopo studio existing.yaml` 编辑指定文件。打开终端打印的 URL；有效编辑自动保存到源文件，Ctrl+C 停止服务。

升级：停止 Studio 后运行目标版本的安装器；npm 全局安装重新运行 `npm install -g @nexusfox88/iso-topology@latest`；npx 继续使用 `@latest`，重新运行 `isotopo setup <client>` 更新原生路径配置，或重启使用 npx 的 MCP 客户端以加载更新。卸载：npm 全局安装运行 `npm uninstall -g @nexusfox88/iso-topology`；原生安装删除安装目录中的 `isotopo` 和 `isotopo-mcp`（Windows 带 `.exe`）。npm 缓存引擎位于 `~/.cache/iso-topology`，可单独删除；架构文件不会删除。

### 手动下载

[下载 v0.31.0 的原生包、校验文件与 MCPB](https://github.com/NexusFox88/iso-topology/releases/tag/v0.31.0).

macOS / Linux / Windows 均提供 amd64 与 arm64；SVG 无额外渲染依赖，PNG 需要可选光栅化工具。
{/* distribution:end */}


构建工具需要 Go 1.25 或更高版本。核心 SVG 渲染不需要浏览器；Studio 需要浏览器，PNG 快照需要外部光栅化工具。

## 升级到 v0.17.0

v0.17.0 起，Go 模块路径统一为 `github.com/NexusFox88/iso-topology`。
已有 Go 项目需要更新 import 和 `go.mod` 中的模块前缀，包括 `/iso25d`、
`/yamledit` 等子包，然后执行 `go mod tidy` 和项目测试。CLI 与 MCP 服务
按本页命令重新安装。包名、导出 API、命令名和图源格式保持不变；历史标签
保留各自发布时的模块身份。

## 无 Go 环境：预编译工具

[GitHub Releases](https://github.com/NexusFox88/iso-topology/releases) 提供 macOS、Linux、Windows 的 amd64 / arm64 压缩包，每包包含 CLI `isotopo` 和 MCP 服务 `isotopo-mcp`。下载符合系统与架构的文件，并对照同一版本的 `checksums.txt` 校验 SHA-256 后解压。将解压目录加入 PATH，或在客户端配置中使用可执行文件的绝对路径。

预编译版无需 Go；请使用上方稳定版入口，下载对应系统与 CPU 的包，并按同一发行版的 checksums.txt 校验。

## 从当前源码安装

```bash
go install github.com/NexusFox88/iso-topology/cmd/isotopo@latest
go install github.com/NexusFox88/iso-topology/cmd/isotopo-mcp@latest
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

[用 Agent 画图](/zh/quickstart) · [手动编辑](/zh/guides/manual-quickstart) · [命令行出图](/zh/guides/cli-quickstart) · [完整安装参考（英文）](/getting-started/01-install)

[English](/getting-started/01-install)

<link rel="alternate" hrefLang="en" href="https://iso-topology.beauty/getting-started/01-install" />
<link rel="alternate" hrefLang="zh" href="https://iso-topology.beauty/zh/getting-started/01-install" />
