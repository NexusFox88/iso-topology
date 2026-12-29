#!/usr/bin/env python3
"""Build the curated gallery, task prompts and downloadable source templates."""
import xml.etree.ElementTree as ET
import argparse, hashlib, html, json, re, subprocess
from pathlib import Path
ROOT=Path(__file__).resolve().parents[2]
HERE=Path(__file__).resolve().parent
BASE=json.loads((ROOT/'docs/docs.json').read_text())['seo']['metatags']['canonical'].rstrip('/')
CATEGORIES={'cloud':('Cloud & deployment','Review access paths, placement and recovery.'),'applications':('Applications & change','Explain ownership, failure handling and the next revision.'),'data':('AI & data','Follow ingestion, analysis and serving through distinct systems.')}

def canvas_color(svg):
 # Use the rendered canvas for letterboxing, including diagrams with a custom palette.
 canvas=ET.parse(svg).find(".//*[@data-layer='canvas-bg']")
 color=canvas.get('fill','') if canvas is not None else ''
 if not re.fullmatch(r'#[0-9A-Fa-f]{6}',color):
  raise ValueError(f'{svg}: expected a solid canvas for the gallery')
 return color.lower()

def exhibition():
 plates=json.loads((HERE/'plates.json').read_text())
 groups=['All','AWS','Azure','Google Cloud','Data','AI','Infrastructure']
 if len(set(p['id'] for p in plates))!=len(plates):
  raise ValueError('duplicate plate')
 options=''.join(f'<option value="{k}">{k}</option>' for k in groups)
 rows=[]
 for i,p in enumerate(plates):
  prefix='/assets/plates/'+p['id']
  name=html.escape(p['title'])
  if p['group'] not in groups[1:]:
   raise ValueError(p['id'])
  paper=canvas_color(ROOT/('docs'+prefix+'.svg'))
  for suffix in ('.png','.isotopo.json'):
   assert (ROOT/('docs'+prefix+suffix)).is_file(),prefix
  rows.append(f'''<div className="iso-print" data-category="{p['group']}">
<a className="iso-case-art" href="{prefix}.svg" style={{{{ background: "{paper}" }}}}><img src="{prefix}.png" alt="{html.escape(p['alt'],quote=True)}" loading="{'eager' if i<3 else 'lazy'}" /></a>
<div className="iso-print-caption"><h3><a href="{prefix}.svg">{name} ↗</a></h3><a href="{prefix}.isotopo.json" download="{p['id']}.isotopo.json">Project ↓</a></div>
</div>''')
 return f'''<div className="iso-collection-intro"><h1>Architecture gallery</h1><div className="iso-gallery-guides"><a href="/guides/animate-a-path">Animate a path ↗</a><a href="/solutions">Compare views ↗</a></div></div>
<div className="iso-gallery-guides" role="group" aria-label="Guided edits"><a href="/guides/agent-isometric-cloud-architecture">Trace an AWS write ↗</a><a href="/guides/claude-code-architecture-diagram#continue-from-a-saved-cloud-diagram">Move a query to a replica ↗</a><a href="/articles/edit-architecture-diagrams-with-ai">Insert a queue ↗</a></div>
<div className="iso-filters"><label>Category <select>{options}</select></label><span aria-live="polite">{len(rows)} projects</span></div>
<div className="iso-print-grid">{"".join(rows)}</div>
<div className="iso-collection-intro" id="walkthroughs"><h2>Guided examples</h2><a href="/guides/start-from-gallery">Use a template ↗</a></div>'''


