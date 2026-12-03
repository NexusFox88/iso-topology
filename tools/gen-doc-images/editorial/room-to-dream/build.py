#!/usr/bin/env python3
"""Compose article figures from the canonical scenes; see README.md for font requirements."""
import argparse, json, subprocess, re, os, shutil
from pathlib import Path
from xml.etree import ElementTree as E
SOURCE = Path(__file__).resolve().parent
parser = argparse.ArgumentParser(description='Rebuild the Room to Dream editorial figures.')
parser.add_argument('--output-dir', type=Path, required=True)
args = parser.parse_args()
P = args.output_dir.resolve()
P.mkdir(parents=True, exist_ok=True)
BIN = Path(os.environ.get('ISOTOPO_BIN') or shutil.which('isotopo') or './isotopo').resolve()
NS = 'http://www.w3.org/2000/svg'
E.register_namespace('', NS)
BG = '#101C24'
INK = '#F3F0E7'
MUTED = '#A5B6C0'
RULE = '#31414B'
FONT = 'Avenir Next, sans-serif'
DISPLAY = 'Baskerville, Georgia, serif'

def el(tag, attrs={}, parent=None, text=None):
    n = E.Element('{' + NS + '}' + tag, {k: str(v) for k, v in attrs.items()})
    n.text = text
    if parent is not None:
        parent.append(n)
    return n

def t(r, x, y, s, size=24, color=None, family=None, weight='500', **kw):
    color = color or INK
    family = family or FONT
    return el('text', {'x': x, 'y': y, 'font-size': size, 'fill': color, 'font-family': family, 'font-weight': weight, **kw}, r, s)

def line(r, x1, y1, x2, y2, color=None, width=1):
    color = color or RULE
    el('line', {'x1': x1, 'y1': y1, 'x2': x2, 'y2': y2, 'stroke': color, 'stroke-width': width}, r)

def render(name):
    shutil.copy2(SOURCE / 'scenes' / (name + '.json'), P / (name + '.json'))
    subprocess.run([str(BIN), 'render', '--no-repair', str(P / (name + '.json')), str(P / name)], check=True, capture_output=True)
    path = P / name / 'topology.svg'
    tree = E.parse(path)
    root = tree.getroot()
    bounds = {}
    for g in root:
        pid = g.get('data-part-id')
        tr = g.get('transform', '')
        if not pid:
            continue
        off = re.search('translate\\(([-.\\d]+)[ ,]+([-.\\d]+)\\)', tr)
        if not off:
            continue
        ox, oy = map(float, off.groups())
        for sh in g.iter():
            if sh.get('data-face') == 'silhouette':
                nums = list(map(float, re.findall('-?\\d+(?:\\.\\d+)?', sh.get('d', ''))))
                if len(nums) % 2 == 0 and nums:
                    xs = nums[::2]
                    ys = nums[1::2]
                    bounds[pid] = ((min(xs) + max(xs)) / 2 + ox, max(ys) + oy + 27)
    for g in root.iter():
        if g.get('data-screen-label') and g.get('data-part-id') in bounds:
            x, y = bounds[g.get('data-part-id')]
            for txt in g.iter('{' + NS + '}text'):
                txt.set('x', str(x))
                txt.set('y', str(y))
    tree.write(path, encoding='unicode')
    return path

def embed(r, path, x, y, w, h, prefix='scene'):
    s = E.parse(path).getroot()
    s.set('x', str(x))
    s.set('y', str(y))
    s.set('width', str(w))
    s.set('height', str(h))
    s.set('preserveAspectRatio', 'xMidYMid meet')
    ids = {n.get('id'): prefix + '_' + n.get('id') for n in s.iter() if n.get('id')}
    for n in s.iter():
        for k, v in list(n.attrib.items()):
            if k == 'id':
                n.set(k, ids[v])
                continue
            for a, b in ids.items():
                v = v.replace('url(#' + a + ')', 'url(#' + b + ')')
                v = '#' + b if v == '#' + a else v
            n.set(k, v)
    if prefix.startswith('cover'):
        for par in s.iter():
            for ch in list(par):
                if ch.tag == '{' + NS + '}text':
                    par.remove(ch)
    r.append(s)

