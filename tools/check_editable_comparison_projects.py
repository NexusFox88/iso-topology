#!/usr/bin/env python3
"""Build/check downloadable projects and exercise revision + reopen on real CLI output."""
import argparse
import json
import subprocess
import tempfile
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
SOURCES = ROOT / 'docs/assets/articles/mermaid-isometric'
DEST = ROOT / 'docs/assets/editable-comparisons'
CASES = ('01-service', '02-rag', '03-duckdb')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--write', action='store_true')
    args = parser.parse_args()
    with tempfile.TemporaryDirectory() as directory:
        temp = Path(directory)
        binary = temp / 'isotopo'
        subprocess.run(['go', 'build', '-o', str(binary), './cmd/isotopo'], cwd=ROOT, check=True)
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
    print('Three editable projects match reviewed SVGs; rename preserves source and positions, refreshes SVG, and reopens exactly.')


if __name__ == '__main__':
    main()
