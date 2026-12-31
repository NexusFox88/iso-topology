---
title: "Share an architecture diagram for review"
sidebarTitle: "Share a diagram"
description: "Follow a request and its reply, switch between two views and send an offline copy that a teammate can edit in Studio."
---

When the agent runs tests, which way do the results travel? The two arrows at the top right connect the same pair of components. They carry different messages.

![A coding agent sends run tests to the terminal. The results arrow points back to the agent.](/assets/reading/coding-agent.svg)

[Editable project](/assets/reading/coding-agent.isotopo.json) · [Plan view](/assets/reading/coding-agent-plan.svg) · [Full-size diagram](/assets/reading/coding-agent.svg)

## Follow both directions

With [iso-topology installed](/getting-started/01-install), run these commands in an empty directory. The project already contains the source and layout.

```sh
curl -fsSL https://iso-topology.beauty/assets/reading/coding-agent.isotopo.json -o agent.isotopo.json
isotopo design --deliver agent.isotopo.json handoff
```

The command prints the path to the checked project. Open **read.html** beside it in a browser. No server is needed.

1. Choose **run tests** under **Follow a connection**. Step along the line to Terminal.
2. Switch to **Plan**. The same arrow stays selected. Choose **results** and follow it back to Coding Agent.
3. Return to **Overview**. On a phone, pick a connection from the list below the diagram to read it at a larger scale.

Use the **1×** button to cycle between 1×, 1.5× and 2×. With focus on the diagram, use **←** and **→** to follow the selected line. Press **Esc** to return to the overview. Reloading the page restores the view, connection, step and zoom from the URL.

Send the whole revision folder so the reader can load both SVGs. To make a change, open `project.isotopo.json` in [Studio](/guides/preserve-diagram-layout).

## Find a missing connection before sharing

An upload reaches image review and leaves an audit record. Why can’t the CDN retrieve the image? In the [draft](/assets/reading/uploads-draft.yaml), the review service never writes to the object store. Rendering the draft faithfully would still leave that step out.

![The repaired diagram shows two outputs from Image review, one to the audit log and one to the object store. The CDN reads from the store.](/assets/reading/uploads.svg)

[Edit the corrected project](/assets/reading/uploads.isotopo.json) · [Plan view](/assets/reading/uploads-plan.svg) · [Original request and inventory](/assets/reading/uploads-requirements.yaml)

Choose one language and download its two files to an empty folder. Freeze the inventory separately so you can check a drawing against the request that prompted it.

**English labels**

```sh
curl -fsSL https://iso-topology.beauty/assets/reading/uploads-requirements.yaml -o requirements.yaml
curl -fsSL https://iso-topology.beauty/assets/reading/uploads-draft.yaml -o draft.yaml
```

**Chinese labels**

```sh
curl -fsSL https://iso-topology.beauty/assets/reading/uploads-zh-requirements.yaml -o requirements.yaml
curl -fsSL https://iso-topology.beauty/assets/reading/uploads-zh-draft.yaml -o draft.yaml
```

After downloading one pair, run both commands in that folder.

```sh
isotopo design --seal-requirements requirements.yaml contract.json
isotopo design --deliver --requirements contract.json draft.yaml handoff
```

The last command should stop with `missing_edge` for `review → store`. Check that hop in `requirements.yaml`. The brief explicitly puts the object store after image review, so you can authorize the repair.

```sh
isotopo design --deliver --requirements contract.json --repair-missing draft.yaml handoff
```

Look for **5/5 direct links** and **1 restored**. Open `read.html` in the printed revision folder and select **Image review → Object store**. Switch to **Plan** and check that the audit link still has its own destination. The original `draft.yaml` stays unchanged.

For a teammate who wants to edit, copy `project.isotopo.json` out of the revision and open it with `isotopo serve project.isotopo.json`. In Studio, open the **5/5** check to see the required links. To share a static copy, keep `details.md` together with its `detail-*.svg` files.

