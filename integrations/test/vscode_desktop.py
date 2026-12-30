"""Install the built VSIX in a disposable desktop and exercise the C17 handoff."""

import argparse
import base64
import hashlib
import json
import os
from pathlib import Path
import platform
import re
import shutil
import subprocess
import sys
from tempfile import TemporaryDirectory
from time import monotonic, sleep
from xml.etree import ElementTree

from PIL import Image
from playwright.sync_api import Error, expect, sync_playwright

ROOT = Path(__file__).resolve().parents[2]
NETWORK = ROOT / 'docs/assets/office-network'
SETTINGS = {
    'telemetry.telemetryLevel': 'off',
    'workbench.startupEditor': 'none',
    'workbench.tips.enabled': False,
    'chat.disableAIFeatures': True,
    'update.mode': 'none',
    'extensions.autoUpdate': False,
    'workbench.welcomePage.walkthroughs.openOnInstall': False,
    'workbench.secondarySideBar.defaultVisibility': 'hidden',
    'workbench.activityBar.location': 'hidden',
    'workbench.sideBar.location': 'left',
    'editor.minimap.enabled': False,
    'editor.wordWrap': 'on',
    'editor.stickyScroll.enabled': False,
    'breadcrumbs.enabled': False,
    'files.simpleDialog.enable': True,
    'files.autoSave': 'off',
    'window.restoreWindows': 'none',
    'workbench.colorTheme': 'Default Dark Modern',
    'window.newWindowDimensions': 'maximized',
}


def fixture(folder):
    folder.mkdir()
    path = folder / 'office.isotopo.json'
    shutil.copyfile(NETWORK / 'before.isotopo.json', path)
    shutil.copyfile(ROOT / 'integrations/test/c17.policy.json', folder / 'office.policy.json')

    def git(*args):
        return subprocess.check_output(['git', *args], cwd=folder, text=True).strip()

    git('init', '-q')
    git('-c', 'core.autocrlf=false', 'add', '.')
    base = git('-c', 'user.name=Fixture', '-c', 'user.email=', 'commit-tree',
               git('write-tree'), '-m', 'Office network')
    git('update-ref', 'HEAD', base)
    return path


def wait_for(page, condition, message, timeout=20):
    until = monotonic() + timeout
    while monotonic() < until:
        value = condition()
        if value:
            return value
        page.wait_for_timeout(100)
    raise AssertionError(message)


def webview(page, selector):
    def find():
        for frame in page.frames:
            if frame == page.main_frame or frame.is_detached():
                continue
            try:
                if frame.locator(selector).count():
                    return frame
            except Error:
                # Opening the editor disposes the previous panel asynchronously.
                if not frame.is_detached():
                    raise
        return None

    return wait_for(page, find, 'Missing webview ' + selector)


