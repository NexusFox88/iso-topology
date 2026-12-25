#!/usr/bin/env python3
"""Publish statement coverage, retaining every package in the Go profile."""
import argparse
from collections import defaultdict
from datetime import datetime, timezone
from html import escape
import json
from pathlib import Path
import subprocess


def summarize(text):
    lines = text.splitlines()
    if not lines or lines[0] not in ('mode: set', 'mode: count', 'mode: atomic'):
        raise ValueError('Expected a Go coverage profile')
    # -coverpkg records the same block in multiple test binaries. Count each
    # statement once, and mark it covered if ANY binary executed that block.
    blocks = {}
    for line in lines[1:]:
        location, statements, count = line.rsplit(' ', 2)
        statements, count = int(statements), int(count)
        if statements < 0 or count < 0:
            raise ValueError('Negative coverage count')
        previous = blocks.get(location, (statements, False))
        if previous[0] != statements:
            raise ValueError(f'Inconsistent block: {location}')
        blocks[location] = statements, previous[1] or count > 0
    packages = defaultdict(lambda: [0, 0])
    for location, (statements, covered) in blocks.items():
        package = location.rsplit('/', 1)[0]
        packages[package][0] += statements
        packages[package][1] += statements if covered else 0

    def row(name, total, covered):
        return dict(package=name, statements=total, covered=covered,
                    percent=round(100 * covered / total, 1) if total else None)

    rows = [row(name, *counts) for name, counts in sorted(packages.items())]
    total = sum(r['statements'] for r in rows)
    if not total:
        raise ValueError('Coverage profile contains no statements')
    return dict(total=row('All instrumented packages', total,
                          sum(r['covered'] for r in rows)), packages=rows)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('profile', type=Path)
    parser.add_argument('output', type=Path)
    args = parser.parse_args()
    report = summarize(args.profile.read_text())
    run = lambda *cmd: subprocess.check_output(cmd, text=True).strip()
    report.update(commit=run('git', 'rev-parse', 'HEAD'),
                  generated_at=datetime.now(timezone.utc).isoformat(),
                  go_version=run('go', 'version'),
                  command='go test ./... -coverpkg=./... -coverprofile=tmp/coverage.out',
                  scope='All instrumented Go statements; no package exclusions. '
                        'Cross-package integration tests count toward their target packages. '
                        'Packages without executable statements do not appear.')
    args.output.mkdir(parents=True, exist_ok=True)
    (args.output / 'coverage.out').write_bytes(args.profile.read_bytes())
    (args.output / 'summary.json').write_text(json.dumps(report, indent=2) + '\n')
    subprocess.run(['go', 'tool', 'cover', '-html=' + str(args.profile),
                    '-o', str(args.output / 'source.html')], check=True)
    rows = ''.join(f"<tr><td>{escape(r['package'])}</td><td>{r['covered']:,} / {r['statements']:,}</td>"
                   f"<td>{r['percent']}%</td></tr>" for r in report['packages'])
    commit = escape(report['commit'])
    (args.output / 'index.html').write_text(f'''<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>iso-topology · Test coverage</title>
<style>body{{font:16px/1.6 system-ui,sans-serif;max-width:1100px;margin:48px auto;padding:0 24px;color:#203040}}
a{{color:#075b94}}h1{{line-height:1.2}}.score{{font-size:48px;font-weight:700;margin:12px 0}}
table{{border-collapse:collapse;width:100%}}td,th{{padding:10px;text-align:left;border-bottom:1px solid #ddd}}
td:first-child{{overflow-wrap:anywhere}}code{{overflow-wrap:anywhere}}.table{{overflow-x:auto}}</style>
<h1>iso-topology test coverage</h1><p class="score">{report['total']['percent']}%</p>
<p>{report['total']['covered']:,} of {report['total']['statements']:,} statements covered.</p>
<p>Commit <a href="https://github.com/NexusFox88/iso-topology/commit/{commit}"><code>{commit}</code></a><br>
{escape(report['go_version'])}<br>Generated {escape(report['generated_at'])}</p>
<p>{escape(report['scope'])}</p>
<p><code>{escape(report['command'])}</code></p>
<p><a href="source.html">Browse source coverage</a> · <a href="summary.json">JSON summary</a> ·
<a href="coverage.out">Raw Go profile</a> ·
<a href="https://github.com/NexusFox88/iso-topology/blob/{commit}/CONTRIBUTING.md#before-submitting">Testing guide</a></p>
<p>Statement coverage records executed code. It does not establish assertion quality,
visual correctness, or that every package meets a directory's acceptance criteria.</p>
<h2>All packages</h2><div class="table"><table><thead><tr><th>Package</th><th>Covered / statements</th>
<th>Coverage</th></tr></thead><tbody>{rows}</tbody></table></div></html>''')
    print(f"Coverage: {report['total']['percent']}% across {len(report['packages'])} packages")


if __name__ == '__main__':
    main()
