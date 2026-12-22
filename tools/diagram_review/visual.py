"""Audit generated SVG geometry and browser decodes across the documentation."""

import argparse
import html
import json
import os
from pathlib import Path

from playwright.sync_api import sync_playwright

ROOT = Path(__file__).resolve().parents[2]
WIDTHS = [320, 390, 768, 1440, 1920]
# Use SVG image mode for pixels. An inert XML tree supplies geometry only.
CHECK = """async ({source, widths}) => {
  const doc = new DOMParser().parseFromString(source, 'image/svg+xml');
  const svg = doc.documentElement;
  if (svg.localName !== 'svg') throw new Error('Invalid SVG');
  const view = svg.viewBox.baseVal;
  const problems = [], notes = [];
  const paths = Array.from(svg.querySelectorAll('path[data-connector]'));
  const ends = [];
  for (const path of paths) {
    const size = path.getTotalLength();
    if (!(size > 0)) problems.push('empty path '+path.dataset.connector);
    for (const d of [0,size]) ends.push(path.getPointAtLength(d));
  }
  const tips = svg.querySelectorAll('[data-layer="connector-overlay"] > polygon');
  for (const arrow of tips) {
    const tip = arrow.points[0];
    if (!tip || !ends.some(pt=>Math.hypot(tip.x-pt.x,tip.y-pt.y)<1))
      problems.push('detached arrow');
  }
  const labels = Array.from(svg.querySelectorAll('text[font-size]'));
  const font = Math.min(...labels.map(el=>{
    let matrix = new DOMMatrix();
    // Walk detached SVG transforms. getCTM() lacks a viewport in an XML tree.
    for (let p=el;p && p!==svg;p=p.parentNode) {
      const local=p.transform?.baseVal?.consolidate();
      if(local) matrix = DOMMatrix.fromMatrix(local.matrix).multiply(matrix);
    }
    const {a,b,c,d}=matrix;
    const trace=a*a+b*b+c*c+d*d;
    const scale=Math.sqrt(Math.max(0,(trace-Math.sqrt(Math.max(0,trace*trace-4*(a*d-b*c)**2)))/2));
    return parseFloat(el.getAttribute('font-size'))*scale;
  }).filter(n=>n>0));
  const blocked = svg.querySelectorAll('[data-label-placement="blocked"]').length;
  if (blocked) notes.push('blocked labels: '+blocked);
  // Chromium taints canvases for Blob-backed SVGs with foreignObject.
  const url = source.includes('foreignObject')
    ? 'data:image/svg+xml;charset=utf-8,'+encodeURIComponent(source)
    : URL.createObjectURL(new Blob([source],{type:'image/svg+xml'}));
  const img = new Image();
  try {
    img.src = url;
    await img.decode();
    const canvas = document.createElement('canvas');
    const ctx = canvas.getContext('2d', {willReadFrequently:true});
    const samples = [];
    for(const w of widths){
      canvas.width = w;
      canvas.height = Math.max(1,Math.round(w*img.naturalHeight/img.naturalWidth));
      if (canvas.height > 12000) throw new Error('Excessive aspect ratio');
      ctx.drawImage(img,0,0,w,canvas.height);
      // Sample the actual raster on transparent, light and dark surfaces.
      const data = ctx.getImageData(0,0,w,canvas.height).data;
      let min=[255,255,255], max=[0,0,0];
      const step = 4 * Math.max(1,Math.floor(data.length/4/18000));
      for(let i=0;i<data.length;i+=step){
        const a=data[i+3]/255;
        const y=(.299*data[i]+.587*data[i+1]+.114*data[i+2])*a;
        const values=[a*255,y+(1-a)*255,y+(1-a)*17];
        for(let k=0;k<3;k++){
          min[k]=Math.min(min[k],values[k]);max[k]=Math.max(max[k],values[k]);
        }
      }
      const ranges=max.map((v,i)=>Math.round(v-min[i]));
      if(paths.length && Math.max(...ranges)<3) problems.push('blank at '+w);
      const px = Number.isFinite(font) && view.width>0 ? +(font*w/view.width).toFixed(1) : null;
      samples.push({width:w, nominalMinPx:px, ranges});
    }
    return {paths:paths.length, tips:tips.length, labels:labels.length, samples, problems, notes};
  } finally { URL.revokeObjectURL(url); }
}"""


def audit(engine, engine_name, files, out):
    browser = engine.launch()
    page = browser.new_page()
    rows = []
    for f in files:
        source = f.read_text()
        try:
            data = page.evaluate(CHECK, dict(source=source, widths=WIDTHS))
        except Exception as exc:
            data = {"problems": [str(exc)[:180]]}
        rows.append(dict(file=str(f.relative_to(ROOT)), browser=engine_name, **data))
    browser.close()
    (out / (engine_name + ".json")).write_text(json.dumps(rows, indent=2))
    return rows


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument(
        "--engines", nargs="+", default=["chromium", "firefox", "webkit"]
    )
    parser.add_argument("--out", type=Path, default=ROOT / "tmp/browser-review")
    parser.add_argument(
        "--focus", action="store_true", help="CI subset of editable projects"
    )
    args = parser.parse_args()
    out = args.out.resolve()
    out.mkdir(exist_ok=True, parents=True)
    files = sorted((ROOT / "docs").rglob("*.svg"))
    if args.focus:
        files = [
            f
            for f in files
            if f.parent.name in {"queue-edit", "aws-agent", "read-routing"}
        ]
        assert len(files) >= 6
    files += sorted((ROOT / "dist/playground").glob("*.svg"))
    rows = []
    with sync_playwright() as pw:
        for name in args.engines:
            batch = audit(getattr(pw, name), name, files, out)
            print(
                name,
                len(batch),
                "files",
                sum(bool(i["problems"]) for i in batch),
                "with errors",
                flush=True,
            )
            rows.extend(batch)
    body = [
        "<!doctype html><meta charset=utf-8><title>SVG review</title>",
        "<style>body{font:14px system-ui;margin:3em}td,th{padding:6px 12px;text-align:left}tr:nth-child(even){background:#eee}small{color:#a43}</style>",
        "<h1>SVG review</h1><p>Open a file at full size. Table values estimate the smallest projected label in CSS pixels. Values below 10 need visual review. Blank cells have no measured labels.</p>",
        "<table><tr><th>Asset</th><th>Engine</th><th>Paths / tips</th>"
        + "".join(f"<th>{w}</th>" for w in WIDTHS)
        + "<th>Checks</th></tr>",
    ]
    for r in sorted(rows, key=lambda r: (not r["problems"], r["file"])):
        url = html.escape(os.path.relpath(ROOT / r["file"], out))
        cells = ""
        for sample in r.get("samples", []):
            n = sample["nominalMinPx"]
            value = "" if n is None else f"<small>{n}</small>" if n < 10 else str(n)
            cells += f"<td>{value}</td>"
        notes = html.escape(", ".join(r["problems"] + r.get("notes", [])))
        body.append(f"""<tr><td><a href="{url}">{html.escape(r["file"])}</a></td>
          <td>{r["browser"]}</td><td>{r.get("paths", "")} / {r.get("tips", "")}</td>{cells}<td>{notes}</td></tr>""")
    (out / "index.html").write_text("\n".join(body) + "</table>")
    if any(r["problems"] for r in rows):
        raise SystemExit(1)


if __name__ == "__main__":
    main()
