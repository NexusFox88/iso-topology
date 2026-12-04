#!/usr/bin/env python3
"""Check source provenance and reviewed beginner-article exports without local fonts."""
import hashlib
import json
from pathlib import Path
import re
import struct
import xml.etree.ElementTree as ET

ROOT = Path(__file__).resolve().parents[4]
SOURCE = Path(__file__).resolve().parent
ASSETS = ROOT / 'docs/assets/articles/first-app'


def main():
    manifest = json.loads((SOURCE / 'manifest.json').read_text())
    images = {str(p.relative_to(ROOT)) for p in ASSETS.iterdir() if p.suffix in {'.svg', '.png'}}
    expected = {p for p in manifest['files'] if p.endswith(('.svg', '.png'))}
    assert images == expected, 'Article asset inventory changed'
    for name, digest in manifest['files'].items():
        path = ROOT / name
        data = path.read_bytes()
        assert hashlib.sha256(data).hexdigest() == digest, f'Stale source/export: {name}'
        if path.suffix == '.svg':
            svg = ET.fromstring(data)
            ids = [n.get('id') for n in svg.iter() if n.get('id')]
            assert len(ids) == len(set(ids)), f'Duplicate SVG IDs: {name}'
            assert all(ref.decode() in ids for ref in re.findall(rb'url\(#([^)]*)\)', data)), name
            assert all(n.tag.rsplit('}', 1)[-1] not in {'script', 'pattern'} for n in svg.iter()), name
            w, h = manifest['dimensions'][path.stem]
            assert svg.get('viewBox') == f'0 0 {w} {h}', name
        elif path.suffix == '.png':
            assert data[:8] == b'\x89PNG\r\n\x1a\n', name
            assert struct.unpack('>II', data[16:24]) == tuple(manifest['dimensions'][path.stem]), name
    article = (ROOT / 'docs/articles/architecture-diagram-from-text.md').read_text()
    source = (SOURCE / 'scenes/first-app.d2').read_text()
    assert f'```text\n{source}```' in article, 'Copyable article source differs from rendered example'
    edit = 'queue: Job queue\nworker: Worker\napi -> queue -> worker -> db'
    assert f'```text\n{edit}\n```' in article, 'Documented edit differs from tested source'
    assert source.replace('api -> db', edit) == (SOURCE / 'scenes/first-app-updated.d2').read_text()
    for stem in ['01-overview', '02-text-to-diagram', '03-background-jobs']:
        assert f'/assets/articles/first-app/{stem}.png' in article
    print(f'Beginner article: {len(images)} images, source provenance and copyable example verified')


if __name__ == '__main__':
    main()
