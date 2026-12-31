# Is the battery charging?

The home project has three metered connections. Positive solar and grid readings point toward Home. Positive battery power points to storage. Negative values reverse the direction. A reading within one watt of zero stays still. Missing, conflicting, stale and unsupported samples have no flow.

## Home Assistant

From the preview, open index.html locally to try day, night, grid export, idle and offline. To install, copy only iso-energy.js to your Home Assistant www directory and add /local/iso-energy.js as a dashboard JavaScript module. Add a manual card with your own sensor IDs.

```yaml
type: custom:iso-energy
sensors:
  solar: sensor.solar_power
  grid: sensor.grid_import_power
  battery: sensor.storage_charge_power
```

Use sensors in W or kW matching the signs above. After two minutes without a reading, a value becomes unknown. A last_updated timestamp is required. The card reads three state entries. It has no device controls. Remove the card, its resource entry and the file to uninstall.

## Build a different layout

From the iso-topology checkout use Node 24, `npm ci --prefix integrations` and an isotopo 0.32.0 executable. The project stays in Studio. Give every meter one directed endpoint pair in mapping.json. Use neutral connectors with no fixed arrowheads. Parallel and segmented paths are rejected when the mapping cannot uniquely identify one path.

```sh
ISOTOPO_BINARY="$(command -v isotopo)" node integrations/energy/build.mjs new-demo \
  integrations/energy/home.isotopo.json integrations/energy/mapping.json
node --test integrations/energy/test.mjs
```

## Grafana

Use the optional power build in the Grafana example. Set the TestData data source UID to `testdata` and import dashboard.json into an isolated instance. Inspect a 60-second window ending at the first or last sample. The same battery should switch from charging to discharging. The flow follows the diagram's stored path. If a static dashboard connection is enough, use Canvas and avoid installing the development panel. The unsigned build is for isolated testing only. Apache-2.0.

For the standalone energy archive, open `demo/index.html`. To rebuild the optional Grafana panel from the archive root, install Node 24 and put the actual isotopo executable on PATH. The example targets Grafana 12.3.1. Only add the unsigned build to a disposable local instance.

```sh
npm install --prefix integrations --ignore-scripts --no-save esbuild@0.25.12
ISOTOPO_BINARY="$(command -v isotopo)" node integrations/grafana/build.mjs panels \
  integrations/energy/home.isotopo.json integrations/energy/mapping.json
python3 integrations/energy/check.py demo chrome
```

The last command uses Python Playwright and Chrome to check the offline card. It clears old readings after changing a sensor. The host test uses sample state objects, without a Home Assistant server.

## 看清电池在充电还是放电

打开发布包中的 `demo/index.html`，选 Night 看电池向家庭放电，再选 Offline 确认三条线都停止。Home Assistant 仪表盘只需要加载 demo 里的 iso-energy.js，按上面的配置替换三个实体 ID。核对 W 或 kW 以及正负方向。卡片只读。移除卡片和资源即可卸载。Grafana 示例使用单独的时间序列回放，仅在隔离环境用源码构建，测试完恢复原面板与配置。
