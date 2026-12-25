"""Build the downloadable, offline walkthroughs from the committed projects."""
import argparse
from hashlib import sha256
import io
import json
from pathlib import Path
import subprocess
from tempfile import TemporaryDirectory
from zipfile import ZipFile, ZipInfo, ZIP_DEFLATED

ROOT = Path(__file__).resolve().parents[2]
ASSETS = ROOT / 'docs/assets'
DEST = ASSETS / 'motion'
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


def build(check):
    with TemporaryDirectory() as temporary:
        root = Path(temporary)
        cli = root / 'isotopo'
        subprocess.run(['go', 'build', '-ldflags', '-X main.buildVersion=motion-v1-preview',
                        '-o', cli, './cmd/isotopo'], cwd=ROOT, check=True)
        for name in DEMO:
            folder = root / name
            run(command(cli, root, name, folder))
            bundle = io.BytesIO()
            manifest = json.loads((folder / 'manifest.json').read_bytes())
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
            print('PASS', target.relative_to(ROOT))


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--check', action='store_true')
    build(parser.parse_args().check)
