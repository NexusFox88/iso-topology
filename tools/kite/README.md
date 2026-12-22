# Kite parcel network

Kite is a fictional parcel carrier. All eight marks in `brand/` were drawn for
this exercise. The diagram and marks use the repository's Apache-2.0 license.

## Try an edit

With iso-topology installed, copy `draft.isotopo.json` to `work.isotopo.json`,
then run `isotopo studio work.isotopo.json`. Fit the canvas. Double-click
Dispatch, choose Icon & Text, rename it Kite Hub and use Replace to select
`brand/kite.svg`. Click Update and wait for the file to save.

Copy only `work.isotopo.json` to a new directory. There, run
`isotopo design work.isotopo.json review`. Inspect `review/topology.svg`.
The reference result is `kite.isotopo.json`. Keep the edited project to
continue work. The CLI must already be installed for offline use.

## Build the draft from the folder

Give your coding agent `brief.md` and the eight files in `brand/` to draw
its own version. To reproduce the supplied composition exactly, use Python 3
and the CLI in the unpacked directory. The script writes kite.yaml.

```sh
python3 embed.py
isotopo design kite.yaml draft
isotopo studio draft/project.isotopo.json
```

The template is specific to this example. It embeds the seven referenced
SVG files and leaves kite.svg for the Studio edit. Use self-contained,
trusted artwork. A relative path alone does not travel with the project.
Three external-icon contrast warnings refer to the white marks on purple.
Check the output at the width you intend to share.

[Walkthrough](https://iso-topology.beauty/examples/custom-logos) · [中文教程](https://iso-topology.beauty/zh/examples/custom-logos)
