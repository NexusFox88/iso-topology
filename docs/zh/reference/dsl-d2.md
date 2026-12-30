---
title: "从 D2 图源生成架构图"
sidebarTitle: "D2"
description: "比较 dagre 与 ELK，了解形状、分组与连接如何映射到渲染器。"
---

## 最小示例

将图保存为 `scene.d2`，然后在该目录运行渲染命令。

```d2
user: User { shape: person }
api:  API Gateway
queue: Job Queue { shape: queue }
worker: Worker
db:    Database { shape: cylinder }
cache: Cache    { shape: cylinder }

user -> api: request
api  -> queue: enqueue
api  -> cache: lookup
queue -> worker
worker -> db:    write
worker -> cache: update
```

```bash
isotopo render scene.d2 ./out
```

## 形状与连接

D2 先把图编译成带坐标的布局，再由渲染器转换形状。高度提示用于计算外观。

| D2 形状|对应图元|高度提示 |
|---|---|---|
| `rectangle`, `square`, `package`, `sequence_diagram`, `hierarchy` | `rectangle` | 1.0 |
| `cylinder`, `queue`, `stored_data` | `cylinder` | 1.0 |
| `circle` | `circle` | 1.0 |
| `person`, `c4-person` | `person` | 1.2，较高 |
| `cloud` | `cloud` | 0.8 |
| `class`, `sql_table` | `rectangle` | 1.4，为侧面行留空间 |
| `text`, `code`, `image` | 矮矩形或 `iso_text` | 0.3 |
| `document`, `page` | 扁矩形 | 0.4–0.5 |
| `hexagon`, `step` | 矩形近似 | 0.6–0.7 |
| `callout` | 扁矩形 | 0.5 |

```bash
isotopo capabilities | jq '.shapes[]'
```

### 边与嵌套容器

```d2
api -> db: query
```

边保留方向和标签。嵌套容器会转换成分组，内部节点通过完整路径引用。

```d2
cluster: Kubernetes Cluster {
  wn1: Worker Node 1 {
    proxy1: LiteLLM Proxy
    cache1: Cache { shape: cylinder }
  }
  ingress: Ingress Controller
}

users: Users { shape: person }
users -> cluster.ingress
cluster.ingress -> cluster.wn1.proxy1
```

当两个组内有同名节点时，要把每一层都写入路径。

```d2
cluster.ingress -> cluster.wn1.proxy1
```

## 布局引擎

| 引擎|使用场景 |
|---|---|
| `dagre` | 默认，适合中小规模图，折线转折自然。 |
| `elk` | 适合密集图，需要正交路径和避障时使用。 |

```bash
isotopo render --layout dagre scene.d2 ./out   # default
isotopo render --layout elk   scene.d2 ./out
```

## 转换限制

D2 的图标 URL、阴影、3D、叠层和双边框不会逐一转换成对应样式。图片节点需要 D2 本身接受的图标字段。类与 SQL 表的行布局也可能不同。需要指定材质、端口或表面细节时改用 [YAML](/zh/reference/dsl-yaml)。

## 检查并复用部件

```
out/nodes/cluster.wn1.proxy1.yaml
```

从 `nodes/` 里找到对应路径，检查生成的 YAML 片段。转换是单向的，从片段无法恢复 D2 原有的注释和布局规则。继续使用 D2 时保留原文件并重新编译。

## 节点外观

```bash
isotopo appearance apply --node api --preset gateway --output styled.d2 scene.d2
isotopo render styled.d2 ./out
```

应用前核对节点 ID。保存为独立工程可以保留原始 D2 与附加的外观设置。
