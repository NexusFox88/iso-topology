---
title: "The RAG answer was right. Did Gemini see the right document?"
sidebarTitle: "Google Cloud · RAG evaluation"
description: "Trace a passage from Cloud Storage through AlloyDB to Gemini. Run a four-row SQL experiment to separate retrieval failures from prompt assembly and answer errors."
mode: "wide"
---

A customer asks, “Can I return an item after 21 days?” Gemini says yes. The policy allows returns within 30 days. The test passes. Then you discover that the application sent Gemini an expired policy that allowed **45 days**.

*This exercise uses synthetic policies and traces. An AI agent wrote the walkthrough and drew the architecture with iso-topology. The SQL was tested in SQLite.*

The two policies agree on day 21. An answer-only test has no way to tell them apart. Asking about day 35 makes the difference visible, but even that won't tell you where the stale document entered the request. For that, follow one passage through the architecture.

## Three jobs share the same data

![Blue ingestion and green serving share an embedding model and AlloyDB. A separate yellow evaluation path reads reference cases and logged answers.](/assets/cloud-traces/google.png)

*Figure 1. An adaptation of Google's [AlloyDB RAG reference architecture](https://docs.cloud.google.com/architecture/rag-capable-gen-ai-app-using-vertex-ai). AI-assisted illustration using [Google Cloud icons](https://cloud.google.com/icons).*

The blue area runs when a document changes. The green area runs when a customer asks a question. The yellow area runs when someone wants to measure the system. Each has a different clock.

AlloyDB sits between them. The indexer writes passages and vectors. The serving application searches those vectors. The evaluator reads a separate set of reference cases. The outer dashed line carries information from logged answers in BigQuery back to the evaluation job. A slow evaluation run can finish after the customer closes the chat.

<video controls playsInline preload="none" width="100%" poster="/assets/cloud-traces/google.png" aria-label="Indexing, serving and evaluating a return policy">
<source src="/assets/cloud-traces/google.mp4" type="video/mp4" />
</video>

[Watch the 25.5-second request trace](/assets/cloud-traces/google.mp4) · [Full-size diagram](/assets/cloud-traces/google.png) · [Edit in iso-topology](/assets/cloud-traces/google.isotopo.json)

The animation follows a request with the current policy. At 00:06.5 the question arrives. Follow the green lines to the embedding model and back. At 00:09.5 the application sends a vector to AlloyDB. Follow the adjacent return path. The application now has text it can pass to Gemini. That return trip is where we need our first piece of evidence.

## Blue · Which version made it into the index?

Suppose a retailer replaces a 45-day policy with a 30-day policy. In this example the new terms apply to every test order. A real store might need the policy that applied on the purchase date.

Cloud Storage publishes an object event to Pub/Sub. A Cloud Run function reads the document, splits it into passages, requests embeddings and stores the passages and vectors in AlloyDB. Keep the source object generation with each passage. A filename like `returns.pdf` stays the same across revisions.

