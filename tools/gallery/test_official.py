"""No vendor art is checked in. Optional tests run against private installed packs."""
import json
import os
from pathlib import Path
import subprocess
import tempfile
import unittest
import xml.etree.ElementTree as ET

from official import ROOT, check_images, variants


class VendorExamples(unittest.TestCase):
    def test_case_mapping(self):
        cases = list(variants())
        self.assertEqual(len(cases), 8)
        self.assertEqual(sum(len(refs) for _, _, refs in cases), 33)
        for case, source, refs in cases:
            with self.subTest(case=case):
                self.assertEqual(source.count('icon: cloud://'), len(refs))
                self.assertIn('iconMode: face', source)
                self.assertEqual(bool(refs), case != 'home-lab')

    @unittest.skipUnless(os.getenv('ISOTOPO_VENDOR_CLI'), 'requires local vendor ZIPs')
    def test_installed_catalog(self):
        cli = Path(os.environ['ISOTOPO_VENDOR_CLI']).resolve()
        records = json.loads((ROOT / 'internal/brand/catalog.json').read_text())
        hashes = {f"cloud://{a['namespace']}@{a['version']}/{i['id']}": i['sha256']
                  for a in records for i in a['icons']}
        result = json.loads(subprocess.check_output([cli, 'cloud', 'search', '--official', '--limit', '100']))
        self.assertEqual({m['ref']: m['sha256'] for m in result['matches']}, hashes)
        with tempfile.TemporaryDirectory() as tmp:
            folder = Path(tmp)
            for m in result['matches']:
                with self.subTest(ref=m['ref']):
                    self.assertTrue(m['official'])
                    self.assertNotIn('icon', m)
                    source = folder / 'case.yaml'
                    source.write_text('canvas: {iconMode: face}\nnodes:\n  scene:\n    shape: composite\n'
                                      '    parts:\n    - id: service\n      shape: rectangle\n'
                                      '      geom: {w: 170, d: 144, h: 24}\n      icon: ' + m['ref'] + '\n')
                    subprocess.run([cli, 'render', source, folder / 'out'], check=True)
                    check_images(ET.parse(folder / 'out/topology.svg'), {'service': m['ref']}, 'iso', hashes)


if __name__ == '__main__':
    unittest.main()
