---
title: "Service dependencies with bold shapes and color"
sidebarTitle: "Service dependencies"
description: "An editable service diagram using a cartoon-inspired palette, thick outlines, hard shadows and distinct silhouettes for the user, gateway, queue, worker and storage."
---

A gateway can respond through a cache while background work travels through a queue. This six-node example keeps both paths visible with a bold, cartoon-inspired visual language.

[Use with your agent](/guides/start-from-gallery#microservices) · [Download editable template](/assets/gallery/microservices.yaml) · [Full SVG](/assets/cases/microservices-pop.svg) · [PNG](/assets/cases/microservices-pop.png)

![Bold service architecture on cream paper: a pink user, blue hexagonal gateway, stacked yellow queue, purple worker rack and two colored data stores](/assets/cases/microservices-pop.svg)

## Read the relationships

The user sends a request to the API gateway. The gateway looks up cached data or enqueues work. The worker consumes queued work, writes to the database and updates the cache.

| Shape | Role in this view |
| --- | --- |
| Person | The user initiating the request |
| Hexagonal prism | The API gateway |
| Stacked tiles | One job queue |
| Rack | The worker's execution tier |
| Cylinders | Database and cache, distinguished by label and color |

Queue tiles and rack shelves are visual details within their nodes. They do not specify replica counts or a physical deployment. To review deployment placement, use the [AWS zone example](/concepts/why-isometric) or [Kubernetes views](/examples/kubernetes-architecture).

## Keep the graphic treatment coherent

The source uses solid pastel colors, thick dark contours and offset shadows with zero blur. Corners and extrusion give each object a toy-like shape. Connections use the same dark ink as the outlines, and the cream background keeps the composition light.

To adapt the style:

- Change each node's `style.palette` while keeping a shared outline color.
- Adjust `style.stroke.width` and `style.effects.dropShadow` together so the drawing retains its visual weight.
- Keep connector labels clear of silhouettes and route corners.
- Preserve the different shapes when renaming components; the diagram should remain recognizable at thumbnail size.

For translucent surfaces and gradients, compare the [glass RAG diagram](/examples/rag-pipeline).

## Make the next change

Use the [Agent request](/guides/start-from-gallery#microservices) to substitute your service names while preserving dependency directions. The request asks the agent to keep the outlines, hard shadows and node silhouettes.

With the [CLI installed](/getting-started/01-install):

```bash
isotopo validate microservices.yaml
isotopo render microservices.yaml ./out-services
isotopo serve microservices.yaml
```

Change a label in Studio, save the result and reopen the file. For a dependency review, also export the same graph from above:

```bash
isotopo render --projection top microservices.yaml ./out-services-plan
```

The maintained [JSON source](https://github.com/NexusFox88/iso-topology/blob/main/docs/assets/cases/microservices-pop.json) generates this figure and its YAML template. The earlier [D2 source](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/microservice/input.d2) remains available for the compact auto-layout example. [Back to the Gallery](/gallery).
