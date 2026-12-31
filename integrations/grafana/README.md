# Watch an office network in Grafana

Use the local panel to see which device stopped reporting. It displays the wiring diagram from build time. Status changes arrive through the dashboard query. No project file or renderer is needed on the dashboard server.

Build from the repository root after installing the integration dependencies. Use the CLI built from the same checkout.

```sh
go build -o "$PWD/isotopo" ./cmd/isotopo
ISOTOPO_BINARY="$PWD/isotopo" node integrations/grafana/build.mjs dist/panels
```

Copy `nexusfox88-isotopology-panel` into a disposable Grafana instance's plugins directory. The development build is unsigned. Allow only this plugin ID in that instance using `GF_PLUGINS_ALLOW_LOADING_UNSIGNED_PLUGINS=nexusfox88-isotopology-panel` and restart. Tested with Grafana 12.3.1. Remove that entry and plugin folder to uninstall. Do not enable unsigned loading on production dashboards.

Select **iso-topology** as the visualization. Use table data with three columns in the same frame.

| Field | Type | Example |
| --- | --- | --- |
| `node` | String, exact project ID | `build` |
| `time` | Timestamp in Unix milliseconds | Current sample time |
| `status` | Number | 0 for OK, 1 for Alarm |

Send one row per device. The example includes `fw`, `core_a`, `core_b`, `sw_a`, `sw_b`, `rack_a`, `rack_b`, `nas` and `build`. The newest valid timestamp wins. Omit `nas` and set `build` to 1 to see a missing reading and an alarm together. Stop updates for a minute. Every badge should show a question mark. Query errors, conflicting readings at the same instant and unsupported values also produce an unknown state. Historical samples expire against the viewer's clock.

For a different small network, pass a project path after a fresh output directory. Review the baked-in SVG, node IDs and labels before sharing. Anyone able to fetch the plugin bundle can read them, including people outside a dashboard's access list. This panel is for shareable diagrams only. Check badge positions on your own layout.

## Check charging and grid export

For a disposable power dashboard, run this variant from the repository root. Install it instead of the office demo under the same plugin ID. Back up any existing dashboard and plugin first.

```sh
ISOTOPO_BINARY="$PWD/isotopo" node integrations/grafana/build.mjs dist/energy \
  integrations/energy/home.isotopo.json integrations/energy/mapping.json
```

Use the [energy example](../energy/README.md) with `edge`, `time` (Unix ms), `power` (signed number) and `unit` (W or kW) in one frame. For a historical window, the reading is taken at the end of the selected interval. The sample uses a one-watt deadband. Keep the normal build for node status. Restore the saved plugin and dashboard to roll back. This is an unsigned development build.
