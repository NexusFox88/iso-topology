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
# The two optional browser exercises have their own deployed smoke tests.
# Keep all other docs independent of Pages and require the matching local project.
exercises = {
    'agent-isometric-cloud-architecture': ('aws', '/assets/aws-agent/before.isotopo.json'),
    'open-source-architecture-diagram-tools': ('replica', '/assets/read-routing/primary.isotopo.json'),
}
allowed = {root/'docs/llms-full.txt': []}
failures = []
for slug, (example, fallback) in exercises.items():
    url = f'https://nexusfox88.github.io/iso-topology/?example={example}'
    allowed[root/'docs/llms-full.txt'].append(url)
    for prefix in ('guides', 'zh/guides'):
        guide = root/'docs'/prefix/f'{slug}.md'
        allowed[guide] = [url]
        text = guide.read_text(encoding='utf-8')
        if text.count(f']({url})') != 1 or f']({fallback})' not in text:
            failures.append(f'{guide.relative_to(root)} needs its exercise and project fallback')

# README exercises are also smoke-tested. Require both project fallbacks
# and exactly one link to each exercise in each language.
for readme in root.glob('README*.md'):
    for example, fallback in exercises.values():
        url = f'https://nexusfox88.github.io/iso-topology/?example={example}'
        text = readme.read_text(encoding='utf-8')
        if text.count(f']({url})') != 1 or f'](docs{fallback})' not in text:
            failures.append(f'{readme.name} needs its {example} exercise and project')
        allowed.setdefault(readme, []).append(url)

for path in sorted(docs.union(entries)):
    if not path.is_file() or path.suffix not in {'.md', '.mdx', '.txt', '.json', '.html', '.js', '.css', '.vtt', '.xml', '.py', '.ps1', '.sh', '.cjs'}:
        continue
    if path.is_relative_to(root/'docs/assets/evidence'):
        continue
    for n, line in enumerate(path.read_text(encoding='utf-8').splitlines(), 1):
        for url in allowed.get(path, ()):
            line = line.replace(f']({url})', ']()')
        if legacy.search(line) or (editor.search(line) and path in docs):
            failures.append(f'{path.relative_to(root)}:{n}')
if failures:
    raise SystemExit('Obsolete host in maintained documentation:\n'+'\n'.join(failures))
print('Maintained documentation has no obsolete site or editor links.')
