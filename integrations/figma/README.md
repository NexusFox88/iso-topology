# Bring a diagram into Figma or FigJam

Need artwork for a one-off review? Drag `plan.svg` or `isometric.svg` from the [handoff folder](../export/) into your file. Keep the original project to make changes in Studio.

## Try the development plugin

This is a local preview. The picker and update logic have browser and simulated host tests. Figma and FigJam application behavior remains unverified. Use a disposable copy of a design file.

1. Create a development plugin in the Figma desktop app to get your own ID. Keep that ID for later updates.
2. Run the commands below from the repository root with the matching CLI. Replace the example ID. Without an ID the build writes only a manifest template.
3. Import `dist/figma/manifest.json` as a development plugin. Open the plugin and choose **Choose files**.

```sh
npm ci --prefix integrations --ignore-scripts
FIGMA_PLUGIN_ID=123456789 node integrations/figma/build.mjs
export ISOTOPO_BINARY=/absolute/path/to/isotopo
node integrations/export/run.js docs/assets/office-network/before.isotopo.json dist/office-before
node integrations/export/run.js docs/assets/office-network/office-network.isotopo.json \
  dist/office-after docs/assets/office-network/before.isotopo.json
```

## Follow C17 from A08 to B08

1. From `office-before`, select `project.isotopo.json`, `layers.json` and `plan.svg` together. Enter `office-network` and click **Insert linked**. Check that C17 goes to Access A.
2. Add a note alongside the artwork inside the outer frame. Leave the generated artwork itself intact.
3. Select the outer frame. From `office-after`, choose the same three files **and** `baseline.isotopo.json`. Choose **Update drawing**. Check the Access B endpoint and the note.

The plugin updates one artwork layer at a time. It checks the reference, projection, previous project hash and current layer contents. If the check fails, insert a separate copy and compare. Moving the frame, changing fonts or changing editor versions may also require a new copy. **Restore link** checks the rendered preview of a single-child frame against the original export. It keeps the existing artwork.

## What travels with the drawing

The file picker reads the project locally. The frame stores the project reference, projection, artwork ID and hashes. The SVG itself can contain visible labels, embedded assets and metadata. Review it before sharing a design. The source files and revision history stay in your handoff directory.

Expect a static import. Ports, live connections and animation do not become native editing tools. Text, clipping, filters and embedded icons may render differently. Edits in the design file do not sync back to Studio. If the host cannot import the SVG or export a comparison, keep a standalone copy.
