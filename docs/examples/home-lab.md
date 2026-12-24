---
title: "Draw a home lab with cameras, MQTT and two VLANs"
sidebarTitle: "Home lab · Camera and MQTT"
description: "Map which devices initiate connections between an IoT VLAN and a home lab. Add a second camera and check that the phone still talks only to the recorder for video."
---

The camera sends video, but **Recorder** opens the connection. Which way should the arrow point? This drawing uses the side that initiates the interaction as the tail of each arrow. For MQTT, the arrows describe publish and delivery at the application level.

![A phone views video through the recorder, which pulls from the camera. The sensor publishes through MQTT to the home hub.](/assets/field-notes/home-lab.png)

[Editable project](/assets/field-notes/home-lab.isotopo.json) · [Full SVG](/assets/field-notes/home-lab.svg) · [YAML source](/assets/field-notes/home-lab.yaml)

## Choose the boundary first

The yellow platform contains the camera and sensor on VLAN 30. The purple platform holds the recorder and MQTT broker on VLAN 10. The phone and home hub sit outside those two groups. Their network placement is omitted.

- **Video** follows Phone → Recorder → Camera when traced from the viewer. The recorder pulls the stream. The phone never contacts the camera directly.
- **Telemetry** follows Sensor → MQTT → Home hub. The broker delivers readings to the subscribed hub. A delivery arrow alone cannot tell you which side opened a TCP session.

The [draw.io home lab tutorial](https://www.drawio.com/docs/diagram-types/home-lab-diagrams/) organizes devices into zones. Here each raised platform represents a VLAN. If you need a cabling plan, make a separate view with switch ports and physical links.

## Add the garage camera

[Give the edit to your agent](/guides/start-from-gallery#home-lab) or download the project and paste this request in a folder your agent can access.

```text
Use iso-topology to edit a copy of home-lab.isotopo.json.
Add Garage Cam to the IoT group. Draw Recorder → Garage Cam.
Keep the five existing connections and add no Phone → Camera shortcut.
Show both views and save the SVG and editable project.
```

Count the camera targets from Recorder. You should find two. To check the original drawing at a different angle, run the following command and open `plan/topology.svg`.

```sh
isotopo render --projection top --report home-lab.isotopo.json plan
```

[Use your own device logos](/examples/custom-logos) · [Separate DNS from application traffic](/examples/hybrid-tunnel)

[中文](/zh/examples/home-lab) · [Install iso-topology](/getting-started/01-install) · [Gallery](/gallery)

[Which rack loses its last path?](/solutions/data-center-network)