def base(num, brand, accent, title, sub):
    r = el('svg', {'width': 1600, 'height': 1000, 'viewBox': '0 0 1600 1000'})
    el('rect', {'width': 1600, 'height': 1000, 'fill': BG}, r)
    el('rect', {'x': 64, 'y': 55, 'width': 9, 'height': 20, 'rx': 2, 'fill': accent}, r)
    t(r, 88, 72, 'ROOM TO DREAM  /  ' + brand, 19, accent, weight='600', **{'letter-spacing': 2})
    t(r, 1536, 72, num, 18, MUTED, family='Menlo, monospace', **{'text-anchor': 'end'})
    t(r, 64, 163, title, 68, INK, family=DISPLAY, weight='400')
    t(r, 66, 211, sub, 23, MUTED)
    line(r, 64, 250, 1536, 250)
    line(r, 64, 922, 1536, 922)
    t(r, 64, 963, 'iso-topology', 20, INK, weight='600')
    t(r, 1536, 963, 'CONCEPTUAL ARCHITECTURE  /  EDITABLE SOURCE', 14, MUTED, family='Menlo, monospace', **{'text-anchor': 'end', 'letter-spacing': 1})
    return r

def notes(r, accent, items):
    for i, (head, body) in enumerate(items):
        x = 66 + i * 500
        t(r, x, 821, f'0{i + 1}', 15, accent, family='Menlo, monospace')
        t(r, x, 852, head, 25, INK, weight='600')
        t(r, x, 886, body, 20, MUTED)

def save(r, name):
    E.ElementTree(r).write(P / (name + '.svg'), encoding='unicode')
    subprocess.run(['resvg', '--width', '2400', str(P / (name + '.svg')), str(P / (name + '.png'))], check=True)
    subprocess.run(['resvg', '--width', '800', str(P / (name + '.svg')), str(P / (name + '-review.png'))], check=True)
BG = '#F5F0E4'
INK = '#342C22'
MUTED = '#756B5D'
RULE = '#D8CDBB'
FONT = 'Avenir Next, sans-serif'
DISPLAY = 'Baskerville, Georgia, serif'
duck = render('duckdb-scene')
r = base('01', 'DUCKDB', '#9B6B15', 'Small beginnings. Open possibilities.', 'A local question, a notebook, and another place to run the work.')
embed(r, duck, 65, 275, 1470, 490)
notes(r, '#9B6B15', [('Start with the data', 'Files and SQL are a useful first sketch.'), ('Explore a second path', 'Dashed: an alternative execution route.'), ('Keep the choice visible', 'Athena support is in preview.')])
save(r, '01-duckdb')
BG = '#14212A'
INK = '#F5F2EB'
MUTED = '#ACBCC5'
RULE = '#354750'
FONT = 'Avenir Next, sans-serif'
DISPLAY = 'Avenir Next, sans-serif'
db = render('databricks-scene')
r = base('02', 'DATABRICKS', '#FF9A80', 'Build the path from data to AI.', 'Separate the responsibilities. Make the handoffs visible.')
embed(r, db, 65, 275, 1470, 490)
notes(r, '#FF9A80', [('Data foundation', 'Tables and ownership come first.'), ('Model lifecycle', 'Training and evaluation need a boundary.'), ('Application delivery', 'Serving is an operational commitment.')])
save(r, '02-databricks')
BG = '#F3F8FC'
INK = '#153C55'
MUTED = '#557589'
RULE = '#CCDFEB'
FONT = 'Avenir Next, sans-serif'
DISPLAY = 'Avenir Next, sans-serif'
snow = render('snowflake-scene')
r = base('03', 'SNOWFLAKE', '#2589BE', 'Shared data. Deliberate access.', 'Give business meaning and consumer permissions a place in the picture.')
embed(r, snow, 65, 275, 1470, 490)
notes(r, '#2589BE', [('One data foundation', 'Define which business data is in scope.'), ('A visible access layer', 'Approved views express a design choice.'), ('Distinct consumers', 'An agent needs its own access review.')])
save(r, '03-snowflake')
before = render('revision-before')
after = render('revision-after')
vb = E.parse(after).getroot().get('viewBox')
b = E.parse(before)
b.getroot().set('viewBox', vb)
# Align a shared authored node as well as the viewport: route bounds may move
# the native scene origin when the extra consumer is present.
def anchor(root):
    part = next(n for n in root if n.get('data-part-id') == 'data')
    return tuple(map(float, re.findall(r'-?\d+(?:\.\d+)?', part.get('transform'))))
bx, by = anchor(b.getroot())
ax, ay = anchor(E.parse(after).getroot())
layer = el('g', {'transform': f'translate({ax-bx:.2f} {ay-by:.2f})'})
for child in list(b.getroot()):
    if child.tag != '{' + NS + '}defs' and child.get('data-layer') != 'canvas-bg':
        b.getroot().remove(child)
        layer.append(child)
