---
title: "Webhook failure handling: receipt, retries and parked events"
sidebarTitle: "Webhook failures"
description: "An editable webhook architecture separating invalid signatures, durable receipt, retryable processing and exhausted retries. Includes deduplication and replay review questions."
---

A webhook can fail before your application accepts it, or after the event is safely stored. Draw those two moments separately so the team knows who retries the work.

[Use this with your agent](/guides/start-from-gallery#webhook-recovery) · [Download template](/assets/gallery/webhook-recovery.yaml) · [Full SVG](/assets/cases/webhook-failure-handling.svg) · [PNG](/assets/cases/webhook-failure-handling.png)

![Orthographic webhook decision diagram separates accepted work, invalid-signature rejection, successful effects and exhausted retries](/assets/cases/webhook-failure-handling.svg)

## Follow the receipt boundary

The sender delivers an event to signature verification. Valid events are persisted in a durable inbox. A worker processes accepted work and applies the effect. Amber marks invalid-signature rejection; coral marks processing that has exhausted its retry budget. The top-down composition makes each branch and terminal outcome explicit; the source can also be exported isometrically.

The diagram is a provider-neutral teaching design. Its arrows represent event handling, not every HTTP response. **A successful HTTP acknowledgement follows durable receipt**, before asynchronous business processing finishes. If persistence fails, do not report successful receipt. Stripe's [webhook guidance](https://docs.stripe.com/webhooks) covers signature checks, duplicate deliveries and asynchronous processing for Stripe integrations.

## Keep two retry responsibilities distinct

| Failure | Who owns the next action? | What to retain |
| --- | --- | --- |
| Invalid signature | Reject and investigate configuration or source | Safe diagnostic metadata; never bypass verification |
| Receipt cannot be persisted | Sender may retry according to its delivery policy | Delivery identifier and receipt failure |
| Transient processing failure | Application worker applies a bounded backoff policy | Attempt count, next-attempt time and error class |
| Retry budget exhausted | Operator reviews the parked event | Original event reference, failure history and replay decision |

The worker's retry policy is represented by its label. The picture does not prescribe a broker or draw a separate retry queue. Decide the backoff, maximum attempts, time budget and non-retryable error classes for your application.

## Make duplicate delivery safe

Use a durable receipt key with the provider or account scope and event identity. A duplicate receipt should find the existing processing state. Also make the business effect idempotent: a receipt table alone cannot prevent a crash between applying an external effect and recording completion.

Record ordering assumptions. If a later event can arrive first, decide whether to reconcile from current provider state, reject an invalid transition, or defer the event. Keep manual replay subject to the same deduplication and authorization rules.

## Make the next change

Use the [Agent request](/guides/start-from-gallery#webhook-recovery) to adapt the sender and effect to your integration. Then ask for a replay review view showing who selects a parked event and how it returns to the same safe processing path. Preserve the intake view for readers who only need delivery semantics.

With the [CLI installed](/getting-started/01-install):

```bash
isotopo validate webhook-recovery.yaml
isotopo serve webhook-recovery.yaml
```

For an incremental source-edit example, see [adding a queue while keeping the drawing](/articles/edit-architecture-diagrams-with-ai). [Back to the Gallery](/gallery).
