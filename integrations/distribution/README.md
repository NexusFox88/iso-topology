# Open the office network

Use the three examples separately. Keep the tarball and the renderer from the same kit. The browser demo is self-contained. Node needs an `isotopo` binary with bridge protocol 1. No example uploads a project.

## HTML

In the kit directory run `python3 -m http.server 8080 --bind 127.0.0.1 --directory public`. Open http://127.0.0.1:8080/. Select Build 02 and switch projections. The static SVG works even when JavaScript is disabled.

## Node

Use Node 20 or newer. Install from this directory with `npm install --offline --ignore-scripts --no-audit --no-fund`. Set `ISOTOPO_BINARY` to the absolute path to the matching CLI or put it on PATH. Run `node demo.mjs`. It checks the complete SVG against the example.

## React

After the Node install, add React 19 and esbuild if your app does not already provide them. This step needs access to your npm registry.

```sh
npm install --ignore-scripts react@19 react-dom@19 esbuild@0.25.12
npx --no-install esbuild diagram.jsx --bundle --jsx=automatic --format=esm --outfile=public/app.js
```

Create `public/react.html` with the following markup. Use the same local server and open `/react.html`. Click **Explore diagram** to load the worker. Until then, React displays the static SVG.

```html
<!doctype html>
<meta charset="utf-8">
<title>Office network</title>
<div id="root"></div>
<script type="module" src="./app.js"></script>
```

## Roll back

Keep the original project separate. Unpack the earlier kit into a new directory and use its own tarball, worker assets and matching CLI together. Do not replace files in a running application. Run its Node check before switching back. The checksums record build contents. Verify integrity against a trusted source before installation.
