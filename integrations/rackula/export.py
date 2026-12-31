"""Print a local cabinet review in an offline browser. No source files change."""
from argparse import ArgumentParser
from pathlib import Path
from base64 import b64encode
import re

from playwright.sync_api import sync_playwright


def export(source, out, native=None, channel=None):
    images = sorted(p for p in source.glob("rack-*-iso.svg") if re.fullmatch(r"rack-[1-8]-(front|rear)-iso.svg", p.name))
    if not images or any(p.is_symlink() or p.stat().st_size > 16*1024**2 for p in images):
        raise ValueError("Select an iso-topology rack export with local SVGs.")
    if native and (native.stat().st_size > 16*1024**2 or native.read_bytes()[:8] != b"\x89PNG\r\n\x1a\n"):
        raise ValueError("Use a local PNG export from Rackula.")
    out.mkdir(mode=0o700)
    with sync_playwright() as pw:
        browser = pw.chromium.launch(channel=channel, args=["--disable-gpu"])
        page = browser.new_page(device_scale_factor=2)
        page.context.set_offline(True)
        pictures = []
        for source_file in images:
            uri = "data:image/svg+xml;base64," + b64encode(source_file.read_bytes()).decode()
            page.set_content(f'<style>body{{margin:0}}img{{display:block}}</style><img src="{uri}">')
            img = page.locator("img")
            size = img.evaluate("async el=>{await el.decode();return [el.naturalWidth,el.naturalHeight]}")
            if not (0 < size[0] <= 1400 and 0 < size[1] <= 5000):
                raise ValueError("Unexpected sheet size.")
            for ext in ("png", "jpeg"):
                img.screenshot(type=ext, path=out / f"{source_file.stem}.{ext}", animations="disabled")
            pictures.append(f'<section><img alt="{source_file.stem}" src="{source_file.stem}.png"></section>')
        css = """body{margin:auto;padding:24px;max-width:1280px;font:16px system-ui;color:#162f41}
        main{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(460px,100%),1fr));gap:12px}
        img{display:block;width:100%;object-fit:contain}
        @media print{body{padding:0}main{display:block}section{break-before:page}h1{display:none}
        img{max-height:263mm}section:first-child{break-before:auto}}"""
        if native:
            (out / "native.png").write_bytes(native.read_bytes())
        header = '<section><img src="native.png" alt="Original Rackula export"></section>' if native else ""
        review = out / "compare.html"
        review.write_text(f"""<!doctype html><html lang="en"><meta charset="utf-8">
        <meta name="viewport" content="width=device-width,initial-scale=1">
        <title>Cabinet views</title><style>{css}</style><h1>Cabinet views</h1>
        {header}<main>{''.join(pictures)}</main></html>""", encoding="utf-8")
        page.goto(review.resolve().as_uri())
        page.evaluate("()=>Promise.all(Array.from(document.images,i=>i.decode()))")
        if native:
            page.locator("body > section").evaluate("el=>el.remove()")
        page.pdf(path=out / "racks.pdf", format="A4", print_background=True, margin=dict(top="10mm", bottom="10mm", left="10mm", right="10mm"))
        browser.close()


if __name__ == "__main__":
    parser = ArgumentParser()
    parser.add_argument("source", type=Path)
    parser.add_argument("out", type=Path)
    parser.add_argument("--native", type=Path)
    parser.add_argument("--channel", choices=["chrome", "msedge"])
    opts = parser.parse_args()
    export(opts.source, opts.out, opts.native, opts.channel)
