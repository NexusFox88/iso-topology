---
title: "Draw a two-zone Confluence deployment on AWS"
sidebarTitle: "AWS · Confluence"
description: "Follow a request through two reverse proxies to a shared load balancer. Edit the two private subnets and check which RDS instance receives writes."
---

A reader saves a page on **Confluence B**. Which database gets the write? The nearest database in the picture is the standby. Follow the solid line across the zone boundary to find the writer.

![Each Confluence node writes to Primary. A dashed arrow runs from Primary to Standby.](/assets/field-notes/aws-confluence.png)

[Editable project](/assets/field-notes/aws-confluence.isotopo.json) · [Full SVG](/assets/field-notes/aws-confluence.svg) · [YAML source](/assets/field-notes/aws-confluence.yaml)

The blue platforms are private subnets in separate Availability Zones (AZs) of one VPC. Orange outlines mark the application nodes in the same scaling group. In this example, [RDS Multi-AZ with one standby](https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Concepts.MultiAZSingleStandby.html) has one writer. The blue-gray arrow shows replication. If the application in B wrote directly to Standby, the diagram would tell the wrong story.

## Find the public entry point

![Readers reach two public subnets through an internet gateway. Each reverse proxy forwards requests to the same internal load balancer.](/assets/field-notes/aws-ingress.png)

[Editable project](/assets/field-notes/aws-ingress.isotopo.json) · [Full SVG](/assets/field-notes/aws-ingress.svg) · [YAML source](/assets/field-notes/aws-ingress.yaml)

Pick either green platform. The Elastic IP belongs to that reverse proxy. The short arrow between them records the address association. **Internal ELB** is the handoff between the two drawings. It appears twice and represents one load balancer.

For a design review, show the public view first and ask where the proxy forwards a request. Then open the private view to check which nodes the load balancer can reach. Shared storage and cluster administration are outside this request path.

## Separate two incoming arrows

Download the first project and open it with [Studio](/guides/studio).

```sh
isotopo studio aws-confluence.isotopo.json
```

1. In **Cloud services → Groups and scopes**, hide **Auto Scaling**. The outlines disappear. Each Confluence node stays in its subnet. Show the outlines again.
2. Double-click the line from Confluence B to Primary. Keep the target on the left and change its percentage from 87 to 70. The target becomes `writer.port-left-70`. The other line still ends at `writer.port-left-25`.
3. Switch to **Top view**. Trace the two solid connections into Primary and the single dashed one out to Standby. Switch back to check the labels. Studio saves edits to the open file.

[Ask your agent to rename the B node](/guides/start-from-gallery#aws-confluence) · [Try another two-zone project](/guides/cloud-services)

## How this maps to draw.io

The [draw.io AWS tutorial](https://www.drawio.com/docs/diagram-types/aws-diagrams/) uses overlapping group shapes and fixed or floating connectors. In these two independently drawn views, a group holds the subnet members and a scope marks the scaling policy across groups. A bare node ID lets the router choose an endpoint. A port such as `writer.port-left-70` pins it to a side. The arrows above document the request path chosen for this example.

[中文](/zh/examples/aws-confluence) · [Install iso-topology](/getting-started/01-install) · [Gallery](/gallery)

[Count the EKS pods left after losing one Availability Zone](/examples/eks-failure-domains)

[Where does a write from zone B land?](/solutions/aws-multi-az)
