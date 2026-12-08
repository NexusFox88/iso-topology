"""Visual contracts for the product-workflow collection, measured after export."""
import json
import unittest
import xml.etree.ElementTree as ET
from pathlib import Path
from test_homepage_readability import IDENTITY, linear_transform, multiply, smallest_scale

ROOT = Path(__file__).resolve().parents[2]
CASES = ('duckdb-workbench', 'langchain-agent-loop', 'posthog-event-factory',
         'e2b-code-lab', 'daytona-dev-workspace', 'deepseek-tool-loop')


def parts(nodes):
    for node in nodes:
        yield node
        yield from parts(node.get('parts', []))


class ProductSceneReadability(unittest.TestCase):
    def test_prisms_have_regular_base_and_visible_height(self):
        # Nonuniform w/d was stretching the authored hexagon before projection.
        count = 0
        for case in CASES:
            doc = json.loads((ROOT / f'docs/assets/cases/{case}.json').read_text())
            for node in parts(doc['nodes']['scene']['parts']):
                if node['shape'] == 'hexprism':
                    count += 1
                    g = node['geom']
                    self.assertEqual(g['w'], g['d'], (case, node['id']))
                    self.assertGreaterEqual(g['h'] / g['w'], .25, (case, node['id']))
        self.assertGreaterEqual(count, 4)

    def test_stacked_labels_do_not_show_through_top_surface(self):
        for case in CASES:
            doc = json.loads((ROOT / f'docs/assets/cases/{case}.json').read_text())
            for node in parts(doc['nodes']['scene']['parts']):
                if node.get('stack'):
                    fill = node['style'].get('faces', {}).get('top', {}).get('fill', {})
                    for stop in fill.get('stops', []):
                        color = stop['color']
                        self.assertTrue(len(color) == 7 or color[7:].lower() == 'ff',
                                        (case, node['id'], color))

    def test_exported_labels_at_desktop_width(self):
        for case in CASES:
            with self.subTest(case=case):
                root = ET.parse(ROOT / f'docs/assets/cases/{case}.svg').getroot()
                width = float(root.attrib['viewBox'].split()[2])
                labels = []
                def walk(node, matrix):
                    matrix = multiply(matrix, linear_transform(node.get('transform', '')))
                    if node.tag.endswith('}text'):
                        text = ''.join(node.itertext()).strip()
                        displayed = float(node.attrib['font-size']) * smallest_scale(matrix) * 1200 / width
                        self.assertGreaterEqual(displayed, 12, (text, displayed))
                        labels.append(text)
                    for child in node:
                        walk(child, matrix)
                walk(root, IDENTITY)
                self.assertGreaterEqual(len(labels), 9)