[Cloud Storage notifications](https://docs.cloud.google.com/storage/docs/pubsub-notifications) can arrive more than once. A retry can therefore reprocess a passage. One useful write key combines the bucket, object name, generation, chunking version, chunk index and embedding configuration. Enforce uniqueness for that key and make retries safe.

That still leaves you with two valid sets of vectors. You need a separate rule for which set a query can search. For this exercise, keep an active revision per policy. Load and check the new revision before switching the pointer. A delayed retry for an old revision must never move that pointer backwards.

For the checkout team, the first diagnostic question is quite specific. When the request ran, did the active revision point to the 30-day terms?

## Green · What did the application actually send?

The indexer and the serving application need compatible embeddings. Use the same model version, dimensionality and compatible settings for the two paths. Record the configuration so a later rollout can reproduce the search.

Now consider a request with three retrieved candidates. The current policy is first. A retired policy is second. The third describes exchanges. A formatter removes duplicate titles and accidentally keeps the last passage titled “Returns.” The search found the current policy. The prompt contains the retired one.

Keep a record at each boundary for your controlled test requests.

| Boundary | Evidence for one request |
|---|---|
| Test fixture | Case ID, evaluation run, expected revision and answer |
| Search result | Ranked passage IDs and their revisions |
| Final model input | Passage IDs and revisions after filtering and truncation |
| Response | Request ID, model version, normalized decision and citation IDs |

The prompt list has to come from the final assembly step. Copying the search results into both fields would erase the bug. For an exact text check, compare the final passage content with the versioned fixture as well. An ID alone cannot reveal a truncated sentence.

These records can be small. The worked example uses identifiers and yes/no decisions. Keep private document text and customer messages out of the exercise.

## Yellow · Reproduce three failures with four rows

In the diagram a second Pub/Sub event triggers the evaluator. It joins reference cases from AlloyDB with response records from BigQuery, then writes scores to a separate table. In this variant, each test run carries a request ID and a case ID. That prevents two runs of the same question from being confused.

Here is a four-row version you can run locally in SQLite or in a BigQuery GoogleSQL query editor. Each test has exactly one relevant passage. A value of 1 means the customer can return the item. Revision 2 is the current policy.

```sql
WITH cases AS (
  SELECT 'A' AS id, 21 AS days, 2 AS expected_rev,
         1 AS search_rev, 1 AS prompt_rev, 1 AS answer
  UNION ALL SELECT 'B', 35, 2, 2, 1, 1
  UNION ALL SELECT 'C', 35, 2, 2, 2, 1
  UNION ALL SELECT 'D', 35, 2, 2, 2, 0
)
SELECT id,
  CASE WHEN search_rev = expected_rev THEN 1 ELSE 0 END AS search_ok,
  CASE WHEN prompt_rev = expected_rev THEN 1 ELSE 0 END AS context_ok,
  CASE WHEN answer = (CASE WHEN days <= 30 THEN 1 ELSE 0 END)
       THEN 1 ELSE 0 END AS answer_ok
FROM cases
ORDER BY id;
```

| Case | Search | Context | Answer | Where to look next |
|---|---:|---:|---:|---|
| A | 0 | 0 | 1 | Check the active revision and search filter. |
| B | 1 | 0 | 0 | Inspect deduplication and prompt assembly. |
| C | 1 | 1 | 0 | Inspect the exact prompt, generation and decision parser. |
| D | 1 | 1 | 1 | Keep this run as a passing control. |

Cases A and D both pass the answer test. Only D passes all three checks. Cases B and C give the same wrong answer, but rebuilding the index would be a strange first response to either of them.

The query intentionally scores a single revision at each boundary. In a larger evaluation, record ranked sets, check whether the relevant passage survives into the final context, and score whether the cited text supports the decision. These four rows are a debugging exercise. They give no estimate of a deployed model's accuracy.

## Trace a prompt edit in iso-topology

For case B, mark the component that builds the prompt. The passage arrives on `db → app` and leaves on `app → llm`. Record the revision on both sides of that step. Rebuilding the index would leave the faulty formatter in place.

Download the [editable project](/assets/cloud-traces/google.isotopo.json) or inspect the [native SVG](/assets/cloud-traces/google.svg). The project contains the diagram source and embedded icons. The figure adds a legend and numbered steps. The MP4 follows the exported connector paths.

With the [iso-topology CLI](/getting-started/01-install) installed, run this in a fresh folder in a POSIX shell. It creates a second project with a single label change.

```sh
curl -fLO https://iso-topology.beauty/assets/cloud-traces/google.isotopo.json
sed 's/label: RAG app/label: Prompt v2/' google.isotopo.json > google-test.isotopo.json
isotopo review google.isotopo.json google-test.isotopo.json --json
isotopo design --purpose explanation --width 1680 google-test.isotopo.json rendered
```

The review should report one changed field, `label` on `serve/app`, with **18 connections preserved and 18 routes unchanged**. Check `rendered/topology.svg` at reading size. The renderer flags clearance around complex shapes for visual inspection. It also flags the app’s five outgoing connections. Use the SQL checks to assess the answer.

For a visual edit, run `isotopo studio google-test.isotopo.json`. In [Studio](/guides/studio), change **Prompt v2** back to **RAG app**, save and repeat the review against the original.

Then try to answer one question using last week's test records. **Could we prove which version of the return policy the model saw?**

If the log contains only the customer's question and the final answer, add the final context IDs first. The next time a test passes for the wrong reason, you'll have somewhere to start.


For a simpler system, [separate indexing from retrieval in two layers](/examples/rag-pipeline).
