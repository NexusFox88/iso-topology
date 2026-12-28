# iso-topology SDK

Render two views of the same office network. Follow cable C17 to Build 02 in `top.svg`, then open `iso.svg` to see the rack layout. Your project stays on your machine.

## Run the Node example

In an empty folder with Node.js 20 or later, install the JavaScript client.

```sh
npm init -y
npm install --save-exact @nexusfox88/iso-topology-sdk@0.1.0-alpha.4
```

Download the [example project](https://raw.githubusercontent.com/NexusFox88/iso-topology/52bc1ea79192dea1e7656b16fd21c616903dbc3d/docs/assets/office-network/office-network.isotopo.json) as `office-network.isotopo.json` in that folder.

The client needs a renderer that supports bridge protocol 1. Download the desktop kit for [Apple silicon](https://github.com/NexusFox88/iso-topology-diagrams-example/releases/download/office-c17-preview.1/office-workflow-darwin-arm64.zip), [Windows x64](https://github.com/NexusFox88/iso-topology-diagrams-example/releases/download/office-c17-preview.1/office-workflow-windows-amd64.zip) or [Linux x64](https://github.com/NexusFox88/iso-topology-diagrams-example/releases/download/office-c17-preview.1/office-workflow-linux-amd64.zip). Check the ZIP against [SHA256SUMS](https://github.com/NexusFox88/iso-topology-diagrams-example/releases/download/office-c17-preview.1/SHA256SUMS), extract it and copy `Office C17/bin/isotopo` (`isotopo.exe` on Windows) into the same folder. The Mac preview is not notarized. You can also [build the renderer from source](#build-the-renderer-from-source).

Save this as `preview.mjs` and run `node preview.mjs`. The example stops if an output file already exists.

```js
import { createNativeEngine } from '@nexusfox88/iso-topology-sdk/node'
import { readFile, writeFile } from 'node:fs/promises'
import { resolve } from 'node:path'

const engine = await createNativeEngine({
  binary: resolve(process.platform === 'win32' ? 'isotopo.exe' : 'isotopo'),
  version: '0.29.1+bridge.1',
})
try {
  const doc = engine.open(await readFile('office-network.isotopo.json', 'utf8'))
  for (const projection of ['top', 'iso']) {
    const { svg } = await engine.render(doc, { projection })
    await writeFile(projection + '.svg', svg, { flag: 'wx' })
  }
} finally {
  engine.dispose()
}
```

Use `engine.open(yaml,{format:'yaml',origin:'block'})` for a Markdown block. Pass `origin:'reference'` for a read-only link. Keep the original string and compare it before accepting a candidate. An edit returns a separate document. Only the host saves it.

## Build the renderer from source

From the [preview checkout](https://github.com/NexusFox88/iso-topology/tree/52bc1ea79192dea1e7656b16fd21c616903dbc3d) with Go 1.26.2 or later, run the following command and copy the resulting binary into your example folder. On Windows, use `-o isotopo.exe`.

```sh
go build -ldflags="-X main.buildVersion=0.29.1+bridge.1" -o isotopo ./cmd/isotopo
```

## Web

For a browser-only demo, download the [example archive](https://github.com/NexusFox88/iso-topology-diagrams-example/releases/download/office-c17-preview.1/SDK-preview.zip) and verify [its checksum](https://github.com/NexusFox88/iso-topology-diagrams-example/releases/download/office-c17-preview.1/SHA256SUMS). Extract it, serve its `public` directory over HTTP and open the page. No native CLI is required. The archive also contains an earlier SDK tarball for offline use. Keep the npm version installed above.

To use the worker in your own page, copy `public/renderer` to `sdk/` beside the HTML along with `public/office-network.isotopo.json` and `public/office-network.svg`. Serve all three from the same origin. A browser can show the static image without JavaScript.

```html
<iso-diagram src="office-network.isotopo.json" assets="./sdk/">
  <img src="office-network.svg" alt="The build server connects to Access B">
</iso-diagram>
<script type="module">
  import {defineIsoDiagram} from './sdk/viewer.js'
  defineIsoDiagram()
</script>
```

Use the node selector to focus a device. Press + or − to zoom, arrow keys to pan and 0 to fit the scene. Switching projections retains the selected device. Host applications can listen for `rendered`, `selectionchange` and `diagramerror`.

## Compatibility

| Input | Preview | Edit |
|---|---|---|
| Version 1 project containing YAML or JSON | Saved layout | New source/state pair |
| Standalone YAML or JSON | Source diagram | Source only |
| A referenced document | Yes | Read-only |
| Future project version | Original text retained | Read-only |
| D2 project or more than 40 nodes or 2 MiB | Use the native CLI | Unsupported in the bridge |

The browser engine supports rendering and editing. The native engine additionally provides `review`, `verify` and `animateChanges` for projects. Handle failed verification separately from malformed input and unavailable tooling. The bridge accepts passive SVG output with local fragment references and verified built-in fonts. Do not insert an SVG into host HTML as raw markup.

## Loading and recovery

Add `defer` to the HTML element to keep the static image and postpone both project and engine requests until the reader selects **Explore diagram**. Keep a download link outside the element.

The viewer shows what it is loading. If the first preview takes longer than eight seconds, including the project download, it stops and restores the static image. **Cancel** also stops the request. **Retry** reads the project again. Hosts can listen for `diagramerror` to report failures. Cancelling by hand does not raise an error.

If the first preview is slow, expand **Render locally with the CLI**.
For files over 2 MiB or diagrams over 40 nodes, these instructions open
automatically. Use **Reload file** after replacing a file served by URL.
Save a copy under the suggested name in an empty folder, run the displayed
command and open `preview/topology.svg`. The command uses the requested
projection and input format. It never includes the project URL.

To stop one preview in a shared engine, pass an `AbortSignal` to that request.
Cancelling the last request also stops a pending worker download. If you start
a replacement in the same turn, it can reuse the download. Other callers keep
their own pending requests. Call `engine.dispose()` when the host closes.

A host that embeds only the lite renderer can keep showing supported diagrams
after a layout returns `unsupported`. Open that particular project in the CLI.

A request to `isotopo bridge` uses the bundled [protocol schema](https://github.com/NexusFox88/iso-topology/blob/52bc1ea79192dea1e7656b16fd21c616903dbc3d/integrations/sdk/protocol.schema.json). Check the process exit code and the response. A failed edit never returns a candidate. Use `expectedSource` to reject a stale draft and compare against the current host document again when saving.

## Markdown and UI components

Install the optional peer for the host you use. The React viewer uses React 18 or 19. The Vue viewer uses Vue 3.4 or later. Both start with a static poster. Pass `projection` and `onProjectionChange` in React or bind `v-model:projection` in Vue to control the view. Both emit the selected node ID. The viewer loads the local runtime only after **Explore diagram** by default.

For Markdown, use `markdown-it` 14.4 with `createCompiler` from `@nexusfox88/iso-topology-sdk/markdown`. Supply the documentation root and a native engine. Call `compile('page.md', text)` with a root-relative path to an existing page. Write the returned asset map to your configured asset directory. Use `fingerprint` to identify the exact renderer and bundled fonts if you reuse cache entries across builds.

~~~md
```isotopo
{"src":"network.isotopo.json","projection":"top","alt":"Build 02 connects to Access B"}
```
~~~

The source is relative to the Markdown page. A fence can also contain inline YAML. To reference a local logo from a project, use `icon: "asset:team"` and include `"icons":{"team":"icons/team.svg"}` in the reference descriptor. Logo paths are relative to the referenced project. The compiler resolves files within the documentation root, hashes the content and never changes the original project. Strict mode stops on errors. With `strict:false` the original fence stays in the page and the result lists the failing file and line.

## Edit an embedded project

Build the worker as above. Add `<iso-editor></iso-editor>` to your page. The host owns the original source and chooses how to persist a change. In this example Save updates the current tab only.

```js
import { open } from '@nexusfox88/iso-topology-sdk'
import { defineIsoEditor } from '@nexusfox88/iso-topology-sdk/editor'

defineIsoEditor()
const editor = document.querySelector('iso-editor')
const response = await fetch('/examples/before.isotopo.json')
if (!response.ok) throw Error('Project unavailable')
let source = await response.text()
let revision = 1

await editor.load({
  documentId: 'Office network',
  document: open(source),
  version: String(revision),
  assets: '/renderer/',
  async commit(change) {
    if (change.expectedVersion !== String(revision) || change.expectedSource !== source)
      return null
    source = change.source
    return String(++revision)
  }
})
```

Click a line to change its endpoints or label. Click a device to rename it or expand **Position & snapping** for exact movement. You can also select either from the list. **Preview change** runs validation. **Undo**, **Redo** and **Discard** affect the draft. Only **Save** calls `commit`. The host must check both the version and original bytes in the same transaction as the write. Return a new version on success or `null` on conflict. A failed save keeps the draft. A physical jack number is part of the field record. A diagram port names a geometric attachment.

Use `open(source, {origin:'reference'})` for inspection only. Before unmounting, check `editor.snapshot()?.dirty` and finish any save. Calling `load` with a different project refuses pending edits unless the host explicitly passes `discard: true`. An engine supplied by the host stays under host ownership.

For a custom UI, import `createSession` from `@nexusfox88/iso-topology-sdk/session`. Pass the same document, ID, version and commit callback with a matching engine. Subscribe with `notify`. Each event carries a document ID, revision, origin and request ID. Dispose the session when finished.

## Docusaurus and MDX

The `remark` export compiles `isotopo` blocks to a figure with a caption. Install `markdown-it` alongside the SDK and make a compatible `isotopo` binary available at build time. In your Docusaurus config, use

```js
import remarkTopology from '@nexusfox88/iso-topology-sdk/remark'

export default {
  // Keep the site's URL, base URL and other options.
  presets: [['classic', {
    docs: {remarkPlugins: [[remarkTopology, {root: process.cwd()}]]},
  }]],
}
```

Paths resolve from each MDX file, including translations and older versions. Give the block a caption after the language name or set `alt` in the reference. The rendered SVG is embedded as a data URL. Allow `data:` in your site's `img-src` policy. A static page downloads no WebAssembly.

For a switchable view, set `component: 'NetworkFigure'` and register the component in `src/theme/MDXComponents.js`. It receives `src`, `alternate`, `view` and `alt`. The [bilingual example](https://github.com/NexusFox88/iso-topology/tree/52bc1ea79192dea1e7656b16fd21c616903dbc3d/integrations/examples/docusaurus/) shows the initial image before hydration and adds view switching and enlargement afterwards. This opt-in includes both SVGs in the MDX bundle.

For Python documentation sites, use the [MkDocs plugin](https://github.com/NexusFox88/iso-topology/tree/52bc1ea79192dea1e7656b16fd21c616903dbc3d/integrations/mkdocs/). To put both images directly in a GitHub README, run `python3 integrations/examples/github/create.py /path/to/new-directory` from the repository root with `isotopo` on PATH.

## Check a change before saving it

Open [the Next.js review example](https://github.com/NexusFox88/iso-topology/blob/52bc1ea79192dea1e7656b16fd21c616903dbc3d/integrations/examples/next/app/review/page.jsx) or [the VitePress review example](https://github.com/NexusFox88/iso-topology/blob/52bc1ea79192dea1e7656b16fd21c616903dbc3d/integrations/examples/vitepress/review.md) after building the sites. Choose **Compare** to see which switch now feeds Build 02. Pan or zoom either drawing to inspect the same area in both. Step through the list to separate a cable change from a rename or a saved position. The SVG downloads work offline. The animated version shows the proposed view when the reader prefers reduced motion.

To test a conflict, choose **Edit**, rename Build 02, and apply the draft. Check **Simulate a save conflict** and save. The label stays in the draft. Clear the checkbox and save again. **Before** opens the read-only baseline. Reloading the example clears the in-memory revision.

Both `@nexusfox88/iso-topology-sdk/react` and `@nexusfox88/iso-topology-sdk/vue` export `IsoDiff` and `IsoEditor`. Pass opened documents to `before` and `after`. For editing, pass `document`, `documentId`, `version` and `commit` as above. Set `assets` to the same worker directory as the viewer. Rendering starts after mounting in the browser. Use `onGuard` in React or `@guard` in Vue to block navigation while there is pending input, unsaved work or a write in progress. After a successful save, update the document and version together. The examples keep the original baseline for comparison.

For plain HTML, register the component with `defineIsoDiff()` from `@nexusfox88/iso-topology-sdk/diff`. Call `await element.load({ before, after, assets })` on an `<iso-diff>` element. Use `step(0)` to focus the first change, `exportSVG()` for a static comparison and `exportSVG(true)` for a replay.

To use a native save dialog in a webview, listen for `exportrequest` on the diff element. Call `event.preventDefault()` synchronously to stop the browser download. The event supplies `detail.projection` and `detail.animated`. The host chooses the destination and can render the comparison from its own copy of both revisions.

## Prepare a maintenance window in Node

With the native engine and iso-topology 0.30.0 or later, pass the contents of
[office.yaml](https://github.com/NexusFox88/iso-topology/blob/main/network/testdata/office.yaml).
The returned file map includes the offline player and the two endpoint schedules.

```js
const files = await engine.network(source, {
  failure: 'device:access_a',
  move: { cable: 'C17', from: 'access_a:A08', to: 'access_b:B08' },
})
console.log(files['proposed-schedule.csv'])
```

Use `await engine.views(project, viewsYaml)` to render audience views.
`await engine.drift(project, bindingsYaml, { kubernetes, terraform })`
accepts local manifest and show JSON strings. Check `status` for
`pass` or `drift`. Invalid input rejects the promise. All three methods
use a temporary directory, leave the input untouched and accept an abort signal.