def run(page, source, out):
    original = source.read_bytes()
    approved = (NETWORK / 'office-network.isotopo.json').read_bytes()
    results = {}
    page.set_default_timeout(20000)

    def shot(name):
        page.wait_for_timeout(260)
        page.screenshot(path=out / (name + '.png'))
        print(name, flush=True)

    def save_dialog(dest):
        dialog = page.locator('.quick-input-widget input:visible').first
        expect(dialog).to_have_value(re.compile(r'.*' + re.escape(dest.name) + '$'))
        assert Path(dialog.input_value()).resolve() == dest.resolve()
        dialog.press('Enter')
        wait_for(page, lambda: dest.exists() and dest.stat().st_size, f'{dest.name} was not written')
        expect(dialog).not_to_be_visible()

    def export(view, projection, kind, *, draft=False):
        dest = source.parent / f'office-{projection}.{kind}'
        assert not dest.exists()
        view.locator('#options').click()
        if kind == 'svg':
            shot(('draft' if draft else projection) + '-menu')
        view.locator('#save' if kind == 'svg' else '#png').click()
        save_dialog(dest)
        return dest

    try:
        page.bring_to_front()
        # Monaco first paints cached labels as spans, then replaces them
        # with buttons when the provider has supplied their commands.
        lens = page.locator('.monaco-editor').get_by_role('button', name='Preview with Source', exact=True)
        expect(lens).to_be_visible(timeout=18000)
        toolbar = page.get_by_label('Preview with Source', exact=True)
        expect(toolbar).to_be_visible()
        toolbar.hover()
        shot('project-actions')
        toolbar.click()
        preview = webview(page, '#options')
        expect(preview.locator('footer span')).to_contain_text('9 nodes')
        preview.wait_for_function("document.querySelector('main img').naturalWidth > 0")
        shot('first-open')
        # Return to the project and exercise the inline command separately.
        tabs = page.locator('.tab .label-name')
        tabs.get_by_text(source.name, exact=True).first.click()
        expect(lens).to_be_visible()
        lens.click(delay=80)
        active = page.locator('.tab.active .label-name')
        expect(active.get_by_text(source.name + '.yaml', exact=True)).to_be_visible()
        shot('source-lens')
        # Go from the rendered face to its ID, then back from a different line.
        lines = json.loads(original)['source'].splitlines()

        def node_line(name):
            return next(i for i, line in enumerate(lines, 1) if line.strip() == '- id: ' + name)

        frame = preview.locator('#targets path')
        preview.locator('#targets polygon[data-id=build]').first.click(delay=100)
        expect(preview.locator('#locate')).to_have_value('build')
        expect(frame).to_have_attribute('data-id', 'build')
        # The preview may keep keyboard focus on macOS even after Monaco reveals
        # the selection. Its status bar then omits the editor's line and column.
        # Check the revealed line first, then focus the tab without moving the caret.
        line = node_line("build")
        expect(page.locator('.monaco-editor .line-numbers').filter(
            has_text=re.compile(f'^{line}$'))).to_be_visible(timeout=15000)
        active.get_by_text(source.name + '.yaml', exact=True).click()
        expect(page.locator('.statusbar-item[id*=selection]')).to_contain_text(
            f'Ln {line}, Col 16 (5 selected)', timeout=15000)
        shot('device-source')
        page.keyboard.press('Control+g')
        goto = page.locator('.quick-input-widget input:visible').first
        goto.fill(f':{node_line("sw_a")}:12')
        goto.press('Enter')
        expect(preview.locator('#locate')).to_have_value('sw_a')
        expect(frame).to_have_attribute('data-id', 'sw_a')
        shot('source-device')
        preview.locator('#head').click()
        expect(preview.locator('aside')).to_contain_text('Changes requested')
        shot('before')
        preview.locator('#head').click()
        for projection in ['iso', 'top']:
            if projection == 'top':
                preview.locator('#top').click()
            image = preview.locator('main img')
            expect(image).to_have_attribute('alt', source.name + ' · ' + projection)
            preview.wait_for_function("document.querySelector('main img').naturalWidth > 0")
            expected = base64.b64decode(image.get_attribute('src').split(',')[1])
            shot(projection)
            svg = export(preview, projection, 'svg')
            assert svg.read_bytes() == expected
            attrs = ElementTree.fromstring(expected).attrib
            assert attrs.get('data-projection', 'iso') == projection
            png = export(preview, projection, 'png')
            with Image.open(png) as pixels:
                assert pixels.format == 'PNG'
                assert pixels.width > 1000 and pixels.height > 1000
                assert max(pixels.size) <= 4096
                assert abs(pixels.width / pixels.height - float(attrs['width']) / float(attrs['height'])) < 0.002
                assert pixels.convert('RGB').getcolors(64) is None
                results[projection] = dict(size=pixels.size, svg=hashlib.sha256(expected).hexdigest())
            for path in (png, svg):
                shutil.copy2(path, out)
            assert source.read_bytes() == original
        preview.locator('#edit').click()
        editor = webview(page, 'iso-editor')
        item = editor.locator('iso-editor [name=item]')
        expect(item.locator('option[value="edge:8"]')).to_have_text('C17 · A08')
        editor.wait_for_function("document.querySelector('iso-editor').view==='top'")
        item.select_option('edge:8')
        editor.locator('iso-editor [name=from]').select_option('sw_b.port-right')
        editor.locator('iso-editor [name=to]').select_option('build.port-left')
        editor.locator('iso-editor [name=label]').fill('C17 · B08')
        expect(editor.locator('#options')).to_be_disabled()
        shot('reconnect')
        apply = editor.get_by_role('button', name='Apply edit', exact=True)
        expect(apply).to_be_in_viewport(ratio=1)
        apply.click()
        expect(item.locator('option:checked')).to_have_text('C17 · B08')
        assert source.read_bytes() == original
        expect(editor.locator('#options')).to_be_enabled()
        # Exercise the visual editor without committing the change to disk.
        for kind in ['svg', 'png']:
            (source.parent / ('office-top.' + kind)).unlink()
            draft = export(editor, 'top', kind, draft=True)
            assert source.read_bytes() == original
            if kind == 'svg':
                assert 'C17 · B08' in draft.read_text(encoding='utf-8')
                assert draft.read_bytes() == editor.locator('iso-editor').evaluate(
                    '(element) => element.result.svg').encode()
            else:
                with Image.open(draft) as image:
                    assert image.size == results['top']['size']
                    assert image.convert('RGB').getcolors(64) is None
            shutil.copy2(draft, out / ('draft.' + kind))
        # A failed PNG must leave the SVG action reachable, including by keyboard.
        editor.evaluate("HTMLCanvasElement.prototype.getContext = () => null")
        editor.locator('#options').click()
        editor.locator('#png').click()
        expect(editor.locator('#save')).to_be_focused()
        expect(editor.get_by_text('PNG unavailable')).to_be_visible()
        page.keyboard.press('Escape')
        expect(editor.locator('#save')).to_be_hidden()
        editor.locator('#compare').click()
        expect(editor.locator('#options')).to_be_hidden()
        expect(editor.locator('iso-diff li button')).to_have_count(2)
        expect(editor.locator('body > pre')).to_contain_text('Checks passed')
        expect(editor.locator('body > pre')).to_contain_text('0 moved')
        expect(editor.locator('body > pre')).to_contain_text('8 unchanged routes')
        expect(editor.locator('#summary')).to_contain_text('C17 moved from Access A to Access B')
        shot('review')
        for action, suffix in [('static', '.svg'), ('motion', '.motion.svg')]:
            dest = source.parent / ('office-top-comparison' + suffix)
            editor.locator(f'iso-diff button[data-action={action}]').click()
            save_dialog(dest)
            svg = dest.read_bytes()
            pair = ElementTree.fromstring(svg).findall('.//{*}image')
            assert len(pair) == 2
            assert (b'@keyframes reveal' in svg) == (action == 'motion')
            for layer, path in zip(pair, [out / 'office-top.svg', out / 'draft.svg']):
                assert base64.b64decode(layer.attrib['href'].split(',')[1]) == path.read_bytes()
            shutil.copy2(dest, out)
        assert source.read_bytes() == original
        editor.locator('#compare').click()
        page.keyboard.press('Meta+s' if sys.platform == 'darwin' else 'Control+s')
        wait_for(page, lambda: source.exists() and source.read_bytes() == approved,
                 'Saved revision differs from reference')
        shot('saved')
        shutil.copy2(source, out)
        print('C17 saved byte for byte', flush=True)
        return results
    except Exception:
        shot('failure')
        for f in page.frames[1:]:
            if not f.is_detached() and f.locator('body').count():
                print(f.locator('body').inner_text()[:300].encode('ascii', 'replace').decode())
        raise