The count covers the links in the frozen inventory. If a request only says “sync with storage”, ask which component writes the data before adding an arrow. [Checking a later edit](/reference/options#check-every-hop) uses the saved project as the starting point.

## How do I tell two connections apart on a phone?

Open `read.html`. The first connection shows its endpoints and direction above the diagram. Tap it for a close look or pick another connection from the list. Two calls between the same endpoints have different numbers. Numbers follow source order and carry no timing information.

When you [check a delivery against a frozen inventory](/reference/options), the same folder includes `details.md`. Open it without scripts or embed a sheet in Markdown. Keep the relative path intact.

```md
![Connection details](detail-001.svg)
```

`coverage.json` maps each sheet to node IDs and zero-based connection indexes. Use the sheets to read names and actions. Open `topology.svg` or `plan.svg` to inspect the actual routing. Copy the whole folder and edit the project outside it. If a sheet is missing or changed, the next delivery will stop until you restore it or use a new directory.

## Where do the two lines cross?

[Open the isometric diagram](/assets/reading/telemetry.svg) and follow the blue line from **Payments** to **Monitor**. It crosses the green line from **Orders** to **Metrics**. The gap in the green line marks an overpass. Each service sends its own signal directly to its destination.

![The Payments line passes over the Orders line. The two routes have separate endpoints.](/assets/reading/telemetry.svg)

[Editable project](/assets/reading/telemetry.isotopo.json) · [Plan view](/assets/reading/telemetry-plan.svg)

Save the project as `telemetry.isotopo.json` and run this command beside it.

```sh
isotopo design --deliver telemetry.isotopo.json signals
```

Open `read.html` in the new revision. Select **Payments → Monitor** and switch to **Plan**. The line may bend differently. Its endpoints stay the same. In `report.json`, `route-bridge` identifies a marked crossing. Check any `route-crossing` separately.

Try removing only **Payments → Monitor** in a copy of the project. You should still see **Orders → Metrics** and eight connections in total.

## Edit a copy in Studio

```sh
isotopo serve agent.isotopo.json
```

Rename Terminal to **Test runner** and save. Check that both arrows kept their direction. Open the filename menu and choose **Check and export revision**. Studio writes the result to a sibling folder ending in `.exports`.

Start a new diagram with `isotopo design architecture.yaml preview`. Use `--width 960` for a README or `--width 1600` for a wide slide. Check the result at the width readers will see. [Choosing a layout](/guides/scene-design) covers saved positions and manual routes.

## Review an order event

An order enters through the load balancer. Which service updates stock? Follow **Orders → Kafka → Inventory**. The call from Payments to Stripe takes a separate route.

![Orders publishes to Kafka and Inventory consumes the event. Payments calls Stripe outside the cluster.](/assets/reading/orders.svg)

[Editable project](/assets/reading/orders.isotopo.json) · [Plan view](/assets/reading/orders-plan.svg) · [Full-size diagram](/assets/reading/orders.svg)

To send a review question with the drawing, save the project as `orders.isotopo.json` and run the following command.

```sh
isotopo design --deliver --review-title "Order processing" --review-summary "Which service updates stock?" orders.isotopo.json handoff
```

The extra `review.svg` carries the question and a key for the dashed monitoring link. Use `topology.svg` for a document that already has its own heading.

## Check what changed between revisions

In this knowledge base, the ingestion job writes vectors and the search service reads them. The second revision adds a review step between the model and the client. Compare the position of the database and the path to Analytics.

![The model sends a draft through Review before an answer reaches the web client.](/assets/reading/answer-review.svg)

| Revision | Editable file | Views |
| --- | --- | --- |
| Before | [Knowledge base](/assets/reading/knowledge-base.isotopo.json) | [Plan](/assets/reading/knowledge-base-plan.svg) · [Isometric](/assets/reading/knowledge-base.svg) |
| After | [Answer review](/assets/reading/answer-review.isotopo.json) | [Plan](/assets/reading/answer-review-plan.svg) · [Isometric](/assets/reading/answer-review.svg) |

Download both projects as `before.isotopo.json` and `after.isotopo.json`. Ask your coding agent to check the change.

```text
Run isotopo review before.isotopo.json after.isotopo.json.
Identify the new node and the two added connections.
Check whether any existing nodes moved or the analytics path changed.
Report the differences before making any edits.
```

For an automated handoff, point your script at `handoff/current.json`. Its `revision` field names the last successful folder. A failed check leaves that pointer in place. By default the check compares the submitted source with the drawing. If a connection was missing from the source too, supply an independently reviewed [expected graph](/guides/scene-design#hand-off-a-diagram-someone-else-can-edit) with `--expect-graph`.

### Projects with Chinese labels

[Image uploads](/assets/reading/uploads-zh.isotopo.json) · [Orders](/assets/reading/orders-zh.isotopo.json) · [Knowledge base](/assets/reading/knowledge-base-zh.isotopo.json) · [Answer review](/assets/reading/answer-review-zh.isotopo.json) · [Service monitoring](/assets/reading/telemetry-zh.isotopo.json)
