"""Replay the published isometric exercises with the repository CLI."""
import json
from pathlib import Path
import subprocess
import tempfile
import unittest
from xml.etree import ElementTree as ET

ROOT = Path(__file__).resolve().parents[2]
ASSETS = ROOT / 'docs/assets/field-notes'
CASES = {
    'aws-confluence': ['aws-ingress', 'aws-confluence'],
    'azure-jobs': ['azure-front-door', 'azure-jobs', 'azure-reads'],
    'gcp-sensors': ['gcp-sensors'],
    'home-lab': ['home-lab'],
    'hybrid-tunnel': ['hybrid-tunnel'],
}


def links(svg):
    return [(n.attrib['data-from'], n.attrib['data-to']) for n in ET.parse(svg).iter()
            if 'data-connector' in n.attrib]


class FieldNotes(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        work = tempfile.TemporaryDirectory()
        cls.addClassCleanup(work.cleanup)
        cls.work = Path(work.name)
        cls.cli = cls.work / 'isotopo'
        subprocess.run(['go', 'build', '-o', cls.cli, './cmd/isotopo'], cwd=ROOT, check=True)

    def invoke(self, *args):
        return subprocess.check_output([self.cli, *args], cwd=self.work, text=True)

    def test_published_views(self):
        for case, names in CASES.items():
            for name in names:
                with self.subTest(name=name):
                    for lang in ('', 'zh'):
                        text = (ROOT / 'docs' / lang / 'examples' / (case + '.md')).read_text()
                        for suffix in ['png', 'svg', 'yaml', 'isotopo.json']:
                            self.assertIn(f'/assets/field-notes/{name}.{suffix}', text)
                    project = ASSETS / (name + '.isotopo.json')
                    self.assertFalse(json.loads(self.invoke('validate', project))['issues'])
                    self.invoke('design', '--width', '960', ASSETS / (name + '.yaml'), 'source')
                    for view in ('iso', 'top'):
                        self.invoke('render', '--projection', view, '--report', project, view)
                        self.assertFalse(json.loads((self.work / view / 'report.json').read_text())['defects'])
                        self.assertEqual(links(ASSETS / (name + '.svg')), links(self.work / view / 'topology.svg'))
                    self.assertEqual((self.work / 'source/topology.svg').read_bytes(),
                                     (self.work / 'iso/topology.svg').read_bytes())

    def test_initiators_and_destinations(self):
        edges = links(ASSETS / 'aws-confluence.svg')
        self.assertEqual([a for a, b in edges if b == 'writer'], ['wiki_a', 'wiki_b'])
        self.assertEqual([a for a, b in edges if b == 'standby'], ['writer'])
        edges = links(ASSETS / 'home-lab.svg')
        self.assertEqual([a for a, b in edges if b == 'camera'], ['recorder'])
        self.assertIn(('owner', 'recorder'), edges)
        edges = links(ASSETS / 'hybrid-tunnel.svg')
        self.assertIn(('dns', 'zone'), edges)
        self.assertEqual(len(edges), 5)

    def test_isolated_copy(self):
        source = ASSETS / 'azure-jobs.yaml'
        self.invoke('design', '--width', '1920', source, 'production')
        self.invoke('design', '--width', '1920', '--reading-views', '--clone', 'app', source, 'staging')
        diff = json.loads(self.invoke('review', 'production/project.isotopo.json',
                                      'staging/project.isotopo.json', '--json'))
        self.assertEqual(diff['routes']['unchanged'], 6)
        self.assertEqual(diff['connections']['preserved'], 6)
        self.assertEqual(len(diff['connections']['added']), 2)
        self.assertEqual(links(self.work / 'staging/topology.svg')[-2:],
                         [('origin-copy', 'queue-copy'), ('queue-copy', 'worker-copy')])
        clone = json.loads((self.work / 'staging/clone.json').read_text())
        self.assertEqual({e['to'].split('.')[0] for e in clone['excluded_links']}, {'sql', 'logs', 'monitor'})

    def test_vendor_styling_in_published_svgs(self):
        # Match the roles and relative line weights documented in tools/gallery/README.md.
        plates = {
            'aws-ingress': {'dmz_a': ('#E9F3E6', '#248814')},
            'aws-confluence': {'az_a': ('#E6F2F8', '#147EBA')},
            'azure-jobs': {'app': ('#E6E6E6', 'none')},
            'gcp-sensors': {'devices': ('#F1F8E9', 'none'), 'client': ('#F3E5F5', 'none'),
                            'ingest': ('#E1F5FE', 'none'), 'topic': ('#FFFFFF', '#DDDDDD')},
        }
        for name, roles in plates.items():
            root = ET.parse(ASSETS / (name + '.svg'))
            for part, expected in roles.items():
                with self.subTest(name=name, part=part):
                    faces = [e for n in root.iter() if n.get('data-part-id') == part
                             for e in n.iter() if (e.get('fill'), e.get('stroke')) == expected]
                    self.assertTrue(faces)
                    if part == 'topic':
                        self.assertEqual(float(faces[0].get('stroke-width')), 2.5)
            if name == 'aws-confluence':
                scopes = [e.get('stroke') for e in root.iter() if e.get('data-scope-member')]
                self.assertEqual(scopes, ['#D86613', '#D86613'])
        for name in CASES['azure-jobs'] + ['hybrid-tunnel', 'gcp-sensors']:
            root = ET.parse(ASSETS / (name + '.svg'))
            for edge in (n for n in root.iter() if 'data-connector' in n.attrib):
                if name == 'gcp-sensors':
                    self.assertEqual((edge.get('stroke'), float(edge.get('stroke-width'))), ('#4284F3', 5))
                else:
                    self.assertEqual(edge.get('stroke'), '#222222' if edge.get('stroke-dasharray') else '#6C8EBF')
                    self.assertEqual(float(edge.get('stroke-width')), 2.4)
