"""Build the downloadable, offline walkthroughs from the committed projects."""
import argparse
from hashlib import sha256
import io
import json
from pathlib import Path
import re
import subprocess
from tempfile import TemporaryDirectory
from zipfile import ZipFile, ZipInfo, ZIP_DEFLATED

ROOT = Path(__file__).resolve().parents[2]
ASSETS = ROOT / 'docs/assets'
DEST = ASSETS / 'motion'
VIDEO_INDEX = Path(__file__).with_name('video-sources.json')
VIDEO_COVERS = {
    'gcp': 4350, 'sql': 4400, 'aws': 2000,
    'clickhouse': 3650, 'kubernetes': 5890, 'store': 2200,
}
DEMO = {
    'sql': ('field-notes/langchain-sql-agent', '3440,4400,5420'),
    'aws': ('field-notes/aws-ingress', '2000,3800,6000'),
    'gcp': ('field-notes/gcp-sensors', '1850,4350,5400'),
    'clickhouse': ('clickhouse.yaml', '1150,2800,5300,9600'),
    'kubernetes': ('plates/kubernetes-request', '1750,3250,5900,7700'),
    'regions': ('regions.yaml', '1500,2450,5120,9500'),
    'tool-loop': ('langchain-agent-loop.json', '1250,2350,4500'),
    'webhook': ('webhook.yaml', '1750,3100,4600,5400'),
    'level': ('webhook.yaml', '500,2450,5000,7950,8450'),
    'join': ('field-notes/gcp-sensors', '1400,2500,3200,5400'),
    'assembly': ('layers.yaml', '200,1200,2600,3900,7100,8650'),
    'layers': ('layers.yaml', '0,900,1800,3300,5300'),
    'store': ('solutions/store-pilot', ''),
    'store-wrong': ('solutions/store-current', ''),
    'queue': ('articles/queue-edit/after', ''),
}


def command(cli, root, name, folder):
    stem, times = DEMO[name]
    if stem.endswith(('.yaml', '.json')):
        source = (ROOT / 'samples/motion/projects' if stem.endswith('.yaml')
                  else ASSETS / 'cases') / stem
        design = root / (name + '-source')
        if not design.exists():
            run([cli, 'design', source, design])
        project = design / 'project.isotopo.json'
    else:
        project = ASSETS / (stem + '.isotopo.json')
    if name.startswith('store'):
        base = ASSETS / 'solutions/store-current.isotopo.json'
        if name == 'store-wrong':
            data = json.loads(base.read_bytes())
            assert data['source'].count('old.port-right') == 1
            data['source'] = data['source'].replace('old.port-right', 'new.port-right')
            project = root / 'wrong.isotopo.json'
            project.write_bytes(json.dumps(data).encode())
        return [cli, 'motion', 'changes', base, project, folder, '--expect',
                ROOT / 'tools/diagram_review/rules/store.json']
    if name == 'queue':
        return [cli, 'motion', 'changes', project.with_name('before.isotopo.json'), project, folder]
    score = ROOT / 'samples/motion' / (name + '.motion.yaml')
    scene = ['--scene', 'recovered'] if name == 'webhook' else []
    return [cli, 'motion', 'export', project, score, folder, '--frames', times, *scene]


def run(args):
    subprocess.run(args, check=True, stdout=subprocess.DEVNULL, cwd=ROOT)


def fingerprint(drawing, movie):
    return {p.name: sha256(p.read_bytes()).hexdigest() for p in (drawing, movie)}


def guide_captions(timeline, check):
    # Mirror the submitted SQL cues below the video at a readable size. A
    # changed sentence needs a fresh translation before it can be published.
    translations = {
        'List the available tables.': '列出可用的数据表。',
        'Read the schema.': '读取表结构。',
        'Draft the query.': '根据表结构起草 SQL。',
        'Check the draft before execution.': '检查 SQL 草稿，暂不执行。',
        'Run the checked query.': '将检查过的 SQL 发给数据库。',
        'Return the answer.': '返回查询结果。',
    }
    rows = [[e['start_ms'], e['until_ms'], e['caption'], translations[e['caption']]]
            for e in timeline['events']]
    guide = ROOT / 'docs/motion-guide.js'
    content = guide.read_text()
    start = content.index('  const cuesSQL = ')
    end = content.index('];', start) + 1
    payload = ',\n'.join('    ' + json.dumps(row, ensure_ascii=False) for row in rows)
    updated = content[:start] + '  const cuesSQL = [\n' + payload + '\n  ]' + content[end:]
    if check and content != updated:
        raise ValueError('The SQL captions are stale. Run python3 tools/motion/pack.py')
    if not check and updated != content:
        guide.write_text(updated)


