---
title: "Keep multiple architecture diagrams consistent"
sidebarTitle: "Keep views consistent"
description: "Use one authored inventory to generate request and ownership diagrams, detect model drift, and update both SVGs in GitHub Actions. Includes a runnable example."
---

If the nodes and connections stay the same, keep **one project**. Render it with `--projection top` for a plan and `--projection iso` for a 2.5D view. [Try both on a leaf-spine network](/solutions/data-center-network) and compare the changed ports in Git.

For a handoff between operations and management, [move one cash register to a new switch](/articles/switch-migration-wiring-diagram). Review the wiring in a pull request and put the isometric view in the change brief.

If the arrows mean different things in each diagram, keep their shared IDs and labels in one authored inventory, then generate each view's diagram document. Give each view its own relationship rules. This avoids renaming a component in one picture while leaving another picture behind. [中文](../zh/guides/keep-diagram-views-consistent.md).

The [runnable shared-inventory example](https://github.com/NexusFox88/iso-topology-diagrams-example/tree/main/multi-view) implements this pattern with a Kubernetes request view and an ownership view. Its small Python generator belongs to the example repository; iso-topology itself does not provide automatic synchronization between arbitrary diagram files or import a live cluster.

## Keep a checkout slide in sync with the detailed drawing

[Download the payment project and five views](https://nexusfox88.github.io/iso-topology/files/9fe5677364a4f5de0fab0126a0dda1bbfb7302ad8bdc3ca2d02166d875e52dc3/payment-views.zip). Open `views.html` and compare `view-payment.svg` with `view-writes.svg`. A shopper can see the return page before the order is confirmed. The writes view follows the separate event that updates the order.

![Checkout splits into two paths, one returning to the customer and one checking the payment event before confirmation.](/assets/handoffs/payment.png)

The briefing hides the cart and folds fraud screening into Checkout. The engineering overview keeps all nine parts. To rename Checkout on the slide alone, change `labels.api` under `briefing` in `views.yaml`. To change the API in every view, edit `project.isotopo.json` in Studio. With version 0.30.0 or later, rebuild in a new folder.

```sh
isotopo bundle project.isotopo.json updated --views views.yaml
isotopo bundle project.isotopo.json updated --views views.yaml --check
```

Check `manifest.json` for original edge IDs and hidden parts. In Studio, choose **Export → Both views + project → Add audience views** to include a view specification. The bundle includes the full source. For a restricted audience, share just the approved slide or image.

[Review the payment handler](/solutions/payment-processing) · [Get an AWS deck](/solutions/aws-multi-az) · [Give an installer a patch list](/guides/switch-shutdown)

## Hand off both views of the same wiring

Download the [store project](/assets/solutions/store-pilot.isotopo.json) and open it in Studio. Under **Export → Both views + project**, select **Start and end**. Choose **Router** and **Till 2**. The highlighted path should run through **SW-02** in both views. If several paths connect the endpoints, choose **Pick connections in order** and select each cable by its ports.

Add a note for the next shift and download the ZIP. Send the original views with the highlighted pair so the reader can still check the other till. The project includes the source, comments and layout. Check those before sharing it outside the team.

The equivalent CLI export and a repeat check use the same input file, flags and tool version.

```bash
isotopo bundle store-pilot.isotopo.json handoff --from edge --to lane2
isotopo bundle store-pilot.isotopo.json handoff --from edge --to lane2 --check
```

Open `handoff/README.txt` for the endpoints. To edit offline, run `isotopo studio handoff/project.isotopo.json` with the installed CLI. A matching bundle shows that the files belong together. To check which cables changed, [compare against the old project](/articles/verify-architecture-diagram-changes).

## Separate shared identity from view-specific relationships

The [Kubernetes tutorial](../examples/kubernetes-architecture.md) explains why a Service-to-Pod request edge differs from a ReplicaSet-to-Pod ownership edge. The two views share the same conceptual Pods but answer different questions.

The example's `inventory.json` owns the Pod IDs, labels, scope and state. `scripts/views.py` supplies the fixed objects, edges and placement for each view. It generates two JSON diagram documents and a scope note; the renderer then produces two SVGs.

| Authoritative input | Derived output | What an edit changes |
| --- | --- | --- |
| Pod ID and label in the inventory | Pod objects in both JSON documents | Shared identity in both views |
| Replica list in the inventory | Both node lists and their appropriate edges | Which conceptual replicas appear |
| View rules in the generator | Service or ReplicaSet connections | The meaning of each diagram |
| Renderer revision | SVG output | Rendering behavior and layout details |

The inventory is an example-specific format. The generated files are diagram documents, not Kubernetes manifests. Keep scope notes separate from DSL fields that the renderer does not recognize.

## Run the example

Clone the [example repository](https://github.com/NexusFox88/iso-topology-diagrams-example). Use Python 3.10 or later and the renderer revision pinned in its shared-inventory workflow. Then run:

```bash
python3 -m unittest discover -s scripts -p test_views.py -v
python3 scripts/views.py
python3 scripts/views.py --check
ISOTOPO_BIN=/absolute/path/to/isotopo bash scripts/render-views.sh
```

The generator uses only Python's standard library. `--check` detects missing or changed generated models without writing. The render script regenerates the models, validates both, and redraws the SVGs.

Rename a Pod label in `multi-view/inventory.json`, keeping its ID. Re-run the render script and review the inventory, both generated documents, and both SVGs together. If there are fewer than three Pods, add another with a unique ID. The compact example deliberately accepts one to three Pods; this is a limit of its teaching layout, not the renderer.

## Review the CI artifact before merging

The example's [workflow](https://github.com/NexusFox88/iso-topology-diagrams-example/blob/main/.github/workflows/multi-view.yml) tests identity propagation, stale-file detection and invalid IDs. It builds a pinned renderer and publishes a `shared-inventory-views` artifact with the inventory, generated models, scope note and images.

Pull requests do not push generated changes. After a source-only inventory change reaches main, the workflow can commit both updated models and images. Branch protection may reject that bot commit; use the artifact through the repository's normal review process in that case.

This pipeline synchronizes **authored inventory → diagram documents → images**. It does not synchronize application code or cluster state into the inventory. See [diagrams from code](./architecture-diagrams-from-code.md) for that separate evidence-gathering step.

## Choose where the next edit belongs

Editing a generated JSON document directly creates a change the generator will overwrite. If a view needs a reusable rule, change the generator. If you want an independent drawing, copy the document outside the generated directory, then edit the copy in Studio. That copy becomes a new source of truth and no longer follows this inventory automatically.

When adapting the inventory to your cluster, check Pod labels, selectors and owner references against the deployment you are documenting.

[Edit an AI-generated diagram](./edit-ai-generated-diagrams.mdx) · [Choose a diagram format](./choose-format.md) · [Publish diagrams](../getting-started/05-publishing.md)

If the views describe different points in time, keep their states explicit: [current and target architecture](./current-and-target-architecture.md).

## Follow Till 2 between views

In Studio, open **Export → Both views + project → Follow object**. In a downloaded bundle, open `views.html`. Choose Till 2 in the drawing or the object list. Press → for the isometric view and ← to return. The chosen route stays marked. The top face outline follows the selected object.

For straight, aligned connections between equal-height rectangular devices with local glyphs, the bundle can include `turn.svg`. This plays once from the top view to the isometric view. When geometry, icons or routes require a different presentation, the locator switches between the original drawings. Split paths or assets that cannot be embedded can prevent an interactive preview. The original static views remain in the bundle.
