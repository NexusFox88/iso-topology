# Place a diagram on a slide or a board

Both panes use the [same two local image folders](../). Try a disposable presentation or board. The host adapters have simulated tests only. Treat shared slides and boards as uploads to their providers. Only choose PNGs approved for everyone with access.

Host just the files in this directory over HTTPS on an origin you control. Serve `.mjs` with a JavaScript MIME type. The pages load their respective vendor SDKs. Keep the project, receipts and image folders outside the web root.

## PowerPoint

Sideload `powerpoint.xml` in a development environment. Its default address is `https://localhost:3443/slides.html`. Set the source to your own HTTPS endpoint if needed. Use a blank landscape slide.

1. Open the task pane. Choose the plan from `office-a/upload` and click **Insert a copy**.
2. Move the shape and add a text box beside it. Select only the diagram.
3. Choose the corresponding PNG from `office-b/upload` and click **Refresh selected**. Confirm the orange connection changes to Access B. The slide position and adjacent text should remain intact.

The pane uses a [picture fill](https://learn.microsoft.com/en-us/javascript/api/powerpoint/powerpoint.shapefill?view=powerpoint-js-preview) on a rectangle. It checks for PowerPointApi 1.8 before creating or changing shapes. The shape tag contains the opaque export filename. The slide has no live connection to your project.

| Target | Verification still needed |
| --- | --- |
| PowerPoint desktop | Sideload, move and refresh, save and reopen. Check the picture and notes. |
| PowerPoint web | Sideload in the test tenant, check shape selection and permissions, download and reopen. |

On an older host, keep the original shape. Use **Insert → Pictures** to place a copy alongside it. Compare the two before removing anything.

## Miro

Configure a development app with `miro.html` as its URL and `boards:read` and `boards:write` scopes. Install only in a test team. Open the app from a blank board.

Insert the first isometric PNG, add a comment and draw an arrow nearby. Select only the image. Choose its new version and click **Refresh selected**. Confirm the image retains its ID, comment and position. The adapter sets the [image data URL](https://developers.miro.com/docs/websdk-reference-image) and syncs the existing item. If the board rejects a write or the SDK cannot update the image, keep the annotated item and use **Download PNG** to share a separate copy.

## Before refreshing

Both adapters require a matching filename and similar aspect ratio. They cannot verify manual changes to the pixels or certify the underlying source. Use **Insert a copy** if the picture has been retouched. An interrupted host request may have already changed the picture. Inspect the result before trying again.
