---
title: "One network diagram for the wiring check and the change briefing"
sidebarTitle: "Switch migration"
description: "Move one cash register to a new switch. Review the cable change in Git, then give the store manager a 2.5D view from the same editable project."
---

“Which checkout can I keep open?”

The store manager needs that answer before the morning shift. The technician needs to know which cable to move. If the technician updates a wiring diagram and someone else redraws it for a slide, the slide can be a revision behind before the meeting starts.

In this worked example, both switches already have uplinks. **Move Till 2 from SW-01 to SW-02. Leave Till 1 and the guest access point where they are.** Keep one iso-topology project in Git. Give the technician a flat view of its connections and the manager an isometric view of the same equipment.

## Which cable moved?

| Before | Proposed |
| --- | --- |
| [![The orange link runs down from SW-01 to Till 2.](/assets/solutions/store-current-plan.png)](/assets/solutions/store-current-plan.svg) | [![The orange link now runs across from SW-02 to Till 2.](/assets/solutions/store-pilot-plan.png)](/assets/solutions/store-pilot-plan.svg) |
| [Download the original project](/assets/solutions/store-current.isotopo.json) | [Download the proposed revision](/assets/solutions/store-pilot.isotopo.json) |

Follow the orange line. The till stays put. Its connection changes from the switch above it to the one on its left. The two router uplinks, Till 1 and the guest AP account for the four other links.

The arrows run from upstream equipment to attached devices. For the actual cutover, keep cable tags, jack numbers and switch interface IDs in the work order. A name like `port-front` tells the renderer where to attach a line on a shape.

## What goes in the morning briefing?

[![SW-02 on the left now serves Till 2 and the guest AP. Till 1 remains on the right under SW-01.](/assets/solutions/store-pilot.png)](/assets/solutions/store-pilot.svg)

> Plan to take Till 2 out of service for the move. Keep Till 1 staffed. Test a sale on Till 2 before reopening it. If the test fails, keep checkout on Till 1 and follow the rollback plan.

There's a useful follow-up in the picture. Till 2 and the guest AP will both depend on SW-02. If the next maintenance window involves restarting that switch, bring both owners into the discussion. Sharing a switch tells us nothing about VLAN isolation or live reachability.

[Compare with the previous briefing](/assets/solutions/store-current.svg) · [Download the previous PNG](/assets/solutions/store-current.png)

## Let a coding agent edit the project

Save the original as `shop.isotopo.json` at the root of a Git repository and commit it. Give the agent this ticket.

```text
In shop.isotopo.json, move only Till 2 (lane2) from SW-01 (old) to SW-02 (new).
Replace old.port-front → lane2.port-back with new.port-right → lane2.port-left.
Keep the other four connections, device IDs, positions and styles intact.
Render a wiring diagram and an isometric view from the edited file.
Compare it with HEAD and show me the removed and added endpoints before committing.
```

To reproduce the review without an agent, download both revisions above into an empty directory. With Node.js and npm installed, run

```sh
npm install -g @nexusfox88/iso-topology@0.28.0
isotopo review store-current.isotopo.json store-pilot.isotopo.json
isotopo render --projection top store-pilot.isotopo.json wiring
isotopo render --projection iso store-pilot.isotopo.json briefing
```

Open `wiring/topology.svg` and `briefing/topology.svg`. The two downloads represent different points in time. Both pictures of the proposed change come from **one** of them, `store-pilot.isotopo.json`.

## What should block the pull request?

For the agent's edit, compare your working copy with the committed file before staging it.

```sh
git show HEAD:shop.isotopo.json > baseline.isotopo.json
isotopo review baseline.isotopo.json shop.isotopo.json
```

Here is the relevant part of the review for the proposed revision.

```text
Connections: 1 added, 1 removed, 4 preserved
  - old.port-front → lane2.port-back
  + new.port-right → lane2.port-left
Routes: 4 unchanged, 0 changed, 0 unverified
```

Moving **Till 1** by mistake gives exactly the same connection counts. The removed line would end in `lane1.port-left`. Reject it even if the slide looks right.

For this ticket, use [jq](https://jqlang.org/) to check the two endpoint pairs. Run these commands from the directory with both downloads. In a pull request, substitute the base and proposed versions of the tracked file.

```sh
isotopo review --json store-current.isotopo.json store-pilot.isotopo.json > review.json
jq -e '
  .connections == {
    removed: [{from: "old.port-front", to: "lane2.port-back"}],
    added: [{from: "new.port-right", to: "lane2.port-left"}],
    preserved: 4
  } and .nodes == {}
' review.json
```

Try the mistake yourself. With the original project, use jq to move the connection for Till 1 instead. Run the same filter above on the new `review.json`. It prints `false` and exits with status 1.

```sh
jq '.source |= sub("old[.]port-right"; "new.port-right")' store-current.isotopo.json > wrong.isotopo.json
isotopo review --json store-current.isotopo.json wrong.isotopo.json > review.json
```

The endpoint check covers this ticket. Read the diagnostics too. Both revisions report uncertain clearance around solid shapes. Open the isometric SVG at full size and follow the lines into the switch faces. The review compares drawings. Confirm the physical patch and test the register separately.

## What if the presentation needs a rack view?

[![Two spine switches feed two leaf switches. Each rack has just one link to its leaf.](/assets/solutions/fabric.png)](/solutions/data-center-network)

In the [rack maintenance example](/solutions/data-center-network), operations needs to trace a surviving path and management needs to see which rack could go offline. [Open the wiring diagram](/assets/solutions/fabric-plan.svg) or [replay both changes in GitHub Actions](https://github.com/NexusFox88/iso-topology-diagrams-example/tree/main/network-review). Attach the two views from the same commit to the ticket so the next shift can find the source.

If a presentation needs different connections altogether, such as reporting lines instead of cables, [define separate relationships over a shared inventory](/guides/keep-diagram-views-consistent).
