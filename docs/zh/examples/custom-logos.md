---
title: "用自己的 Logo 画一张物流架构图"
sidebarTitle: "自定义 Logo 与离线交付"
description: "让 Agent 读取本地 SVG，在 Studio 换上正式标志，再把一份可继续编辑的项目交给没有原图的同事。"
mode: "wide"
---

调度中心刚换了 Logo。你手里有架构图和品牌素材，同事的离线电脑上装了 iso-topology。要把哪些文件发给他？

把 [Kite 可编辑项目](/assets/kite/kite.isotopo.json) 给他就够了。7 个图标都在文件里。想先试自己的 Logo，可以直接在 [Studio](/zh/guides/studio) 双击黄绿色的调度中心，选 **图标与文字 → 替换…**。

![订单和仓库扫码汇入中央的 Kite Hub，再派车、写入运单库。车队向右侧的追踪服务上报位置。](/assets/kite/kite.svg)

[看 34 秒录屏](#在-studio-换上正式标志) · [放大查看 SVG](/assets/kite/kite.svg) · [下载 PNG](/assets/kite/kite.png) · [精修前的项目](/assets/kite/draft.isotopo.json) · [English](/examples/custom-logos)

## 让 Agent 读取品牌目录

Kite 是一家虚构的物流公司。顾客下单后，订单经 **Store → Orders** 进入调度中心。包裹到仓后，**Depot** 才会发来第一次扫码记录。排查「有订单，没揽收」时，就要分开看这两条线。

下载并解压 [Kite 练习包](https://nexusfox88.github.io/iso-topology/files/f83762963eab1d70b0919be77a55a912257e21f701eb0680d75f2e92c0ac8181/kite-v1.zip)。要从头画，可以只把 `brief.md` 和 `brand/` 交给编程 Agent。目录里有 8 份原创 SVG，第一版用其中 7 份，留一份给设计师定稿。

```text wrap
读 brief.md，列出 ./brand/ 里的 SVG。用 iso-topology 画出需求里的六条连接。按文件名匹配服务，Dispatch 先用 dispatch.svg，留下 kite.svg 让我手动换。

把 SVG 数据内嵌到各自的节点，保存 draft.isotopo.json 和 draft.svg。检查紫色底板上的白色图标是否清楚，然后用 Studio 打开项目。
```

想得到和上图相同的构图，可以先[安装 iso-topology](/zh/getting-started/01-install)，在解压目录用 Python 3 运行随包脚本。

```bash
python3 embed.py
isotopo design kite.yaml draft
isotopo studio draft/project.isotopo.json
```

脚本按 `network.yaml` 中的路径读取 SVG，把图像数据写入 `kite.yaml`。如果只写 `./brand/orders.svg` 这样的相对路径，换电脑后仍要带上原图。建议使用自包含的 SVG，交付前也请确认素材可以分享，拿到项目的人能提取其中的图片。

## 在 Studio 换上正式标志

打开终端打印的本地地址。也可以直接下载[精修前的项目](/assets/kite/draft.isotopo.json)，复制一份，在副本所在目录运行 `isotopo studio draft.isotopo.json`。Studio 会把修改写回当前打开的文件。

1. 点「适应窗口」，双击 **Dispatch**，打开 **图标与文字**。
2. 把标签改成 **Kite Hub**。下滑到 **图标**，点击 **替换…**，选择 `brand/kite.svg`。
3. 点击 **更新**，等自动保存完成。中心的箭头换成了三片式风筝标志，原来的六条连接都保留下来。

<video data-caption-zh="https://nexusfox88.github.io/iso-topology/files/55b0cc3cea16f8d46b96ece80a8a119734c0ae7bb744e754bbe48c494fd108c2/zh.vtt" data-caption-en="https://nexusfox88.github.io/iso-topology/files/18a9fecb609475f16d287da1de5f2d391a960a6df134842958a09f316118fbba/en.vtt" controls playsInline preload="none" width="100%" crossOrigin="anonymous" poster="/assets/kite/brand-folder.png" aria-label="本地 SVG 素材、Studio 换标与离线重开">
<source src="/assets/kite/walkthrough.mp4" type="video/mp4" />
<track kind="captions" src="https://nexusfox88.github.io/iso-topology/files/55b0cc3cea16f8d46b96ece80a8a119734c0ae7bb744e754bbe48c494fd108c2/zh.vtt" srcLang="zh" label="中文" />
<track kind="captions" src="https://nexusfox88.github.io/iso-topology/files/18a9fecb609475f16d287da1de5f2d391a960a6df134842958a09f316118fbba/en.vtt" srcLang="en" label="English" />
</video>

这段无声录屏从 Codex 编写的图源开始，前 9 秒重放素材读取和生成命令，随后用浏览器自动操作 Studio 演示换标。第 25 秒起禁止渲染进程联网和读取品牌目录。离线导出的 SVG 与定稿逐字节一致。[下载 MP4](/assets/kite/walkthrough.mp4)。

## 同事只拿到一个文件

把 Studio 刚保存的项目单独复制到空目录，命名为 `kite.isotopo.json`。在已经安装 CLI 的电脑上断开网络，进入该目录运行下面两条命令。

```bash
isotopo design kite.isotopo.json review
isotopo studio kite.isotopo.json
```

打开 `review/topology.svg`，看中央的风筝、左下的仓库条码和最右侧的定位标志是否都在。再到 Studio 里给 Fleet 改个名字，保存后刷新。需要继续改图的同事拿项目文件，看图的同事拿导出的 SVG。

[回到 Gallery](/gallery) · [在 CI 里检查架构图变更](/zh/articles/verify-architecture-diagram-changes)

[在 VS Code 检查保存的工程](/zh/integrations/vscode)