def generate():
 cases=json.loads((HERE/'catalog.json').read_text())
 assert cases and len({c['id'] for c in cases})==len(cases)
 assert sum(c['featured'] for c in cases)==3
 outputs={}; records=[]
 templates=json.loads(subprocess.check_output(['go','run','./tools/gallery/export'],cwd=ROOT))
 for key,project in templates.items():
  if key.startswith(('cloud/', 'field-notes/', 'solutions/')):
   outputs['docs/assets/'+key+'.isotopo.json']=project
 def card(c,featured=False):
  paper=canvas_color(ROOT/('docs'+c['svg']))
  download=c.get('project',c['template'])
  action='Get project' if 'project' in c else 'Get template'
  id=c['id'];alt=html.escape(c['question'],quote=True)
  return f'''<div className="iso-case" data-case="{id}">
  <a className="iso-case-art" style={{{{ background: "{paper}" }}}} href="{c['page']}" aria-label="View {html.escape(c['title'],quote=True)}"><img src="{c['image']}" alt="{alt}" loading="{'eager' if featured else 'lazy'}" decoding="async" /></a>
  <div className="iso-case-copy"><h3><a href="{c['page']}">{html.escape(c['title'])}<span aria-hidden="true">↗</span></a></h3><p>{html.escape(c['question'])}</p></div>
  <div className="iso-case-actions"><a href="{download}" download>{action}</a><a href="/guides/start-from-gallery#{id}">Use with agent<span aria-hidden="true"> ↗</span></a></div>
</div>'''
 for c in cases:
  source=ROOT/c['source'];assert source.is_file(),source
  c['template']=f"/assets/gallery/{c['id']}.yaml"
  outputs['docs'+c['template']]=templates[c['id']]
  if 'project' in c:
   saved=json.loads((ROOT/('docs'+c['project'])).read_text())
   assert saved['source']==templates[c['id']] and saved['layout_state']['positions'], c['id']
  # The source is the template; source + state projects are produced by design.
  prompt=f'''Use iso-topology to adapt the {c['title']} example.
If iso-topology is missing, install it following:
{BASE}/getting-started/01-install
Download this editable source into the current project folder:
{BASE}{c['template']}
Read the example's scope and relationships:
{BASE}{c['page']}

{c['request']}

Author the changes for me; do not ask me to write the diagram source.
Validate the result and inspect labels, routes and arrowheads.
Save the edited source and a project with its layout state.
Export SVG, reopen the saved project, and confirm the export matches.
Give me the image and local file paths so I can keep editing.'''
  outputs[f"docs/assets/gallery/{c['id']}-agent.txt"]=prompt+'\n'
  c['prompt']=prompt
  records.append({'id':c['id'],'source':c['source'],'template':c['template'],'source_sha256':hashlib.sha256(source.read_bytes()).hexdigest(),'image':c['image'],'svg':c['svg'],'page':c['page']})
 intro='''---
title: "Architecture gallery"
sidebarTitle: "Gallery"
description: "Explore systems, visual styles and editable architecture templates."
mode: "custom"
---

<div className="iso-gallery" data-home-path="/gallery">
'''+exhibition()+'''
<div role="navigation" className="iso-collection-nav" aria-label="Browse architecture cases"><a href="#cloud">Cloud</a><a href="#applications">Applications</a><a href="#data">AI &amp; data</a><a href="/guides/cloud-services">Cloud projects ↗</a></div>
<div className="iso-spotlights" aria-label="Featured architecture examples">
'''
 gallery=intro+'\n'.join(card(c,True) for c in cases if c['featured'])+'\n</div>\n'
 for cat,(title,description) in CATEGORIES.items():
  gallery+=f'<section id="{cat}" className="iso-collection-section" aria-label="{html.escape(title,quote=True)}"><div className="iso-collection-heading"><h2>{html.escape(title)}</h2><p>{description}</p></div><div className="iso-case-grid">\n'
  section=[c for c in cases if c['category']==cat and not c['featured']]
  section.sort(key=lambda c: not c['image'].startswith('/assets/field-notes/'))
  gallery+='\n'.join(card(c) for c in section)+'\n</div></section>\n'
 gallery+='''<div className="iso-collection-footer"><a href="/quickstart">Quickstart</a><a href="/agent/SAMPLES">More source files</a><a href="/guides/scene-design">Design a scene</a><a href="/guides/switch-shutdown">Print a rack plan</a><a href="/guides/add-cache-without-reflow">Add a cache</a></div>
</div>

'''
 # Keep structural JSX boundaries separate from Markdown paragraphs.
 gallery=re.sub(r'(</?(?:div|section|article|nav)\b[^>]*>)',r'\n\n\1\n\n',gallery)
 gallery='\n'.join(line.rstrip() for line in gallery.splitlines())+'\n'
 gallery=re.sub(r'\n{3,}', '\n\n', gallery)
 outputs['docs/gallery.mdx']=gallery.rstrip()+"\n"
 guide='''---
title: "Make a gallery template your own"
sidebarTitle: "Use a gallery template"
description: "Pick a complete architecture template, paste a task-specific request into your coding agent, and get an edited diagram plus a saved project. Includes a local Studio path."
---

Choose a case in the [Gallery](/gallery), then copy its request below into your coding agent's chat. Work in a local folder where the agent can run tools and save files. Each request includes installation guidance and the exact template URL.

**Expect an updated picture, editable source and a saved project.** Review the result, then describe the next change in the same chat. You do not need to learn the diagram format first.

## Open a template yourself

[Install iso-topology](/getting-started/01-install), download a template, and open a terminal in its download folder. For example:

```bash
isotopo validate tenant-isolation.yaml
isotopo render tenant-isolation.yaml ./out-saas
isotopo serve tenant-isolation.yaml
```

Open the local Studio URL printed in the terminal. Studio saves accepted edits to that file. If the agent produces a `.isotopo.json` project, serve that project to keep its saved layout state. See [Studio](/guides/studio) for source and project handling.

The templates are diagram documents. They do not deploy cloud resources or process real events.

'''
 for c in cases:
  heading_id=re.sub(r'[^a-z0-9 -]', '', c['title'].lower()).replace(' ', '-')
  anchor='' if heading_id==c['id'] else f"<span id=\"{c['id']}\" />\n"
  guide+=f'''{anchor}
## {c['title']}

{c['question']} [Read the case]({c['page']}) · [Download template]({c['template']}) · [Plain-text request](https://raw.githubusercontent.com/NexusFox88/iso-topology/main/docs/assets/gallery/{c['id']}-agent.txt)

```text
{c['prompt']}
```

'''
 outputs['docs/guides/start-from-gallery.mdx']=guide.rstrip()+'\n'
 outputs['docs/assets/gallery/provenance.json']=json.dumps(records,indent=2)+'\n'
 return outputs

def main():
 p=argparse.ArgumentParser(description=__doc__);p.add_argument('--check',action='store_true');args=p.parse_args()
 outputs=generate()
 for name,content in outputs.items():
  b=content.encode() if isinstance(content,str) else content;path=ROOT/name
  if args.check:
   assert path.exists() and path.read_bytes()==b,f'Stale gallery artifact: {name}; run python3 tools/gallery/build.py'
  else:path.parent.mkdir(parents=True,exist_ok=True);path.write_bytes(b)
 actual={str(p.relative_to(ROOT)) for p in (ROOT/'docs/assets/gallery').iterdir() if p.is_file()}
 expected={p for p in outputs if p.startswith('docs/assets/gallery/')}
 assert actual==expected,f'Untracked gallery exports: {actual^expected}'
 print('Gallery: editable YAML templates and task-specific agent requests verified.')
if __name__=='__main__':main()
