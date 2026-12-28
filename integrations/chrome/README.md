# Open a diagram in a local tab

Unpack the extension into a new folder. In a separate Chrome profile, open
`chrome://extensions`, enable Developer mode and choose **Load unpacked**.
Select the folder containing `manifest.json`. This is a development preview.

1. Click the extension icon, then **Open a local diagram**.
2. Choose **Open file** and pick one `.isotopo.json`, YAML or JSON file.
3. Select a device, then switch between **Plan** and **Isometric** to trace its cables.
4. Press **Clear** to release the worker. Open the original in Studio to edit it.

The manifest requests no site, file-system or account permissions. There is
no background worker or content script. The viewer only receives the file
you select. It does not follow references to other files, write a copy or
start a server. Files above 2 MiB or 40 nodes need the native CLI.

To build from the repository root, run `bash integrations/sdk/build-worker.sh`
then `node integrations/chrome/build.mjs`. Load `dist/chrome`. To remove it,
close the tab, remove the unpacked extension and discard its directory.
Your project stays in its original location.