def downloads(pin):
    # Keep old download keys available even when a walkthrough is rebuilt.
    import sys
    sys.path.insert(0, str(ROOT / 'tools'))
    from site_assets import INDEX, URL, index, object_key, source

    files = index()
    docs = ROOT / 'docs'
    config = docs / 'docs.json'
    redirects = {r['source']: r['destination'] for r in json.loads(config.read_bytes())['redirects']}
    guides = [docs / lang / 'guides/animate-a-path.md' for lang in ('', 'zh')]
    pages = {p: p.read_text(encoding='utf-8') for p in [config, *guides]}
    for name in DEMO:
        path = f'/assets/motion/{name}.zip'
        old = redirects[path]
        archive = DEST / (name + '.zip')
        key = object_key(archive)
        target = URL + key
        if not old.startswith(URL) or old.removeprefix(URL) not in files:
            raise ValueError(f'Unknown motion download for {path}')
        if old != target:
            if not pin:
                raise ValueError(f'Stale motion download for {path}')
            previous = old.removeprefix(URL)
            if files[previous] == 'docs' + path:
                data = subprocess.check_output(['git', 'show', 'HEAD:docs' + path], cwd=ROOT)
                if sha256(data).hexdigest() != previous.split('/')[0]:
                    raise ValueError(f'Archive the previous bytes of {path} before updating the index')
                saved = INDEX.parent / 'archive' / previous
                saved.parent.mkdir(exist_ok=True, parents=True)
                if not saved.exists():
                    saved.write_bytes(data)
                files[previous] = saved.relative_to(ROOT).as_posix()
            source(previous, files)
            files[key] = 'docs' + path
        source(key, files)
        for guide in guides:
            if '](' + old + ')' not in pages[guide]:
                raise ValueError(f'Check the link to {path} in {guide}')
        if pin:
            for page in pages:
                pages[page] = pages[page].replace(old, target)
    if pin:
        INDEX.write_text(json.dumps(files, indent=2, sort_keys=True) + '\n', encoding='utf-8')
        for page, body in pages.items():
            page.write_text(body, encoding='utf-8')



def build(check, videos=False):
    # Verify the exact standalone SVG emitted alongside the encoded video.
    # Readers of --check never need ffmpeg, resvg or a particular codec build.
    index = json.loads(VIDEO_INDEX.read_bytes()) if check else {}
    if check and set(index) != set(VIDEO_COVERS):
        raise ValueError('Video list changed. Regenerate with --videos.')

    with TemporaryDirectory() as temporary:
        root = Path(temporary)
        cli = root / 'isotopo'
        version = json.loads((ROOT / 'distribution/release.json').read_bytes())['version']
        subprocess.run(['go', 'build', '-ldflags', f'-X main.buildVersion={version}',
                        '-o', cli, './cmd/isotopo'], cwd=ROOT, check=True)
        for name in DEMO:
            folder = root / name
            run(command(cli, root, name, folder))
            bundle = io.BytesIO()
            manifest = json.loads((folder / 'manifest.json').read_bytes())
            if name == 'sql':
                guide_captions(manifest['timeline'], check)
            with ZipFile(bundle, 'w') as archive:
                for f in sorted(folder.iterdir()):
                    data = f.read_bytes()
                    if f.name != 'manifest.json':
                        assert manifest['files'][f.name] == sha256(data).hexdigest()
                    archive.writestr(ZipInfo(f.name), data, compress_type=ZIP_DEFLATED)
            target = DEST / (name + '.zip')
            if check:
                # zlib versions can produce different compressed streams.
                with ZipFile(target) as stored, ZipFile(bundle) as built:
                    assert stored.namelist() == built.namelist()
                    for f in stored.namelist():
                        assert stored.read(f) == built.read(f), (name, f)
            else:
                DEST.mkdir(parents=True, exist_ok=True)
                target.write_bytes(bundle.getvalue())
            if name in VIDEO_COVERS:
                drawing = folder / 'diagram.motion.svg'
                movie = DEST / (name + '.mp4')
                if videos:
                    encoded = root / (name + '-encoded')
                    run([*command(cli, root, name, encoded), '--video', 'mp4',
                         '--cover', str(VIDEO_COVERS[name]), '--captions'])
                    if drawing.read_bytes() != (encoded / drawing.name).read_bytes():
                        raise ValueError(f'{name}: video and download have different timelines')
                    movie.write_bytes((encoded / 'diagram.mp4').read_bytes())
                    index[name] = fingerprint(drawing, movie)
                elif check and fingerprint(drawing, movie) != index[name]:
                    raise ValueError(f'{name}: video or source changed. Regenerate with --videos.')
            print('PASS', target.relative_to(ROOT))
        if videos:
            VIDEO_INDEX.write_text(json.dumps(index, sort_keys=True, indent=2) + '\n')


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument('--check', action='store_true')
    mode.add_argument('--videos', action='store_true', help='Rebuild the six captioned MP4s and their source index')
    mode.add_argument('--pin-downloads', action='store_true', help='Pin both guides to the SHA-256 of each downloadable ZIP')
    opts = parser.parse_args()
    if opts.check or opts.pin_downloads:
        downloads(opts.pin_downloads)
    if opts.pin_downloads:
        raise SystemExit(0)
    build(opts.check, opts.videos)
