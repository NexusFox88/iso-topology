"""Round-trip Jaeger downloads without sending raw spans or overwriting Studio files."""
import json
import os
from pathlib import Path
import socket
import subprocess
import sys
from tempfile import TemporaryDirectory
from time import sleep
from urllib.request import urlopen

from playwright.sync_api import expect, sync_playwright

ROOT = Path(__file__).resolve().parents[2]
SAMPLE = (ROOT / 'integrations/trace/example/incident.json').read_bytes()
SECRET = '82828282828282828282828282828282'


def exercise(browser, cli, source, original, folder):
    source.write_bytes(original)
    with socket.socket() as sock:
        sock.bind(('127.0.0.1', 0))
        port = sock.getsockname()[1]
    url = f'http://127.0.0.1:{port}'
    server = subprocess.Popen([cli, 'studio', source], env=dict(os.environ, ISOTOPO_PORT=str(port)))
    context = browser.new_context(viewport={'width': 1240, 'height': 810})
    page = context.new_page()
    requests, errors = [], []
    page.on('pageerror', lambda error: errors.append(str(error)))
    page.on('request', lambda req: requests.append((req.url, req.post_data or '')))
    try:
        for _ in range(100):
            try:
                urlopen(url + '/api/ping', timeout=1).close()
                break
            except OSError:
                sleep(0.08)
        page.goto(url)
        page.wait_for_function('serverOK && !syncing && designIsCurrent()')
        page.click('#file-menu summary')
        page.click('#trace-import')
        page.locator('#trace-reader input').set_input_files(
            {'name': 'old.json', 'mimeType': 'application/json', 'buffer': b'{"data":[{"spans":[]}]}'})
        expect(page.locator('#trace-reader [role=status]')).to_contain_text('OTLP')
        page.keyboard.press('Escape')
        page.wait_for_selector('#trace-reader', state='detached')
        page.evaluate("""sample => {
          const files = new DataTransfer()
          files.items.add(new File([JSON.stringify({data:[sample,sample]})], 'trace.json'))
          document.getElementById('viewport').dispatchEvent(
            new DragEvent('drop',{bubbles:true,cancelable:true,dataTransfer:files}))
        }""", json.loads(SAMPLE))
        expect(page.locator('#trace-reader [role=status]')).to_contain_text('Choose one request')
        expect(page.locator('#trace-preview svg')).to_have_count(0)
        page.get_by_label('Request', exact=True).select_option(value='2')
        if source.suffix == '.d2':
            expect(page.locator('#trace-preview svg')).to_be_visible()
            with page.expect_download() as download:
                page.click('#trace-edit')
            download.value.save_as(folder / 'd2-copy.isotopo.json')
            assert json.loads((folder / 'd2-copy.isotopo.json').read_bytes())['format'] == 'json'
            assert source.read_bytes() == original and not errors
            return
        expect(page.locator('#trace-preview svg')).to_be_visible()
        page.get_by_label('Sheet', exact=True).select_option(index=1)
        expect(page.locator('#trace-preview')).to_contain_text('inferred')
        with page.expect_download() as download:
            page.get_by_text('Download offline report', exact=True).click()
        report = folder / 'report.html'
        download.value.save_as(report)
        page.click('#trace-edit')
        page.wait_for_function("copySession && designIsCurrent() && srcEl.value.includes('inferred')")
        expect(page.locator('#zoomer svg')).to_contain_text('inferred')
        # Change a label on the detached sheet, then try both save paths.
        page.evaluate('''() => {
          const drawing = JSON.parse(srcEl.value)
          drawing.nodes.scene.parts[0].label = 'Dispatch'
          srcEl.value = JSON.stringify(drawing, null, 2)
          srcEl.dispatchEvent(new Event('input'))
        }''')
        expect(page.locator('#zoomer svg')).to_contain_text('Dispatch')
        page.evaluate('syncTick()')
        page.evaluate('overwriteFile()')
        page.click('#export-menu summary')
        with page.expect_download() as download:
            page.click('#projectexport')
        project = folder / 'copy.isotopo.json'
        download.value.save_as(project)
        sheet = json.loads(project.read_bytes())['source']
        assert 'inferred' in sheet and 'Dispatch' in sheet
        assert source.read_bytes() == original
        assert not any('/api/save' in url for url, _ in requests)
        for token in (SECRET, '0000000000000001', 'gateway', 'deadline exceeded'):
            assert token not in report.read_text() and token not in project.read_text()
            assert all(token not in url + body for url, body in requests)
        offline = context.new_page()
        offline.on('pageerror', lambda error: errors.append(str(error)))
        context.set_offline(True)
        offline.goto(report.as_uri())
        offline.click('#iso')
        offline.check('#errors')
        expect(offline.locator('#timeline button')).to_have_count(1)
        expect(offline.locator('#observed')).to_contain_text('timeout')
        offline.uncheck('#errors')
        offline.locator('#timeline button').last.click()
        expect(offline.locator('#reason')).to_contain_text('Receipt is unknown')
        offline.evaluate("window.dispatchEvent(new Event('beforeprint'))")
        expect(offline.locator('#print-sheets svg')).to_have_count(2)
        assert not errors, errors
    finally:
        context.close()
        server.terminate()
        server.wait(timeout=10)


if __name__ == '__main__':
    with TemporaryDirectory() as tmp, sync_playwright() as pw:
        folder = Path(tmp)
        cli = str(Path(sys.argv[1]).resolve())
        browser = pw.chromium.launch()
        exercise(browser, cli, folder / 'draft.yaml', b'nodes:\n  app: {shape: rectangle}\n', folder)
        exercise(browser, cli, folder / 'saved.isotopo.json',
                 (folder / 'copy.isotopo.json').read_bytes(), folder)
        exercise(browser, cli, folder / 'original.d2', b'client -> api\n', folder)
        browser.close()
