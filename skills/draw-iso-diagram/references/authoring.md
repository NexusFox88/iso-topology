# Inventory and source examples

## Before drawing

1. Create `requirements.yaml`. Use `brief: |-` and copy the original message beneath it, including all punctuation, quotes and line breaks. Omit only the slash command. Never normalize typography or paraphrase. For a request supplied as a file, read it directly. List every group and leaf once in a flat `nodes` list. In this first file use only `id`, `label` and `parent` on nodes. The children identify a group. Keep visual fields for the second file. Include `parent` only for members. Give each hop of every chain and each recipient of a fan-out a separate `edges` entry. Preserve names, endpoints and any explicitly requested link text. Re-read the verbs, counts and exclusions against the original. A request with a specified output is one action. Do not invent return arrows unless the user separately describes a return or callback. For each edge identify a clause for the action and its direction. A list of tools joined by “+” does not imply a call between them. When tools share a role, distinguish the collector from a viewer. For “a producer publishes an event to a channel, a subscriber consumes it”, record producer → channel and channel → subscriber. The subscriber is the destination, including when it is the grammatical subject. Label a data flow with what arrives at the receiver. Label a query only on an arrow from the requesting client to the data source. Do not add an interaction just to connect an isolated node. Use `kind: forbid` for prohibited links, `optional` for optional links and `path` for reachability only. Ask about unresolved referents before drawing.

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
