---
title: "Kubernetes 架构图怎么画：区分请求流量与管理关系"
sidebarTitle: "Kubernetes 的两种视图"
description: "用两张可编辑架构图解释 Kubernetes Service、Deployment、ReplicaSet 与 Pod 的关系，提供 YAML 图源、SVG、PNG 和本地复现命令。"
---

画 Kubernetes 架构图时，先确定这张图要回答的是**请求能到哪里，还是谁管理这些 Pod**。把两种关系分开，就不会把 Deployment 误画成流量必须经过的节点。下面用同一个教学应用的两张图说明，并提供可修改的完整图源。

在[可编辑模板](/assets/gallery/kubernetes-routing.yaml)中把服务选择器、Deployment 和 Pod 分开检查。先确定入口把请求交给哪个 Service，再核实哪些 Pod 实际满足选择条件。

[English](../../examples/kubernetes-architecture.md)。

示例假设一个普通的、使用 selector 的 Service，以及一个有两个 Pod 副本的 Deployment；它们位于同一 namespace。这是人为编写的教学模型，没有扫描集群，也不是生产部署实测。下载的 YAML 是 **iso-topology 图表文档，不是 Kubernetes 资源清单**，不要交给 `kubectl apply`。

## 第一张：请求可以到哪里

![Client 通过 Service 抽象访问 Pod A 或 Pod B](../../assets/kubernetes-request.svg)

[下载可编辑 YAML](../../assets/kubernetes-request.yaml) · [打开 SVG](../../assets/kubernetes-request.svg) · [下载 PNG](../../assets/kubernetes-request.png)

**箭头含义：可能的请求方向。** 两条分支表示可选后端，不表示每个请求都广播给两个 Pod。Client 在本例中是集群内调用者；图中的 Kubernetes 对象属于同一示例 namespace。

