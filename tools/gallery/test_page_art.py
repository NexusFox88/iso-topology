"""Site chrome must track artwork and the editable source across both locales."""
import json
import re
import unittest
import xml.etree.ElementTree as ET
from pathlib import Path

from build import ROOT, canvas_color


class PageArtwork(unittest.TestCase):
    def test_spreads_match_rendered_paper_and_intrinsic_size(self):
        spreads = []
        for locale in ('', 'zh'):
            mdx = (ROOT / 'docs' / locale / 'index.mdx').read_text()
            images = re.findall(r'<a className="iso-(?:work|system)-art".*?</a>', mdx, re.S)
            self.assertGreaterEqual(len(images), 13)
            paths = []
            for image in images:
                src = re.search(r'<img src="([^"]+)"', image)[1]
                paths.append(src)
                path = ROOT / ('docs' + src)
                with self.subTest(locale=locale, path=src):
                    svg = ET.parse(path).getroot()
                    self.assertIn(f'href="{src}"', image)
                    self.assertIn(f'background: "{canvas_color(path)}"', image)
                    for key in ('width', 'height'):
                        self.assertIn(f'{key}="{svg.get(key)}"', image)
            self.assertEqual(len(paths), len(set(paths)))
            spreads.append(paths)
        self.assertEqual(*spreads)

    def test_vendor_projects_keep_their_visual_direction(self):
        # Editorial choices from the reference pages, not a vendor certification.
        pairs = {
            'langchain-agent-loop': ('030710', '79C7FF'),
            'duckdb-workbench': ('FCFCFC', 'FFF100'),
            'posthog-event-factory': ('EEEFE9', 'FFBF39'),
            'e2b-code-lab': ('000000', 'FF5319'),
            'daytona-dev-workspace': ('0A0A0A', '008DFF'),
            'deepseek-tool-loop': ('F9F9FE', '4D6BFE'),
        }
        cases = json.loads(Path(__file__).with_name('catalog.json').read_text())
        for name, (paper, accent) in pairs.items():
            with self.subTest(name=name):
                case = next(c for c in cases if c['id'] == name)
                source = json.loads((ROOT / case['source']).read_text())
                svg = ROOT / ('docs' + case['svg'])
                self.assertEqual(source['canvas']['background'], '#' + paper)
                self.assertEqual(canvas_color(svg), '#' + paper.lower())
                self.assertIn('#' + accent.lower(), svg.read_text().lower())
                article = ROOT / ('docs' + case['page'] + '.md')
                self.assertIn(case['request'], article.read_text())
