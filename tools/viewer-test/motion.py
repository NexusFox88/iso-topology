"""Drive real Studio controls, then compare the download with CLI and stdio MCP."""
from hashlib import sha256
import json
import os
from pathlib import Path
import socket
import subprocess
import sys
from tempfile import TemporaryDirectory
from time import sleep
from urllib.request import urlopen
from zipfile import ZipFile

from playwright.sync_api import expect, sync_playwright

ROOT = Path(__file__).resolve().parents[2]
OUT = os.getenv('HANDOFF_EVIDENCE')


def verify(cli, mcp, work, archive):
    with ZipFile(archive) as z:
        manifest = json.loads(z.read('manifest.json'))
        for name, digest in manifest['files'].items():
            assert sha256(z.read(name)).hexdigest() == digest
        project = work / 'project.isotopo.json'
        score = work / 'story.motion.yaml'
        project.write_bytes(z.read(project.name))
        score.write_bytes(z.read(score.name))
        animated = z.read('diagram.motion.svg')
        assert b'hold_ms: 1500  # Let' in score.read_bytes()
    timeline = manifest['timeline']
    assert timeline['projection'] == 'top' and timeline['events'][4]['start_ms'] == 5350
    target = work / 'replay'
    args = [cli, 'motion', 'export', project, score, target, '--projection', 'top', '--json']
    report = json.loads(subprocess.check_output(args))
    assert report['timeline'] == timeline
    assert animated == (target / 'diagram.motion.svg').read_bytes()
    assert subprocess.run(args, capture_output=True).returncode == 2
    assert animated == (target / 'diagram.motion.svg').read_bytes()
    args = dict(project=json.loads(project.read_bytes()), score=score.read_text(), projection='top')

    def call(action, failed=False, **kwargs):
        payload = dict(jsonrpc='2.0', method='tools/call', id=1,
                       params=dict(name='iso_motion', arguments=dict(args, action=action, **kwargs)))
        reply = json.loads(subprocess.check_output([mcp], input=json.dumps(payload)+'\n',
                                                  text=True, timeout=45))['result']
        assert reply['isError'] == failed, reply['content'][0]['text'][:240]
        if failed:
            return reply['content'][0]['text']
        assert json.loads(reply['content'][0]['text']) == reply['structuredContent']
        return reply['structuredContent']

    checked = call('validate')['report']
    assert checked['timeline'] == timeline
    hashes = {k: checked[k] for k in ('project_sha256', 'motion_sha256')}
    assert call('export', **hashes)['artifact']['data'].encode() == animated
    change = dict(track='query-path', step=3, hold_ms=1000)
    restored = call('edit', change=change, **hashes)
    assert restored['report']['timeline']['events'][4]['start_ms'] == 4850
    assert restored['score'] == (ROOT / 'samples/motion/sql.motion.yaml').read_text()
    assert 'stale' in call('export', failed=True, score=restored['score'], **hashes)
    assert 'unknown field' in call('validate', failed=True, path='project.isotopo.json')
    assert '<animate' not in call('preview', at_ms=4400)['svg']


def check_projection_progress(dialog, work):
    # Draft → Check measures 60 units in isometric and 80 in top view.
    # At 80 units/s the same Check hold ends at 4600 vs 4850 ms.
    source = (ROOT / 'samples/motion/sql.motion.yaml').read_text()
    score = work / 'speed.motion.yaml'
    score.write_text(source.replace('duration_ms: 1000', 'speed: 80', 1))
    dialog.locator('input[type=file]').set_input_files(score)
    expect(dialog.locator('.motion-row')).to_have_count(6)
    seek = dialog.locator('input[type=range]')
    view = dialog.locator('.motion-head select')
    caption = dialog.locator('.motion-caption')
    expect(seek).to_be_enabled()
    for iso, top, text in [(4700, 4950, 'Run the checked query'),
                           (3225, 3350, 'Check the draft'),
                           (3600, 3850, 'Check the draft'),
                           (4100, 4350, 'Check the draft'),
                           (4600, 4850, 'Run the checked query'),
                           (8000, 8000, 'The agent checks')]:
        seek.evaluate("e=>{e.value=" + str(iso) + ";e.dispatchEvent(new Event('input'))}")
        expect(caption).to_contain_text(text)
        for mode, expected in [('top', top), ('iso', iso)]:
            view.select_option(mode)
            expect(seek).to_be_enabled()
            expect(caption).to_contain_text(text)
            expect(seek).to_have_value(str(expected))
            elapsed = dialog.locator('iframe').evaluate('e=>e.contentDocument.rootElement.getCurrentTime()')
            assert abs(elapsed * 1000 - expected) < 1, (iso, top, elapsed)
    expect(dialog.locator('textarea')).to_have_value(score.read_text())


