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
        package = json.loads((HERE / 'package.json').read_text(encoding='utf-8'))
        self.assertEqual(package['homepage'], SITE + '/integrations/vscode')
        self.assertIn('## ' + package['version'] + '\n', (HERE / 'CHANGELOG.md').read_text(encoding='utf-8'))
        listing = (HERE / 'README.md').read_text(encoding='utf-8')
        for link in re.findall(r'\]\(https://iso-topology\.beauty/([^)]+)\)', listing):
            page = DOCS / link.split('#')[0]
            self.assertTrue(any(Path(str(page) + suffix).is_file()
                                for suffix in ('', '.mdx', '.md')), link)

        commands = {c['command']: c['title'] for c in package['contributes']['commands']}
        start = commands['isoTopology.start']
        self.assertIn(start, listing)
        walkthrough = package['contributes']['walkthroughs'][0]['steps'][0]['description']
        self.assertIn('(command:isoTopology.start)', walkthrough)
        self.assertIn('Compare with example', walkthrough)
        for lang in ('', 'zh'):
            guide = (DOCS / lang / 'integrations/vscode.mdx').read_text(encoding='utf-8')
            self.assertIn(start, guide)
            self.assertIn('Resume draft', guide)
            self.assertIn('orders-cache.isotopo.json', guide)
            cursor = (DOCS / lang / 'integrations/cursor.mdx').read_text(encoding='utf-8')
            self.assertIn('isotopo review data-pipeline.isotopo.json alerts.isotopo.json --json', cursor)
            self.assertIn('alerts.isotopo.json', cursor)
            self.assertIn('routes.unchanged', cursor)

    def test_bilingual_media(self):
        expected = {
            'index': ['office-review'],
            'integrations/vscode': ['orders-cache', 'office-review'],
            'integrations/cursor': ['alerts'],
        }
        for lang in ('', 'zh'):
            for name in (*expected, 'integrations/obsidian'):
                page = (DOCS / lang / (name + '.mdx')).read_text(encoding='utf-8')
                self.assertIn('NexusFox88.iso-topology', page)
                if name != 'index':
                    for link in re.findall(r'/assets/[\w./-]+', page):
                        self.assertTrue((DOCS / link.lstrip('/')).is_file(), link)
                clips = [v for v in re.findall(r'<video\b.*?</video>', page, re.S)
                         if '/assets/editor/' in v]
                names = []
                for clip in clips:
                    stem = re.search(r'/assets/editor/([\w-]+)\.mp4', clip)[1]
                    names.append(stem)
                    self.assertTrue((DOCS / 'assets/editor' / (stem + '.mp4')).is_file())
                    self.assertIn('crossOrigin="anonymous"', clip)
                    tracks = re.findall(r'<track\b[^>]+>', clip)
                    self.assertEqual(len(tracks), 2)
                    for code in ('en', 'zh'):
                        track, = [tag for tag in tracks if f'srcLang="{code}"' in tag]
                        self.assertEqual(' default' in track, code == (lang or 'en'))
                        filename = f'{stem}-{code}.vtt'
                        data = (DOCS / 'assets/editor' / filename).read_bytes()
                        self.assertTrue(data.startswith(b'WEBVTT\n'))
                        digest = hashlib.sha256(data).hexdigest()
                        self.assertIn(f'/files/{digest}/{filename}"', track)
                if name in expected:
                    self.assertEqual(names, expected[name])
