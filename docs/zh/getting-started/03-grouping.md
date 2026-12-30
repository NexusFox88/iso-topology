---
title: "给服务加上 VPC 与集群边界"
sidebarTitle: "分组与嵌套"
description: "先用 D2 嵌套描述归属，再用 YAML 控制分组内部的排列和间距。"
---

继续使用[上一节的五个节点](/zh/getting-started/02-first-scene)。把入口保留在外面，将 API、后台任务和数据库放进同一块带标题的区域。

## 用 D2 表达归属

将 `services.d2` 改为下面的内容。

```d2
user:  User { shape: person }
edge:  Edge LB

vpc: AWS VPC {
  api:    API Gateway
  worker: Worker
  db:     Database { shape: cylinder }
}

user    -> edge:        HTTPS
edge    -> vpc.api:     route
vpc.api -> vpc.worker:  enqueue
vpc.worker -> vpc.db:   write
```

```bash
isotopo render services.d2 ./out
open ./out/topology.html
```

打开 `out/topology.html`。检查三个内部服务都在 VPC 面板上。外部箭头通过 `vpc.api` 这样的完整路径引用内部部件。移动节点到新分组后，要同步修改跨组连接。

## 从集群继续划分区域

```d2
cluster: Kubernetes Cluster {
  region_a: Region A {
    pod: API Pod
    cache: Cache { shape: cylinder }
  }
  region_b: Region B {
    pod: API Pod
    cache: Cache { shape: cylinder }
  }
}
```

通过层级路径区分不同区域里同名的节点。嵌套层数增加时，先看读者能否追踪跨区路径，再决定是否要拆成两张图。

## 用 YAML 指定内部排列

需要分别控制标题、内边距和排列方式时，保存以下内容为 `scene.yaml`，运行 `isotopo render scene.yaml out`。

```yaml
nodes:
  scene:
    shape: composite
    parts:
      - id: vpc
        shape: group
        label:  "AWS VPC"
        layout: {mode: row, gap: 1.5}
        parts:
          - id: api
            shape: rectangle
            geom:  {w: 120, d: 80, h: 30}
            label: API
          - id: db
            shape: cylinder
            geom:  {w: 100, d: 100, h: 36}
            label: DB
```

将下面的监控节点加入外层 `parts`，与 `vpc` 同级。这样它会相对整个分组定位，容器随内部组件变大时，监控节点也能跟随。

```yaml
      - id: monitor
        shape: rectangle
        place: {rightOf: vpc, gap: 2}
        geom:  {w: 100, d: 100, h: 40}
        label: Monitoring
```

用 `isotopo validate scene.yaml` 检查引用，再看[副本和标注](/zh/getting-started/04-replicas-annotations)。
