"""Open the previous runner's Studio download in a fresh workspace."""
import argparse
from hashlib import sha256
import json
from pathlib import Path
from tempfile import TemporaryDirectory
from zipfile import ZipFile
import subprocess

from playwright.sync_api import expect, sync_playwright
from roundtrip import serve

CASES = {
    'shop': ('lane2', 'Till 2', 'Till B'),
    'returns': ('rules', 'Policy', 'Terms'),
    'reports': ('reports', 'Reports', 'Metrics'),
}


def receive(browser, cli, inbox, output, name):
    node, old, new = CASES[name]
    with TemporaryDirectory() as tmp:
        root = Path(tmp)
        with ZipFile(inbox / (name + '.zip')) as archive:
            manifest = json.loads(archive.read('manifest.json'))
            for f, digest in manifest['sha256'].items():
                data = archive.read(f)
                assert sha256(data).hexdigest() == digest, f
                if f in ('project.isotopo.json', 'iso.svg', 'top.svg'):
                    (root / f).write_bytes(data)
        project = root / 'project.isotopo.json'
        original = project.read_bytes()
        before = json.loads(original)
        dest = output / name
        dest.mkdir(parents=True)
        errors = []
        page = browser.new_page(viewport=dict(width=1600, height=1000), offline=True)
        page.on('request', lambda r: errors.append(r.url) if r.url.startswith(('https:', 'http:')) else None)
        for view in ['top', 'iso']:
            page.goto((root / (view + '.svg')).as_uri())
            assert old in page.locator('svg').text_content()
            page.evaluate("document.fonts.ready")
            page.screenshot(path=dest / (view + '.png'))
        page.close()
        with serve(cli, project) as url:
            page = browser.new_page(viewport=dict(width=1360, height=840))
            page.set_default_timeout(18000)
            page.on('pageerror', lambda error: errors.append(str(error)))
            page.on('request', lambda r: errors.append(r.url)
                    if not r.url.startswith((url+'/', 'blob:', 'data:')) or '/api/save' in r.url else None)
            page.route('**/*', lambda route: route.continue_()
                       if route.request.url.startswith((url+'/', 'blob:', 'data:')) else route.abort())
            page.goto(url)
            page.wait_for_function('serverOK && !syncing && designIsCurrent()')
            page.click('#file-menu summary')
            page.click('#try-copy')
            page.locator(f'#zoomer [data-part-id="{node}"]').first.dblclick()
            page.get_by_text('Icon & Text', exact=True).first.click()
            field = page.locator('#detailFields input[data-key=label]')
            expect(field).to_have_value(old)
            field.fill(new)
            page.click('#detailApply')
            page.wait_for_function('name => designIsCurrent() && srcEl.value.includes(name)', arg=new)
            page.click('#file-menu summary')
            page.click('#save-copy')
            page.fill('#copy-filename', 'next.isotopo.json')
            page.keyboard.press('Enter')
            expect(page.locator('#new-project-copy [role=status]')).to_contain_text('Saved next')
            page.close()
        assert project.read_bytes() == original and not errors, errors
        copy = root / 'next.isotopo.json'
        saved = json.loads(copy.read_bytes())
        assert before['source'].count('label: '+old) == 1
        assert saved['source'] in [before['source'].replace('label: '+old, 'label: '+value)
                                   for value in (new, json.dumps(new))]
        assert saved['layout_state']['positions'] == before['layout_state']['positions']
        subprocess.run([cli, 'bundle', copy, dest / 'updated'], check=True, cwd=root)
        updated = json.loads((dest / 'updated/manifest.json').read_bytes())
        for key, view in manifest['views'].items():
            after = updated['views'][key]
            assert after['connections'] == view['connections']
            assert after['labels'][node] == new
        print('PASS', name, old, '→', new, 'both views retain original wiring', flush=True)


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    for arg in ['cli', 'inbox', 'output']:
        parser.add_argument(arg, type=Path)
    opts = parser.parse_args()
    with sync_playwright() as pw:
        browser = pw.chromium.launch()
        for case in CASES:
            receive(browser, opts.cli.resolve(), opts.inbox, opts.output.resolve(), case)
        browser.close()
