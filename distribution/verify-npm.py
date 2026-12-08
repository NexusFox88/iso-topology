#!/usr/bin/env python3
"""Verify that the public npm version is the exact reviewed release tarball."""
import argparse
import base64
import hashlib
import json
import pathlib
import tarfile
import time
import urllib.error
import urllib.parse
import urllib.request

parser = argparse.ArgumentParser()
parser.add_argument('--tarball', type=pathlib.Path, required=True)
parser.add_argument('--version', required=True)
parser.add_argument('--allow-missing', action='store_true')
parser.add_argument('--wait', action='store_true')
parser.add_argument('--output', type=pathlib.Path, help='GitHub Actions output file')
args = parser.parse_args()
with tarfile.open(args.tarball) as archive:
    package = json.load(archive.extractfile('package/package.json'))
assert package['version'] == args.version
assert package['mcpName'] == 'io.github.NexusFox88/iso-topology'
assert package['bin'][package['name'].split('/')[-1]] == 'bin/isotopo-mcp.cjs'
expected = 'sha512-' + base64.b64encode(hashlib.sha512(args.tarball.read_bytes()).digest()).decode()
url = 'https://registry.npmjs.org/' + urllib.parse.quote(package['name'], safe='') + '/' + args.version
published = None
# npm acknowledges uploads before its asynchronous processing makes them readable.
deadline = time.monotonic() + 300 if args.wait else None
while True:
    try:
        with urllib.request.urlopen(url, timeout=20) as response:
            published = json.load(response)
        break
    except urllib.error.HTTPError as error:
        if error.code != 404:
            raise
        if args.allow_missing:
            break
        if deadline is None or time.monotonic() >= deadline:
            raise
        print('npm is still processing this version; waiting for public metadata...', flush=True)
        time.sleep(min(5, max(0, deadline - time.monotonic())))
if published is not None:
    for field in ('name', 'version', 'mcpName', 'bin'):
        assert published[field] == package[field], field + ' differs from the release'
    assert published['dist']['integrity'] == expected, 'Published npm tarball differs from the release; do not overwrite it'
    print('Verified public npm metadata and exact SHA-512 integrity:', package['name'], args.version)
else:
    print('npm version is not published:', package['name'], args.version)
if args.output:
    with args.output.open('a') as output:
        output.write('exists=' + str(published is not None).lower() + '\n')
