---
title: "One network diagram for the wiring check and the change briefing"
sidebarTitle: "Switch migration"
description: "Move one cash register to a new switch. Review the cable change in Git, then give the store manager a 2.5D view from the same editable project."
---

<div className="iso-post-meta"><a href="/blog">All posts</a><a href="/zh/articles/switch-migration-wiring-diagram" hrefLang="zh">简体中文</a></div>

“Which checkout can I keep open?”

The store manager needs that answer before the morning shift. The technician needs to know which cable to move. If the technician updates a wiring diagram and someone else redraws it for a slide, the slide can be a revision behind before the meeting starts.

In this worked example, both switches already have uplinks. **Move Till 2 from SW-01 to SW-02. Leave Till 1 and the guest access point where they are.** Keep one iso-topology project in Git. Give the technician a flat view of its connections and the manager an isometric view of the same equipment.

## Which cable moved?

| Before | Proposed |
| --- | --- |
| [![The orange link runs down from SW-01 to Till 2.](/assets/solutions/store-current-plan.png)](/assets/solutions/store-current-plan.svg) | [![The orange link now runs across from SW-02 to Till 2.](/assets/solutions/store-pilot-plan.png)](/assets/solutions/store-pilot-plan.svg) |
| [Download the original project](/assets/solutions/store-current.isotopo.json) | [Download the proposed revision](/assets/solutions/store-pilot.isotopo.json) |

[Try moving one cable in your browser](https://nexusfox88.github.io/iso-topology/?example=store). Choose **Till 2** and **SW-02**, then **Move cable**. Switch to **Top-down** and compare with **Show original**. Return to the edit and download the **Editable project** to keep working in Studio.

Follow the orange line. The till stays put. Its connection changes from the switch above it to the one on its left. The two router uplinks, Till 1 and the guest AP account for the four other links.

## The switch is right. Is the cable in the right port?

The ticket says Gi0/8 on SW-02. The worksheet says Gi0/6. Both connections would produce the same diagram. A connector starting at `new.port-right` leaves the right face of SW-02 in the drawing. The jack number belongs in the patch list.

| Sample record | Switch | Jack | Destination |
| --- | --- | --- | --- |
| Before | SW-01 | Gi0/8 | Till 2, eth0 |
| Approved | SW-02 | Gi0/8 | Till 2, eth0 |
| Observed | SW-02 | Gi0/6 | Till 2, eth0 |

[Download both projects and three sample cable lists](https://raw.githubusercontent.com/NexusFox88/iso-topology/main/docs/assets/labs/field-notes-v1.zip). Unzip the file and run these commands from the extracted folder using Python 3.11 in a POSIX shell.

```bash
python3.11 -m venv .venv
. .venv/bin/activate
python -m pip install PyYAML==6.0.5
python network/check.py
```

The script compares directed device pairs, including repeated links, then checks the physical jacks at both ends. All three lists agree with their respective diagrams. The deliberate mismatch in `network/observed.csv` produces this result.

```text
Expected ('new', 'Gi0/8', 'lane2', 'eth0')
Observed ('new', 'Gi0/6', 'lane2', 'eth0')
Hold sign-off. Device pairs match but the physical jack differs.
```

The exercise passes when it catches that mismatch. It reads local files only. Verify the actual port with the technician before signing off. Keep the approved CSV next to the project in Git so a jack change on the same switch can be reviewed even when the drawing stays identical.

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
npm install -g @nexusfox88/iso-topology@0.29.1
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

For CI, use the [approved change file](https://github.com/NexusFox88/iso-topology/blob/main/tools/diagram_review/rules/store.json) with [`isotopo verify`](/reference/cli). Pin the checker to a trusted release and read the rules from the base branch. The [workflow](https://github.com/NexusFox88/iso-topology/blob/main/tools/diagram_review/verify_pr.yml) includes a text summary and two drawings at the same scale.

## What if the presentation needs a rack view?

[![Two spine switches feed two leaf switches. Each rack has just one link to its leaf.](/assets/solutions/fabric.png)](/solutions/data-center-network)

In the [rack maintenance example](/solutions/data-center-network), operations needs to trace a surviving path and management needs to see which rack could go offline. [Open the wiring diagram](/assets/solutions/fabric-plan.svg) or [replay both changes in GitHub Actions](https://github.com/NexusFox88/iso-topology-diagrams-example/tree/main/network-review). Attach the two views from the same commit to the ticket so the next shift can find the source.

If a presentation needs different connections altogether, such as reporting lines instead of cables, [define separate relationships over a shared inventory](/guides/keep-diagram-views-consistent).

## Render the proposed revision independently

With a compatible CLI, compare the two downloaded projects first. Then generate both views from the same proposed file.

```bash
isotopo review store-current.isotopo.json store-pilot.isotopo.json
```

```bash
isotopo render --projection top store-pilot.isotopo.json wiring
isotopo render --projection iso store-pilot.isotopo.json briefing
```

<div role="navigation" className="iso-next-post" aria-label="More from the blog"><a href="/articles/kubernetes-diagram-vscode"><small>Read next</small>Which Pods sit behind this Service? →</a></div>
