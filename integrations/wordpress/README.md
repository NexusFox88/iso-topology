# Publish an architecture diagram in WordPress

Insert the **Architecture diagram** block in the block editor. Choose a local
`.isotopo.json` file, then select **Isometric** to show the layout or **Plan**
to trace a connection. You can try the [office network](https://iso-topology.beauty/solutions/office-network).

1. Check the labels. The local preview is visible only to you in the editor.
2. Enter alternative text in the block settings. Describe the relationship a reader needs to know.
3. Choose **Insert PNG**. WordPress uploads that image to Media Library immediately.
4. Save or publish the post. Readers see a normal image, even with JavaScript disabled.

**Change project** opens a new preview. **Cancel** leaves the existing image intact.
**Replace with PNG** uploads another image and clears the previous download link.
WordPress retains earlier uploads. If you cannot upload media, choose **Download PNG**
and send the image to an editor who can.

## Share an editable copy

The block does not upload your project. In block settings you can explicitly
add a link to a public HTTPS `.isotopo.json` file. Anyone who can read the page
can follow that link. Use a file you have already published without access tokens.
To update a diagram, reopen the original in Studio and choose the revised file.

The editor runs a local WebAssembly worker. Use a trusted WordPress installation
that serves the plugin assets locally and allows workers. The lightweight build
accepts self-contained projects up to 2 MiB and 40 nodes. Use the desktop CLI for
larger files and place the exported image in a standard Image block.

## Build the plugin

With Go, Node, Python and zip installed, run these commands at the repository root.

```sh
npm ci --prefix integrations --ignore-scripts --no-audit --no-fund
bash integrations/sdk/build-worker.sh
node integrations/wordpress/build.mjs
(cd dist/wordpress && zip -qr ../iso-topology-wordpress.zip iso-topology)
```

Upload `dist/iso-topology-wordpress.zip` under **Plugins → Add Plugin → Upload Plugin**
and activate it. Use WordPress 6.5 or later. Keep the directory named `iso-topology`.
