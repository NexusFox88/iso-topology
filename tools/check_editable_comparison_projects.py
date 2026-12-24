#!/usr/bin/env python3
"""Build/check downloadable projects and exercise revision + reopen on real CLI output."""
import argparse
import json
import subprocess
import tempfile
import xml.etree.ElementTree as ET
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
SOURCES = ROOT / 'docs/assets/articles/mermaid-isometric'
DEST = ROOT / 'docs/assets/editable-comparisons'
CASES = ('01-service', '02-rag', '03-duckdb')


def check_read_routing(binary, temp, write):
    """Re-route one read from an existing project and compare both published revisions."""
    assets = ROOT / 'docs/assets/read-routing'
    original = (assets / 'primary.yaml').read_text()
    revised = (assets / 'replica.yaml').read_text()
    assert original.replace('reports.port-back, to: primary.port-front',
                            'reports.port-right, to: replica.port-front, waypoints: [{wx: 392, wy: 372}]') == revised
    positions = None
    unchanged = None
    for name in ('primary', 'replica'):
        source = assets / 'primary.yaml'
        if name == 'replica':
            project = json.loads((assets / 'primary.isotopo.json').read_text())
            project['source'] = revised
            source = temp / 'edited.isotopo.json'
            source.write_text(json.dumps(project))
        out = temp / name
        subprocess.run([str(binary), 'design', str(source), str(out)], check=True)
        project = (out / 'project.isotopo.json').read_bytes()
        target = assets / f'{name}.isotopo.json'
        if write:
            target.write_bytes(project)
        assert target.read_bytes() == project, f'Regenerate project: {target}'
        state = json.loads(project)
        assert state['source'] == (assets / f'{name}.yaml').read_text()
        current = state['layout_state']['positions']
        assert set(current) == {'orders', 'primary', 'replica', 'reports'}
        assert positions is None or current == positions, 'Read routing moved a node'
        positions = current
        assert not json.loads((out / 'report.json').read_text())['defects']
        svg = (out / 'topology.svg').read_bytes()
        assert svg == (assets / f'{name}.svg').read_bytes()
        routes = {(e.get('data-from'), e.get('data-to')): e.get('d')
                  for e in ET.fromstring(svg).iter() if 'data-connector' in e.attrib}
        assert len(routes) == 3
        read = routes.pop(('reports', name))
        assert read.count('L') == (1 if name == 'primary' else 2), 'Unexpected read detour'
        assert set(routes) == {('orders', 'primary'), ('primary', 'replica')}
        assert unchanged is None or routes == unchanged, 'Write or replication path changed'
        unchanged = routes
        replay = temp / f'{name}-reopened'
        subprocess.run([str(binary), 'design', str(target), str(replay)], check=True)
        assert (replay / 'topology.svg').read_bytes() == svg, 'Reopen mismatch'

    # The homepage lets readers switch between these exact saved projects.
    report = json.loads(subprocess.check_output([
        str(binary), 'review', str(assets / 'primary.isotopo.json'),
        str(assets / 'replica.isotopo.json'), '--json',
    ]))
    assert report['connections'] == {
        'added': [{'from': 'reports.port-right', 'to': 'replica.port-front'}],
        'removed': [{'from': 'reports.port-back', 'to': 'primary.port-front'}],
        'preserved': 2,
    }
    assert report['routes']['unchanged'] == 2


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--write', action='store_true')
    args = parser.parse_args()
    with tempfile.TemporaryDirectory() as directory:
        temp = Path(directory)
        binary = temp / 'isotopo'
        subprocess.run(['go', 'build', '-o', str(binary), './cmd/isotopo'], cwd=ROOT, check=True)
        check_read_routing(binary, temp, args.write)
        for case in CASES:
            first = temp / case
            subprocess.run([str(binary), 'design', str(SOURCES / f'{case}.yaml'), str(first)], check=True)
            project = first / 'project.isotopo.json'
            data = project.read_bytes()
            target = DEST / f'{case}.isotopo.json'
            if args.write:
                DEST.mkdir(parents=True, exist_ok=True)
                target.write_bytes(data)
            assert target.read_bytes() == data, f'Regenerate project: {target}'
            assert (first / 'topology.svg').read_bytes() == (SOURCES / f'{case}.svg').read_bytes()
            replay = temp / f'{case}-reopened'
            subprocess.run([str(binary), 'design', str(target), str(replay)], check=True)
            assert (replay / 'topology.svg').read_bytes() == (first / 'topology.svg').read_bytes()
            if case == '01-service':
                revised = json.loads(data)
                source = revised['source']
                assert source.count('label: API\n') == 1
                revised['source'] = source.replace('label: API\n', 'label: App\n')
                edit = temp / 'revised.isotopo.json'
                edit.write_text(json.dumps(revised))
                after = temp / 'after'
                subprocess.run([str(binary), 'design', str(edit), str(after)], check=True)
                result = json.loads((after / 'project.isotopo.json').read_text())
                assert result['source'] == revised['source'], 'Revision lost source edits'
                assert result['layout_state']['positions'] == revised['layout_state']['positions'], 'Rename moved geometry'
                assert (after / 'topology.svg').read_bytes() != (first / 'topology.svg').read_bytes(), 'Stale preview'
                reopened = temp / 'after-reopened'
                subprocess.run([str(binary), 'design', str(after / 'project.isotopo.json'), str(reopened)], check=True)
                assert (after / 'topology.svg').read_bytes() == (reopened / 'topology.svg').read_bytes(), 'Reopen mismatch'
    print('Five projects match reviewed SVGs. Rename and read routing preserve positions and reopen exactly.')


if __name__ == '__main__':
    main()