b.getroot().append(layer)
b.write(P / 'revision-before/aligned.svg')
r = base('04', 'THE NEXT EDIT', '#2589BE', 'Give the next idea a shape.', 'Add an agent. Keep the existing reporting path. Review what changed.')
t(r, 67, 300, 'BEFORE', 16, MUTED, family='Menlo, monospace', **{'letter-spacing': 2})
t(r, 837, 300, 'AFTER', 16, '#2589BE', family='Menlo, monospace', **{'letter-spacing': 2})
line(r, 800, 282, 800, 740)
embed(r, P / 'revision-before/aligned.svg', 30, 322, 735, 400, 'before')
embed(r, after, 830, 322, 735, 400, 'after')
el('rect', {'x': 66, 'y': 770, 'width': 1468, 'height': 112, 'rx': 8, 'fill': '#E3EFF6'}, r)
t(r, 92, 808, 'THE EDIT', 14, '#2589BE', family='Menlo, monospace', **{'letter-spacing': 2})
t(r, 92, 846, '+ Read-only agent', 25, INK, family='Menlo, monospace')
t(r, 700, 846, '+ Approved views → agent', 25, INK, family='Menlo, monospace')
save(r, '04-next-edit')
BG = '#F7F4ED'
INK = '#273239'
MUTED = '#617078'
RULE = '#D5D7D2'
DISPLAY = 'Baskerville, Georgia, serif'
r = el('svg', {'width': 1600, 'height': 1000, 'viewBox': '0 0 1600 1000'})
el('rect', {'width': 1600, 'height': 1000, 'fill': BG}, r)
t(r, 64, 70, 'FIELD NOTES  /  DATA + AI', 18, MUTED, family='Menlo, monospace', **{'letter-spacing': 2})
t(r, 64, 195, 'Architecture,', 106, INK, family=DISPLAY, weight='400')
t(r, 64, 300, 'with room to dream.', 106, INK, family=DISPLAY, weight='400')
t(r, 68, 365, 'Different platforms. Different possibilities. Diagrams you can keep editing.', 27, MUTED)
for i, (name, scene, c, bg) in enumerate([('DuckDB', duck, '#9B6B15', '#F5F0E4'), ('Databricks', db, '#FF9A80', '#14212A'), ('Snowflake', snow, '#2589BE', '#F3F8FC')]):
    x = 64 + i * 500
    el('rect', {'x': x, 'y': 427, 'width': 470, 'height': 395, 'rx': 10, 'fill': bg}, r)
    t(r, x + 23, 477, name, 29, c, weight='600')
    embed(r, scene, x + 8, 505, 454, 300, 'cover' + str(i))
    t(r, x, 866, ['Where does the query run?', 'How does data become a model?', 'Who gets to ask the question?'][i], 21, INK)
line(r, 64, 921, 1536, 921)
t(r, 64, 963, 'iso-topology', 20, INK, weight='600')
t(r, 1536, 963, 'ROOM TO DREAM. A DIFF WHEN YOU CHANGE YOUR MIND.', 14, MUTED, family='Menlo, monospace', **{'text-anchor': 'end'})
save(r, '00-cover')
r = el('svg', {'width': 1600, 'height': 1500, 'viewBox': '0 0 1600 1500'})
el('rect', {'width': 1600, 'height': 1500, 'fill': '#D8DEDF'}, r)
for i, name in enumerate(['00-cover', '01-duckdb', '02-databricks', '03-snowflake', '04-next-edit']):
    embed(r, P / (name + '.svg'), i % 2 * 800, i // 2 * 500, 800, 500, 'sheet' + str(i))
E.ElementTree(r).write(P / 'contact-sheet.svg', encoding='unicode')
subprocess.run(['resvg', str(P / 'contact-sheet.svg'), str(P / 'contact-sheet.png')], check=True)
print('Created differentiated vendor artwork:', P)
r = el('svg', {'width': 1200, 'height': 630, 'viewBox': '0 0 1200 630'})
el('rect', {'width': 1200, 'height': 630, 'fill': '#F7F4ED'}, r)
embed(r, P / '00-cover.svg', 96, 0, 1008, 630, 'og')
E.ElementTree(r).write(P / 'og-cover.svg', encoding='unicode')
subprocess.run(['resvg', str(P / 'og-cover.svg'), str(P / 'og-cover.png')], check=True)
