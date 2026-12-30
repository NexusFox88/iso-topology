---
title: "Draw a Google Cloud sensor pipeline from BLE to BigQuery"
sidebarTitle: "Google Cloud · Sensor streams"
description: "Trace Bluetooth readings through a gateway, join the HTTPS feed at Pub/Sub and split Dataflow output into a raw archive and a query table."
---

A BLE sensor and an HTTPS meter report the same measurement. Only the sensor needs a nearby gateway. Where can the two paths meet?

![The BLE sensor reaches Pub/Sub via Gateway. The meter publishes over HTTPS. Dataflow branches to Cloud Storage and BigQuery.](/assets/field-notes/gcp-sensors.png)

[Editable project](/assets/field-notes/gcp-sensors.isotopo.json) · [Full SVG](/assets/field-notes/gcp-sensors.svg) · [YAML source](/assets/field-notes/gcp-sensors.yaml)

Follow the two arrows entering **Pub/Sub**. The authorized gateway translates the local Bluetooth readings. The meter can already publish over HTTPS. The diagram begins at the devices and omits credentials and provisioning.

## Why two outputs?

In this example Dataflow keeps the original message in Cloud Storage and writes a normalized row to BigQuery. If a reading is present in the archive but missing in the query, compare the message ID with the processing logs and table output before troubleshooting the radio. These paths show intended destinations. A successful write to one says nothing about the other.

## Check the gateway assumption

Download the editable project and open it in [Studio](/guides/studio).

```sh
isotopo studio gcp-sensors.isotopo.json
```

Switch to **Top view**. Trace Sensor → Gateway → Pub/Sub, then trace Meter → Pub/Sub. Rename Meter to Pump 2. Check that the gateway has one incoming arrow and Dataflow has two outgoing arrows.

This is a smaller working version of the [draw.io sensor stream template](https://github.com/jgraph/drawio-diagrams/blob/844e04e13de45dec8e5c57b503b66ef859517bca/templates/gcp/internet_of_things_sensor_stream_ingest_and_processing.xml). The green and lilac platforms separate device protocols. Pale blue groups the cloud stages. Keep the blue arrows twice as heavy as the card borders so the processing order stays visible at a glance.

[Try the rename with an agent](/guides/start-from-gallery#gcp-sensors) · [Follow a local MQTT message](/examples/home-lab)

[中文](/zh/examples/gcp-sensors) · [Install iso-topology](/getting-started/01-install) · [Gallery](/gallery)

To check what reaches the model, [trace a policy revision from AlloyDB to Gemini](/examples/google-cloud-rag-evaluation).

[Why are meter readings missing from BigQuery?](/solutions/industrial-iot)

## Try a change on a copy

<a id="edit-gcp-sensors"></a>

**Google Cloud · Telemetry** · [`gcp-sensors.isotopo.json`](/assets/plates/gcp-sensors.isotopo.json)

Distinguish raw event storage from the analytics path.

<a id="edit-gcp-pipeline"></a>

**Google Cloud · Streaming** · [`gcp-pipeline.isotopo.json`](/assets/plates/gcp-pipeline.isotopo.json)

Highlight the path into BigQuery and dim the archive path.
