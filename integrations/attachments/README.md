# Share a diagram without the project

Use this local export to send a wiring plan and an isometric view to a page editor. The PNGs still show every visible label. Review both images before sharing them.

Install [resvg](https://github.com/linebender/resvg) on PATH. From the repository root, build the CLI and create a new folder for the first revision.

```sh
go build -o "$PWD/isotopo" ./cmd/isotopo
export ISOTOPO_BINARY="$PWD/isotopo"
node integrations/attachments/run.mjs docs/assets/office-network/before.isotopo.json office-a
```

Open `office-a/index.html` locally. The orange C17 cable should connect Access A to Build 02. Only attach the two files inside `upload/`. Keep the local receipt and review page alongside your private project. The receipt records the exact project revision and both PNG hashes. The random names keep the local filename out of the upload.

## Confluence Cloud

1. Choose a page with the right audience. Confirm you can add attachments. If you cannot, give the two reviewed images to an authorized page editor through an approved channel.
2. Attach both PNGs and place them on the page. Record a short team revision in the caption, such as **C17 A08**. No macro is required.
3. Before updating, download the current original attachments into a new folder called `current`. Check them against the first receipt. If someone has replaced a view, reconcile the change with the editor first.

```sh
node integrations/attachments/run.mjs --check office-a current
node integrations/attachments/run.mjs docs/assets/office-network/office-network.isotopo.json office-b office-a
```

4. Review `office-b/index.html`. The cable now leaves Access B. Check that the intended page and both originals still match. Upload each replacement to the same page under its existing name using [Confluence attachment versions](https://support.atlassian.com/confluence-cloud/docs/manage-uploaded-files/). Update the caption to **C17 B08**. The two uploads are separate operations. If the second fails, restore the first or finish the pair before announcing the change.
5. Download both originals again into a clean folder and run `--check office-b FOLDER`. Check both views in a page export. Confirm that a restricted reader cannot open the page or either attachment URL. Keep prior versions in mind when changing the audience.

## Notion

Use two [image blocks](https://www.notion.com/help/images-files-and-media) on a page shared only with approved readers. Upload the plan and the isometric view in that order. Give both the same revision caption. For an update, compare the new pair beside the old one before removing the two old blocks. If your editor changes filenames or recompresses downloads, the byte check cannot confirm a match. Compare the visible endpoints and the revision manually.

Only for images already approved for public hosting, you can embed the PNG URLs instead. Test as a reader on desktop and mobile. If an [embed needs a login](https://www.notion.com/help/embed-and-connect-other-apps) or the workspace disallows embeds, keep the uploaded image blocks. Never publish a private project or the local review directory to enable an embed.

## Google Docs and Slides

[Try the bound script](google/) on a disposable copy to refresh one selected diagram.

## PowerPoint and Miro

[Try the slide and board panes](panes/) to update an existing shape or whiteboard image.

## Scope

These commands work offline. They do not authenticate, change page permissions, upload files or lock a page. A successful comparison confirms the two local files against a trusted receipt. Test the target workspace and any exported copy separately.

## Refresh an Office copy offline

Use this when the editor cannot run an add-in and you have permission to edit a local DOCX or PPTX. Start with the original file and two reviewed exports from the same project. The second export must reuse the first folder's attachment names, as in the Confluence example above.

With Python 3.10 or later, run these commands from the repository root. Use a new filename for each output.

```sh
python3 -I integrations/attachments/office.py brief.docx brief-next.docx office-a office-b --view plan
python3 -I integrations/attachments/office.py review.pptx review-next.pptx office-a office-b --view plan --view isometric
```

The first command updates one wiring plan. The second updates both views together. Each selected PNG must match the old export byte for byte and be used just once. Headings, speaker notes, links, captions and picture positions stay as they were. Check any text that mentions the old port, then open the new file to inspect both endpoints.

Use trusted, unsigned documents up to 128 MiB expanded. If the editor recompressed a picture, reused it, or changed the proportions, place a new copy manually. Keep the original and both receipts. Only the embedded PNGs change. The document retains its existing metadata and any external links.