def review_download(page, source, out):
    """Start in the diagram, choose an original explicitly, and leave both files intact."""
    page.set_default_timeout(18000)
    page.bring_to_front()
    try:
        editor = webview(page, 'iso-editor')
        expect(editor.locator('body > header strong')).to_contain_text('9 nodes', timeout=15000)
        page.screenshot(path=out / 'diagram.png')
        dialog = page.locator('.quick-input-widget input:visible').first
        compare = editor.locator('#compare')
        status = editor.locator('body > pre')
        compare.click()
        expect(dialog).to_be_visible()
        dialog.press('Escape')
        expect(status).to_contain_text('unchanged')

        def choose(name):
            compare.click()
            picker = page.locator('.quick-input-widget:visible')
            picker.get_by_text(name, exact=True).click()
            if dialog.is_visible():
                dialog.press('Enter')
            expect(dialog).not_to_be_visible()

        choose(source.name)
        expect(status).to_contain_text('Choose a different project')
        choose('before.isotopo.json')
        expect(status).to_contain_text('No policy applied', timeout=15000)
        expect(status).to_contain_text('8 unchanged routes')
        expect(editor.locator('iso-diff li button')).to_have_count(2)
        expect(editor.locator('iso-diff .pair')).to_be_visible()
        page.screenshot(path=out / 'file-review.png')
        compare.click()
        expect(editor.locator('iso-editor')).to_be_visible()
        assert source.read_bytes() == (NETWORK / 'office-network.isotopo.json').read_bytes()
        assert (source.parent / 'before.isotopo.json').read_bytes() == (NETWORK / 'before.isotopo.json').read_bytes()
        return {'changes': 2, 'unchangedRoutes': 8, 'filesIntact': True, 'policy': False}
    except Exception:
        page.screenshot(path=out / 'failure.png')
        raise


