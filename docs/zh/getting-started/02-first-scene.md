---
title: "用五个节点画出第一张服务图"
sidebarTitle: "第一张 D2 图"
description: "用一份 D2 文件生成 SVG 和 HTML，再通过一次拼写错误学会读诊断。"
---

[安装 CLI](/zh/getting-started/01-install) 后，在空目录把下面的内容保存为 `services.d2`。

```d2
user:    User { shape: person }
edge:    Edge LB
api:     API Gateway
worker:  Worker
db:      Database { shape: cylinder }

user   -> edge:    HTTPS
edge   -> api:     route
api    -> worker:  enqueue
worker -> db:      write
```

## 看懂图源

冒号前是稳定 ID，冒号后是读者看到的名称。`shape` 指定形状。连接写作 `from -> to: label`，标签可省略。可以运行 `isotopo capabilities` 查找合法形状，或看 [D2 语法](/zh/reference/dsl-d2)。

## 生成并打开

```bash
isotopo render services.d2 ./out
open ./out/topology.html
```

`open` 适用于 macOS。其他系统可直接用浏览器打开 `out/topology.html`。从用户入口沿箭头检查服务和存储。需要插入文档时用 `out/topology.svg`，要单独使用组件时查看 `out/nodes/`。

## 故意拼错一次

在副本里把用户声明替换为下面一行，观察形状名。

```d2
user: User { shape: persen }   # 'persen' instead of 'person'
```

```bash
isotopo validate services.d2
```

检查诊断里的路径、严重程度和建议。将 `persen` 改回 `person`，再校验一次。没有问题后，[给内部服务加上 VPC 边界](/zh/getting-started/03-grouping)。
