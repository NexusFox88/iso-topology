---
title: "在本地运行浏览器编辑器"
sidebarTitle: "本地浏览器编辑器"
description: "从仓库构建浏览器编辑器，在本地端口运行并导出工程。"
---

日常绘图可以直接[打开原生 Studio](/zh/quickstart)。需要在本机测试浏览器版本时，准备 Git、Go 1.25 或更高版本、Python 3 和 POSIX Shell。可使用 macOS、Linux 或 WSL。首次下载依赖需要网络。

```bash
git clone https://github.com/NexusFox88/iso-topology.git
cd iso-topology
bash scripts/build-playground.sh
python3 -m http.server 8080 --bind 127.0.0.1 --directory dist/playground
```

访问 `http://localhost:8080`。保持终端运行，结束后按 Ctrl+C。浏览器版本支持不超过 40 个节点且不超过 2 MiB 的 YAML 场景，并支持工程导入和导出。编辑后要下载工程才能保存图源与布局，完整画布编辑请用原生 Studio。

## 修改节点外观

选择组件，展开 **Node appearance**，描述形状，点击 **Copy request for Agent**。检查请求中的节点与当前架构，再交给 Agent 生成设计，将结果导入画布。浏览器在本地工作线程里构建几何体。

首次使用会下载固定版本且经过完整性检查的建模运行时。更换组件或修改源文件会取消尚未完成的生成。无效设计或失败的渲染不会覆盖已接受的图。使用 **Use basic shape** 移除外观，可通过撤销恢复。导出工程后再打开，无需重新生成。