def walkthrough(page, source, out):
    """Exercise the installed contribution in an empty folder without a Git baseline."""
    page.set_default_timeout(20000)
    try:
        expect(page.locator('.monaco-workbench')).to_be_visible()
        prompt = page.locator('.quick-input-widget input:visible').first
        rows = page.locator('.quick-input-list .monaco-list-row')
        guide = rows.filter(has_text='Edit an office network diagram').first

        # Exercise a fresh installation before using the older file-first walkthrough.
        start = webview(page, '#examples')
        for mode in ('light', 'dark'):
            mark = start.locator(f'header .{mode}-mark')
            data = (ROOT / 'docs/assets' / f'wordmark-{mode}.svg').read_bytes()
            expect(mark).to_have_attribute('src', 'data:image/svg+xml;base64,' + base64.b64encode(data).decode())
        start.wait_for_function('document.querySelector("header img").naturalWidth > 0')
        covers = start.locator('#examples img')
        expect(covers).to_have_count(4)
        start.wait_for_function('Array.from(document.querySelectorAll("#examples img")).every(img => img.complete && img.naturalWidth > 0)')
        start.locator('#office-network').click()
        trial = webview(page, '#saveProject')
        trial.wait_for_function('document.querySelector("#home img").naturalWidth > 0')
        trial.locator('iso-editor polygon[data-id=build]').first.dblclick()
        rename = trial.locator('#rename input')
        rename.fill('Draft build')
        rename.press('Escape')
        expect(trial.locator('[name=label]')).to_have_value('Build 02')
        trial.locator('iso-editor polygon[data-id=build]').first.dblclick()
        rename.fill('Build 03')
        rename.press('Enter')
        expect(trial.locator('#state')).to_have_text('Unsaved draft')
        trial.locator('#compare').click()
        expect(trial.locator('#summary')).to_contain_text('Renamed Build 02 → Build 03')
        expect(trial.locator('#summary')).to_contain_text('9 connections unchanged')
        trial.locator('#compare').click()
        trial.locator('#undo').click()
        expect(trial.locator('#state')).to_have_text('Practice copy')
        trial.locator('#redo').click()
        expect(trial.locator('#state')).to_have_text('Unsaved draft')
        trial.locator('#add').click()
        rename.fill('Cache')
        rename.press('Enter')
        expect(trial.locator('header strong').first).to_contain_text('10 nodes')
        trial.locator('#connect').click()
        trial.locator('polygon[data-id=build]').first.click()
        expect(trial.locator('header strong').first).to_contain_text('10 connections')
        trial.locator('#remove').click()
        expect(trial.locator('header strong').first).to_contain_text('9 connections')
        # Drag the other way. Capture must finish on the actual destination,
        # even when the pointer leaves the original node.
        def face_center(node):
            box = trial.locator(f'polygon[data-id={node}]').first.bounding_box()
            return box['x'] + box['width'] / 2, box['y'] + box['height'] / 2

        origin, destination = face_center('build'), face_center('node')
        trial.locator('#connect').click()
        page.mouse.move(*origin)
        page.mouse.down()
        page.mouse.move(*destination, steps=14)
        page.mouse.up()
        expect(trial.locator('header strong').first).to_contain_text('10 connections')
        expect(trial.locator('[name=item] option:checked')).to_contain_text('Build 03 → Cache')
        trial.locator('#remove').click()
        expect(trial.locator('header strong').first).to_contain_text('9 connections')
        trial.locator('[name=item]').select_option('node:node')
        trial.locator('#duplicate').click()
        expect(rename).to_be_visible()
        rename.press('Escape')
        expect(trial.locator('header strong').first).to_contain_text('11 nodes')
        trial.locator('#remove').click()
        expect(trial.locator('header strong').first).to_contain_text('10 nodes')
        assert not source.exists()
        trial.locator('#saveProject').click()
        expect(prompt).to_be_visible()
        prompt.press('Escape')
        expect(prompt).not_to_be_visible()
        assert not source.exists()
        # Closing the draft must leave the previous walkthrough usable.
        page.keyboard.press('Meta+w' if sys.platform == 'darwin' else 'Control+w')
        expect(page.locator('.tab.active').filter(has_text='Draft')).not_to_be_visible()

        def listed():
            # VS Code snapshots registered walkthroughs when the picker opens.
            # During cold start it can initially contain only the built-in ones.
            page.keyboard.press('F1')
            prompt.fill('>Welcome: Open Walkthrough')
            rows.filter(has_text='Open Walkthrough').first.click()
            expect(rows.filter(has_text='Get started with VS Code').first).to_be_visible()
            if guide.is_visible():
                return True
            prompt.press('Escape')
            expect(prompt).not_to_be_visible()
            return False

        wait_for(page, listed, 'Installed walkthrough missing from the picker')
        guide.click()
        button = page.get_by_text('Create an office project', exact=True).first
        expect(button).to_be_visible()
        expect(prompt).not_to_be_visible()
        def choose_copy():
            button.click()
            expect(prompt).to_have_value(re.compile(r'.*office-network\.isotopo\.json$'))
            assert Path(prompt.input_value()).resolve() == source.resolve()

        # VS Code collapses the illustration on a 1024-wide desktop. The
        # action must still work there, and the wide view must show the diagram.
        page.set_viewport_size({'width': 1024, 'height': 720})
        expect(button).to_be_in_viewport(ratio=1)
        page.screenshot(path=out / 'compact.png', animations='disabled')
        choose_copy()
        prompt.press('Escape')
        expect(prompt).not_to_be_visible()
        assert not source.exists()

        page.set_viewport_size({'width': 1440, 'height': 900})
        illustration = page.get_by_alt_text('C17 connects Build 02 to Access B in the office network.')
        expect(illustration).to_be_visible()
        expect(illustration).to_have_js_property('complete', True)
        assert illustration.evaluate('img => img.naturalWidth') > 0
        page.screenshot(path=out / 'welcome.png', animations='disabled')

        choose_copy()
        prompt.press('Enter')
        editor = webview(page, 'iso-editor')
        original = (NETWORK / source.name).read_bytes()
        assert source.read_bytes() == original
        editor.locator('iso-editor [name=item]').select_option('node:build')
        editor.locator('iso-editor [name=label]').fill('Build 03')
        editor.get_by_role('button', name='Apply edit', exact=True).click()
        compare = editor.locator('#compare')
        expect(compare).to_contain_text('Compare with example')
        compare.click()
        expect(editor.locator('body > pre')).to_contain_text('Office network example')
        expect(editor.locator('iso-diff li button')).to_have_count(1)
        expect(editor.locator('iso-diff')).to_contain_text('Build 02')
        expect(editor.locator('iso-diff')).to_contain_text('Build 03')
        page.screenshot(path=out / 'compare.png')
        assert source.read_bytes() == original
        compare.click()
        page.keyboard.press('Meta+s' if sys.platform == 'darwin' else 'Control+s')
        renamed = original.replace(b'Build 02', b'Build 03')
        assert renamed != original
        wait_for(page, lambda: source.exists() and source.read_bytes() == renamed,
                 'Saved example differs from the expected rename')
        return {'project': source.name, 'sha256': hashlib.sha256(renamed).hexdigest(),
                'cancelledFirst': True, 'comparedBeforeSave': True}
    except Exception:
        page.screenshot(path=out / 'failure.png')
        raise


