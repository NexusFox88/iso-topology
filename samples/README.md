# One network file for the wiring diagram and the rack walkthrough

Operations wants to check a cable change in a pull request. The presenter needs
a spatial view of the racks. With iso-topology the coding agent edits one file,
then the team renders a flat network plan and a 2.5D isometric diagram from it.
The port names below identify diagram endpoints. Use the cabling inventory to
confirm physical jack numbers and rack units before maintenance.

[Open the leaf-spine example](https://iso-topology.beauty/solutions/data-center-network) or use the
[project in this checkout](../docs/assets/solutions/fabric.isotopo.json).
Both views use the six connections saved in that file. Start at the repository root with Node.js 20+ and tar.

```sh
npm install -g @nexusfox88/iso-topology@latest
isotopo render --projection top docs/assets/solutions/fabric.isotopo.json tmp/plan
isotopo render --projection iso docs/assets/solutions/fabric.isotopo.json tmp/racks
```

| [Plan SVG](../docs/assets/solutions/fabric-plan.svg) | [Isometric SVG](../docs/assets/solutions/fabric.svg) |
|---|---|
| ![Trace both paths from the spines to Leaf A](../docs/assets/solutions/fabric-plan.png) | ![Find the single cable between Leaf A and Rack 01](../docs/assets/solutions/fabric.png) |

## Which cable did the agent remove?

The work order names Spine A and Leaf A. Check the endpoints before accepting a change.
Both of these proposals remove one connection and leave all six devices in place.

| Download the proposed edit | What remains |
|---|---|
| [Remove the uplink](https://raw.githubusercontent.com/NexusFox88/iso-topology-diagrams-example/364a12ea5e3401d848048b4205ca4e721f1965e7/network-review/results/uplink/after.isotopo.json) | Rack 01 still has a path through Spine B. |
| [Remove the rack cable](https://raw.githubusercontent.com/NexusFox88/iso-topology-diagrams-example/364a12ea5e3401d848048b4205ca4e721f1965e7/network-review/results/rack/after.isotopo.json) | Neither spine reaches Rack 01. |

Save either proposal as `tmp/after.isotopo.json`, or ask your coding agent to make the change on a copy.
Run the following in the same shell to review it against the committed project.

```sh
git show HEAD:docs/assets/solutions/fabric.isotopo.json > tmp/base.isotopo.json
isotopo review tmp/base.isotopo.json tmp/after.isotopo.json
```

[See both reviews and the CI check](https://github.com/NexusFox88/iso-topology-diagrams-example/tree/main/network-review) ·
[Compare five project pairs](https://iso-topology.beauty/solutions) ·
[Browse the fixture index](../docs/agent/SAMPLES.md)
