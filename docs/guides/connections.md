---
title: "Connect nodes, ports, and routes"
sidebarTitle: "Connections and ports"
description: "Choose connector routing, add labels and ports, and understand explicit waypoint constraints."
---

A connector records a relationship between stable part IDs. Add an arrow when direction matters, and use a short label to explain the traffic.

## Add a connection

Start from the [starter YAML](../assets/first-diagram.yaml). Its connector list includes:

```yaml
connectors:
  - from: api
    to: db
    label: query
    routing: orthogonal
    arrow: triangle
```

This is a fragment inside `nodes.scene`. Render the full document to inspect the line and label together.

## Choose the route

| Routing | Use it for | Check afterwards |
| --- | --- | --- |
| `straight` | A direct connection with an open path | Does it pass through another body? |
| `orthogonal` | Legs aligned to the isometric ground axes | Are the elbow and label clear? |
| `orthogonal2` | Obstacle-aware routing around nearby objects | Does the full result remain readable? |
| `bezier` | An intentionally curved relationship | Does the curve communicate direction clearly? |

For same-level nodes with automatic endpoints, `orthogonal` now tries clear straight and simple one-bend routes before keeping a more complex path. Selection checks the projected body silhouettes and other connections, so an open corridor does not need manual waypoints. This behavior is available from [v0.17.2](https://github.com/NexusFox88/iso-topology/releases/tag/v0.17.2); the [microservices example](../examples/microservices.md) shows it with unchanged D2 source.

Explicit anchors, ports, elbows, bends and waypoints preserve your routing intent. Cross-level links keep their height transitions, and `orthogonal2` retains its obstacle-search and adaptive channel behavior. Dense scenes may still need more space or a narrower scope.

For asynchronous traffic, add `stroke: {dash: "6 4"}` to the connector. Keep this convention consistent within a diagram.

## Pick a port in Studio

Open a YAML scene with `isotopo serve input.yaml`. Hover a node, drag one displayed port to a port on another node, and release. The edit writes an explicit port reference and uses `orthogonal2` routing.

Port connections work in isometric and plan views. Segment dragging is supported in isometric view; plan segment dragging is not yet supported.

## Move a segment deliberately

Drag an unambiguous visible segment in the isometric view. Release commits the preview and creates an undo step. Escape cancels the gesture. Explicit `waypoints3d` preserve the chosen world-space path, so later automatic repair may leave it unchanged.

Manual paths can still intersect bodies. After moving nodes or groups, inspect authored waypoints and run [quality checks](./quality.md). Full fields are in the [YAML reference](../reference/dsl-yaml.md).

## Coordinate automatic routes

For a graph with competing routes, ask your agent:

> Enable coordinated routing for this diagram. Keep every node and connection,
> preserve explicit ports and waypoints, and save the SVG and editable project.
> Check the result at its intended reading width and report unresolved conflicts.

This is an optional routing policy. It leaves ordinary diagrams unchanged.
In Studio, select the canvas and use **Route coordination → negotiated**, or
have the agent add this document setting:

```yaml
canvas:
  routing: negotiated
```

Automatic connections use orthogonal world-space paths. The router considers
endpoint faces, ordered fan-out, separate lanes, available passage width and
competing routes together. It can move a flexible route out of a constrained
route's passage, then check labels against the resulting arrangement. Explicit
anchors, ports, elbows, bends and waypoints remain constraints; coordinated
routing does not silently move them.

Keep the editable project when iterating. It stores resolved route preferences
alongside node positions, without turning automatic coordinates into authored
waypoints. Reopening an unchanged project replays the accepted routes. Editing
an endpoint can repair its approach while retaining usable existing corridors;
use an explicit reflow when you want a new overall composition.

Coordination is bounded, not a promise that every graph has a crossing-free
layout. A dense scene, fixed ports or a narrow passage can still require more
space. Read the [routing report](../reference/diagnostics.md#coordinated-routing)
and inspect the exported image. `needs-attention` and `budget-exhausted` are
unresolved results, not successful quality certificates.
