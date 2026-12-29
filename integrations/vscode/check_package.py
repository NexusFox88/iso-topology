"""Verify the staged desktop extension before publishing its VSIX checksum."""
from hashlib import sha256
import json
from pathlib import Path
import sys
from xml.etree import ElementTree
from zipfile import ZipFile


def check_channel(metadata, channel):
    flags = metadata.findall('.//{*}Property[@Id="Microsoft.VisualStudio.Code.PreRelease"]')
    values = [flag.get('Value') for flag in flags]
    expected = {'preview': ['true'], 'stable': []}
    if values != expected.get(channel):
        raise ValueError(f'Unexpected preview flags for {channel}: {values}')


def check(archive, target, stage, channel):
    manifest = json.loads((stage / 'package.json').read_bytes())
    binary = 'bin/isotopo.exe' if target.startswith('win32-') else 'bin/isotopo'
    names = ['package.json', manifest['main'].removeprefix('./'), manifest['icon'],
             'media/visual.js', 'file.svg', 'syntax.json', binary,
             'office-network.isotopo.json', 'office-network.png',
             'LICENSES/DEPENDENCIES.txt', 'LICENSES/yaml.txt']
    with ZipFile(archive) as vsix:
        metadata = ElementTree.fromstring(vsix.read('extension.vsixmanifest'))
        identity = metadata.find('.//{*}Identity')
        expected = dict(TargetPlatform=target, Id=manifest['name'],
                        Publisher=manifest['publisher'], Version=manifest['version'])
        if any(identity.get(k) != v for k, v in expected.items()):
            raise ValueError('VSIX identity does not match this build')
        check_channel(metadata, channel)
        allowed = {'extension/' + name for name in names}
        allowed.update('extension/LICENSES/' + path.name for path in (stage / 'LICENSES').iterdir())
        allowed.update(['extension/LICENSE.txt', 'extension/readme.md', 'extension/changelog.md',
                        'extension.vsixmanifest', '[Content_Types].xml'])
        if set(vsix.namelist()) != allowed or len(vsix.namelist()) != len(allowed):
            raise ValueError('Missing, duplicate or unexpected files in desktop package')
        for name in names:
            if vsix.read('extension/' + name) != (stage / name).read_bytes():
                raise ValueError('Incorrect packaged file: ' + name)
    digest = sha256(archive.read_bytes()).hexdigest()
    archive.with_suffix('.vsix.sha256').write_bytes(f'{digest}  {archive.name}\n'.encode())
    print(f"{manifest['publisher']}.{manifest['name']} {manifest['version']} · {target} · {digest}")


if __name__ == '__main__':
    check(Path(sys.argv[1]), sys.argv[2], Path.cwd(), sys.argv[3])
