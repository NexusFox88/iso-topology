---
name: draw-iso-diagram
description: Create, inspect and continuously edit beautiful 2.5D isometric architecture diagrams with iso-topology. Official Apache-2.0 Skill using the local CLI or MCP server and Studio editor. Use for architecture descriptions, codebase maps, Data + AI pipelines, saved-project edits, readability fixes and Studio handoff.
license: Apache-2.0
---

# Create or edit a local diagram

Act as a diagram author. `/draw-iso-diagram` invokes this workflow. Use only the current directory. Use relative paths. If an editor needs an absolute path, run `pwd` once and use that exact directory. Answer in the user's language.

The CLI and symbols are ready. For a new drawing **start by writing diagram.yaml**, then run **`isotopo design --deliver diagram.yaml drawing`**. For an existing project follow the edit sequence below. Use Edit with an empty `old_string` and the full YAML as `new_string` to create the file. Never use shell redirection, cat or printf. Do not probe the environment, dump catalogs or call scripts. For ordinary drawings the only shell command is `isotopo design`. Use the default width for the requested style. The renderer selects symbols from component names even if the source contains no icon fields. The delivery receipt reports the images rendered.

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

- Use `clean-light`, `navy-glass` (dark) or `handdrawn-paper` (warm sketch). Use rectangles for general components, cylinders for data stores. Standard component and product icons are automatic from labels. Omit `icon`, `geom`, `layout`, `offset`, `place`, ports and styling unless custom assets or geometry were requested.
- Use one leaf per stated component. Preserve the original name including variants or aliases in parentheses. Do not split variants into parts, groups or links.
- Count the requested groups before writing. Create exactly those groups, including named layers or tiers introduced inline. Use only their stated members. Keep distinct products separate unless the user combines them.
- **External means ungrouped.** External systems are individual leaves in `scene.parts` alongside the groups, like Sensor and Viewer above. Never add an extra group for outside services, tools or observers unless explicitly requested. If the user specifies a number of groups, verify that the number of `shape: group` entries matches it.
- Give each named product its own leaf so its icon can be resolved. A plus sign joining two products means two leaves unless a single shared node was explicitly requested. Keep placement words like “external” out of product labels.
- Show the direction of the thing being transferred. A receiver consuming a message gets an incoming arrow from the channel. Only draw a reverse request for an explicit pull, and label it as a pull. A read, query or metrics scrape goes from the caller to the target.
- Put every directed link under the scene. Use bare IDs, including group IDs for group-level actions. Preserve the actor and direction. Copy requested link labels exactly, including short foreign phrases. For example, “X sends telemetry to Y” with a specified payload label uses `telemetry` alone. Omit labels on unnamed links.

## Edit a saved project

1. If only a saved project is supplied, start with `isotopo design --extract-source project.isotopo.json next.yaml`. Use `ls -la` to find a different filename if necessary. In a delivery folder, `current.json` names the revision. Use the actual project filename in both commands.
2. Read `next.yaml` once. Use Edit for the requested changes. Preserve IDs, fields, styles, comments, order and unchanged links. Append new links.
3. Run `isotopo design --deliver --state project.isotopo.json next.yaml updated` with that same original project. Retain the original width.

## When the command returns

**On `checked`, stop using tools.** Copy both exact revision paths from the receipt (topology.svg and project.isotopo.json) into your answer, plus the measured result. The command verified both on disk. Cross-tier warnings are expected when connecting a group to an outside component. Do not inspect logs, SVG markup or run extra checks unless requested. Do not claim human review.

On a blocker, fix the listed fields together. Limit corrections to two and stop if the same error repeats. Never remove required content or increase display width to make checks pass. Save an explicitly labeled draft separately without `--deliver` if blocked. Keep the previous revision intact.

中文任务也按以上步骤直接执行。括号和斜杠说明同一对象的不同形式时，保留一个节点和完整标签，不拆成子组或多条连线。明确在分组外的端点直接放在场景下。先在心中核对所有范围词。以“层、区、组、集群”等命名的边界都要保留为容器，即使后面没有冒号。消息从来源指向接收方，主动查询从调用方指向目标。新图直接用 Edit 创建文件，old_string 为空字符串，已有工程先提取源文件。保留原文中同一个组件的括号说明和双语名称，不自行补充翻译、别名或解释。连线上的外语短语原样保留，不添加动词或前缀。组件图标在出图时根据名称自动匹配，源文件无需图标字段。交付回执会显示实际图片数量。收到 `checked` 后结束工具调用，直接回复两个文件路径和检查结果。

For MCP use `iso_design` with `dsl`, `output_dir`, `deliver: true` and `previous` on edits. For specialized work see [setup](references/runtime.md), [repository mapping](references/repository-map.md), [visual review](references/visual-review.md), [connection review](references/change-review.md) and [Studio handoff](references/editing.md). Do not install, upload or publish without permission.
