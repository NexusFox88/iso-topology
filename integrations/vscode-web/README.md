# Preview in a web workspace

Open an `.isotopo.json` file and run **iso-topology: Open Read-only Web Preview** from the Command Palette. Switch between Plan and Isometric, zoom or select a device. Changes in the text editor refresh the view, including unsaved changes.

The panel reads only the active text buffer. It has no save, local terminal, Git or Studio command. Virtual file systems and untrusted workspaces use the same preview. The bundled renderer needs WebAssembly, Web Workers and gzip decompression. Use the desktop app for advanced layouts or projects larger than 2 MiB. If rendering stops, keep editing the original text. No source is uploaded by the extension.

## Build a web VSIX

Run these commands from the repository root with Go, Node.js 22 or later and Python installed.

```sh
npm ci --prefix integrations --ignore-scripts --no-fund --no-audit
bash integrations/sdk/build-worker.sh
node integrations/vscode-web/build.mjs
(cd dist/web-extension && ../../integrations/node_modules/.bin/vsce package --no-dependencies --target web --pre-release --out ../iso-topology-web.vsix)
```

In a browser workbench that allows local extensions, use **Extensions: Install from VSIX**. Alternatively start the VS Code test workbench with the unpacked extension and a scratch project.

```sh
mkdir -p dist/web-example
cp docs/assets/office-network/office-network.isotopo.json dist/web-example/
npx --yes --package=@vscode/test-web@0.0.81 vscode-test-web --browserType=none --quality=stable --host=127.0.0.1 --port=39644 --extensionDevelopmentPath="$PWD/dist/web-extension" "$PWD/dist/web-example"
```

Visit http://localhost:39644/ so that the worker and webview have separate local subdomains. This HTTP server belongs to the test harness. The extension itself starts no server. With the workbench running, use Python Playwright and Chromium to run `python3 integrations/test/web_extension.py dist/web-check`. The test sets the virtual editor read-only and checks both projections, then simulates a browser without Worker support in the panel.
