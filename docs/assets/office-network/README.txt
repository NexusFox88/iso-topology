Office network / cable C17

Open motion/player.html locally from the extracted ZIP to step through the move.
Compare office-network-flat.svg and office-network.svg. Both come from
office-network.isotopo.json. Open it in Studio or start with before.isotopo.json.

The maintenance ticket
Move Build 02 (eth0) from Access A jack 08 to Access B jack 08.
The two jacks are assumed to be on the same access VLAN 30. Verify the
actual port configuration and service recovery on site. This lab changes
a diagram. It never connects to a switch.

Reproduce with iso-topology 0.29.1 on PATH and Python 3.9 or newer
  python3 replay.py
  isotopo review before.isotopo.json office-network.isotopo.json
  isotopo verify before.isotopo.json wrong.isotopo.json --expect ticket.json

The last command should exit 1. The orange cable is connected to the NAS.
Read c17.diff to see exactly what changed in the approved YAML.
The project is authoritative. The YAML files are extracts for Git review.
Do not maintain two copies of the diagram.

Try your own change
  Ask a coding agent to edit the starting project, preserving the eight
  other links and every saved position. Change the C17 label to C17 · B08.
  Save as proposed.isotopo.json, keeping this directory intact.
  python3 replay.py --check proposed.isotopo.json

The script enforces this exact patch including the jack label and layout.
The CLI policy checks the endpoints. Geometric ports identify the sides
of a drawing. The label records the jack from the ticket.

  isotopo render --projection top proposed.isotopo.json plan
  isotopo render --projection iso proposed.isotopo.json racks
  isotopo motion changes before.isotopo.json proposed.isotopo.json replay --expect ticket.json
