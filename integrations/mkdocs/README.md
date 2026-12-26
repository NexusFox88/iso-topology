# Build an offline diagram with MkDocs

Install the wheel in your MkDocs environment. The build host also needs Node.js 20 or later and an `isotopo` executable with `bridge` support. Visitors need neither. Use the default MkDocs theme or Material.

```yaml
# mkdocs.yml
site_name: Network field guide
plugins:
  - search
  - iso-topology
```

Place your project in `docs/network/office.isotopo.json`. In `docs/network/index.md` add

````md
```isotopo
{"src":"office.isotopo.json","projection":"top","alt":"C17 connects Access B to Build 02."}
```
````

Use `"iso"` for an isometric view. Inline YAML or JSON works inside the same fence. Run `mkdocs build --strict`. The generated pages reference local SVGs and keep their captions with JavaScript disabled. Use `mkdocs serve` without dirty reload for changes to shared files.

MkDocs publishes files under `docs_dir` by default. To keep source files out of the built site, configure `exclude_docs` for the relevant files and check the output before publishing. Use only trusted build inputs. You can set `binary` on the plugin to an absolute path instead of searching PATH.

To build the wheel from this repository, install the integration dependencies with `npm ci --prefix integrations --ignore-scripts`. Run `node integrations/mkdocs/build.mjs` followed by `python -m build --wheel dist/mkdocs`.