def desktop(code, package, out, proposal=False, first_run=False):
    if sys.platform == 'darwin' and not code.is_file():
        # Some test-electron versions still return MacOS/Electron.
        import plistlib
        info = plistlib.loads((code.parents[1] / 'Info.plist').read_bytes())
        code = code.with_name(info['CFBundleExecutable'])
    app = (code.parents[1] / 'Resources' if sys.platform == 'darwin'
           else code.parent / 'resources') / 'app'
    if sys.platform == 'win32' and not (app / 'package.json').is_file():
        # Windows archives may keep application resources under a build ID.
        (manifest,) = code.parent.glob('*/resources/app/package.json')
        app = manifest.parent
    version = json.loads((app / 'package.json').read_bytes())['version']
    print('Host', version, platform.system(), platform.machine(), package.name, flush=True)
    with TemporaryDirectory(ignore_cleanup_errors=True) as tmp:
        root = Path(tmp)
        folder = root / 'Cable lab'
        if first_run:
            folder.mkdir()
            source = folder / 'office-network.isotopo.json'
            launch = [folder]
            exercise = walkthrough
        elif proposal:
            exercise = review_download
            subprocess.run(['node', ROOT / 'integrations/agent/c17.mjs',
                            NETWORK / 'before.isotopo.json', folder], check=True, timeout=90)
            source = folder / 'candidate.isotopo.json'
            launch = [folder / 'Office.code-workspace', source]
        else:
            exercise = run
            source = fixture(folder)
            launch = [source]
        profile = root / 'profile'
        user = profile / 'User'
        user.mkdir(parents=True)
        settings = dict(SETTINGS)
        if not (first_run or proposal):
            # The source-lens suite explicitly exercises a text-editor override.
            settings['workbench.editorAssociations'] = {'*.isotopo.json': 'default'}
        (user / 'settings.json').write_text(json.dumps(settings))
        flags = ['--user-data-dir', str(profile), '--extensions-dir', str(root / 'extensions')]
        env = os.environ.copy()
        env.pop('VSCODE_IPC_HOOK_CLI', None)
        env.pop('ELECTRON_RUN_AS_NODE', None)
        subprocess.run([code, app / 'out/cli.js', *flags, '--install-extension', package, '--force'],
                       check=True, env=dict(env, ELECTRON_RUN_AS_NODE='1'), timeout=90)
        # Only the bundled sample is trusted. Never reuse a user's profile or folder.
        # The hosted Linux runner cannot start Electron's bundled setuid helper.
        if sys.platform == 'linux' and env.get('RUNNER_ENVIRONMENT') == 'github-hosted':
            flags.append('--no-sandbox')
        process = subprocess.Popen([code, *flags, '--disable-workspace-trust', '--skip-welcome',
                                    '--skip-release-notes', '--disable-updates', '--disable-gpu',
                                    '--remote-debugging-port=0', '--new-window', *launch], env=env)
        try:
            with sync_playwright() as pw:
                port_file = profile / 'DevToolsActivePort'
                for _ in range(400):
                    if port_file.exists() and port_file.stat().st_size:
                        break
                    if process.poll() is not None:
                        raise RuntimeError('Desktop exited during startup')
                    sleep(.1)
                port = port_file.read_text().splitlines()[0]
                browser = pw.chromium.connect_over_cdp('http://127.0.0.1:' + port)
                ctx = browser.contexts[0]
                page = next((p for p in ctx.pages if 'workbench' in p.url), None)
                if not page:
                    page = ctx.pages[0] if ctx.pages else ctx.wait_for_event('page')
                    page.wait_for_url('**/*workbench*.html*')
                results = exercise(page, source, out)
                page.close()
                results.update(version=version, os=platform.system(), arch=platform.machine(),
                               vsix=hashlib.sha256(package.read_bytes()).hexdigest())
                (out / 'result.json').write_text(json.dumps(results, indent=2))
        finally:
            if process.poll() is None:
                process.terminate()
                try:
                    process.wait(timeout=10)
                except subprocess.TimeoutExpired:
                    process.kill()
                    process.wait()


if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('code', type=Path)
    parser.add_argument('vsix', type=Path)
    parser.add_argument('output', type=Path)
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument('--proposal', action='store_true')
    mode.add_argument('--walkthrough', action='store_true')
    args = parser.parse_args()
    args.output.mkdir(parents=True, exist_ok=True)
    desktop(args.code.resolve(), args.vsix.resolve(), args.output.resolve(), args.proposal, args.walkthrough)
