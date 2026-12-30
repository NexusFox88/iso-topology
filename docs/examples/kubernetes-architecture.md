---
title: "Kubernetes architecture diagrams: requests and ownership"
sidebarTitle: "Kubernetes: two views"
description: "Draw Kubernetes Service, Deployment, ReplicaSet, and Pod relationships in two editable diagrams. Download YAML, SVG, and PNG and reproduce them locally."
---

[Use this template with your agent](/guides/start-from-gallery#kubernetes-routing) · [Download editable source](/assets/gallery/kubernetes-routing.yaml) · [Gallery](/gallery)


Draw a Kubernetes architecture diagram around one question at a time: **where can a request go, or which object manages these Pods?** Keeping those views separate avoids drawing a Deployment as a network hop. This tutorial provides two small, editable diagrams of the same illustrative application. [中文](../zh/examples/kubernetes-architecture.md).

The example assumes one ordinary selector-based Service and a Deployment with two Pod replicas in one namespace. It is an authored teaching model, not a cluster scan or an observed production deployment. The YAML downloads are **iso-topology diagram documents, not Kubernetes manifests**; do not pass them to `kubectl apply`.

## View 1: logical request routing

![Client connects through a Service abstraction to either Pod A or Pod B](../assets/kubernetes-request.svg)

[Editable YAML](../assets/kubernetes-request.yaml) · [Full SVG](../assets/kubernetes-request.svg) · [PNG](../assets/kubernetes-request.png)

**Arrow meaning: possible request direction.** The two outgoing arrows identify alternative backends; they do not mean that every request is broadcast to both Pods. The Client is an in-cluster caller in this example. All Kubernetes objects shown belong to the same illustrative namespace.

A Service can select Pods by labels; the backing endpoint information is maintained in EndpointSlices. The Service box represents the logical access abstraction, not a separate application process that every packet must traverse. See the official [Service documentation](https://kubernetes.io/docs/concepts/services-networking/service/).

EndpointSlices, DNS, the network implementation, readiness details, and response arrows are omitted to keep this a logical overview. Add them only when the question requires that detail. Do not insert Deployment or ReplicaSet between Service and Pod: that would mix request routing with workload management.

## View 2: controller ownership

![Deployment owns a ReplicaSet which owns Pod A and Pod B](../assets/kubernetes-ownership.svg)

[Editable YAML](../assets/kubernetes-ownership.yaml) · [Full SVG](../assets/kubernetes-ownership.svg) · [PNG](../assets/kubernetes-ownership.png)

**Arrow meaning: owner to managed dependent.** Pod A and Pod B refer to the same conceptual replicas as in the request view; there are not four Pods. Ownership can be checked through `metadata.ownerReferences`; matching a Service selector is a different relationship. See [owners and dependents](https://kubernetes.io/docs/concepts/overview/working-with-objects/owners-dependents/).

This is a steady-state view with one active ReplicaSet. A Deployment rollout can involve old and new ReplicaSets at the same time, so use a separate rollout view when explaining replacement or version transitions. See [Deployments](https://kubernetes.io/docs/concepts/workloads/controllers/deployment/).

## Check a Service against a manifest

[Open the editable project](/assets/kubernetes-service.isotopo.json). Service `ingress` listens on port 80. Its selector `app: checkout` matches the Pod template of Deployment `checkout` in the same namespace. That template declares TCP 8080. The arrow here means a selector match. Pods receive the traffic.

To reproduce it, use the local CLI and Python with PyYAML from the [repository root](https://github.com/NexusFox88/iso-topology).

```sh
python3 tools/diagram_review/service_route.py tools/diagram_review/deployment.yaml > service.yaml
isotopo design service.yaml review
isotopo studio review/project.isotopo.json
```

Change just the selector in a copy of the Service. The script stops on zero or multiple matching Deployments. This small example requires one Service, one numeric TCP target and a matching declared container port. It embeds [Kubernetes resource icons](https://github.com/kubernetes/community/tree/b7bb7d7c98dbdd362c4c4a631c1c1046ff404617/icons). It never queries live endpoint readiness.

## Choose boundaries before adding icons

| Question | View to build | Evidence to check |
| --- | --- | --- |
| Which backends can receive this request? | Service and backend view | Service selector, Pod labels, endpoint information |
| What maintains or replaces these Pods? | Ownership view | Deployment, ReplicaSet, owner references |
| Where are the Pods scheduled? | Node placement view | Pod scheduling information and Nodes |
| Which environment does an object belong to? | Namespace or cluster scope | Actual object namespace and cluster context |

A namespace boundary should represent object scope. Do not use it as a physical Node boundary: Kubernetes Nodes are cluster-scoped. The official [namespace documentation](https://kubernetes.io/docs/concepts/overview/working-with-objects/namespaces/) explains this distinction. This example uses a written scope note rather than an extra box around every object.

## Reproduce and edit both diagrams

Use an [installed CLI](../getting-started/01-install.md), or build from the repository with Go 1.25 or later and Git:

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

Record the revision when sharing results. On Windows, build and run `isotopo.exe`. The SVGs are `out-request/topology.svg` and `out-ownership/topology.svg`; each output directory also contains an HTML preview. Both sources use the isometric projection. To compare a flat view, run `./isotopo render --projection top docs/assets/kubernetes-request.yaml ./out-request-plan`. The published images are regenerated from their source.

To edit, first copy the source and then bind Studio to your copy:

```bash
cp docs/assets/kubernetes-request.yaml my-request.yaml
./isotopo serve my-request.yaml
```

Studio saves accepted source changes to that file. After editing, render the copy again to update its exported SVG. Use [local Studio](/guides/studio) to continue editing the downloaded YAML.

Try these changes:

1. Rename Service to `Catalog Service`, keeping the `service` ID so edges stay connected.
2. Add `pod_c` with a new position and a Service edge. Add the same replica to the ownership view if both views describe the same state.
3. Split a rollout into its own diagram rather than mixing old/new replicas into the request overview without explanation.

Check labels and routes at the actual display size, then compare selectors and owner references with your cluster. Keep the two source files and their scope notes together in review.

[Open-source tool selection](../guides/open-source-architecture-diagram-tools.md) · [Diagrams from code](../guides/architecture-diagrams-from-code.md) · [Microservices example](./microservices.md) · [Publish diagrams](../getting-started/05-publishing.md)

To share the replica inventory and update both views through CI, use the [view-consistency example](../guides/keep-diagram-views-consistent.md).

[Count the EKS pods left after losing one Availability Zone](/examples/eks-failure-domains)

## Try a change on a copy

<a id="edit-kubernetes-request"></a>

**Kubernetes · Service** · [`kubernetes-request.isotopo.json`](/assets/plates/kubernetes-request.isotopo.json)

Mark Pod B unavailable and show the remaining request path.

<a id="edit-kubernetes-ownership"></a>

**Kubernetes · Ownership** · [`kubernetes-ownership.isotopo.json`](/assets/plates/kubernetes-ownership.isotopo.json)

Highlight the ReplicaSet that owns both Pods.
