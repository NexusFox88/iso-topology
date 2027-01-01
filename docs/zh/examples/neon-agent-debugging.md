---
title: "Neon 后端分支：一次头像上传，两条执行路径"
sidebarTitle: "Neon 后端分支"
description: "生产环境写入 Postgres 超时，Agent 在隔离分支重放成功。用一张等距图对照两边的路径。"
mode: "wide"
---

<div className="iso-playback">
<video controls playsInline muted loop preload="none" width="100%" poster="/assets/neon/cover.png" aria-label="生产环境上传头像时写库超时。Agent 查日志，创建测试分支，重新上传后写入成功。">
  <source src="/assets/neon/avatar.mp4" type="video/mp4" />
</video>
<button type="button" className="iso-watch" hidden>播放 · 13 秒</button>
</div>

[下载工程](/assets/plates/neon-avatar.isotopo.json) · [等距 SVG](/assets/plates/neon-avatar.svg) · [平面 SVG](/assets/neon/plan.svg) · [MP4](/assets/neon/avatar.mp4)

在 [Neon 的头像上传案例](https://neon.com/blog/debug-your-neon-backend-with-your-agent)里，照片上传成功，更新用户资料却超时了。Agent 查完日志，创建分支，在分支上验证新索引。绿色路径表示同一张照片再次上传后写入成功。

## 把同一条路径画两次

[![左右两列分别是生产和测试分支的上传路径，中间一列是日志、Agent 和分支操作。](/assets/neon/plan.png)](/assets/neon/plan.svg)

1. 用 [Studio](/zh/guides/studio) 打开工程，切到平面图。沿左列从存储桶往上读到 Postgres。
2. 沿中间一列向下读。两条虚线分别标出 Agent 从哪里开始排查、从哪里重新发起上传。
3. 把 **Logs** 改成 **分支日志**，再切到等距图，检查两边相同的服务是否依然对齐。

动画在这 8 条连线的基础上增加了分支名称、底板和移动标记。
