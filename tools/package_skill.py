#!/usr/bin/env python3
"""Package the canonical skill for folder and single-Markdown marketplaces."""
import argparse
from pathlib import Path
import re
import zipfile

ROOT = Path(__file__).resolve().parents[1]
SOURCE = ROOT / 'skills/draw-iso-diagram'


def package(output):
    output.mkdir(parents=True, exist_ok=True)
    files = sorted(p for p in SOURCE.rglob('*') if p.is_file())
    with zipfile.ZipFile(output / 'draw-iso-diagram.zip', 'w', zipfile.ZIP_DEFLATED) as archive:
        for path in files:
            archive.write(path, path.relative_to(SOURCE))
    entry = (SOURCE / 'SKILL.md').read_text()
    refs = sorted((SOURCE / 'references').glob('*.md'))
    anchors = {p.name: p.stem + '-reference' for p in refs}

    def links(text):
        def replace(match):
            name = Path(match.group(2)).name
            if name in anchors:
                return f'[{match.group(1)}](#{anchors[name]})'
            return match.group(0)
        return re.sub(r'\[([^\]]+)\]\(([^)]+)\)', replace, text)

    bundled = links(entry)
    bundled += '\n\n## Source and bundled references\n\n'
    bundled += ('This single-file distribution includes the same workflow references as '
                'the [canonical skill folder](https://github.com/NexusFox88/iso-topology/tree/main/skills/draw-iso-diagram). '
                'Read the relevant reference below when the workflow calls for it. '
                '[Installation and examples](https://iso-topology.mintlify.site/agent/skill). '
                'License: Apache-2.0.\n')
    for path in refs:
        bundled += f'\n\n<a id="{anchors[path.name]}"></a>\n\n' + links(path.read_text())
    (output / 'draw-iso-diagram.md').write_text(bundled)
    # A package missing references is not an acceptable marketplace artifact.
    with zipfile.ZipFile(output / 'draw-iso-diagram.zip') as archive:
        for path in files:
            assert archive.read(str(path.relative_to(SOURCE))) == path.read_bytes()
    assert not re.search(r'\]\((?:references/)?(?:runtime|editing|repository-map|visual-review)\.md\)', bundled)
    print(f'Packaged {len(files)} files; bundled {len(refs)} references into Markdown: {output}')


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--output', type=Path, required=True)
    package(parser.parse_args().output)
