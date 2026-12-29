---
title: "Top-down or isometric? Compare an AWS failure-domain view"
sidebarTitle: "Why isometric?"
description: "Compare identical AWS components, availability-zone groups and connections in top-down and isometric projections. Choose the view that makes failure boundaries easier to review."
---

[Use this template with your agent](/guides/start-from-gallery#aws-two-az) · [Download editable source](/assets/gallery/aws-two-az.yaml) · [Gallery](/gallery)


An architecture view earns its space when readers can answer a question from it. For this example, the question is: **if Availability Zone A goes away, which application components share that failure boundary?** [中文](../zh/concepts/why-isometric.md).

Questions such as [which failures an Availability Zone boundary covers](https://www.reddit.com/r/aws/comments/1976hyr/) are a useful starting point for this view. The example below is a teaching model.

The two drawings use the same Application Load Balancer, checkout and pricing components, four relationships, colors, groups and authored positions. Only `canvas.projection` changes. The renderer calculates each projection's shapes, routes and labels.

## Start with the top-down view

![Top-down AWS example: a shared load balancer connects to checkout in each of two availability zones; each checkout calls its local pricing component](../assets/cases/aws-failure-domains-top.svg)

[Editable JSON](../assets/cases/aws-failure-domains-top.json) · [Full SVG](../assets/cases/aws-failure-domains-top.svg) · [PNG](../assets/cases/aws-failure-domains-top.png)

The grouped boxes make the zone membership explicit. Follow one request path from the load balancer through Checkout A to Pricing A, then follow the corresponding B path.

## Give the groups a physical surface

![Isometric view of the identical AWS example: two separate availability-zone platforms carry their checkout and pricing components](../assets/cases/aws-failure-domains.svg)

[Editable JSON](../assets/cases/aws-failure-domains.json) · [Full SVG](../assets/cases/aws-failure-domains.svg) · [PNG](../assets/cases/aws-failure-domains.png)

Here each zone becomes a platform. White service faces and neutral connectors keep the AWS service icons recognizable; the lightly tinted platforms carry the grouping. Depth communicates membership rather than adding an unrelated layer of decoration.

This is a focused application placement view. The load balancer tile represents the shared regional service; its [per-zone routing and target health](https://docs.aws.amazon.com/elasticloadbalancing/latest/application/introduction.html), subnets, security rules and data stores are not expanded here. AWS describes [subnets as belonging to one Availability Zone](https://docs.aws.amazon.com/vpc/latest/userguide/configure-subnets.html). A production review should include those placements in a more detailed network view.

## Test the view with three questions

| Ask the reader | Answer in this model | What the drawing helps assess |
| --- | --- | --- |
| What is inside Zone A? | Checkout A and Pricing A | Both tiles belong to the same labeled platform or box |
| Does Checkout B depend on Pricing A? | No such edge is modeled; its shown dependency is Pricing B | The local dependency stays within the B group |
| Does two-zone placement prove failover works? | No; it shows placement and intended request paths | Review health checks, surviving capacity and state dependencies separately |

Use the size at which the figure will actually appear. At phone width, open the full SVG to read service labels; keep the surrounding question visible so the reader knows what to inspect. Choose a top-down view for a dense routing review if it is easier to trace. Choose isometric when the group surfaces make ownership or placement clearer for your audience.

Checkout B calls Pricing B in its own zone. What changes when both zones share a writer? [Follow API B to the primary](/guides/agent-isometric-cloud-architecture) and switch views in the [two-zone database project](/assets/plates/aws-dual-az.isotopo.json).

## Try the comparison on your own model

After [connecting an agent](/quickstart), ask:

```text
Open aws-failure-domains.json in iso-topology.
Export both isometric and top-down versions of the same source.
Keep IDs, labels, groups, colors and edges identical; change only projection.
Inspect both images. Can a reviewer identify the two availability zones,
follow each checkout-to-pricing path and distinguish the shared load balancer?
Save both editable sources and full-resolution SVG exports.
```

In [Studio](../guides/studio.md), use **Iso / Plan** to inspect the alternatives. Native projections can use different label placement, icon treatment and arrow styling even when their authored settings match. If either view is crowded, split the question into a more focused diagram before adding nodes.

The AWS ALB and ECS icons are unmodified assets from the AWS Architecture Icons package; the surrounding isometric scene is an iso-topology example. For another kind of boundary, see the [Azure private-access proposal](../guides/design-architecture-before-terraform.md). For stages rather than placement, see [a current-to-target migration](../guides/current-and-target-architecture.md).

[Count the EKS pods left after losing one Availability Zone](/examples/eks-failure-domains)
