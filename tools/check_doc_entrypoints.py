#!/usr/bin/env python3
"""Keep maintained documentation independent of the hosted Pages editor.

Historical evaluation evidence is immutable and is not a current entry point.
Active media tracks live outside that evidence directory and are checked here.
"""
from pathlib import Path
import re
root = Path(__file__).resolve().parent.parent
paths = [*root.glob('README*.md'), *root.joinpath('docs').rglob('*'), root/'distribution/sync.py']
blocked = re.compile(r'nexusfox88\.github\.io', re.I)
failures = []
for path in paths:
    if not path.is_file() or path.suffix not in {'.md', '.mdx', '.txt', '.json', '.html', '.js', '.css', '.vtt', '.xml', '.py'}:
        continue
    if path.is_relative_to(root/'docs/assets/evidence'):
        continue
    for n, line in enumerate(path.read_text(encoding='utf-8').splitlines(), 1):
        if blocked.search(line):
            failures.append(f'{path.relative_to(root)}:{n}')
if failures:
    raise SystemExit('Hosted Pages dependency in maintained documentation:\n'+'\n'.join(failures))
print('Maintained documentation has no hosted Pages links or media dependencies.')
