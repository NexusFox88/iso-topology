# Verify published documentation

Run `scripts/check.sh docs` before pushing documentation. After Mintlify deploys
that revision, run `python3 tools/seo_audit.py --output tmp/seo-audit.json` or the
**Published documentation audit** workflow. The checkout must match the deployed
source: owned downloads are compared against local files.

## Core entry points

The deployed audit checks the homepage, Quickstart, the agent workflow, the
layout-preservation guide and the Mermaid comparison for server-rendered article
text and links within that article. It also checks canonical URLs, indexability,
metadata, discovery files, Markdown endpoints and downloads across the navigation.

A successful audit establishes accessibility, not Google indexing. In Search
Console, inspect each core URL separately and record:

- Last crawl, crawl permission, fetch result and indexing permission.
- Declared and Google-selected canonical URLs.
- Live test result; inspect the rendered page and failed resources when available.
- Whether an indexing request was accepted, separately from whether it was indexed.

Save dated observations in ignored `tmp/`. A successful live test or an accepted
indexing request does not mean the page has entered the index. A disabled
“View crawled page” control means the historical HTML is unavailable; do not
claim to have compared it with the current revision. Do not repeatedly request
indexing for the same unchanged URL.

## Video captions

The two source-handoff guides use commit-pinned jsDelivr URLs for their WebVTT
tracks. Mintlify currently returns 404 for these `.vtt` asset paths, while GitHub
Raw serves them as `text/plain`. The CDN serves `text/vtt` and allows cross-origin
loading; the video retains `crossOrigin="anonymous"`.

Edit the readable sources in `docs/assets/handoff-captions-{en,zh}.vtt`. If their
content changes, commit the source first, then update both language guides to
that exact commit's CDN URLs. Do not use a moving branch or edit historical
evaluation evidence. The deployed audit validates MIME type, CORS and source
bytes; it also rejects missing or duplicate language tracks in the published HTML.

Inspect the deployed browser DOM as well: enable each caption track and verify
that `readyState` is 2 and the expected cues load. The current recording has six
cues in each language. Preview and production Markdown compilers can differ, so
local markup validation alone is insufficient acceptance.

## External product records

Use the current repository, release and documentation as factual sources:

- https://github.com/NexusFox88/iso-topology
- https://github.com/NexusFox88/iso-topology/releases/latest
- https://iso-topology.mintlify.site/
- https://registry.modelcontextprotocol.io/v0/servers/io.github.NexusFox88%2Fiso-topology/versions/latest

Check the live directory page before reporting stale search snippets. A registry
snapshot may lag a release, and a retired directory entry may already return 404.
When correcting a record, supply specific outdated fields and source URLs. Keep
independent evaluations and untested compatibility claims separate from factual
metadata. Record “feedback accepted” separately from “public page updated.” Never
send email on the user's behalf.
