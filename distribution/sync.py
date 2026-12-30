#!/usr/bin/env python3
"""Regenerate versioned onboarding blocks from one release configuration."""
import argparse,json,pathlib,re
p=argparse.ArgumentParser();p.add_argument('--check',action='store_true');a=p.parse_args()
root=pathlib.Path(__file__).resolve().parent.parent
cfg=json.loads((root/'distribution/release.json').read_text(encoding='utf-8'));v=cfg['version']
assert re.fullmatch(r'\d+\.\d+\.\d+',v)
base=f'https://github.com/NexusFox88/iso-topology/releases/download/v{v}'
npm_spec=cfg['npmName']+'@latest'
latest='https://github.com/NexusFox88/iso-topology/releases/latest/download'
start='{/* distribution:start */}';end='{/* distribution:end */}'
failed=[]
def write(file,text):
 path=root/file;old=path.read_text(encoding='utf-8')
 if old!=text:
  if a.check: failed.append(file)
  else:path.write_text(text,encoding='utf-8')
def block(file,text):
 path=root/file;s=path.read_text(encoding='utf-8');assert start in s and end in s,file
 write(file,s[:s.index(start)]+start+'\n'+text.rstrip()+'\n'+s[s.index(end):])
for file in ['scripts/install.sh','scripts/install.ps1']:
 s=(root/file).read_text(encoding='utf-8');s=re.sub(r"'\d+\.\d+\.\d+'(,? # release-version)","'"+v+"'"+r'\1',s);write(file,s)
