# Publish two views of one diagram with MkDocs

A single office network project supplies a rack view and a flat cable schedule. Edit the project and rebuild to update both pages. Readers can open the diagrams offline with JavaScript disabled.

## Try the downloadable example

From a trusted **Integration contracts** run on [GitHub Actions](https://github.com/NexusFox88/iso-topology/actions/workflows/integrations.yml), download **mkdocs-preview**. Pick a successful push on the intended branch and check the commit. Extract the ZIP into a new folder. Compare the package hashes below with the **MkDocs preview** section of that run's summary before installing. Save the ZIP and the trusted hashes together if you need to roll back. Preview artifacts expire after seven days.

Use Python 3.10 or newer, Node.js 20 or newer and an `isotopo` CLI with bridge support on PATH. From the extracted folder, in a fresh Python virtual environment, run these shell commands.

```sh
python -m pip hash *.whl *.tar.gz
python -m pip install mkdocs==1.6.1
python -m pip install --no-index ./*.whl
cd office
mkdocs build --strict
```

Open `site/index.html`. Follow **cable schedule** and trace C17 to B08. Change **Build 02** in `docs/office.isotopo.json`, update the text in the two Markdown captions, then rebuild. Publish only the contents of `site/`. Keep `office/docs/` for editing.

For Material, install `mkdocs-material==9.8.3` and run `mkdocs build --strict -f material.yml`. To try an earlier wheel, repeat the install in a fresh environment with the matching example and CLI.

## Use an existing site

Add the plugin to `mkdocs.yml`. Keep any plugins already in use.

```yaml
site_name: Network field guide
plugins:
  - search
  - iso-topology
```

Place the project at `docs/network/office.isotopo.json`. In `docs/network/index.md` add

````md
```isotopo
{"src":"office.isotopo.json","projection":"top","alt":"C17 connects Access B to Build 02."}
```
````

Use `"iso"` for the rack view. Inline YAML or JSON also works inside the fence. Set `binary` on the plugin if the CLI lives outside PATH. Use trusted build inputs and a clean `mkdocs build --strict` or `mkdocs serve`.

## Choose what readers can download

Starting with 0.1.0a2, the plugin excludes `*.isotopo.json`, `*.isotopo.yaml` and `*.isotopo.yml` files from the site by default. It also skips the files used by compiled diagram blocks, including bound icons. The rendered SVG still contains the visible labels and artwork. Use `exclude_docs` for other private assets such as unused YAML files. Review your output, especially if another plugin also copies files. Replace any old deployed copies when upgrading.

If the site intentionally offers the original files, allow MkDocs to copy them with the following setting. Existing `exclude_docs` rules still apply.

```yaml
plugins:
  - search
  - iso-topology:
      publish_sources: true
```

## Build the package locally

From the repository root, run `npm ci --prefix integrations --ignore-scripts`, `node integrations/mkdocs/build.mjs` and `python -m build dist/mkdocs` with the Python `build` package installed. The wheel and source archive appear in `dist/mkdocs/dist/`.
