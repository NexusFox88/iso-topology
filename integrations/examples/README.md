# Follow one cable from a static page into an interactive diagram

The examples read the office network project in [the C17 tutorial](https://iso-topology.beauty/solutions/office-network). Open the plan, select **Build 02**, then switch to the isometric view. The orange cable leads to Access B. The diagram shows the intended connection. Confirm the jack at the rack before changing hardware.

## Go

Run from the repository root with Go 1.25 or later.

```sh
go run ./integrations/examples/go docs/assets/office-network/office-network.isotopo.json > preview.svg
```

The program reads the project with the public Go API and prints the selected design. It does not write a new layout.

## Next.js and VitePress

Use Node 22, npm, Go and Python 3 in a Bash shell. The first build downloads the frameworks and Go dependencies. The script builds a local CLI and packages the SDK from this checkout. Both sites use the package's public exports.

```sh
bash integrations/examples/build.sh
python3 -m http.server 8000 --bind 127.0.0.1 --directory dist/field-guide/examples/next/out
```

Open [the Next.js example](http://127.0.0.1:8000/). **Explore diagram** loads the renderer. Without JavaScript, the page still shows the wiring and a download link. Stop the server with Ctrl+C.

VitePress uses a nested base path. Serve its static export under `/field-guide/`.

```sh
mkdir -p dist/press-server/field-guide
cp -R dist/field-guide/examples/vitepress/.vitepress/dist/. dist/press-server/field-guide/
python3 -m http.server 8001 --bind 127.0.0.1 --directory dist/press-server
```

Open [the VitePress example](http://127.0.0.1:8001/field-guide/). The first page contains a Markdown fence compiled to SVG. **Inspect the rack view** opens the Vue component. The reader can switch views without sending the project to a server.

For automated checks, install Playwright for Python and Chromium, then run `python3 integrations/test/guides.py`. The test exercises both exports with JavaScript enabled and disabled, selects both projections, checks that both cable endpoints stay visible and verifies that unmounting releases the worker.

## Edit the office network in a browser

From the repository root, build the demo and serve the output on loopback.

```sh
bash integrations/examples/editor/build.sh
python3 dist/editor/serve.py
```

Open the printed URL. Choose **C17 · A08**. Set the source to **Access B · port-right**, destination to **Build 02 · port-left**, and label to **C17 · B08**. Apply the draft, switch to Plan and check the orange cable. Undo and redo, save, then download the project. Saving stages a copy in this browser tab. Refreshing discards the copy. The server never accepts writes.

## Present a cable move

Use Node 24. First [export the office network with its baseline and video](../export/). From the repository root run `bash integrations/examples/publish.sh review`. The script installs Chromium for the Slidev PDF. Serve the printed `public` path with `python3 -m http.server 8000 --bind 127.0.0.1 --directory PATH`. Open these paths at http://127.0.0.1:8000.

- `/handbook/` opens the Astro wiring plan. Follow the link to the Starlight rack view. Each source fence compiles to a linked SVG. Both pages work with JavaScript disabled. Change the base in the Astro config, Markdown link and compiler together if you move the site.
- `/talk/` opens Slidev. Press the right arrow to disconnect A08. Replay the change or advance to B08. Leaving the slide stops playback. Serve numbered routes with a fallback to `/talk/index.html` for direct links. Download `/talk/slidev-exported.pdf` for the three stills.
- `/marp.html` is self-contained. Print in landscape with background graphics and no margins. The three steps work without JavaScript. Expand the replay below the third page to watch the captioned MP4.

Serve only `public`. The slides contain device names, port labels and speaker notes. Review those before sharing. The two projects themselves stay outside the site. To run keyboard and offline checks, install Python Playwright and Chromium, then run `python3 integrations/test/publishing.py PATH OUTPUT_FOLDER`.

For hands-on changes try the [campus, cloud and data pipeline projects](industries/).
