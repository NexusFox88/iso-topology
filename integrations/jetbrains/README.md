# Preview an architecture diagram in PyCharm

This preview targets macOS on Apple Silicon and PyCharm 2025.1.2. It includes the local renderer. No Node server or cloud account is required.

1. Build the ZIP below. In **Settings → Plugins**, use **Install Plugin from Disk** and select the ZIP. Restart the IDE when prompted.
2. In a trusted project, right-click an [.isotopo.json file](https://iso-topology.beauty/solutions/office-network) and choose **Preview Architecture Diagram**. Local YAML and JSON sources also work.
3. Switch to **Plan** to trace the cable. Choose **Isometric** to see how the equipment is arranged. The preview follows unsaved edits to that file.
4. Choose **Export SVG** and a new filename. The export uses the visible projection. Existing files are protected.

If rendering fails, **Show issue** opens the source. Line numbers in the diagnostic take precedence. When the renderer cannot identify a location the editor opens at the start. The preview supports up to 40 devices and 2 MiB of source.

## Continue in Studio

Save a project or YAML file in the IDE first. Choose **Open Studio**, then **Continue in browser** to start the local editor. Studio writes directly to that file. Finish in the browser and choose **Stop Studio** before editing the file in PyCharm again. Closing the project also stops the server. Standalone JSON diagrams can be previewed and exported only.

## Build from the repository root

```sh
IDE_HOME="/Applications/PyCharm.app/Contents" bash integrations/jetbrains/build.sh
```

Use the path to your local installation. The ZIP is written to `dist/jetbrains/`. The build uses the IDE's bundled Java 21 compiler, Go, Python 3 and zip.

To check the packaged renderer and Studio lifecycle, use the same IDE_HOME with `bash integrations/jetbrains/check.sh`. This builds a fresh ZIP and tests it in a temporary directory.
