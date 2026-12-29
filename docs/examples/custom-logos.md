---
title: "Draw a parcel network with your own SVG logos"
sidebarTitle: "Custom logos with Kite"
description: "Give an agent a folder of SVGs. Replace the dispatch mark in Studio and open the finished diagram offline with just the project file."
mode: "wide"
---

The delivery team has a new logo. You have the dispatch diagram. Your colleague has neither the artwork folder nor access to your laptop. What do you send?

[**Kite’s editable project**](/assets/kite/kite.isotopo.json) contains all seven marks. Open it in [Studio](/guides/studio), double-click the lime hub and choose **Icon & Text → Replace…** to try your own.

![Orders and Depot feed the lime Kite Hub. The hub assigns Fleet and writes Ledger. Fleet updates Tracking.](/assets/kite/kite.svg)

[Watch the 34-second demo](#replace-the-dispatch-mark) · [Full-size SVG](/assets/kite/kite.svg) · [PNG](/assets/kite/kite.png) · [Before the edit](/assets/kite/draft.isotopo.json) · [中文](/zh/examples/custom-logos)

## Start with a folder of logos

Kite is a fictional parcel carrier. A customer order arrives by way of **Store → Orders**. A barcode scan comes straight from **Depot**. They meet at the same dispatch service. This distinction matters when a shipment is booked but the parcel hasn't arrived.

Download the [Kite exercise](https://nexusfox88.github.io/iso-topology/files/f83762963eab1d70b0919be77a55a912257e21f701eb0680d75f2e92c0ac8181/kite-v1.zip) and unpack it. Give your coding agent access to that directory. For a fresh drawing, use only `brief.md` and `brand/` as inputs. The eight SVGs include a spare, `kite.svg`, for the designer.

```text wrap
Read brief.md and list the SVGs in ./brand/. Use iso-topology to draw the six links in the brief. Match filenames to services, use dispatch.svg for Dispatch and leave kite.svg for my edit.

Embed each SVG in its node. Save draft.isotopo.json and draft.svg. Check that the white marks are visible on purple, then open the project in Studio.
```

The diagram above uses a specific layout. To reproduce it exactly, [install iso-topology](/getting-started/01-install) and run these commands in the exercise folder with Python 3.

```bash
python3 embed.py
isotopo design kite.yaml draft
isotopo studio draft/project.isotopo.json
```

The supplied script reads the SVGs referenced by `network.yaml` and writes their bytes into `kite.yaml` as data URIs. An icon path such as `./brand/orders.svg` by itself still depends on a file. Use self-contained SVGs you have permission to share. Anyone with the project can extract the embedded images.

## Replace the dispatch mark

Open the address printed by Studio. To jump straight here with the bundled [draft](/assets/kite/draft.isotopo.json), run `isotopo studio draft.isotopo.json` on a copy. Studio saves changes to the file you open.

1. Fit the canvas and double-click **Dispatch**. Choose **Icon & Text**.
2. Change the label to **Kite Hub**. Scroll to **Icon**, select **Replace…** and pick `brand/kite.svg`.
3. Click **Update** and wait for the save. The arrow becomes a three-piece kite. The six connections stay in place.

<video data-caption-en="https://nexusfox88.github.io/iso-topology/files/18a9fecb609475f16d287da1de5f2d391a960a6df134842958a09f316118fbba/en.vtt" data-caption-zh="https://nexusfox88.github.io/iso-topology/files/55b0cc3cea16f8d46b96ece80a8a119734c0ae7bb744e754bbe48c494fd108c2/zh.vtt" controls playsInline preload="none" width="100%" crossOrigin="anonymous" poster="/assets/kite/brand-folder.png" aria-label="From local SVGs to a new logo in Studio and an offline export">
<source src="/assets/kite/walkthrough.mp4" type="video/mp4" />
<track kind="captions" src="https://nexusfox88.github.io/iso-topology/files/18a9fecb609475f16d287da1de5f2d391a960a6df134842958a09f316118fbba/en.vtt" srcLang="en" label="English" />
<track kind="captions" src="https://nexusfox88.github.io/iso-topology/files/55b0cc3cea16f8d46b96ece80a8a119734c0ae7bb744e754bbe48c494fd108c2/zh.vtt" srcLang="zh" label="中文" />
</video>

The silent recording starts with the source Codex wrote. It replays the local commands, then shows the Studio edit using browser automation at 0:09. At 0:25 the CLI loses access to the network and the brand folder. Its offline SVG matches the approved export byte for byte. [Download MP4](/assets/kite/walkthrough.mp4).

## Hand off one file

Copy the project Studio just saved into an empty directory as `kite.isotopo.json`. With the CLI installed, disconnect from the network and run these commands there.

```bash
isotopo design kite.isotopo.json review
isotopo studio kite.isotopo.json
```

Open `review/topology.svg`. Look for the kite in the center, the Depot barcode and the pin on Tracking. In Studio, try renaming Fleet and reload after saving. Share the project for further edits and the exported SVG for viewing.

[Adapt the Gallery template](/guides/start-from-gallery#custom-logos) · [Check a diagram change in CI](/articles/verify-architecture-diagram-changes)

[Inspect the saved project in VS Code](/integrations/vscode)
