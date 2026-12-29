"""Exercise the public path from an extension listing to a working project."""
import hashlib
import json
from pathlib import Path
import re
import unittest

HERE = Path(__file__).resolve().parent
DOCS = HERE.parents[1] / 'docs'
SITE = 'https://iso-topology.beauty'


class EditorGuides(unittest.TestCase):
    def test_listing(self):
        package = json.loads((HERE / 'package.json').read_text())
        self.assertEqual(package['homepage'], SITE + '/integrations/vscode')
        self.assertIn('## ' + package['version'] + '\n', (HERE / 'CHANGELOG.md').read_text())
        listing = (HERE / 'README.md').read_text()
        for link in re.findall(r'\]\(https://iso-topology\.beauty/([^)]+)\)', listing):
            page = DOCS / link.split('#')[0]
            self.assertTrue(any(Path(str(page) + suffix).is_file()
                                for suffix in ('', '.mdx', '.md')), link)

    def test_bilingual_media(self):
        for lang in ('', 'zh'):
            for name in ('vscode', 'cursor', 'obsidian'):
                page = (DOCS / lang / 'integrations' / (name + '.mdx')).read_text()
                self.assertIn('NexusFox88.iso-topology', page)
                for link in re.findall(r'/assets/[\w./-]+', page):
                    self.assertTrue((DOCS / link.lstrip('/')).is_file(), link)
                if name == 'vscode':
                    tracks = re.findall(r'/files/([0-9a-f]+)/([\w-]+\.vtt)', page)
                    self.assertEqual(len(tracks), 4)
                    for digest, filename in tracks:
                        data = (DOCS / 'assets/editor' / filename).read_bytes()
                        self.assertEqual(hashlib.sha256(data).hexdigest(), digest)
