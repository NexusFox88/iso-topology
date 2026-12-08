"""Measure the exported lead diagram, including nested SVG projection transforms."""
import math
import re
import unittest
import xml.etree.ElementTree as ET
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
IDENTITY = (1.0, 0.0, 0.0, 1.0)


def multiply(p, q):
    a, b, c, d = p
    e, f, g, h = q
    return (a*e+c*f, b*e+d*f, a*g+c*h, b*g+d*h)


def linear_transform(value):
    result = IDENTITY
    for kind, args in re.findall(r'([A-Za-z]+)\(([^)]*)\)', value):
        n = [float(v) for v in re.findall(r'[-+]?(?:\d*\.\d+|\d+)(?:[eE][-+]?\d+)?', args)]
        if kind == 'translate':
            continue
        if kind == 'matrix':
            current = tuple(n[:4])
        elif kind == 'scale':
            current = (n[0], 0, 0, n[-1])
        elif kind == 'rotate':
            angle = math.radians(n[0])
            current = (math.cos(angle), math.sin(angle), -math.sin(angle), math.cos(angle))
        else:
            raise ValueError('Unmeasured SVG transform: ' + kind)
        result = multiply(result, current)
    return result


def smallest_scale(m):
    a, b, c, d = m
    trace = a*a+b*b+c*c+d*d
    determinant = (a*d-b*c)**2
    return math.sqrt(max(0, (trace-math.sqrt(max(0, trace*trace-4*determinant)))/2))


class HomepageReadability(unittest.TestCase):
    def test_measurement_includes_parent_projection(self):
        projection = linear_transform('translate(20, 10) matrix(.8660254 .5 -.8660254 .5 0 0) scale(2)')
        self.assertAlmostEqual(smallest_scale(projection), math.sqrt(2), places=6)

    def test_clickhouse_labels_at_desktop_display_width(self):
        root = ET.parse(ROOT / 'docs/assets/clickhouse-hub.svg').getroot()
        width = float(root.attrib['viewBox'].split()[2])
        labels = []
        def walk(node, matrix):
            matrix = multiply(matrix, linear_transform(node.get('transform', '')))
            if node.tag.endswith('}text'):
                text = ''.join(node.itertext()).strip()
                size = float(node.attrib['font-size'])
                # The smallest singular value includes the iso plane's compression;
                # checking the authored font-size alone misses unreadable small text.
                displayed = size * smallest_scale(matrix) * 1200 / width
                self.assertGreaterEqual(displayed, 12, (text, displayed))
                labels.append(text)
            for child in node:
                walk(child, matrix)
        walk(root, IDENTITY)
        self.assertTrue({'Databases', 'Query tools', 'Streams & logs', 'App clients',
                         'Lakes & storage', 'Dictionaries', 'Projections', 'ClickPipes'} <= set(labels))
        self.assertEqual(labels.count('Ingest'), 2)
        self.assertEqual(labels.count('Query'), 2)
        self.assertIn('Ingest / external', labels)
