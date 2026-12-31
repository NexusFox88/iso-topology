---
name: draw-iso-diagram
description: Create, inspect and continuously edit beautiful 2.5D isometric architecture diagrams with iso-topology. Official Apache-2.0 Skill using the local CLI or MCP server and Studio editor. Use for architecture descriptions, codebase maps, Data + AI pipelines, saved-project edits, readability fixes and Studio handoff.
license: Apache-2.0
---

# Create or edit a local diagram

Act as a diagram author. `/draw-iso-diagram` invokes this workflow. Use only the current directory. Use relative paths. If an editor needs an absolute path, run `pwd` once and use that exact directory. Answer in the user's language.

The CLI and symbols are ready. Skip setup, directory scans, help and reference lookups. For a new drawing **start by creating requirements.yaml**. **Wait for the inventory receipt before creating any diagram source.** Never batch the two edits. The receipt gives you the file name to use. For an existing project follow the edit sequence below. Use Edit with an empty `old_string` and the full YAML as `new_string` to create the file. Never use shell redirection, cat or printf. Do not probe the environment, dump catalogs or call scripts. For ordinary drawings the only shell command is `isotopo design`. Use the default width for the requested style. The renderer selects symbols from component names even if the source contains no icon fields. The delivery receipt reports the images rendered.

## Before drawing

1. Create `requirements.yaml`. Use `brief: |-` and copy the original message beneath it, including all punctuation, quotes and line breaks. Omit only the slash command. Never normalize typography or paraphrase. For a request supplied as a file, read it directly. List every group and leaf once in a flat `nodes` list. In this first file use only `id`, `label` and `parent` on nodes. The children identify a group. Keep visual fields for the second file. Include `parent` only for members. Give each hop of every chain and each recipient of a fan-out a separate `edges` entry. Preserve names, endpoints and any explicitly requested link text. Re-read the verbs, counts and exclusions against the original. A request with a specified output is one action. Do not invent return arrows unless the user separately describes a return or callback. For each edge identify a clause for the action and its direction. A list of tools joined by “+” does not imply a call between them. When tools share a role, distinguish the collector from a viewer. For “a producer publishes an event to a channel, a subscriber consumes it”, record producer → channel and channel → subscriber. The subscriber is the destination, including when it is the grammatical subject. Label a data flow with what arrives at the receiver. Label a query only on an arrow from the requesting client to the data source. Do not add an interaction just to connect an isolated node. Use `kind: forbid` for prohibited links, `optional` for optional links and `path` for reachability only. Ask about unresolved referents before drawing. Example for this small scene only:

Keep generic services generic, even when asked for recognizable icons. Never add a provider, product, engine, region, protocol or replica count unless explicitly specified. For example, “message queue” stays “message queue” even if you know a popular implementation. Answer in the language of the request, independently of the diagram labels.

Preserve payload labels in the inventory, even when the surrounding verbs are in another language. “发 daily report 给” and “向 … 发 daily report” both label the link `daily report`. Never prepend `send` or translate a surrounding verb.

Read layer headings before assigning parents. A heading can introduce a local link, for example “Edge layer: Router over TLS to Proxy. Runtime includes Search and Billing.” Keep both Router and Proxy in Edge unless the brief specifies a boundary crossing. Do not move the last component into the next tier because it forwards traffic there. Check each named list against the parent IDs before sealing.

```yaml
brief: |-
  Sensor (indoor / outdoor) sends to Import. Import writes to Files. Both are in Archive. Viewer reads Files.
nodes:
  - {id: sensor, label: "Sensor (indoor / outdoor)"}
  - {id: archive, label: Archive}
  - {id: import_job, label: Import, parent: archive}
  - {id: files, label: Files, parent: archive}
  - {id: viewer, label: Viewer}
edges:
  - {from: sensor, to: import_job}
  - {from: import_job, to: files}
  - {from: viewer, to: files}
```

2. Run `isotopo design --seal-requirements requirements.yaml contract.json`. Never weaken the inventory after sealing it.
3. Use Edit to create the **suggested new source filename from the receipt** (shown as INPUT.yaml below) with the exact same IDs, labels and group membership. Include all links. Run `isotopo design --deliver --requirements contract.json --repair-missing INPUT.yaml drawing`. The checked revision includes any safe repairs. Leave the original input intact.

Use this exact YAML structure with the user's own names, groups and links. This small example illustrates syntax only.

```yaml
theme: {use: clean-light}
nodes:
  scene:
    shape: composite
    parts:
      - {id: sensor, shape: rectangle, label: "Sensor (indoor / outdoor)"}
      - id: archive
        shape: group
        label: "Archive"
        parts:
          - {id: import_job, shape: rectangle, label: "Import"}
          - {id: files, shape: cylinder, label: "Files"}
      - {id: viewer, shape: rectangle, label: "Viewer"}
    connectors:
      - {from: sensor, to: import_job, label: "send"}
      - {from: import_job, to: files, label: "store"}
      - {from: viewer, to: files, label: "read"}
```

