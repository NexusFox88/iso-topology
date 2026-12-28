# Refresh a diagram in Google Docs or Slides

This is a [bound Apps Script](https://developers.google.com/apps-script/guides/bound) prototype. The picker runs in a browser. The host tests use simulated Docs and Slides objects. Try it on a disposable document first.

1. Prepare [two revisions](../) of the Office diagrams locally. Keep `office-a` and `office-b`. For the second revision, supply the first folder so the names stay consistent.
2. Open **Extensions → Apps Script** in a fresh Google document or presentation. Copy `Code.gs` into the script editor. For a presentation change `HOST` from `'docs'` to `'slides'`. Add an HTML file named `Picker` with the contents of `Picker.html`.
3. Save and reopen the document. Review the script and authorization prompt before running it. This prototype uses the current file and its document properties. It sends the selected PNG to Google. Keep the source project, local receipt and other files private.
4. Choose a PNG to see it in the dialog before sending it. Click a port to magnify it, or use **Actual size** and the arrow keys. Press **Escape** to fit the image again. The old and new exports share a filename. Check the visible cable label each time.
5. If scripts or edits are blocked, give the approved images from `office-b/upload/` to an authorized editor for manual replacement. No public URL is needed.

You can also open `Picker.html` directly on your computer for a local preview. Insert and refresh stay disabled outside the editor. The picker expects the original files in `upload/` (up to 1,920 pixels per side). It rejects extra PNG metadata and trailing data. Review the visible labels before sharing.

## Docs

Place the cursor in an empty paragraph between two lines of text. Select **Diagram → Insert or refresh a PNG**. Choose the plan in `office-a/upload/` and click **Insert a copy**. Select just that image, reopen the dialog and choose the plan in `office-b/upload/`. Click **Refresh selected**. Confirm that the orange cable now starts at Access B and the surrounding paragraphs match the original.

## Slides

Prepare two regular slides with headings and speaker notes. Insert the wiring plan on the first slide and the isometric view on the second. Use the first pair to follow C17 from Access A to Build 02. Refresh each selected picture with its corresponding second image. Check Access B on both pages and compare speaker notes. Export a PDF and reopen it offline. The diagrams are flat pictures. Project editing, playback and the refresh link do not travel with the PDF.

Refresh checks the stored filename, current image bytes and picture proportions. If you added a hyperlink, use **Insert a copy** to keep the link on the original. Refresh preserves the picture description. Recheck crops, captions and styling after an update. Changing the image title breaks the reference. Copied pictures can share one reference. Insert a separate copy if you need independent revisions. Keep the same view and aspect ratio when updating. Use file version history if a network or permission error interrupts a refresh.

[Refresh a local DOCX or PPTX copy](../#refresh-an-office-copy-offline) if the host cannot update the picture and you have an editable export.
