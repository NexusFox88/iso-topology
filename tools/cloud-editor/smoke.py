"""Run the same edits against local or deployed Pages, without a model account."""
import argparse
from base64 import b64decode
import json
from pathlib import Path
from tempfile import TemporaryDirectory
from xml.etree import ElementTree

from playwright.sync_api import sync_playwright


def check(page, base, name, width, folder, screenshots):
    errors = []
    page.on('pageerror', lambda error: errors.append(str(error)))
    page.set_viewport_size({'width': width, 'height': 820})
    zh = width == 390 and name in ('aws', 'kubernetes')
    page.goto(f'{base.rstrip("/")}/{name}/' + ('?lang=zh' if zh else ''))
    page.set_default_timeout(45000)

    def ready():
        page.locator('#save:enabled,#state.error').first.wait_for()
        assert not page.locator('#state.error').count(), page.locator('#state').inner_text()
        assert page.evaluate('document.body.scrollWidth <= innerWidth')
        assert not errors, errors

    def download(button):
        with page.expect_download() as dl:
            page.locator('#'+button).click()
        target = folder / dl.value.suggested_filename
        dl.value.save_as(target)
        return target

    ready()
    assert page.locator('link[rel="canonical"]').get_attribute('href').endswith('/'+name+'/')
    node = page.locator('#node').input_value()
    old = page.locator('#label').input_value()
    if name == 'kubernetes':
        assert (node, old) == ('service', 'Service')
    if name == 'aws':
        assert (node, old) == ('api_b', 'API B')
    asset = {
        'kubernetes': 'plates/kubernetes-request', 'aws': 'plates/aws-dual-az',
        'azure': 'plates/azure-hub', 'gcp': 'plates/gcp-regions', 'network': 'office-network/office-network',
    }[name]
    docs = Path(__file__).resolve().parents[2] / 'docs'
    source = docs / f'assets/{asset}.isotopo.json'
    assert page.request.get(page.url.split('?')[0] + 'start.isotopo.json').body() == source.read_bytes()
    guide = page.locator('#walkthrough')
    if name != 'azure':
        prefix = '/zh/' if zh else '/'
        url = guide.get_attribute('href')
        assert url.startswith('https://iso-topology.beauty' + prefix)
        assert guide.get_attribute('target') == '_blank'
        slug, _, anchor = url.removeprefix('https://iso-topology.beauty/').partition('#')
        body = next(docs.glob(slug + '.md*')).read_text()
        if anchor:
            body = body.split(f'id="{anchor}"', 1)[1].split('<a id=', 1)[0]
        assert f'/assets/{asset}.isotopo.json' in body
    if screenshots:
        screenshots.mkdir(parents=True, exist_ok=True)
        page.screenshot(path=screenshots / f'{name}-{width}.png')
    initial = json.loads(download('save').read_bytes())
    page.locator('#label').fill('Orders')
    page.locator('#rename button').click()
    ready()
    renamed = json.loads(download('save').read_bytes())
    assert 'Orders' in renamed['source'] and renamed['source'] != initial['source']
    page.locator('[data-view=both]').click()
    assert page.locator('.pane img:visible').count() == 2
    frames = ElementTree.parse(download('svg')).findall('{*}image')
    assert len(frames) == 2
    for frame in frames:
        svg = b64decode(frame.attrib['href'].split(',', 1)[1])
        assert b'Orders' in svg
    if screenshots:
        page.screenshot(path=screenshots / f'{name}-edited-{width}.png', full_page=True)
    page.locator('#undo').click()
    ready()
    assert page.locator('#label').input_value() == old
    page.locator('#redo').click()
    ready()
    page.locator('[data-view=top]').click()
    shape = page.locator(f'#top g[data-id="{node}"] polygon').first
    shape.scroll_into_view_if_needed()
    box = shape.bounding_box()
    x, y = box['x'] + box['width']/2, box['y'] + box['height']/2
    page.mouse.move(x, y)
    page.mouse.down()
    page.mouse.move(x+10, y+3, steps=6)
    page.mouse.up()
    ready()
    moved = json.loads(download('save').read_bytes())
    assert moved['source'] != renamed['source'], 'drag did not move the node'
    assert page.locator('#node').input_value() == node
    endpoints = {page.locator('#'+s).input_value() for s in ['from','to']}
    choices = page.locator('#to option').evaluate_all('os => os.map(o=>o.value)')
    target = next(v for v in choices if v not in endpoints)
    page.locator('#to').select_option(target)
    page.locator('#rewire button').click()
    ready()
    edited = download('save')
    assert json.loads(edited.read_bytes())['source'] != moved['source']
    page.locator('[data-view=both]').click()
    svg = download('svg').read_text()
    assert svg.count('data:image/svg+xml;base64,') == 2
    assert download('png').read_bytes().startswith(b'\x89PNG')
    page.reload()
    ready()
    page.locator('#file').set_input_files(edited)
    page.get_by_text('Local project', exact=True).wait_for()
    ready()
    assert page.locator('#walkthrough').count() == 0
    assert 'Orders' in page.locator('#node').inner_text()
    page.locator('[data-view=both]').click()
    assert download('svg').read_text() == svg, 'reopen changed drawing'
    print(name, width, 'rename, history, drag, reconnect, SVG, PNG and reopen passed', flush=True)


if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('base')
    parser.add_argument('--screenshots', type=Path)
    args = parser.parse_args()
    with sync_playwright() as pw, TemporaryDirectory() as folder:
        browser = pw.chromium.launch()
        for name in ['kubernetes','network','aws','azure','gcp']:
            for width in (1400,390):
                page = browser.new_page()
                check(page, args.base, name, width, Path(folder), args.screenshots)
                page.close()
        browser.close()
