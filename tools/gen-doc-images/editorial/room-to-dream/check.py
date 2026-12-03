#!/usr/bin/env python3
"""Verify the reviewed editorial snapshot without platform-specific font rendering."""
import hashlib
import json
from pathlib import Path
import re
import struct
import xml.etree.ElementTree as ET
import zipfile

ROOT = Path(__file__).resolve().parents[4]
SOURCE = Path(__file__).resolve().parent
ASSETS = ROOT / 'docs/assets/articles/room-to-dream'


def main():
    manifest = json.loads((SOURCE / 'manifest.json').read_text())
    actual_images = {str(p.relative_to(ROOT)) for p in ASSETS.iterdir()
                     if p.suffix in {'.svg', '.png'}}
    expected_images = {p for p in manifest['files'] if p.endswith(('.svg', '.png'))}
    assert actual_images == expected_images, 'Editorial asset inventory changed'
    for name, expected in manifest['files'].items():
        path = ROOT / name
        data = path.read_bytes()
        assert hashlib.sha256(data).hexdigest() == expected, f'Stale editorial provenance: {name}'
        if path.suffix == '.svg':
            svg = ET.fromstring(data)
            ids = [n.get('id') for n in svg.iter() if n.get('id')]
            assert len(ids) == len(set(ids)), f'Duplicate SVG IDs: {name}'
            assert all(ref in ids for ref in re.findall(rb'url\(#([^)]*)\)', data)
                       for ref in [ref.decode()]), f'Unresolved SVG reference: {name}'
            assert all(not n.tag.endswith('script') for n in svg.iter()), name
            expected_viewbox = '0 0 1200 630' if path.stem == 'og-cover' else '0 0 1600 1000'
            assert svg.get('viewBox') == expected_viewbox, f'Unexpected viewport: {name}'
        elif path.suffix == '.png':
            assert data[:8] == b'\x89PNG\r\n\x1a\n', name
            expected_size = (1200, 630) if path.stem == 'og-cover' else (2400, 1500)
            assert struct.unpack('>II', data[16:24]) == expected_size, name
    with zipfile.ZipFile(ASSETS / 'sources.zip') as archive:
        for member, source in manifest['archive_members'].items():
            assert archive.read(member) == (ROOT / source).read_bytes(), f'Stale download member: {member}'
        assert set(archive.namelist()) == set(manifest['archive_members']), 'Unexpected download contents'
    print(f'Editorial article: {len(actual_images)} images and complete source archive verified')


if __name__ == '__main__':
    main()
