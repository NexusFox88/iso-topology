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

Send the whole revision folder, including both SVGs. The reader uses the files next to it. A teammate who wants to make changes can open `project.isotopo.json` in [Studio](/guides/preserve-diagram-layout).

## Edit a copy in Studio

```sh
isotopo serve agent.isotopo.json
```

Rename Terminal to **Test runner** and save. Check that both arrows kept their direction. Open the filename menu and choose **Check and export revision**. Studio writes the result to a sibling folder ending in `.exports`.

For your own YAML, start with `isotopo design --readable architecture.yaml preview`. Add `--width 960` for a README or `--width 1600` for a wide slide. If the check flags a small label, use the width your audience will actually see. Split a dense diagram into smaller views when the page is narrow.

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

[Orders](/assets/reading/orders-zh.isotopo.json) · [Knowledge base](/assets/reading/knowledge-base-zh.isotopo.json) · [Answer review](/assets/reading/answer-review-zh.isotopo.json)
