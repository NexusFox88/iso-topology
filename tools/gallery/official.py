"""Rebuild the field notes locally with verified, user-installed vendor artwork."""
import argparse
import base64
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import xml.etree.ElementTree as ET

ROOT = Path(__file__).resolve().parents[2]
SOURCES = ROOT / 'docs/assets/field-notes'

# Explicit assignments. No guessed service from an arbitrary label or glyph.
CASES = {
    'aws-confluence': {'lb': 'elb', 'wiki_a': 'ec2', 'wiki_b': 'ec2', 'writer': 'rds', 'standby': 'rds'},
    'aws-ingress': {'gateway': 'igw', 'ip_a': 'eip', 'ip_b': 'eip', 'proxy_a': 'ec2', 'proxy_b': 'ec2', 'lb': 'elb'},
    'azure-front-door': {'dns': 'dns', 'identity': 'entra-id', 'front': 'front-door', 'origin': 'web-app', 'static': 'blob'},
    'azure-jobs': {'origin': 'web-app', 'queue': 'storage-queue', 'worker': 'functions', 'monitor': 'monitor',
                   'logs': 'logs', 'sql': 'sql'},
    'azure-reads': {'origin': 'web-app', 'cache': 'redis', 'search': 'search', 'sql': 'sql', 'cosmos': 'cosmos'},
    'hybrid-tunnel': {'vpn': 'vpn', 'zone': 'resolver'},
    'gcp-sensors': {'topic': 'pubsub', 'flow': 'dataflow', 'bucket': 'storage', 'bq': 'bigquery'},
    'home-lab': {},
}


def variants():
    catalog = json.loads((ROOT / 'internal/brand/catalog.json').read_text())
    refs = {(a['namespace'], i['id']): f"cloud://{a['namespace']}@{a['version']}/{i['id']}"
            for a in catalog for i in a['icons']}
    for case, mapping in CASES.items():
        ns = 'azure' if case == 'hybrid-tunnel' else case.split('-')[0]
        lines = (SOURCES / (case + '.yaml')).read_text().splitlines(keepends=True)
        changed = {}
        owner = ''
        for k, line in enumerate(lines):
            if m := re.fullmatch(r'- id: (\S+)', line.strip()):
                owner = m[1]
            elif owner == 'lb' and ns == 'aws' and not line.strip().startswith('icon:'):
                lines[k] = line.replace('248814', '693CC5').replace('C5E1C0', 'DCD1FA').replace('E9F3E6', 'EEE9FF')
            elif owner in mapping and line.strip().startswith('icon: '):
                ref = refs[ns, mapping[owner]]
                changed[owner] = ref
                lines[k] = line.split('icon:')[0] + 'icon: ' + ref + '\n'
        if changed.keys() != mapping.keys():
            raise ValueError(f'check service IDs in {case}')
        yield case, ''.join(lines), changed


def edges(tree):
    return [(x.get('data-from'), x.get('data-to')) for x in tree.iter() if 'data-connector' in x.attrib]


def check_images(tree, icons, view, hashes):
    parents = {child: p for p in tree.iter() for child in p}
    seen = set()
    for img in tree.iter('{http://www.w3.org/2000/svg}image'):
        node = img
        matrix = ''
        while node in parents and 'data-part-id' not in node.attrib:
            node = parents[node]
            if node.get('data-face') == 'top-content':
                matrix = node.get('transform', '')
        owner = node.get('data-part-id')
        if owner not in icons:
            continue
        if view == 'iso' and not matrix.startswith('matrix(0.8660 0.5000 -0.8660 0.5000 '):
            raise ValueError(f'wrong face axes on {owner}')
        if view == 'top' and matrix:
            raise ValueError(f'projected icon in top view on {owner}')
        data = base64.b64decode(img.get('href').split(',', 1)[1], validate=True)
        if hashlib.sha256(data).hexdigest() != hashes[icons[owner]]:
            raise ValueError(f'wrong original bytes for {owner}')
        seen.add(owner)
    if seen != icons.keys():
        raise ValueError(f'missing icons: {icons.keys() - seen}')


def build(cli, dest):
    catalog = json.loads((ROOT / 'internal/brand/catalog.json').read_text())
    hashes = {f"cloud://{a['namespace']}@{a['version']}/{i['id']}": i['sha256']
              for a in catalog for i in a['icons']}
    # Force project reopening without the packs used by design.
    env = {**os.environ, 'ISOTOPO_PACKS': str((dest / 'empty-cache').resolve())}
    for case, text, icons in variants():
        src = dest / (case + '.yaml')
        src.write_text(text)
        subprocess.run([cli, 'design', '--width', '960', src, dest / case], check=True)
        project = dest / case / 'project.isotopo.json'
        for view in ('iso', 'top'):
            target = dest / case / view
            subprocess.run([cli, 'render', '--report', '--projection', view, project, target], check=True, env=env)
            svg = target / 'topology.svg'
            if defects := json.loads((target / 'report.json').read_text())['defects']:
                raise ValueError((case, view, defects))
            root = ET.parse(svg)
            check_images(root, icons, view, hashes)
            if edges(root) != edges(ET.parse(SOURCES / (case + '.svg'))):
                raise ValueError(f'changed connections in {case}/{view}')
            subprocess.run(['resvg', '--width', '1600', svg, dest / f'{case}-{view}.png'], check=True)
        print(case, len(icons), 'verified service assignments')


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('output', type=Path)
    parser.add_argument('--cli', default='isotopo')
    args = parser.parse_args()
    args.output.mkdir(parents=True, exist_ok=False)
    build(args.cli, args.output)
