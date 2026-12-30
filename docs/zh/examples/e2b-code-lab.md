---
title: "E2B 沙箱 · 执行不受信任的代码时，结果如何回到应用？"
sidebarTitle: "E2B 沙箱"
description: "沿着一次代码执行依次找请求方、沙箱和结果接收方。标出哪些文件只存在于临时环境中，哪些需要在环境销毁前取走。"
---

沿着一次代码执行依次找请求方、沙箱和结果接收方。标出哪些文件只存在于临时环境中，哪些需要在环境销毁前取走。

[![E2B 沙箱](/assets/cases/e2b-code-lab.png)](/assets/cases/e2b-code-lab.svg)

[下载可编辑模板](/assets/gallery/e2b-code-lab.yaml) · [复制给 Agent 的修改要求](/zh/guides/start-from-gallery#e2b-code-lab) · [打开原图](/assets/cases/e2b-code-lab.svg)

## 在副本里试一次

标记一次代码执行的输入和输出，区分沙箱里的临时文件与应用需要保存的结果。

模拟沙箱提前停止。如果还需要返回生成文件，明确哪一步负责把它复制到持久存储。

[在 Studio 里操作](/zh/guides/studio) · [交付两种视图](/zh/guides/deliver) · [English](/examples/e2b-code-lab)
