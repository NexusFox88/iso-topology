#!/usr/bin/env python3
"""Render the AWS example, verify additive editing, and export review images."""
import argparse
import base64
import difflib
import hashlib
import json
import subprocess
import tempfile
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
HERE = Path(__file__).resolve().parent


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--output', type=Path, required=True)
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument('--write', action='store_true', help='Refresh published source, projects and SVGs')
    mode.add_argument('--check', action='store_true', help='Compare published artifacts with this run')
    args = parser.parse_args()
    out = args.output.resolve()
    out.mkdir(parents=True, exist_ok=True)
    source = (HERE / 'before.yaml').read_text()
    node = (HERE / 'queue-node.yaml').read_text()
    edges = (HERE / 'queue-edges.yaml').read_text()
    provenance = json.loads((HERE / 'icons/provenance.json').read_text())
    for name, expected in provenance['files'].items():
        data = (HERE / 'icons' / (name + '.svg')).read_bytes()
        assert hashlib.sha256(data).hexdigest() == expected, name
        assert base64.b64encode(data).decode() in source + node, name

    start = source.index('    - from: api.port-front\n')
    end = source.index('    - from: worker.port-back\n', start)
    assert 'to: worker.port-left' in source[start:end]
    revised = (source[:start] + edges + source[end:]).replace(
        '    - id: worker\n', node + '    - id: worker\n', 1)
    # Removing the insertion and restoring one edge recovers every original byte.
    assert revised.replace(node, '', 1).replace(edges, source[start:end], 1) == source
    assert source.count('    - from: ') == 6
    assert revised.count('    - from: ') == 7

    with tempfile.TemporaryDirectory() as td:
        scratch = Path(td)
        binary = scratch / 'isotopo'
        subprocess.run(['go', 'build', '-o', str(binary), './cmd/isotopo'],
                       cwd=ROOT, check=True)

        def design(path, name):
            dest = scratch / name
            subprocess.run([str(binary), 'design', str(path), str(dest)], check=True)
            return dest, json.loads((dest / 'project.isotopo.json').read_text())

        before, bp = design(HERE / 'before.yaml', 'before')
        edited = scratch / 'edited.isotopo.json'
        edited.write_text(json.dumps(dict(bp, source=revised)))
        after, ap = design(edited, 'after')
        assert ap['source'] == revised
        for key, position in bp['layout_state']['positions'].items():
            assert ap['layout_state']['positions'][key] == position, key

        for name, folder, project in [('before', before, bp), ('after', after, ap)]:
            reopened, _ = design(folder / 'project.isotopo.json', name + '-reopened')
            svg = (folder / 'topology.svg').read_bytes()
            assert svg == (reopened / 'topology.svg').read_bytes()
            report = json.loads((folder / 'report.json').read_text())
            assert not report['defects'], f'{name}: {report["defects"]}'
            assert report['iso_route_crowding']['status'] == 'complete'
            (out / (name + '.svg')).write_bytes(svg)
            (out / (name + '.yaml')).write_text(project['source'])
            (out / (name + '.isotopo.json')).write_bytes(
                (folder / 'project.isotopo.json').read_bytes())
            (out / (name + '-report.json')).write_bytes((folder / 'report.json').read_bytes())
            for width in [320, 576, 1600]:
                subprocess.run([
                    'resvg', '--width', str(width), '--skip-system-fonts',
                    '--use-font-file', str(ROOT / 'tools/gen-doc-images/editorial/mermaid-isometric/font-0.ttf'),
                    str(out / (name + '.svg')), str(out / f'{name}-{width}.png')], check=True)

        follow_source = revised.replace('label: "Worker / ECS"', 'label: "Jobs / ECS"', 1)
        assert follow_source != revised
        edited.write_text(json.dumps(dict(ap, source=follow_source)))
        follow, fp = design(edited, 'followup')
        assert fp['source'] == follow_source
        assert fp['layout_state']['positions'] == ap['layout_state']['positions']
        assert (follow / 'topology.svg').read_bytes() != (after / 'topology.svg').read_bytes()
        reopened, _ = design(follow / 'project.isotopo.json', 'followup-reopened')
        assert (follow / 'topology.svg').read_bytes() == (reopened / 'topology.svg').read_bytes()

    (out / 'change.diff').write_text(''.join(difflib.unified_diff(
        source.splitlines(True), revised.splitlines(True),
        fromfile='before.yaml', tofile='after.yaml')))
    if args.write or args.check:
        published = ROOT / 'docs/assets/aws-agent'
        files = {f'{name}.{ext}': f'{name}.{ext}'
                 for name in ['before', 'after']
                 for ext in ['yaml', 'svg', 'isotopo.json']}
        files['change.diff.txt'] = 'change.diff'
        for target, generated in files.items():
            data = (out / generated).read_bytes()
            if args.write:
                published.mkdir(parents=True, exist_ok=True)
                (published / target).write_bytes(data)
            assert (published / target).read_bytes() == data, f'Regenerate AWS {target}'
    (out / 'checks.json').write_text(json.dumps({
        'official_icon_bytes_verified': True,
        'existing_node_source_and_positions_preserved': True,
        'before_after_project_replay_identical': True,
        'followup_edit_and_replay_verified': True,
        'visual_acceptance': 'Requires inspection of review images and reports.'
    }, indent=2) + '\n')
    print('PASS: official asset integrity, additive edit, saved-project replays and follow-up edit.')


if __name__ == '__main__':
    main()
