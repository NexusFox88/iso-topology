# Check both sides of a Rackula cabinet

Two technicians are looking for U9 in the studio. One should find a patch panel, the other a power feed. These half-depth devices share a rail position. Open the front and rear pictures to check which side to visit.

Keep `rackula/` beside `plates/`. In this directory, use Node 22+, npm and iso-topology 0.32.0.

```sh
npm ci --ignore-scripts
npm install -g @nexusfox88/iso-topology@0.32.0
node cli.mjs examples/campus.rackula.yaml handoff
```

Open `handoff/index.html`. Compare the first two drawings at U9. The production cabinet starts at U11 at the top, with a spare feed at U20 on the rear. Cabinet views are separate to keep one rack from obscuring the next. The bottom of the report lists the two physical port names of each cable. The Studio projects contain chassis geometry. The export adds horizontal callouts and face details to the SVG. Decorative vents do not represent port counts.

## Print and compare

The optional print command uses Python 3.10+ and Playwright 1.61 with Chromium. Include a native PNG from Rackula for a side-by-side review or omit `--native`. With a local Chrome installation, pass `--channel chrome` in place of installing Chromium.

```sh
python3 -m pip install playwright==1.61.0
python3 -m playwright install chromium
python3 export.py handoff print --native rackula.png
```

Inspect `print/compare.html`, the PNG and JPEG files and the four-page PDF. The PDF contains one view per sheet. For tall racks use the SVG at full size. Open the original layout to move a device, then export into a new directory. The adapter has no write-back or telemetry.

## Check a link against a NetBox snapshot

```sh
node cli.mjs examples/campus.rackula.yaml checked --mapping examples/map.json --inventory after/inventory.json
```

The [NetBox C17 example](../netbox/) produces `after/inventory.json`. With the sample mapping, `checked/evidence.json` connects the two port IDs to cable 17. Use only an explicit crosswalk for your installation. A missing mapping is marked `unmapped`. A match documents a recorded link. Confirm it on site.

## Input limits

- Tested against [Rackula 60d4649](https://github.com/RackulaLives/Rackula/tree/60d464982c792f2e0093975ac5d277d244474b85) and the [single-cabinet connection fixture](https://github.com/RackulaLives/Rackula/blob/60d464982c792f2e0093975ac5d277d244474b85/src/tests/fixtures/upgrade-corpus/v26.7.0-connections.rackula.yaml). Use uncompressed saved 26.x YAML or JSON with stable IDs. The input limit is 16 MiB and eight cabinets. Keep the source and report private.
- Positions count six internal units per U from the physical bottom. The first version supports whole-U equipment with explicit front, rear or both mounting. It rejects rotated devices, subslots, unsupported legacy coordinates and intersecting placements.
- The drawing distinguishes half and full depth. Missing depth reserves the full slot and raises a notice. The display scales rack depth for legibility. Do not use it to order rails or estimate clearance. Plan views intentionally overlap when equipment shares an XY footprint at different heights. Use the two exported isometric views for vertical positions.
- Remove the generated directories and the adapter to roll back. Code and the campus example use Apache-2.0. Upstream inputs retain their own terms.

## 中文快速上手

运行第一组命令打开 `handoff/index.html`。第一个柜子的正面 U9 是配线架，背面同一高度是电源。第二个柜子从顶部 U11 开始编号，U20 的备用电源在背面。打印命令可生成四页 PDF、PNG、JPEG 和带原厂导出对照的网页。只按明确设备和接口 ID 比对 NetBox。未声明深度会提示并预留整层，图中深度只表示类别。设备移动请修改 Rackula 原文件后重新导出。删除适配器和生成目录即可退出。
