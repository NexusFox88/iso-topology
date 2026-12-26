"""Content-addressed downloads shared by the docs, npm and Pages builds."""
from hashlib import sha256
import json
from pathlib import Path
import re
from shutil import copyfile

ROOT = Path(__file__).resolve().parents[2]
INDEX = Path(__file__).with_name('files.json')
URL = 'https://nexusfox88.github.io/iso-topology/files/'


def index():
    return json.loads(INDEX.read_text(encoding='utf-8'))


def object_key(path):
    return sha256(path.read_bytes()).hexdigest() + '/' + path.name


def source(key, files, root=ROOT):
    if not re.fullmatch(r'[a-f0-9]{64}/[a-zA-Z0-9][a-zA-Z0-9._-]*', key) or key not in files:
        raise ValueError(f'Unknown download {key}')
    relative = files[key]
    path = (root / relative).resolve()
    if (not relative.startswith(('docs/assets/', 'tools/labs/reviewer/', 'tools/site_assets/'))
            or not path.is_relative_to(root.resolve()) or path.relative_to(root.resolve()).as_posix() != relative
            or not path.is_file() or object_key(path) != key):
        raise ValueError(f'Check source and digest for {key} ({relative})')
    return path


def build(folder):
    files = index()
    for key in files:
        path = source(key, files)
        dest = folder / key
        if dest.exists():
            if object_key(dest) != key:
                raise ValueError(f'Refusing to overwrite {dest}')
            continue
        dest.parent.mkdir(parents=True, exist_ok=True)
        copyfile(path, dest)
