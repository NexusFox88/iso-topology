# Review two edits offline

Allow ten minutes. Install Python 3.10+ and run
`npm install -g @nexusfox88/iso-topology@0.30.0` before going offline.
Check `isotopo version`. The files and checker use Apache-2.0.

1. Pick a task below. Copy its start file to a new folder. Keep the original intact.
2. Edit your copy in Studio or give just the task and copy to an agent.
3. From the unpacked kit, run the corresponding check. Record the outcome in
   a copy of results.csv. Inspect both projections before judging the drawing.

## Reporting reads

Reports was renamed Insights in Studio. It can tolerate stale data.
Move its query from Primary to Replica. Keep the order write on Primary,
replication intact and the locked name and position. Use the right port of
reports and the front port of replica. Keep all four other routes.

    python3 check.py reads ../mine/reads.isotopo.json

## Background work

Insert a node with ID queue between API and Worker. Route API front to Queue
back and Queue right to Worker left. Leave every existing node where it is.
Keep all four other routes. Check the clearance near the worker by eye.
The supplied start and answer both report iso-route-clearance-unresolved.

    python3 check.py queue ../mine/queue.isotopo.json

## After the exercise

Run `python3 check.py` to check the archive and test two solutions and
three counterexamples under answers/. To grade without revealing the answers,
move that folder away and use the task commands above. A nonzero exit means
the file failed or could not be evaluated. The checker uses CLI review data
and independent task rules. It does not compare screenshots or validate
deployed infrastructure. A passing file can still have unreadable labels.

This replay needs no model. To test agent continuity, use a fresh conversation
with only the saved project and the reporting task. Record the tool and version,
any manual fixes and the exact result. Keep automated and human runs separate.

[Task details and limitations](https://iso-topology.beauty/evaluation)
