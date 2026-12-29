"""Regression checks for immutable versions and partial registry uploads."""
from hashlib import sha256
import json
from pathlib import Path
from tempfile import TemporaryDirectory
import unittest
from unittest.mock import patch
from zipfile import ZipFile

import registry


class RegistryTest(unittest.TestCase):
    def setUp(self):
        work = TemporaryDirectory()
        self.addCleanup(work.cleanup)
        self.root = Path(work.name)
        self.version = '9.8.7'
        for target in registry.TARGETS:
            path = self.root / registry.package_name(target)
            with ZipFile(path, 'w') as archive:
                archive.writestr('extension.vsixmanifest', f'<PackageManifest><Identity '
                                 f'Publisher="NexusFox88" Id="iso-topology" TargetPlatform="{target}" '
                                 f'Version="{self.version}"/></PackageManifest>')
                archive.writestr('extension/package.json', json.dumps(dict(
                    publisher='NexusFox88', name='iso-topology', version=self.version)))
            digest = sha256(path.read_bytes()).hexdigest()
            path.with_suffix('.vsix.sha256').write_text(f'{digest}  {path.name}\n')

    def test_reject_version_mismatch(self):
        with self.assertRaises(ValueError):
            registry.manifest_version('other')

    def test_404_only(self):
        with patch('subprocess.check_output', return_value='404'):
            self.assertFalse(registry.request('https://example.com/', self.root / 'missing'))
        with patch('subprocess.check_output', return_value='403'), self.assertRaises(RuntimeError):
            registry.request('https://example.com/', self.root / 'denied')

    def test_malformed_metadata(self):
        def fake(url, output):
            output.write_text(json.dumps(dict(namespace='Other', name='iso-topology',
                                              version=self.version, targetPlatform='linux-x64')))
            return True
        with patch.object(registry, 'request', fake), self.assertRaises(ValueError):
            registry.fetch('open-vsx', self.version, 'linux-x64', self.root / 'metadata')

    @patch.dict('os.environ', GITHUB_REPOSITORY='NexusFox88/iso-topology', GITHUB_REF='refs/heads/main',
                GITHUB_EVENT_NAME='workflow_dispatch', ACTIONS_ID_TOKEN_REQUEST_URL='test')
    @patch.object(registry, 'manifest_version')
    @patch.object(registry, 'upload')
    def test_partial_retry(self, upload, manifest):
        def existing(store, version, target, output):
            if target == 'linux-x64':
                return False
            output.write_bytes((self.root / output.name).read_bytes())
            return True
        with patch.object(registry, 'fetch', existing):
            registry.run('publish', 'marketplace', self.version, self.root, 0)
            upload.assert_called_once_with('marketplace', self.root / 'iso-topology-linux-x64.vsix')
            with self.assertRaises(RuntimeError):
                registry.run('audit', 'marketplace', self.version, self.root, 0)
            upload.assert_called_once()

    @patch.dict('os.environ', GITHUB_REPOSITORY='NexusFox88/iso-topology', GITHUB_REF='refs/heads/main',
                GITHUB_EVENT_NAME='workflow_dispatch', ACTIONS_ID_TOKEN_REQUEST_URL='test')
    @patch.object(registry, 'manifest_version')
    @patch.object(registry, 'upload')
    def test_no_overwrite_or_partial_upload_on_drift(self, upload, manifest):
        def drift(store, version, target, output):
            output.write_bytes(b'different')
            return target == 'win32-x64'
        with patch.object(registry, 'fetch', drift), self.assertRaises(ValueError):
            registry.run('publish', 'open-vsx', self.version, self.root, 0)
        upload.assert_not_called()
        with self.assertRaises(ValueError):
            registry.run('publish', 'open-vsx', '0.2.0', self.root, 0)
        upload.assert_not_called()