Service 可以通过标签选择 Pod，后端端点信息由 EndpointSlice 维护。这里的 Service 方框表达逻辑访问抽象，不代表一台所有数据包都必须经过的独立应用服务器。依据见 Kubernetes 官方 [Service 文档](https://kubernetes.io/docs/concepts/services-networking/service/)。

这张概览省略 EndpointSlice、DNS、具体网络实现、就绪状态细节和响应箭头；需要解释这些问题时，再画对应细节。不要在 Service 和 Pod 之间插入 Deployment、ReplicaSet，否则会把流量路径和工作负载管理混为一谈。

## 第二张：谁管理这些 Pod

![Deployment 拥有 ReplicaSet，ReplicaSet 拥有 Pod A 和 Pod B](../../assets/kubernetes-ownership.svg)

[下载可编辑 YAML](../../assets/kubernetes-ownership.yaml) · [打开 SVG](../../assets/kubernetes-ownership.svg) · [下载 PNG](../../assets/kubernetes-ownership.png)

**箭头含义：拥有者指向被管理的对象。** Pod A 和 Pod B 与第一张图中的两个概念副本对应，不是额外增加了两个 Pod。可以通过 `metadata.ownerReferences` 核对拥有关系；Service 的 selector 匹配是另一种关系。依据见官方[拥有者与依赖对象文档](https://kubernetes.io/docs/concepts/overview/working-with-objects/owners-dependents/)。

图中只画稳定状态下的一个活跃 ReplicaSet。Deployment 滚动更新期间可能同时涉及新旧 ReplicaSet，因此解释版本替换时应另画更新视图。依据见官方 [Deployment 文档](https://kubernetes.io/docs/concepts/workloads/controllers/deployment/)。

## 从清单检查一条 Service 连接

[直接打开可编辑项目](/assets/kubernetes-service.isotopo.json)。Service `ingress` 在 80 端口接收请求，选择器 `app: checkout` 匹配同一命名空间下 Deployment `checkout` 的 Pod 模板，模板声明了 TCP 8080。图中的箭头表示匹配关系。实际接收流量的是 Pod。

要复现这张图，在[仓库](https://github.com/NexusFox88/iso-topology)根目录使用本地 CLI 和装有 PyYAML 的 Python 环境。

```sh
python3 tools/diagram_review/service_route.py tools/diagram_review/deployment.yaml > service.yaml
isotopo design service.yaml review
isotopo studio review/project.isotopo.json
```

试着在清单副本中只改 Service 的选择器。匹配零个或多个 Deployment 时，脚本会停下来。这个小例子只处理一个 Service 和一个数字 TCP 端口，要求模板显式声明对应端口。它使用 [Kubernetes 官方图标](https://github.com/kubernetes/community/tree/b7bb7d7c98dbdd362c4c4a631c1c1046ff404617/icons)，不查询集群中实际就绪的端点。

## 哪些边界需要画

| 想回答的问题 | 应选择的视图 | 需要核对的依据 |
| --- | --- | --- |
| 请求可能到哪些后端？ | Service 与后端关系 | selector、Pod 标签、端点信息 |
| 谁维护和替换这些 Pod？ | 管理关系 | Deployment、ReplicaSet、ownerReferences |
| Pod 运行在哪台节点上？ | 节点部署 | 调度结果与 Node |
| 对象属于哪个环境？ | namespace 或集群范围 | 实际 namespace 与集群上下文 |

Namespace 用来说明对象作用域，不应当作物理 Node 的边界；Node 是集群级资源。参见官方 [Namespace 文档](https://kubernetes.io/docs/concepts/overview/working-with-objects/namespaces/)。本例通过文字说明范围，不额外增加装饰性边框。

## 本地复现和修改

可以使用[已安装的 CLI](../getting-started/01-install.md)，也可以准备 Go 1.25 或更高版本与 Git，从仓库构建：

```bash
git clone https://github.com/NexusFox88/iso-topology
cd iso-topology
git rev-parse HEAD
go build -o isotopo ./cmd/isotopo
./isotopo validate docs/assets/kubernetes-request.yaml
./isotopo validate docs/assets/kubernetes-ownership.yaml
./isotopo render docs/assets/kubernetes-request.yaml ./out-request
./isotopo render docs/assets/kubernetes-ownership.yaml ./out-ownership
```

保留执行时的 commit。Windows 下构建和调用 `isotopo.exe`。SVG 分别位于 `out-request/topology.svg` 和 `out-ownership/topology.svg`，输出目录也含 HTML 预览。两份图源使用等距视图。如需比较俯视图，可以执行 `./isotopo render --projection top docs/assets/kubernetes-request.yaml ./out-request-plan`。本页图片由对应图源生成。

修改前先复制文件，再启动本地编辑器：

```bash
cp docs/assets/kubernetes-request.yaml my-request.yaml
./isotopo serve my-request.yaml
```

Studio 会把接受的源码修改保存到绑定文件。修改后重新渲染副本，才能更新导出的 SVG。下载的 YAML 可以继续在[本地 Studio](/zh/guides/studio) 中编辑。

可以依次尝试：

1. 把 Service 标签改成 `Catalog Service`，保持 ID `service` 不变，保留边的关联。
2. 增加具有独立位置的 `pod_c` 和 Service 连线。如果两张图描述同一状态，也在管理视图中增加该副本。
3. 单独画滚动更新视图，说明新旧副本，而不是无说明地把它们全部塞进请求概览。

在实际展示尺寸下检查标签和连线，并按集群里的 selector 与 ownerReferences 核对关系。评审时把两份图源与范围说明放在一起。

[开源工具选型](../guides/open-source-architecture-diagram-tools.md) · [从代码生成架构图](../guides/architecture-diagrams-from-code.md) · [微服务示例](/zh/examples/microservices) · [发布图像](/zh/getting-started/05-publishing)

要让两张图共享副本清单并由 CI 一起更新，见[多视图一致性示例](../guides/keep-diagram-views-consistent.md)。

[如果一个可用区离线，EKS 还能剩几个副本？](/zh/examples/eks-failure-domains)

## 在工程副本中试一试

<a id="edit-kubernetes-request"></a>

**Kubernetes · Service** · [`kubernetes-request.isotopo.json`](/assets/plates/kubernetes-request.isotopo.json)

将 Pod B 标为不可用，突出剩余请求路径。

<a id="edit-kubernetes-ownership"></a>

**Kubernetes · Ownership** · [`kubernetes-ownership.isotopo.json`](/assets/plates/kubernetes-ownership.isotopo.json)

突出管理两个 Pod 的 ReplicaSet。