def exercise(browser, url, work):
    errors = []
    page = browser.new_page(viewport={'width': 1360, 'height': 856})
    page.on('pageerror', lambda e: errors.append(str(e)))
    page.on('request', lambda r: errors.append(r.url) if '/api/save' in r.url else None)
    page.goto(url)
    page.wait_for_function('serverOK && designIsCurrent()')

    def shot(name):
        if OUT:
            page.screenshot(path=Path(OUT) / ('motion-' + name + '.png'))

    # Wait for the actual hit target to settle after the initial fit.
    page.locator('#zoomer path[data-edge-hit="3"]').first.click()
    page.locator('#motion-selection').click()
    d = page.locator('#motion-editor')
    save = d.locator('.motion-primary')
    expect(save).to_be_enabled()
    assert d.locator('iframe').bounding_box()['width'] >= d.bounding_box()['width']*.60
    check_projection_progress(d, work)
    d.locator('input[type=file]').set_input_files(ROOT / 'samples/motion/sql.motion.yaml')
    rows = d.locator('.motion-row')
    expect(rows).to_have_count(6)
    expect(save).to_be_enabled()
    d.locator('input[type=range]').evaluate("e=>{e.value=4400;e.dispatchEvent(new Event('input'))}")
    expect(d.locator('.motion-caption')).to_contain_text('Check the draft')
    shot('check')
    hold = rows.nth(3).locator('input')
    hold.fill('1500')
    hold.press('Tab')
    run = rows.nth(4).locator('small')
    expect(run).to_have_text('5.35 s')
    d.get_by_text('Undo', exact=True).click()
    expect(run).to_have_text('4.85 s')
    d.get_by_text('Redo', exact=True).click()
    expect(run).to_have_text('5.35 s')
    expect(save).to_be_enabled()
    d.get_by_text('Add step', exact=True).click()
    expect(rows).to_have_count(7)
    d.get_by_text('Undo', exact=True).click()
    expect(rows).to_have_count(6)
    expect(save).to_be_enabled()
    page.set_viewport_size({'width': 390, 'height': 844})
    d.evaluate('d=>d.scrollTop=0')
    assert d.evaluate('d=>d.scrollWidth<=d.clientWidth+1')
    shot('mobile')
    d.locator('.motion-head select').select_option('top')
    expect(save).to_be_enabled()
    with page.expect_download() as download:
        save.click()
    download.value.save_as(work / 'result.zip')
    d.get_by_text('Manage scenes', exact=True).click()
    name=d.get_by_label('Scene name')
    name.fill('Timeout')
    d.get_by_text('Duplicate',exact=True).click()
    select=d.get_by_label('Scene',exact=True)
    expect(select).to_have_value('query-2')
    d.get_by_label('Move scene earlier').click()
    expect(select.locator('option').first).to_have_text('Timeout')
    name.fill('Slow check')
    d.get_by_text('Rename',exact=True).click()
    expect(select.locator('option').first).to_have_text('Slow check')
    expect(save).to_be_enabled()
    with page.expect_download() as multiple:
        save.click()
    multiple.value.save_as(work/'multiple.zip')
    with ZipFile(work/'multiple.zip') as z:
        (work/'player.html').write_bytes(z.read('player.html'))
    player=browser.new_page(reduced_motion="reduce")
    player.on('pageerror',lambda e: errors.append(str(e)))
    player.goto((work/'player.html').as_uri())
    expect(player.locator('h1')).to_have_text('Slow check')
    player.locator('#zoom').click()
    player.locator('#next').click()
    player.locator('#scene').select_option('query')
    expect(player.locator('h1')).to_have_text('When does the database see the SQL?')
    expect(player.locator('figure.large svg')).to_have_count(1)
    expect(player.locator('output')).to_have_text('0.00 s')
    player.close()
    d.get_by_text('Remove animation', exact=True).click()
    expect(rows).to_have_count(0)
    expect(save).to_be_disabled()
    d.get_by_text('Undo', exact=True).click()
    expect(save).to_be_enabled()
    current_score = d.locator('textarea').input_value()
    page.evaluate("srcEl.value+='\\n';srcEl.dispatchEvent(new Event('input'))")
    expect(save).to_be_disabled()
    expect(d.locator('.motion-caption')).to_contain_text('Diagram changed')
    expect(rows).to_have_count(0)
    with page.expect_download() as draft:
        d.get_by_text('Save score', exact=True).click()
    assert draft.value.path().read_text() == current_score
    page.close()
    assert not errors, errors


def main(cli, mcp):
    if OUT:
        Path(OUT).mkdir(parents=True, exist_ok=True)
    with TemporaryDirectory() as tmp, sync_playwright() as p:
        work = Path(tmp)
        src = work / 'query.isotopo.json'
        raw = (ROOT / 'docs/assets/field-notes/langchain-sql-agent.isotopo.json').read_bytes()
        src.write_bytes(raw)
        with socket.socket() as sock:
            sock.bind(('127.0.0.1', 0))
            port = sock.getsockname()[1]
        proc = subprocess.Popen([cli, 'serve', src], env=dict(os.environ, ISOTOPO_PORT=str(port)),
                                stdout=subprocess.DEVNULL)
        try:
            url = f'http://localhost:{port}'
            for _ in range(100):
                try:
                    with urlopen(url + '/api/ping', timeout=1):
                        break
                except OSError:
                    sleep(.1)
            browser = p.chromium.launch()
            exercise(browser, url, work)
            browser.close()
            archive = work / 'result.zip'
            verify(cli, mcp, work, archive)
            assert (work / 'project.isotopo.json').read_bytes() == raw
            assert src.read_bytes() == raw
            if OUT:
                (Path(OUT) / 'motion.zip').write_bytes(archive.read_bytes())
            print('PASS Studio motion → CLI → MCP → restored score, original unchanged')
        finally:
            proc.terminate()
            proc.wait(timeout=5)


if __name__ == '__main__':
    main(*sys.argv[1:])
