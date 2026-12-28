# Open the office network

Use the three examples separately. Keep the tarball and the renderer from the same kit. The browser demo is self-contained. Node needs an `isotopo` binary with bridge protocol 1. No example uploads a project.

## Check a downloaded kit

In the **Integration contracts** run for your chosen commit, find **SDK preview**
in the job summary. Use the SHA-256 next to `checksums.json`. For a local
build, save the digest printed by the packager separately from the kit.

Unpack the ZIP into an empty folder. From your trusted iso-topology checkout,
run this **before installing anything or starting a web server**. Substitute
the folder path and the 64-character digest from that build.

```sh
node integrations/distribution/verify.mjs ./dist/kit --sha256 "$KIT_SHA256"
```

The check uses Node 20 or later and runs offline. It checks every file,
the local npm tarball and its integrity value. A clean folder matters.
Even an extra `.npmrc` or `node_modules` directory stops verification.
If a check fails, keep the old version and unpack a fresh copy. Don't
replace a trusted digest with one calculated from the download.

For kits approved by your own release team, add
`--key /trusted/team-public.pem --signature /approvals/checksums.sig`.
The public key must come from outside the kit. The signature is a detached
binary Ed25519 signature over the exact bytes of `checksums.json`. Public
preview builds provide digests only.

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

Keep the original project separate. Unpack the earlier kit into a new directory and use its own tarball, worker assets and matching CLI together. Do not replace files in a running application. Verify the older copy with its own saved digest before installing it. Run `node demo.mjs` there and confirm the nine nodes before switching back.
