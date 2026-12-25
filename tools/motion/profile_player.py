"""Record local reference timings for original diagrams and offline players.

Run on an idle host. Frame gaps use the host's median rAF interval as a
reference. TaskDuration is main-thread work, not overall device CPU time.
"""
import argparse
import json
import platform
from pathlib import Path
from tempfile import TemporaryDirectory
from zipfile import ZipFile

from playwright.sync_api import sync_playwright
from pack import DEST, DEMO


def measure(browser, path):
    page = browser.new_page(viewport=dict(width=1360, height=850))
    cdp = page.context.new_cdp_session(page)
    cdp.send('Performance.enable')

    def busy():
        rows = cdp.send('Performance.getMetrics')['metrics']
        return next(m['value'] for m in rows if m['name'] == 'TaskDuration')

    page.goto(path.as_uri())
    if path.suffix == '.html':
        page.evaluate('step(0); play()')
    before = busy()
    timings = page.evaluate("""() => new Promise(resolve => {
      const intervals = [];
      let first, last;
      function sample(t) {
        if (first === undefined) first = t;
        if (last !== undefined) intervals.push(t - last);
        last = t;
        if (t - first < 2500) return requestAnimationFrame(sample);
        intervals.sort((a,b) => a-b);
        const median = intervals[Math.floor(intervals.length/2)];
        resolve({
          paint_ms:performance.getEntriesByName("first-paint")[0]?.startTime ?? null,
          median_ms:median, p95_ms:intervals[Math.floor(intervals.length*.95)],
          worst_ms:intervals.at(-1), intervals:intervals.length,
          missed_intervals:intervals.reduce((r,v)=>r+Math.max(0,Math.round(v/median)-1),0)
        });
      }
      requestAnimationFrame(sample);
    })""")
    timings['task_ms_per_2500'] = round(1000 * (busy() - before), 3)
    if path.suffix == '.html':
        page.evaluate('pause()')
    page.wait_for_timeout(120)
    before = busy()
    page.wait_for_timeout(1000)
    timings['idle_task_ms_per_1000'] = round(1000 * (busy() - before), 3)
    timings['bytes'] = path.stat().st_size
    page.close()
    return timings


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('output', type=Path)
    parser.add_argument('--cases', nargs='+', choices=DEMO, default=list(DEMO))
    opts = parser.parse_args()
    with TemporaryDirectory() as tmp, sync_playwright() as pw:
        browser = pw.chromium.launch()
        report = dict(platform=platform.platform(), chromium=browser.version, cases={})
        for name in opts.cases:
            folder = Path(tmp) / name
            with ZipFile(DEST / (name + '.zip')) as bundle:
                bundle.extractall(folder)
            case = {f: measure(browser, folder / f) for f in ('diagram.svg', 'player.html')}
            case['svg_bytes'] = (folder / 'diagram.motion.svg').stat().st_size
            report['cases'][name] = case
            print(name, case['player.html'], flush=True)
            opts.output.write_text(json.dumps(report, indent=2))
        browser.close()


if __name__ == '__main__':
    main()
