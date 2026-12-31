# Publish the same Mermaid architecture in a README and a docs site

Keep the Mermaid source in Git. Build a static plan for code review and an isometric picture for your guide. Readers need no icon registry or JavaScript.

Keep `mermaid/` and `plates/` together. Use Node 22+ and `npm install -g @nexusfox88/iso-topology@0.32.0`. From this directory run

```sh
node cli.mjs examples/aws.mmd aws
node cli.mjs examples/azure.mmd azure
node cli.mjs examples/gcp.mmd gcp
```

Open each `index.html` and trace a path. On AWS the ALB crosses a subnet boundary to reach ECS. In Azure, traffic passes through the hub firewall before entering either spoke. In Google Cloud, follow the junction to both Dataflow and the archive. Edit the generated copy in Studio, then reuse its geometry when rebuilding.

```sh
node cli.mjs examples/gcp.mmd next --previous gcp/diagram.isotopo.json
```

The source remains authoritative. Reuse the same IDs to carry positions forward. New nodes follow the first known port direction in each component. Ambiguous geometry or a route that turns out of the wrong side can block export. Simplify the diagram or edit positions in the previous project. Group outlines are recomputed around their members.

## Supported input

The samples parse in Mermaid 11.12.2. See the [architecture syntax](https://mermaid.js.org/syntax/architecture.html). The adapter reads a subset without executing Mermaid.

| Construct | Accepted |
| --- | --- |
| Header | `architecture-beta` or `architecture` |
| Group | One named level, declared before its services. The group title is drawn. The icon key stays in the index. |
| Service | ASCII letter first in its ID. Optional local icon, simple label and `in` group |
| Junction | A visible square with an explicit ID |
| Edges | L, R, T, B on individual services or junctions. `-->`, `<--` and `--`. Use one declaration per line. |
| Symbols | Local glyphs from the CLI. `--icons icons.json` replaces the mapping. An unknown key keeps the label and records a warning. |

Unsupported directives, nested groups, group-edge modifiers, self-loops, label syntax outside this subset and duplicate links stop with a line number. Limit the source to 16 MiB, 40 declarations and 256 links. The symbols in these examples are Apache-2.0 iso-topology glyphs. No provider artwork is bundled. The static output includes the names you supply.

## Publish

In CI keep both folders under `adapters/`, install the pinned CLI and run `node adapters/mermaid/cli.mjs architecture.mmd public/architecture` after creating `public/`. Copy that folder to the documentation site. Keep the source beside a checked-in picture in the README for a restricted Markdown host.

```md
[![Network and application spokes](public/architecture/diagram-top.svg)](architecture.mmd)
[Isometric view](public/architecture/diagram-iso.svg)
```

Build into a fresh directory each time. Compare `evidence.json` and both pictures before replacing a published copy. Remove the build step and generated folder to roll back. Apache-2.0.

## 中文快速上手

保留同级 `plates/` 目录，使用 Node 22 和 iso-topology 0.32.0 运行上面的三个示例。打开 `index.html` 对照源文件行号，检查 AWS 跨子网访问、Azure 中心防火墙和 GCP 事件分流。README 引用平面 SVG，文档站可直接使用等距 SVG。继续维护原始 Mermaid 文件，用 `--previous` 复用 Studio 位置。缺失映射保留服务名，语法超出支持范围时按行号处理。移除生成步骤与输出目录即可退回原始代码块。