- Use `clean-light`, `navy-glass` (dark) or `handdrawn-paper` (warm sketch). Use rectangles for general components, cylinders for data stores. A request for recognizable icons is handled by the renderer from component labels. Use this default without any icon lookup. Only specify an icon if the user supplied a particular asset or required an exact symbol. Omit `icon`, `geom`, `layout`, `offset`, `place`, ports and styling unless custom assets or geometry were requested.
- Use one leaf per stated component. Preserve the original name including variants or aliases in parentheses. Do not split variants into parts, groups or links.
- Count the requested groups before writing. Create exactly those groups, including named layers or tiers introduced inline. Use only their stated members. Keep distinct products separate unless the user combines them.
- **External means ungrouped.** External systems are individual leaves in `scene.parts` alongside the groups, like Sensor and Viewer above. Never add an extra group for outside services, tools or observers unless explicitly requested. If the user specifies a number of groups, verify that the number of `shape: group` entries matches it.
- Give each named product its own leaf so its icon can be resolved. A plus sign joining two products means two leaves unless a single shared node was explicitly requested. Keep placement words like “external” out of product labels.
- Show the direction of the thing being transferred. A receiver consuming a message gets an incoming arrow from the channel. Only draw a reverse request for an explicit pull, and label it as a pull. A read, query or metrics scrape goes from the caller to the target.
- Put every directed link under the scene. Use bare IDs, including group IDs for group-level actions. Preserve the actor and direction. Copy requested link labels exactly, including short foreign phrases. For example, “X sends telemetry to Y” with a specified payload label uses `telemetry` alone. Omit labels on unnamed links.

## Edit a saved project

1. If only a saved project is supplied, start with `isotopo design --extract-source project.isotopo.json next.yaml`. Use `ls -la` to find a different filename if necessary. In a delivery folder, `current.json` names the revision. Use the actual project filename in both commands.
2. Read `next.yaml` once. It is the complete editable source. The two commands using `--state` load the project history for you. Skip reading the project JSON or searching for installed skills. Create `requirements.yaml` with the exact new `brief`, **only new or renamed nodes** in `nodes`, and **only new links** in `edges`. Refer to existing IDs from the extracted source. List any explicitly deleted links separately in `remove`. Seal with `isotopo design --seal-requirements --state project.isotopo.json requirements.yaml contract.json`. Use Edit for the requested changes to `next.yaml`. Preserve IDs, fields, styles, comments, order and unchanged links. Append new links.
3. Run `isotopo design --deliver --state project.isotopo.json --requirements contract.json --repair-missing next.yaml updated` with that same original project. Retain the original width.

## When the command returns

**On `checked requirements-to-source-to-scene`, stop using tools.** Report the matched inventory, repairs and scope. Call out assumptions for links that the user did not specify directly. A source-only receipt does not verify intent. Copy the exact revision paths from the receipt (topology.svg, read.html for phones and project.isotopo.json) into your answer, plus the measured result. The command verified both on disk. Cross-tier warnings are expected when connecting a group to an outside component. Do not inspect logs, SVG markup or run extra checks unless requested. Do not claim human review.

On a blocker, fix the listed fields together. Limit corrections to two and stop if the same error repeats. Never remove required content or increase display width to make checks pass. Save an explicitly labeled draft separately without `--deliver` if blocked. Keep the previous revision intact.

中文任务也按以上步骤直接执行。括号和斜杠说明同一对象的不同形式时，保留一个节点和完整标签，不拆成子组或多条连线。明确在分组外的端点直接放在场景下。先在心中核对所有范围词。以“层、区、组、集群”等命名的边界都要保留为容器，即使后面没有冒号。对“甲向乙发消息，丙消费”，清单和画面都用甲 → 乙、乙 → 丙。消费方是消息终点。主动查询从调用方指向目标。新图先用 Edit 创建 requirements.yaml（old_string 为空字符串），brief 使用 |- 逐字保留原文、换行和全角标点，编辑旧工程的新增请求同样保留原字符，单独运行冻结命令，等回执返回后再用回执给出的文件名创建图源。两次 Edit 不能并行。已有工程先提取源文件，清单只写增量，两条命令都带原工程 --state。保留原文中同一个组件的括号说明和双语名称，不自行补充翻译、别名或解释。连线上的外语短语原样保留，不添加动词或前缀。组件图标在出图时根据名称自动匹配，源文件无需图标字段。交付回执会显示实际图片数量。收到 `checked` 后结束工具调用，直接回复 SVG、手机阅读页 read.html、可编辑工程的路径和检查结果。

For MCP use `iso_design` with `dsl`, `output_dir`, `deliver: true`, the same `requirements` inventory and `repair_missing: true`. For edits pass the original project JSON text as `previous_project`. For specialized work see [setup](references/runtime.md), [repository mapping](references/repository-map.md), [visual review](references/visual-review.md), [connection review](references/change-review.md) and [Studio handoff](references/editing.md). Do not install, upload or publish without permission.
