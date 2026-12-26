---
title: "How many EKS pods survive a zone failure?"
sidebarTitle: "Amazon EKS · Failure domains"
description: "Count ready pods by Availability Zone, test two placements against the same outage and trace ALB requests to individual pod IPs."
mode: "wide"
---

The checkout Deployment has twelve ready pods. Its six workers span three AWS Availability Zones, two nodes in each. If zone A goes offline, how many pods are left?

Pause at the first frame. Count the orange layers above the **four nodes outside A**.

<video data-caption-en="https://nexusfox88.github.io/iso-topology/files/2d240b2846632662eac8fa1e16d692e4e9529afd793d2555b2c1b2cfee0025b9/en.vtt" data-caption-zh="https://nexusfox88.github.io/iso-topology/files/17f15318ac98127f39b49afa649ce010346345df688caeb73244ebb7c434f251/zh.vtt" controls playsInline preload="none" width="100%" crossOrigin="anonymous" poster="/assets/eks/01-concentrated.png" aria-label="EKS pod placement before and after a zone failure">
<source src="/assets/eks/placement.mp4" type="video/mp4" />
<track kind="captions" src="https://nexusfox88.github.io/iso-topology/files/2d240b2846632662eac8fa1e16d692e4e9529afd793d2555b2c1b2cfee0025b9/en.vtt" srcLang="en" label="English" />
<track kind="captions" src="https://nexusfox88.github.io/iso-topology/files/17f15318ac98127f39b49afa649ce010346345df688caeb73244ebb7c434f251/zh.vtt" srcLang="zh" label="中文" />
</video>

[Watch the 25-second recording](/assets/eks/placement.mp4) · [Open the first project](/assets/eks/01-concentrated.isotopo.json) · [中文](/zh/examples/eks-failure-domains)

## Read the placement

One dashed boundary encloses an Availability Zone. Each pale compute base is a worker. Each orange layer is one replica. The application load balancer and checkout Service line summarize reachability. A line ending at a stack represents the endpoints on that worker. It says nothing about the load balancer target type or which pod gets a request.

### 1. Count the busiest zone

![Zone A has two stacks of four pods. Each of the other four workers has one pod.](/assets/eks/01-concentrated.png)

[Editable project](/assets/eks/01-concentrated.isotopo.json) · [Isometric SVG](/assets/eks/01-concentrated.svg)

All six workers host checkout pods. Two of those workers hold eight replicas between them. The Deployment's ready count hides that concentration.

### 2. Remove A from the count

![Two stacks in A go offline. Zones B and C each keep two pods.](/assets/eks/02-zone-a-down.png)

[Editable project](/assets/eks/02-zone-a-down.isotopo.json) · [Isometric SVG](/assets/eks/02-zone-a-down.svg)

At the instant A becomes unreachable, **four** replicas are outside the failed zone. Lose B instead and ten would remain. For a single-zone planning exercise, subtract the largest zone count from the total. Here that gives `12 − max(8, 2, 2) = 4`.

This is a placement model. It assumes all other pods and dependencies remain reachable. Health checks and Kubernetes status can lag the outage.

### 3. Change only the placement

![Two pods now sit on each of six workers, four per zone.](/assets/eks/03-distributed.png)

[Editable project](/assets/eks/03-distributed.isotopo.json) · [Isometric SVG](/assets/eks/03-distributed.svg)

Reset the scenario. Assign two replicas from A to B and two to C. Each worker now hosts two. The animation follows four diagram objects between snapshots. Kubernetes creates replacement pods when a workload is rolled out.

### 4. Lose A again

![A is unavailable. Four pods in B and four in C remain.](/assets/eks/04-zone-a-down.png)

[Editable project](/assets/eks/04-zone-a-down.isotopo.json) · [Isometric SVG](/assets/eks/04-zone-a-down.svg)

Eight replicas remain before replacements start. Suppose checkout receives 600 requests per second and requests divide evenly. Four survivors would need to handle 150 requests per second each. Eight would need 75 each. A load test at your latency objective tells you whether either arrangement is sufficient.

![Comparison of 8/2/2 and 4/4/4 placements. Losing A leaves 33.3% and 66.7% of the pods respectively.](/assets/eks/comparison.png)

## Which targets can still receive traffic?

A Ready pod might still be waiting for its load balancer health check. Take the balanced placement and switch to the target group's point of view. This example uses the AWS Load Balancer Controller with `alb.ingress.kubernetes.io/target-type: ip`. The [ALB can route directly to pod IPs](https://docs.aws.amazon.com/eks/latest/userguide/alb-ingress.html). In instance mode the next hop would be a node's NodePort.

<video controls playsInline preload="none" width="100%" poster="/assets/eks/targets.png" aria-label="Four simulated requests go to A2, B3, B3 and C1. A goes offline between requests two and three.">
<source src="/assets/eks/trace.mp4" type="video/mp4" />
</video>

Four simulated requests go to A2, B3, B3 and C1. A goes offline between requests two and three.

[Open the twelve-target project](/assets/eks/targets.isotopo.json) · [Full-size SVG](/assets/eks/targets.svg)

