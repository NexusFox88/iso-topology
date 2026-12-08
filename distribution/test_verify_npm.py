"""Regression cases for npm's asynchronous publish visibility and byte identity."""
import base64
import contextlib
import hashlib
import io
import json
import pathlib
import runpy
import sys
import tarfile
import tempfile
import unittest
import urllib.error
from unittest.mock import patch


class PublicPackageVerification(unittest.TestCase):
    def exercise(self, visible_after, corrupt=False):
        clock = [0.0]
        metadata = {'name': '@nexusfox88/iso-topology', 'version': '0.23.3',
                    'mcpName': 'io.github.NexusFox88/iso-topology',
                    'bin': {'iso-topology': 'bin/isotopo-mcp.cjs'}}
        with tempfile.TemporaryDirectory() as directory:
            archive = pathlib.Path(directory) / 'package.tgz'
            data = json.dumps(metadata).encode()
            with tarfile.open(archive, 'w:gz') as output:
                info = tarfile.TarInfo('package/package.json')
                info.size = len(data)
                output.addfile(info, io.BytesIO(data))
            metadata['dist'] = {'integrity': 'sha512-' + base64.b64encode(
                hashlib.sha512(archive.read_bytes()).digest()).decode()}
            if corrupt:
                metadata['dist']['integrity'] = 'sha512-different-published-bytes'

            def response(url, **_kwargs):
                if clock[0] < visible_after:
                    raise urllib.error.HTTPError(url, 404, 'processing', {}, None)
                return io.BytesIO(json.dumps(metadata).encode())

            def sleep(seconds):
                clock[0] += seconds

            args = ['verify-npm.py', '--tarball', str(archive), '--version', '0.23.3', '--wait']
            with patch.object(sys, 'argv', args), patch('urllib.request.urlopen', response), \
                    patch('time.monotonic', lambda: clock[0]), patch('time.sleep', sleep), \
                    contextlib.redirect_stdout(io.StringIO()):
                runpy.run_path(str(pathlib.Path(__file__).with_name('verify-npm.py')), run_name='__main__')
        return clock[0]

    def test_registry_can_take_two_minutes_after_accepting_upload(self):
        self.assertEqual(self.exercise(120), 120)

    def test_missing_version_eventually_fails(self):
        with self.assertRaises(urllib.error.HTTPError):
            self.exercise(float('inf'))

    def test_different_published_bytes_still_fail_immediately(self):
        with self.assertRaisesRegex(AssertionError, 'differs from the release'):
            self.exercise(0, corrupt=True)


if __name__ == '__main__':
    unittest.main()
