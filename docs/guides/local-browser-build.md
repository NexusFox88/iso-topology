---
title: "Run the optional browser editor locally"
description: "Build and serve the browser editor from your checkout without depending on a hosted deployment."
---

For normal use, follow the [native Studio quickstart](/quickstart). This optional developer workflow builds the smaller browser editor locally. It needs Git, Go 1.25+, Python 3 and a POSIX shell; use macOS, Linux or WSL. Dependency downloads require network access during setup.

```bash
git clone https://github.com/NexusFox88/iso-topology.git
cd iso-topology
bash scripts/build-playground.sh
python3 -m http.server 8080 --bind 127.0.0.1 --directory dist/playground
```

Open `http://localhost:8080`. The app and drawing engine are served from your checkout. Keep the terminal running and stop with Ctrl+C when finished. This build supports YAML scenes up to 40 nodes / 2 MiB and project import/export. It does not save back to your files automatically: download a project to retain source and layout. Use native Studio for the full canvas-editing workflow.

## Node appearance in the local browser build

Select a component and expand **Node appearance**. Describe the shape and use
**Copy request for Agent**. The request includes the selected node and current
architecture; paste it into your Agent and ask it to return the design JSON file.
Choose **Open design from Agent**, review its name and description, then choose
**Generate and apply**. Opening the design alone does not modify the diagram.
The playground constructs the actual geometry in a local worker; it does not
send the description to an AI provider or select a fixed model for you.

First use downloads a pinned, integrity-checked modeling runtime. Generation can
be cancelled. Changing source or selecting another component cancels a pending
generation; an old result cannot overwrite the new revision. Invalid designs or
failed renders retain the accepted diagram. **Use basic shape** removes the
selected appearance; Undo restores it. Save a project to keep the generated
geometry, editable design and layout together. Reopening it needs no generation.

