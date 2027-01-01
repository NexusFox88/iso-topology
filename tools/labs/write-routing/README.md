# Can Billing write to the replica?

From the repository root, with Python 3.10+ and `isotopo` on PATH, run

```sh
python3 tools/labs/write-routing/check.py
```

The replay renders both saved projects in temporary folders and succeeds only
when both exports match their connections and the checker rejects exactly the
misrouted write. The original [fixed-endpoint exercise](../../../docs/assets/labs/read-routing-v2.zip)
is unchanged.

Open either project in Studio. Follow the two arrows out of Billing. In
[correct](correct.isotopo.json), the green read goes to Replica and the orange
write goes to Primary. In [misrouted](misrouted.isotopo.json), both point at
Replica. Only the destination of the write changes. Both drawings can look
perfectly legible.

```sh
cd tools/labs/write-routing
isotopo studio correct.isotopo.json
# In another terminal in the same folder
isotopo render --report correct.isotopo.json preview
python3 check.py correct.isotopo.json --svg preview/topology.svg --json
python3 check.py misrouted.isotopo.json --json
```

The last command exits 1. Pass the first drawing's SVG to that command and
you'll also see a stale export. With no SVG the export is unchecked.

## What the check can prove

[access.json](access.json) assigns one operation per stable source port. The
operation follows the caller when the destination changes. Add a service by
adding its ports to this file. Keep this policy under review independently
of the diagram. Changing the text, colors or coordinates cannot change an
operation. A missing, reused or unknown binding fails the check.

Reads may go to either role. Writes require a primary. Replication runs from
a primary to a replica. A combined read/write annotation is ambiguous and fails
closed. If a router chooses the database, model its downstream routes before
drawing a conclusion about where writes land.

This lab reads one flat scene in a version 1 JSON-source project. The SVG
check compares directed node pairs including multiplicity. It cannot detect
purely visual changes or two ports swapped between identical node pairs.
Neither check observes live database traffic.

## Can a shortcut hide a line?

Run `python3 -m unittest discover -s tools/labs -p test_downloads.py -k shortcut`
from the repository root with Go installed. The test keeps the same five
nodes, source and destination. It moves the two bends from a clear lane into
Primary. The CLI reports a `route-covered` warning on connector 0 naming
Primary. This is a geometry check, independent of the database policy.
