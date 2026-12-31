# Which pipes actually meet?

Open cooling.drawio in draw.io and trace the line from Return to Bypass. In plan it crosses the line into Valve. In the [editable project](cooling.isotopo.json) the return runs 92 units higher. The only junction with three connections is Tee. Watch the orange marker move under the blue line.

Use a fresh copy of the project for Studio. Studio saves changes to the open file. Use isotopo 0.32.0 in this directory.

```sh
isotopo motion export cooling.isotopo.json cooling.motion.yaml playback
cp cooling.isotopo.json exercise.isotopo.json
isotopo studio exercise.isotopo.json
```

Open playback/player.html or use diagram.svg for print and diagram.motion.svg for playback. Drag Valve along the pipe, select it and change the vertical offset to 16. Undo twice. Double-click the branch from Tee to Drain. Change the target to tank and the port to Left. Update and reopen the file. Only the branch endpoint should change. Delete the copy and the output folder to start over.

| Reference cell | Source port | Target port |
| --- | --- | --- |
| pipe0 | feed.port-right | tee.port-left |
| pipe1 | tee.port-right | valve.port-left |
| pipe2 | valve.port-right | elbow.port-left |
| pipe3 | elbow.port-front | tank.port-back |
| pipe4 | tee.port-front | drain.port-back |
| pipe5 | return.port-front | bypass.port-back |

## Check a fresh download

Run `python3 check.py` with PyYAML installed. The check compares the eight vertex IDs and six directed pairs, then verifies that all four moving steps follow their actual strokes. The top projection reports a clearance warning for pipe1 and pipe5. This is the intended crossing. The 2.5D check requires a clean report.

The draw.io file is a separate flat reference, checked with the draw.io 33.0.9 editor. Named ports and elevations live in the iso-topology project. The comparison covers this one uncompressed, single-layer page and its endpoint IDs. Run `isotopo review cooling.drawio candidate.drawio --json` before comparing changes. Rotated or nested objects return `unverified`. The example does not convert symbol geometry, infer connections from crossings or certify fabrication dimensions. Apache-2.0.
