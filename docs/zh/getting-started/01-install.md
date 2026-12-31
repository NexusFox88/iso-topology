---
title: "安装与版本选择"
sidebarTitle: "安装与版本"
description: "安装本地 CLI 和 MCP 服务，配置 Go 二进制路径，理解 main 与标签版本。"
---

新配置默认开启使用统计。可在首次使用前设置 `ISOTOPO_TELEMETRY=0`，或运行 `isotopo telemetry disable` 持久关闭。 [查看隐私设置](/zh/privacy)

只想在编辑器里画图？[安装 VS Code 扩展](https://marketplace.visualstudio.com/items?itemName=NexusFox88.iso-topology)，[画第一条连线](/zh/integrations/vscode)，或[用 Cursor 打开工程](/zh/integrations/cursor)。扩展自带渲染器。下文介绍终端和 Agent 如何调用本地工具。

{/* distribution:start */}
## 安装稳定版 — v0.34.0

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

[下载 v0.34.0 的原生包、校验文件与 MCPB](https://github.com/NexusFox88/iso-topology/releases/tag/v0.34.0).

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

## 使用 Go 安装

先安装 Go 1.25 或更高版本。以下命令安装最新发行版的 CLI。

```bash
go install github.com/NexusFox88/iso-topology/cmd/isotopo@latest
```

在 macOS 或 Linux 中将默认目录加入 PATH。

```bash
export PATH="$HOME/go/bin:$PATH"
isotopo capabilities
```

Windows PowerShell 使用下列写法。自定义过 GOBIN 时，先用 `go env GOBIN GOPATH` 确认目录。

```powershell
$env:Path += ";$HOME\go\bin"
isotopo capabilities
```

## 从源码构建与测试

```bash
git clone https://github.com/NexusFox88/iso-topology
cd iso-topology
go build -o isotopo ./cmd/isotopo
./isotopo render samples/topology/microservice/input.d2 ./out
```

```bash
go test ./...
```

## 在 Go 应用中使用

在已有模块目录加入依赖。

```bash
go get github.com/NexusFox88/iso-topology@latest
```

下面是函数片段，完整程序见[四种接口的运行示例](/zh/reference/examples)。

```go
import isotopo "github.com/NexusFox88/iso-topology"

func renderScene(yamlBytes []byte) (string, error) {
    doc, err := isotopo.Parse(yamlBytes)
    if err != nil {
        return "", err
    }
    return isotopo.RenderWithCanvas(
        doc.Scene(),
        doc.Theme,
        doc.Canvas,
        doc.Annotations,
    ), nil
}
```

只有在调试本地 D2 副本时才需要在 `go.mod` 里覆盖模块路径。

```go.mod
// uncomment in go.mod
replace oss.terrastruct.com/d2 => ../path/to/d2/repo
```

## 确认调用的是正确版本

运行 `isotopo version` 和 `isotopo doctor`。装过多个版本时，用 `command -v isotopo` 或 PowerShell 的 `Get-Command isotopo` 检查实际路径。下列检查还需要 jq。

```bash
# Quick "everything is wired" check
isotopo capabilities | jq '{version, shapes: (.shapes | length)}'

# Round-trip render
echo 'a -> b -> c' > /tmp/test.d2
isotopo render /tmp/test.d2 /tmp/test-out
ls /tmp/test-out
# topology.svg, topology.html, topology.d2, nodes/
```

## 卸载 Go 安装的 CLI

先检查 `go env GOBIN`。如果输出为空，请使用默认 Go 安装目录并核对实际文件。仅删除确认由你安装的可执行文件。

```bash
bin="$(go env GOBIN)"
if [ -z "$bin" ]; then bin="$(go env GOPATH)/bin"; fi
ls -l "$bin/isotopo"
rm -i "$bin/isotopo"
```

[快速开始](/zh/quickstart) · [命令行出图](/zh/guides/cli-quickstart) · [手动编辑](/zh/guides/manual-quickstart)

[English](/getting-started/01-install)

<link rel="alternate" hrefLang="en" href="https://iso-topology.beauty/getting-started/01-install" />
<link rel="alternate" hrefLang="zh" href="https://iso-topology.beauty/zh/getting-started/01-install" />