pkg=json.loads((root/'distribution/npm/package.json').read_text(encoding='utf-8'));pkg.update(name=cfg['npmName'],version=v)
write('distribution/npm/package.json',json.dumps(pkg,indent=2)+'\n')
for lang,file in [('en','docs/getting-started/01-install.md'),('zh','docs/zh/getting-started/01-install.md')]:
 zh=lang=='zh'
 block(file,f'''## {'安装稳定版' if zh else 'Install the stable release'} — v{v}

{'无需 Go 或模型 API Key。选择与你当前工作流匹配的入口。' if zh else 'No Go toolchain or model API key is required. Choose the entry point for your workflow.'}

| {'入口 | 方式' if zh else 'Entry point | Method'} |
| --- | --- |
| {'本地 Studio / CLI' if zh else 'Local Studio / CLI'} | {'使用下面的原生安装器' if zh else 'Use the native installer below'} |
| Node / npx | {'使用下面的 latest npm 包' if zh else 'Use the latest npm package below'} |
| Agent | [MCP + Skill]({'/zh' if zh else ''}/agent/MCP) |
| {'应用集成' if zh else 'Application integration'} | {'Go 库见下文，另有 [Node.js、React 和 Vue SDK 预览版](https://github.com/NexusFox88/iso-topology/tree/main/integrations/sdk)' if zh else 'Go library below and [SDK preview for Node.js, React and Vue](https://github.com/NexusFox88/iso-topology/tree/main/integrations/sdk)'} |

### macOS / Linux

```bash
curl -fsSL {latest}/install.sh -o install-isotopo.sh
sh install-isotopo.sh
export PATH="$HOME/.local/bin:$PATH"
isotopo doctor
isotopo studio
```

{'安装器识别 CPU，校验发行包 SHA-256，将两个可执行文件安装到用户目录；不会执行 sudo 或修改 shell 配置。可用 `--dir` 选择目录、`--version` 固定其他稳定版本。' if zh else 'The installer detects your CPU, verifies the archive SHA-256, and installs both executables into your user directory. It does not use sudo or edit your shell profile. Use `--dir` for a different directory or `--version` for another stable release.'}

### Windows PowerShell

```powershell
Invoke-WebRequest {latest}/install.ps1 -OutFile install-isotopo.ps1
./install-isotopo.ps1
$env:Path = "$env:LOCALAPPDATA\\iso-topology\\bin;$env:Path"
isotopo doctor
isotopo studio
```

{'也可使用 `-InstallDir` 和 `-Version`。若本机策略不允许运行下载脚本，请使用下方预编译包手动安装。' if zh else 'Use `-InstallDir` and `-Version` to customize. If your local policy blocks downloaded scripts, use the manual release archive below.'}

### Node / npm

{'已有 Node 20+ 和系统 tar 时，在终端安装；没有 Node 时使用上方原生安装器即可。' if zh else 'With Node 20+ and system tar already available, install in your terminal. Otherwise use the native installer above.'}

```bash
npm install -g {npm_spec}
isotopo doctor
isotopo studio
```

{'这会提供 `isotopo` 和 `isotopo-mcp` 命令。若找不到命令，将 npm 全局可执行目录加入 PATH；也可使用下面的 npx 方式，无需全局安装权限。' if zh else 'This provides isotopo and isotopo-mcp commands. If they are not found, add the npm global executable directory to PATH, or use npx below without global installation permissions.'}

### Node / npx

{'需要 Node 20+ 和系统 tar。此 npm 包提供 CLI/MCP 启动器，不是前端渲染 SDK。' if zh else 'Requires Node 20+ and system tar. This npm package is a CLI/MCP launcher, not a frontend rendering SDK.'}

```bash
npx --yes --package={npm_spec} isotopo studio
```

{'首次运行下载同版本原生引擎，按包内固定的 SHA-256 校验；之后可离线复用缓存。无 postinstall 脚本。' if zh else 'The first run downloads the matching native engine and verifies SHA-256 values pinned in the package. Later runs reuse the verified cache, including offline. There is no postinstall script.'}

{'将末尾的 `studio` 换成 `doctor` 可自检，换成 `render input.yaml out` 可出图。' if zh else 'Replace `studio` with `doctor` to check the setup, or with `render input.yaml out` to render a diagram.'}

{'MCP 客户端使用 `npx --yes '+npm_spec+'`；包名的默认命令启动 MCP，Studio/CLI 使用上方明确的 `isotopo` 入口。' if zh else 'MCP clients use `npx --yes '+npm_spec+'`; the package default starts MCP. Studio/CLI use the explicit `isotopo` entry above.'}

{'若 npm 注册表不可用，同一版本的发布包仍可安装：' if zh else 'If the npm registry is unavailable, the same versioned release package remains available:'}

[{'打开最新发布页下载 npm tarball 或原生安装器' if zh else 'Open the latest release to download the npm tarball or native installer'}](https://github.com/NexusFox88/iso-topology/releases/latest).

### {'开始编辑、升级和卸载' if zh else 'Edit, upgrade and uninstall'}

{'`isotopo studio` 只在当前目录不存在 `architecture.yaml` 时创建示例；已有文件不会被覆盖。`isotopo studio existing.yaml` 编辑指定文件。打开终端打印的 URL；有效编辑自动保存到源文件，Ctrl+C 停止服务。' if zh else '`isotopo studio` creates a starter only when architecture.yaml does not exist in the current directory. Existing files are preserved. Use `isotopo studio existing.yaml` for your file. Open the URL printed in the terminal; accepted edits auto-save to source. Stop with Ctrl+C.'}

{'升级：停止 Studio 后运行目标版本的安装器；npm 全局安装重新运行 `npm install -g @nexusfox88/iso-topology@latest`；npx 继续使用 `@latest`，重新运行 `isotopo setup <client>` 更新原生路径配置，或重启使用 npx 的 MCP 客户端以加载更新。卸载：npm 全局安装运行 `npm uninstall -g @nexusfox88/iso-topology`；原生安装删除安装目录中的 `isotopo` 和 `isotopo-mcp`（Windows 带 `.exe`）。npm 缓存引擎位于 `~/.cache/iso-topology`，可单独删除；架构文件不会删除。' if zh else 'Upgrade: stop Studio and rerun the installer for the desired version; rerun `npm install -g @nexusfox88/iso-topology@latest` for a global npm install, or use `@latest` with npx; rerun `isotopo setup <client>` for native-path configurations, or restart npx-based MCP connections to load the update. Uninstall: for global npm run `npm uninstall -g @nexusfox88/iso-topology`; for native installation remove isotopo and isotopo-mcp from the install directory (.exe on Windows). The npm engine cache is ~/.cache/iso-topology and can be removed separately. Your diagram files are kept.'}

### {'手动下载' if zh else 'Manual download'}

[{'下载 v'+v+' 的原生包、校验文件与 MCPB' if zh else 'Download v'+v+' native archives, checksums and MCPB'}](https://github.com/NexusFox88/iso-topology/releases/tag/v{v}).

{'macOS / Linux / Windows 均提供 amd64 与 arm64；SVG 无额外渲染依赖，PNG 需要可选光栅化工具。' if zh else 'macOS, Linux and Windows each have amd64 and arm64 builds. SVG needs no extra renderer; PNG needs an optional rasterizer.'}
''')
block('docs/zh/agent/MCP.md',f'''[v{v} MCPB 包]({base}/iso-topology-mcp-{v}.mcpb) · [SHA-256]({base}/mcpb-checksums.txt) · [注册信息]({base}/server.json)''')
block('docs/agent/MCP.md',f'''## Install and check

Install both native executables using [Installation](/getting-started/01-install), then run:

```bash
isotopo setup --list
# No client assumption: print portable stdio MCP configuration
isotopo setup generic
```

`isotopo setup <client>` registers supported clients or prints their import configuration; see [all integrations](/agent/clients). Automatic registration runs `doctor` first to verify local launch, MCP initialization and required tool discovery. It does not invoke a model or spend API credits. After setup, start a new chat and check that the connected tools appear in your client.

### Node / npx without global installation

```bash
claude mcp add --scope project isotopo -- npx --yes {npm_spec}
codex mcp add isotopo -- npx --yes {npm_spec}
# Cline CLI (VS Code extension uses its MCP settings panel)
cline mcp install isotopo -- npx --yes {npm_spec}
```

Node 20+ and system tar are required. The first launch downloads the matching release and verifies pinned hashes; download messages go to stderr, leaving MCP stdout clean. Run the same package with `isotopo doctor` once before connecting a client with a short startup timeout.

For another local stdio client, merge this entry into its MCP configuration, preserving existing servers:

```json
{{
  "mcpServers": {{
    "isotopo": {{
      "command": "npx",
      "args": ["--yes", "{npm_spec}"]
    }}
  }}
}}
```

The configuration above follows `latest`. [Download a release-pinned configuration]({latest}/mcp-config.json) when reproducibility is required. On Windows, use `npx.cmd` if the host cannot resolve `npx`. If the host does not inherit your shell PATH, use the absolute path to that executable. This starts a local process; it is not a remote HTTP endpoint.

The package default starts the MCP server. Use `npx --yes --package={npm_spec} isotopo doctor` for a health check, or replace `doctor` with `studio` to open the editor. The [release tarball]({base}/iso-topology-{v}.tgz) and native setup remain available.

### Agent skill

```bash
npx --yes skills@latest add NexusFox88/iso-topology --skill draw-iso-diagram
```

Choose your client and installation scope in the installer. For a reproducible skill revision, install the complete `skills/draw-iso-diagram` directory from a chosen repository commit. Skill instructions can change independently of engine releases. The existing [copy/link installer](https://github.com/NexusFox88/iso-topology/blob/main/skills/README.md) remains available. The installer adds the complete skill folder, including its task references. The skill guides your agent through drawing, repository mapping, continued edits and Studio handoff. It reuses connected MCP tools or an installed CLI; if neither is available, its first-use instructions cover npm and native installation. Installing the skill itself does not install the renderer or configure MCP.

### MCPB desktop bundle

[v{v} MCPB bundle]({base}/iso-topology-mcp-{v}.mcpb) · [SHA-256]({base}/mcpb-checksums.txt) · [Registry metadata]({base}/server.json)

The bundle contains the same release's native stdio server for macOS, Linux and Windows on amd64/arm64. A compatible host supplies Node 18+. No Go toolchain or executable download at startup is required. Verify the bundle checksum before importing. Import the bundle through your host’s local-extension installer, then check that the tools appear in a new chat.
''')
# The step-by-step manual ships the installation matrix. Quickstart links to it.
for file in ['docs/guides/manual-quickstart.mdx', 'docs/zh/guides/manual-quickstart.mdx']:
 block(file,f'''<Tabs>
  <Tab title="Node / npm">
```bash
npm install -g {npm_spec}
isotopo doctor
```
  </Tab>
  <Tab title="macOS / Linux">
```bash
curl -fsSL {latest}/install.sh -o install-isotopo.sh
sh install-isotopo.sh
export PATH="$HOME/.local/bin:$PATH"
isotopo version
```
  </Tab>
  <Tab title="Windows PowerShell">
```powershell
Invoke-WebRequest {latest}/install.ps1 -OutFile install-isotopo.ps1
./install-isotopo.ps1
$env:Path = "$env:LOCALAPPDATA\\iso-topology\\bin;$env:Path"
isotopo version
```
  </Tab>
</Tabs>
''')
if failed:raise SystemExit('Distribution drift: '+', '.join(failed)+'; run python3 distribution/sync.py')
print('Distribution version and onboarding blocks synchronized:',v)
