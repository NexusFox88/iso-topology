---
title: "Choose D2, YAML, or JSON"
sidebarTitle: "Choose a format"
description: "Choose a source format for graph authoring, visual editing, programmatic generation, and the agent repair loop."
---

Already have a diagram? [Choose the shortest edit for your file](/articles/edit-architecture-diagrams-with-ai#which-file-do-you-have). Keep a saved `.isotopo.json` project together with its layout history.

Start with **D2** for a small relationship graph. Choose **YAML** when an agent will repair the scene or a person will adjust it in Studio. Use **JSON** when another program produces the composition.

| Task | D2 | YAML | JSON |
| --- | --- | --- | --- |
| Describe nodes and relationships | Compact graph syntax | Explicit scene model | Same scene model as YAML |
| Automatic layout | Dagre or ELK | Container modes and relative placement | Same composition layout |
| Themes, groups, geometry | Supported translated subset | Full composition vocabulary | Full composition vocabulary |
| Render SVG / top-down view | Yes | Yes | Yes |
| Source repair | No | Yes | No |
| Studio visual-edit workflow | Prefer source editing | Recommended | Prefer source editing |

Use YAML for canvas editing and source repair. For D2 and JSON, edit the source and use Studio to preview the result.

## A relationship graph

```d2
user: User { shape: person }
api: API Gateway
db: Database { shape: cylinder }
user -> api: HTTPS
api -> db: query
```

Save it as `services.d2`, then `isotopo render services.d2 ./out`.

## An editable composition

Download the [complete YAML starter](../assets/first-diagram.yaml), save it as `input.yaml`, and run `isotopo serve input.yaml`. It expresses the same three roles with a row layout and explicit styles.

YAML and JSON share the `canvas`, `theme`, and `nodes` model. They support `layout`, `place`, and explicit offsets. JSON is useful at a program boundary; YAML is convenient for human and agent revisions.

## Moving between formats

To move a D2 graph into YAML, re-author its nodes and connections using the composition model. Keep node IDs and inspect the resulting layout and styles; there is no lossless D2-to-YAML conversion command.

[CLI quickstart](./cli-quickstart.md) · [YAML reference](../reference/dsl-yaml.md) · [D2 mapping](../reference/dsl-d2.md)