Pick B3 and trace its purple line back to the ALB. Each line represents a possible destination for a request. The four exits on each face are drawing anchors. Two explicit bends per path keep adjacent lines separate.

Now assume the ALB has stopped selecting A's targets and B and C are healthy. Trace B3 again.

![The four A paths are gone. The client path and eight paths to B and C stay in place.](/assets/eks/targets-remaining.png)

[Open the eight-target project](/assets/eks/targets-remaining.isotopo.json) · [Full-size SVG](/assets/eks/targets-remaining.svg)

The diagram skips detection time. Check [target health](https://docs.aws.amazon.com/elasticloadbalancing/latest/application/target-group-health-checks.html) during a drill. If every registered target is unhealthy the ALB can fail open, so this exercise depends on healthy alternatives.

Compare the two projects with the [CLI](/getting-started/01-install) in an empty directory. The result lists A1 through A4 as removed destinations and nine unchanged paths, including the client connection.

```sh
curl -fLO https://iso-topology.beauty/assets/eks/targets.isotopo.json
curl -fLO https://iso-topology.beauty/assets/eks/targets-remaining.isotopo.json
isotopo review targets.isotopo.json targets-remaining.isotopo.json --json |
  jq '{removed: [.connections.removed[].to], unchanged: .routes.unchanged}'
```

## Check your own placement

With read access to pods and nodes, use `kubectl` and `jq` in a private working directory. Confirm your context and replace the namespace and selector. The files can contain internal details. Keep them local.

```sh
kubectl get nodes -o json > nodes.json
kubectl get pods -n shop -l app=checkout -o json > pods.json
jq --slurpfile nodes nodes.json '
($nodes[0].items | map({
  key: .metadata.name,
  value: .metadata.labels["topology.kubernetes.io/zone"]
}) | from_entries) as $zone
| [.items[]
   | select(.metadata.deletionTimestamp == null)
   | select(any(.status.conditions[]?; .type == "Ready" and .status == "True"))
   | ($zone[.spec.nodeName] // error("Ready pod without a known zone"))]
| if length == 0 then error("No ready pods") else . end
| group_by(.) | map({zone: .[0], ready: length})
| {by_zone: ., worst_case_remaining: (map(.ready) | add - max)}
' pods.json
```

The query joins each non-terminating Ready pod to its node's zone label. It stops on a missing zone. A zone with no matching pods will be absent. Compare the result with your expected zones and repeat after a rollout if the two snapshots disagree. Use a selector unique to this workload.

## Decide what to enforce

For checkout pods labeled `app: checkout`, this fragment asks the scheduler to check both the zone count and the host count for new placements.

```yaml
# Under spec.template.spec in a Deployment
topologySpreadConstraints:
  - topologyKey: topology.kubernetes.io/zone
    maxSkew: 1
    whenUnsatisfiable: DoNotSchedule
    labelSelector:
      matchLabels:
        app: checkout
  - topologyKey: kubernetes.io/hostname
    maxSkew: 1
    whenUnsatisfiable: DoNotSchedule
    labelSelector:
      matchLabels:
        app: checkout
```

With three eligible zones and enough space on all six eligible hosts, two replicas per host satisfy both constraints. A pending pod is a possible outcome if no node meets both. For example, the least populated zone might have no room for the pod's memory request. Inspect scheduling events before changing the constraints.

The eligible zones can also change. With only two eligible zones, a skew limit alone can permit six replicas in each. If you require three domains, review the consequences of `minDomains: 3` on the zone constraint during a failure. A stricter policy can prevent replacements from starting when you need them most.

See [AWS guidance on EKS data plane resilience](https://docs.aws.amazon.com/eks/latest/best-practices/data-plane.html) and [Kubernetes topology spread semantics](https://kubernetes.io/docs/concepts/scheduling-eviction/topology-spread-constraints/).

## Reopen the diagrams

[Install the CLI](/getting-started/01-install) or use `npm install -g @nexusfox88/iso-topology@latest`. Run these commands in an empty directory.

```sh
curl -fLO https://iso-topology.beauty/assets/eks/01-concentrated.isotopo.json
curl -fLO https://iso-topology.beauty/assets/eks/03-distributed.isotopo.json
isotopo review 01-concentrated.isotopo.json 03-distributed.isotopo.json --json > review.json
jq '.nodes.moved[].id' review.json
isotopo studio 03-distributed.isotopo.json
```

The moved IDs are `pod_03`, `pod_04`, `pod_07` and `pod_08`. The Kubernetes marks follow the tops of the stacks. The diff checks diagram edits. Use the cluster query to verify placement.

In [Studio](/guides/studio), keep the isometric view. Layers on one worker intentionally share a footprint and overlap in a top view. The project contains the platforms, workers and replicas. The video adds the traffic schematic, labels and counters.

**Try a third placement.** Ask your agent to open the balanced project and show three pods per worker in A, two in B and one in C. Keep all worker positions fixed. Check that losing A leaves six replicas and losing C leaves ten.

[Trace a Service request](/examples/kubernetes-architecture) · [Compare projections](/concepts/why-isometric) · [AWS architecture icons](https://aws.amazon.com/architecture/icons/)
