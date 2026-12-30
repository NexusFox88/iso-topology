---
title: "让 Agent 加一个 Redis，怎么保证其他节点不动？"
sidebarTitle: "加缓存，保留原布局"
description: "从 Kubernetes 清单里找到图上漏画的 Redis，校验只增加一条调用关系，保住原来的 24 个节点位置和 27 条走线。"
---

部署清单里已经有 Redis，架构图里的订单 API 还没连上缓存。团队刚排好这张图，这次只允许增加一个节点和一条线。

[下载前后两个工程、清单和回放脚本](https://nexusfox88.github.io/iso-topology/files/359a193ff5e3def82b0f6b69ef3da521c92e1055dd2aa88b55ce396907cae33c/cache-change.zip) · [在 GitHub 查看源文件](https://github.com/NexusFox88/iso-topology-diagrams-example/tree/main/cache-change) · [English](/guides/add-cache-without-reflow)

![红色的 Redis 放在 API 旁的空位，周围服务保留原位置](/assets/handoffs/cache.png)

## 先让检查失败一次

[安装 iso-topology](/zh/getting-started/01-install) 0.30.0 或更高版本，解压后在目录里运行下面的命令，预期退出码为 1。

```sh
isotopo drift before.isotopo.json bindings.yaml --kubernetes cluster.yaml --terraform values.json
```

报告里的 `k8s/Service/shop/redis` 指向 shop 命名空间下的 Service。清单有这项资源，映射表里也有对应 ID，但图里还没有这个节点。至于谁调用 Redis，要看应用代码或工单。这里的依据是 `ticket.json`。

```yaml
version: 1
bind:
  k8s/Service/shop/orders: api
  k8s/Service/shop/redis: redis
  tf/aws_db_instance.orders: orders
  tf/aws_db_instance.replica: replica
```

## 只补缺少的内容

对照打开 `before.svg` 和 `proposed.svg`。这个例子预留了缓存的位置。如果你的图已经放满，先和同事约定允许移动的节点，再调整规则。

在解压目录里，把这段话交给已配置 [MCP](/zh/agent/MCP) 的 Agent。

```text
读 before.isotopo.json、additions.json 和 ticket.json。
在图源副本中加入 Redis 和 API 到 Redis 的连线。
用 iso_design，把原 layout_state 传给 previous，输出到新目录。
用 iso_review 比较原工程和提案，expect 使用工单。
已有位置或走线发生变化就停下，给我看差异。
```

如果只想复跑工具调用，确保终端能找到 `isotopo` 和 `isotopo-mcp`，执行 `python3 replay.py`。脚本在临时目录生成提案并核对保存的样例，再故意挪动 Web，确认审查会拒绝越界的修改。

## 合并前检查什么

```sh
isotopo drift proposed.isotopo.json bindings.yaml --kubernetes cluster.yaml --terraform values.json
isotopo verify before.isotopo.json proposed.isotopo.json --expect ticket.json
isotopo studio proposed.isotopo.json
```

第一项检查匹配了 4 个资源 ID。第二项只允许加缓存和一条线。原来 **24 个节点的位置不变，27 条走线不变，没有无法核验的走线**。想撤回这次实验，重新打开保留的原工程即可。

在 CI 里，从基线提交读取工单和原工程，对提案分别执行两项检查。`drift` 发现不一致时返回 1，输入无效时返回 2。也要看跳过了多少资源。示例用的是渲染过的 Kubernetes YAML 和模拟的 Terraform JSON。真实计划可能含敏感信息，请留在受信任的任务里，不要提交或作为附件上传。

[查看这次实际的拉取请求](https://github.com/NexusFox88/iso-topology-diagrams-example/pull/6)，对照缺少 Redis 时的失败记录和补图后通过的检查。

[核对支持的资源类型](/zh/reference/cli) · [从仓库追一条请求](/zh/guides/architecture-diagrams-from-code)
