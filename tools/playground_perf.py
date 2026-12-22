"""Reproducible Chromium lab test. Warm runs reuse the same HTTP cache."""

import argparse
import json
import math
import statistics

from playwright.sync_api import sync_playwright


def measure(browser, args, run):
    example = ["aws", "replica"][run % 2]
    context = browser.new_context(
        viewport={"width": 390 if run % 4 < 2 else 1340, "height": 840}
    )
    page = context.new_page()
    cdp = context.new_cdp_session(page)
    cdp.send("Network.enable")
    cdp.send(
        "Network.emulateNetworkConditions",
        dict(
            offline=False,
            latency=args.ms,
            downloadThroughput=args.mbps * 125000,
            uploadThroughput=1250000,
        ),
    )
    page.add_init_script("""
      window.times = {};
      document.addEventListener('load', e => {
        if (['starter','diagram'].includes(e.target.id) && !e.target.hidden)
          times[e.target.id] ??= performance.now();
      }, true);
      new MutationObserver(() => {
        if (document.querySelector('#apply:enabled') && document.querySelector('#diagram[src^="blob:"]'))
          times.edit ??= performance.now();
      }).observe(document, {attributes:true,childList:true,subtree:true});
    """)
    try:
        for state in ("cold", "warm"):
            page.goto(
                args.url.rstrip("/") + "/?example=" + example,
                wait_until="domcontentloaded",
            )
            page.locator("#apply:enabled").wait_for(state="attached", timeout=65000)
            page.evaluate("() => document.getElementById('diagram').decode()")
            row = page.evaluate("""() => ({...times, ...Object.fromEntries(performance.getEntriesByType('mark')
                .map(e => [e.name, Math.round(e.startTime)]))})""")
            row["visible"] = min(row.get("starter", row["diagram"]), row["diagram"])
            yield dict(run=run, state=state, example=example, **row)
    finally:
        context.close()


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("url")
    parser.add_argument("--runs", type=int, default=20)
    parser.add_argument("--mbps", type=float, default=20)
    parser.add_argument("--ms", type=int, default=45)
    args = parser.parse_args()
    rows = []
    with sync_playwright() as pw:
        browser = pw.chromium.launch()
        for i in range(args.runs):
            for result in measure(browser, args, i):
                print(json.dumps(result), flush=True)
                rows.append(result)
        browser.close()
    for state in ("cold", "warm"):
        items = [r for r in rows if r["state"] == state]
        for key in ("visible", "edit"):
            values = sorted(r[key] for r in items)
            print(
                json.dumps(
                    dict(
                        state=state,
                        metric=key,
                        n=len(items),
                        mbps=args.mbps,
                        latency=args.ms,
                        median=statistics.median(values),
                        p75=values[math.ceil(len(items) * 0.75) - 1],
                        worst=max(values),
                    )
                )
            )
