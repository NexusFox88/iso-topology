#!/usr/bin/env python3
"""Keep maintained documentation on the public domain.

Historical evaluation evidence is immutable and is not a current entry point.
Active media tracks live outside that evidence directory and are checked here.
"""
from pathlib import Path
import re
root = Path(__file__).resolve().parent.parent
docs = {*root.glob('README*.md'), *root.joinpath('docs').rglob('*'), root/'distribution/sync.py'}
entries = [root/name for name in (
    'llms.txt', 'llms-install.md', 'studio/studio.html', 'playground/index.html',
    'scripts/install.sh', 'scripts/install.ps1', 'distribution/mcpb/build.py',
    'distribution/mcpb/server.template.json', 'distribution/npm/README.md',
    'distribution/npm/package.json', 'tools/skill-distribution/README.md',
)]
entries.extend(root.glob('distribution/npm/bin/*.cjs'))
entries.extend(root.glob('skills/**/*.md'))
legacy = re.compile(r'iso-topology\.mintlify\.(?:site|app)\b', re.I)
editor = re.compile(r'nexusfox88\.github\.io', re.I)
failures = []
for path in sorted(docs.union(entries)):
    if not path.is_file() or path.suffix not in {'.md', '.mdx', '.txt', '.json', '.html', '.js', '.css', '.vtt', '.xml', '.py', '.ps1', '.sh', '.cjs'}:
        continue
    if path.is_relative_to(root/'docs/assets/evidence'):
        continue
    for n, line in enumerate(path.read_text(encoding='utf-8').splitlines(), 1):
        if legacy.search(line) or (editor.search(line) and path in docs):
            failures.append(f'{path.relative_to(root)}:{n}')
if failures:
    raise SystemExit('Obsolete host in maintained documentation:\n'+'\n'.join(failures))
print('Maintained documentation has no obsolete site or editor links.')
