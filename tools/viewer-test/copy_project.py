"""Check trial edits, name conflicts and recovery without writing the original."""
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


def check_line_endings(page, path, data, writes, errors):
    """Real browser textarea values are LF even when the project is CRLF."""
    def poll():
        page.wait_for_function("serverOK && !syncing && designIsCurrent()")
        page.evaluate("syncTick()")

    def source():
        return json.loads(path.read_bytes())['source']

    for view in ('#view-top', '#viewtoggle'):
        page.click(view)
        expect(page.locator(view)).to_have_attribute('aria-pressed', 'true')
        poll()
        poll()
    assert path.read_bytes() == data and not writes, writes
    assert page.input_value('#src') == source().replace('\r\n', '\n')

    def edit(label):
        before = source()
        with page.expect_response(lambda r: '/api/save?' in r.url) as pending:
            page.evaluate(r"""label => {
                srcEl.value += '# ' + label + '\n';
                srcEl.dispatchEvent(new Event('input'));
            }""", label)
        assert pending.value.ok
        poll()
        end = '\r\n' if '\r\n' in before else '\n'
        assert source() == before + '# ' + label + end

    edit('保存')
    # A line-ending-only change must update the revision and the encoding
    # of the next save without creating an edit or resetting the view.
    external = json.loads(path.read_bytes())
    external['source'] = external['source'].replace('\r\n', '\n')
    path.write_bytes(json.dumps(external).encode())
    poll()
    edit('new revision')
    external['source'] = '# external\r\n' + source().replace('\n', '\r\n')
    changed = json.dumps(external).encode()
    path.write_bytes(changed)
    poll()
    poll()
    assert page.input_value('#src').startswith('# external\n')
    assert path.read_bytes() == changed and len(writes) == 2 and not errors, (writes, errors)


def run(browser, cli, case, asset):
    with TemporaryDirectory() as tmp:
        project = Path(tmp) / 'original.isotopo.json'
        original = json.loads((ROOT / 'docs/assets' / (asset + '.isotopo.json')).read_bytes())
        original['source'] = '# Retain this comment.\n' + original['source']
        if case == 'crlf':
            original['source'] = '\r\n' + original['source'].rstrip().replace('\n', '\r\n') + '\r\n'
        data = json.dumps(original).encode()
        project.write_bytes(data)
        with socket.socket() as s:
            s.bind(("127.0.0.1", 0))
            port = s.getsockname()[1]
        server = subprocess.Popen([cli, "serve", project], env=dict(os.environ, ISOTOPO_PORT=str(port)),
                                  stdout=subprocess.DEVNULL)
        try:
            url = f"http://localhost:{port}"
            for _ in range(100):
                try:
                    with urlopen(url + "/api/ping", timeout=1):
                        break
                except OSError:
                    sleep(.1)
            errors, writes = [], []
            page = browser.new_page(viewport={"width": 1360, "height": 860})
            page.on("pageerror", lambda e: errors.append(str(e)))
            page.on("request", lambda r: writes.append(r.url) if "/api/save" in r.url else None)
            page.set_default_timeout(10000)
            page.goto(url)
            if case == 'crlf':
                check_line_endings(page, project, data, writes, errors)
                page.close()
                print(case, 'passed', flush=True)
                return
            def action(button):
                page.wait_for_function("serverOK && !syncing && designIsCurrent()")
                page.click("#file-menu summary")
                page.click(button)
            def shot(stage):
                if dest := os.environ.get("HANDOFF_EVIDENCE"):
                    page.screenshot(path=str(Path(dest) / f"{case}-copy-{stage}.png"))
            action('#try-copy')
            expect(page.locator('.save-policy')).to_contain_text('autosave off')
            old, new = {'sql': ('Check', 'Compile'), 'team': ('Orders', 'Delivery'),
                        'locked': ('Operator', 'Clerk')}[case]
            page.evaluate("""([old, label]) => {
              const el = document.getElementById('src');
              pushUndo();
              el.value = '# Test edit\\n' + el.value.replace('label: ' + old,'label: ' + label);
              el.dispatchEvent(new Event('input'));
            }""", [old, new])
            page.wait_for_function("designIsCurrent()")
            page.wait_for_timeout(1200)
            assert not writes and project.read_bytes() == data
            action('#save-copy')
            page.keyboard.press('Escape')
            expect(page.locator('#new-project-copy')).to_have_count(0)
            action('#save-copy')
            page.fill('#copy-filename', project.name)
            page.keyboard.press('Enter')
            expect(page.locator('#new-project-copy [role=status]')).to_contain_text('File exists')
            shot("conflict")
            assert project.read_bytes() == data
            assert page.evaluate("undoStack.length > 0")
            page.fill('#copy-filename', 'next.isotopo.json')
            page.keyboard.press('Enter')
            expect(page.locator('#new-project-copy [role=status]')).to_contain_text('Saved next')
            shot("saved")
            page.click('#new-project-copy button:visible')
            saved = json.loads((Path(tmp) / 'next.isotopo.json').read_bytes())
            assert saved['source'] == '# Test edit\n' + original['source'].replace('label: ' + old, 'label: ' + new)
            if case == 'locked':
                assert saved['layout_state']['positions']['user']['locked']
            assert saved['layout_state']['positions'] == original['layout_state']['positions']
            # An external writer edits the bound file during the trial.
            external = dict(original, source='# External\n' + original['source'])
            project.write_text(json.dumps(external))
            page.wait_for_timeout(1200)
            assert page.input_value('#src') == saved['source']
            action('#compare-project')
            page.set_input_files("#review-before", {"name":"backup.isotopo.json","mimeType":"application/json","buffer":data})
            page.click('.restore-copy')
            page.click('#new-project-copy button:last-child')
            expect(page.locator('#new-project-copy [role=status]')).to_contain_text('Saved backup-restored')
            shot('restored')
            assert json.loads((Path(tmp)/'backup-restored.isotopo.json').read_bytes()) == original
            assert json.loads(project.read_bytes()) == external
            page.click('#new-project-copy button:visible')
            page.keyboard.press('Escape')
            # A finished write to a new sibling must not mark newer edits saved.
            page.evaluate('''() => {
              const send=window.fetch;
              window.fetch=async (...args)=>{
                const result=await send(...args);
                if(args[0]==='/api/project-copy')await new Promise(done=>window.releaseCopy=done);
                return result;
              };
            }''')
            action('#save-copy')
            page.fill('#copy-filename', 'snapshot.isotopo.json')
            page.keyboard.press('Enter')
            page.wait_for_function('Boolean(window.releaseCopy)')
            page.evaluate('''() => {
              const src=document.getElementById('src');
              src.value='# newer\\n'+src.value;
              src.dispatchEvent(new Event('input'));
              window.releaseCopy();
            }''')
            expect(page.locator('#new-project-copy [role=status]')).to_contain_text('Newer edits')
            expect(page.locator('.save-policy')).to_contain_text('autosave off')
            assert json.loads((Path(tmp)/'snapshot.isotopo.json').read_bytes()) == saved
            assert not writes and not errors, (writes,errors)
            if case == 'locked':
                # An edit in the IDE lands after Studio has unsaved fields.
                # Both versions must survive, including the pinned node.
                page.reload()
                page.wait_for_function("serverOK && !syncing && designIsCurrent()")
                draft = '# Local changes\n' + external['source']
                page.evaluate("""text => {
                  srcEl.value = text
                  srcEl.dispatchEvent(new Event('input'))
                }""", draft)
                project.write_bytes(data)
                expect(page.locator('#save-conflict')).to_be_visible()
                expect(page.locator('#save-retry')).to_be_hidden()
                shot('conflict')
                with page.expect_download() as download:
                    page.click('#keep-draft')
                recovered = json.loads(download.value.path().read_bytes())
                assert recovered['source'] == draft
                assert recovered['layout_state']['positions']['user']['locked']
                page.wait_for_timeout(1200)
                assert len(writes) == 1 and not errors, (writes, errors)
                assert project.read_bytes() == data
                page.reload()
                page.wait_for_function("serverOK && !syncing && designIsCurrent()")
                assert page.input_value('#src') == original['source']
            page.close()
        finally:
            server.terminate()
            server.wait(timeout=5)
        print(case,'passed',flush=True)


if __name__=='__main__':
    with sync_playwright() as p:
        browser=p.chromium.launch()
        run(browser, sys.argv[1], 'crlf', 'office-network/office-network')
        for name,asset in [('sql','field-notes/langchain-sql-agent'),('team','field-notes/langchain-multi-agent'),('locked','claude-code/studio')]:
            run(browser,sys.argv[1],name,asset)
        browser.close()
