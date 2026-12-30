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

ZH_TITLES={
 'aws-dual-az':'AWS · 双可用区', 'langchain':'LangChain · Agent 应用',
 'gcp-sensors':'Google Cloud · 遥测', 'lakehouse':'湖仓 Agent', 'duckdb-local':'DuckDB · 本地文件',
 'aws-events':'AWS · 死信队列','aws-ingress':'AWS · 流量入口','aws-accounts':'AWS · 集中日志',
 'aws-failure-domains':'AWS · 结账流程','azure-recovery':'Azure · 温备恢复',
 'azure-private-deployment':'Azure · 部署','azure-private-runtime':'Azure · 私有访问',
 'azure-reads':'Azure · 读取路径','azure-hub':'Azure · 中心辐射型网络','hybrid-tunnel':'Azure · 混合 DNS',
 'gcp-pipeline':'Google Cloud · 流处理','gcp-regions':'Google Cloud · 区域 API',
 'data-pipeline':'数据管道','star-schema':'星型模型','snowflake-schema':'雪花模型',
 'kubernetes-ownership':'Kubernetes · 资源归属','rag':'检索增强生成',
 'report-generation':'后台任务','home-lab':'家庭实验室','service-with-cache':'缓存查询',
}

def exhibition(zh=False):
 plates=json.loads((HERE/'plates.json').read_text())
 groups=['All','AWS','Azure','Google Cloud','Data','AI','Infrastructure']
 if len(set(p['id'] for p in plates))!=len(plates):
  raise ValueError('duplicate plate')
 labels={'All':'全部分类','Data':'数据','Infrastructure':'基础设施'} if zh else {'All':'All categories'}
 options=''.join(f'<option value="{k}">{labels.get(k,k)}</option>' for k in groups)
 lang='zh' if zh else 'en'
 tasks={'All':('All tasks','全部任务'),'trace':('Trace a path','追踪路径'),'change':('Change a connection','改动连接'),'failure':('Check a failure','验证故障'),'handoff':('Explain a design','交付方案')}
 task_options=''.join(f'<option value="{k}">{v[zh]}</option>' for k,v in tasks.items())
 search='搜索工程' if zh else 'Find a project'
 category='分类' if zh else 'Category'
 task='任务' if zh else 'Task'
 reset='重置' if zh else 'Reset'
 filters=f'''<div className="iso-filters"><input type="search" aria-label="{search}" placeholder="{search}" /><label aria-label="{category}"><select>{options}</select></label><label aria-label="{task}"><select>{task_options}</select></label><button type="button">{reset}</button><span aria-live="polite">{len(plates)} {'个项目' if zh else 'projects'}</span></div>'''
 download='下载项目' if zh else 'Project'
 rows=[]
 for i,p in enumerate(plates):
  prefix='/assets/plates/'+p['id']
  name=html.escape(ZH_TITLES.get(p['id'],p['title']) if zh else p['title'])
  alt=name+' 架构图' if zh else html.escape(p['alt'],quote=True)
  if p['group'] not in groups[1:]:
   raise ValueError(p['id'])
  assert p['task'] in tasks and p['task']!='All'
  title=html.escape(p['action'][lang]) if 'action' in p else name
  check=f'<p className="iso-check">{html.escape(p["check"][lang])}</p>' if 'check' in p else ''
  paper=canvas_color(ROOT/('docs'+prefix+'.svg'))
  for suffix in ('.png','.isotopo.json'):
   assert (ROOT/('docs'+prefix+suffix)).is_file(),prefix
  change=html.escape(p['change']['zh' if zh else 'en'])
  guide=('/zh' if zh else '')+p['guide']
  edit='复制修改要求' if zh else 'Copy edit'
  rows.append(f'''<div className="iso-print" data-category="{p['group']}" data-task="{p['task']}" data-name="{name} {p['id']}">
<a className="iso-case-art" href="{prefix}.svg" style={{{{ background: "{paper}" }}}}><img src="{prefix}.png" alt="{alt}" loading="{'eager' if i<3 else 'lazy'}" /></a>
<div className="iso-print-caption"><h3><a href="{guide}">{title} ↗</a></h3></div>
<p className="iso-change">{change}</p>{check}
<div className="iso-print-actions"><a href="{prefix}.isotopo.json" download="{p['id']}.isotopo.json">{download} ↓</a><button type="button" data-iso-copy="" aria-label="{edit} · {name}" aria-live="polite">{edit}</button><a href="{guide}">{'相关案例' if zh else 'Guide'} →</a></div>
</div>''')
 if zh:
  return f'''<div className="iso-collection-intro"><h1>架构图库</h1></div>
<p className="iso-instruction">复制修改要求，交给 Agent。<a href="/zh/agent/skill">安装 Skill（可选）↗</a></p>\n{filters}
<div className="iso-print-grid">{"".join(rows)}</div>
<a className="iso-mobile-setup" href="{'/zh' if zh else ''}/agent/skill">{'安装 Skill（可选）' if zh else 'Optional skill setup'} ↗</a>'''
 return f'''<div className="iso-collection-intro"><h1>Architecture gallery</h1></div>
<p className="iso-instruction">Copy an edit for your agent. <a href="/agent/skill">Optional skill setup ↗</a></p>\n{filters}
<div className="iso-print-grid">{"".join(rows)}</div>
<a className="iso-mobile-setup" href="{'/zh' if zh else ''}/agent/skill">{'安装 Skill（可选）' if zh else 'Optional skill setup'} ↗</a>
<div className="iso-collection-intro" id="walkthroughs"><h2>Guided examples</h2><a href="/guides/start-from-gallery">Use a template ↗</a></div>
<div className="iso-gallery-guides" role="group" aria-label="Guided edits"><a href="/guides/agent-isometric-cloud-architecture">Trace an AWS write ↗</a><a href="/guides/claude-code-architecture-diagram#continue-from-a-saved-cloud-diagram">Move a query to a replica ↗</a><a href="/articles/edit-architecture-diagrams-with-ai">Insert a queue ↗</a></div>'''


def generate():
 cases=json.loads((HERE/'catalog.json').read_text())
 assert cases and len({c['id'] for c in cases})==len(cases)
 assert sum(c['featured'] for c in cases)==3
 outputs={}; records=[]
 templates=json.loads(subprocess.check_output(['go','run','./tools/gallery/export'],cwd=ROOT))
 for key,project in templates.items():
  if key.startswith(('cloud/', 'field-notes/', 'solutions/')):
   outputs['docs/assets/'+key+'.isotopo.json']=project
 def card(c,zh=False):
  paper=canvas_color(ROOT/('docs'+c['svg']))
  download=c.get('project',c['template'])
  action=('下载工程' if 'project' in c else '下载模板') if zh else ('Get project' if 'project' in c else 'Get template')
  lang='/zh' if zh else ''
  if zh:
   c={**c,**c['zh']}
  details=lang+c['page']
  agent='交给 Agent' if zh else 'Use with agent'
  view='查看' if zh else 'View'
  id=c['id'];alt=html.escape(c['question'],quote=True)
  return f'''<div className="iso-case" data-case="{id}">
  <a className="iso-case-art" style={{{{ background: "{paper}" }}}} href="{details}" aria-label="{view} {html.escape(c['title'],quote=True)}"><img src="{c['image']}" alt="{alt}" loading="lazy" decoding="async" /></a>
  <div className="iso-case-copy"><h3><a href="{details}">{html.escape(c['title'])}<span aria-hidden="true">↗</span></a></h3><p>{html.escape(c['question'])}</p></div>
  <div className="iso-case-actions"><a href="{download}" download>{action}</a><a href="{lang}/guides/start-from-gallery#{id}">{agent}<span aria-hidden="true"> ↗</span></a></div>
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
description: "Browse editable architecture diagrams. Download a project or ask a coding agent to change one part of the drawing."
mode: "custom"
---

<div className="iso-gallery" data-home-path="/gallery">
'''+exhibition()+'''
<div role="navigation" className="iso-collection-nav" aria-label="Browse architecture cases"><a href="#cloud">Cloud</a><a href="#applications">Applications</a><a href="#data">AI &amp; data</a><a href="/guides/cloud-services">Cloud projects ↗</a></div>
<div className="iso-spotlights" aria-label="Featured architecture examples">
'''
 gallery=intro+'\n'.join(card(c) for c in cases if c['featured'])+'\n</div>\n'
 for cat,(title,description) in CATEGORIES.items():
  gallery+=f'<section id="{cat}" className="iso-collection-section" aria-label="{html.escape(title,quote=True)}"><div className="iso-collection-heading"><h2>{html.escape(title)}</h2><p>{description}</p></div><div className="iso-case-grid">\n'
  section=[c for c in cases if c['category']==cat and not c['featured']]
  section.sort(key=lambda c: not c['image'].startswith('/assets/field-notes/'))
  gallery+='\n'.join(card(c) for c in section)+'\n</div></section>\n'
 gallery+='''<div className="iso-collection-footer"><a href="/guides/animate-a-path">Animate a path ↗</a><a href="/solutions">Compare views ↗</a><a href="/quickstart">Quickstart</a><a href="/agent/SAMPLES">More source files</a><a href="/guides/scene-design">Design a scene</a><a href="/guides/switch-shutdown">Print a rack plan</a><a href="/guides/add-cache-without-reflow">Add a cache</a><a href="/zh/gallery" hrefLang="zh" lang="zh">简体中文</a></div>
</div>

'''
 # Keep structural JSX boundaries separate from Markdown paragraphs.
 gallery=re.sub(r'(</?(?:div|section|article|nav)\b[^>]*>)',r'\n\n\1\n\n',gallery)
 gallery='\n'.join(line.rstrip() for line in gallery.splitlines())+'\n'
 gallery=re.sub(r'\n{3,}', '\n\n', gallery)
 zh_gallery='''---
title: "架构图库"
sidebarTitle: "图库"
description: "按服务商和系统类型查看架构图，下载可在本地继续编辑的项目。"
mode: "custom"
---

<div className="iso-gallery" lang="zh" data-home-path="/zh/gallery">
'''+exhibition(zh=True)+'''
<div className="iso-collection-intro" id="walkthroughs"><h2>跟着案例动手</h2><a href="/zh/guides/start-from-gallery">用 Agent 改模板 ↗</a></div>
<div className="iso-gallery-guides" role="group" aria-label="动手修改"><a href="/zh/guides/agent-isometric-cloud-architecture">追踪 AWS 跨区写入 ↗</a><a href="/zh/guides/claude-code-architecture-diagram">跟着 Claude Code 改图 ↗</a><a href="/zh/articles/edit-architecture-diagrams-with-ai">加入队列 ↗</a></div>
<div className="iso-spotlights" aria-label="精选案例">
'''+ '\n'.join(card(c,zh=True) for c in cases if c['featured'])+'\n</div>\n'
 for category,title in [('cloud','云与部署'),('applications','应用与变更'),('data','AI 与数据')]:
  zh_gallery+=f'<section id="{category}" className="iso-collection-section"><div className="iso-collection-heading"><h2>{title}</h2></div><div className="iso-case-grid">\n'
  zh_gallery+='\n'.join(card(c,zh=True) for c in cases if c['category']==category and not c['featured'])
  zh_gallery+='\n</div></section>\n'
 zh_gallery+='''<div role="navigation" className="iso-collection-footer" aria-label="继续探索"><a href="/zh/guides/animate-a-path">演示请求路径 ↗</a><a href="/zh/solutions">对照两种视图 ↗</a><a href="/zh/guides/studio">在 Studio 中编辑 →</a><a href="/zh/quickstart">快速开始</a><a href="/zh/agent/SAMPLES">更多图源</a><a href="/zh/guides/scene-design">设计场景</a><a href="/zh/guides/switch-shutdown">打印机架图</a><a href="/zh/guides/add-cache-without-reflow">添加缓存</a><a href="/zh/blog">阅读工程博客 →</a><a href="/gallery" hrefLang="en" lang="en">English</a></div>
</div>
'''
 zh_gallery=re.sub(r'(</?(?:div|section|article|nav)\b[^>]*>)',r'\n\n\1\n\n',zh_gallery)
 zh_gallery='\n'.join(line.rstrip() for line in zh_gallery.splitlines())
 outputs['docs/zh/gallery.mdx']=re.sub(r'\n{3,}', '\n\n',zh_gallery).rstrip()+'\n'
 outputs['docs/gallery.mdx']=gallery.rstrip()+"\n"
 guide='''---
title: "Make a gallery template your own"
sidebarTitle: "Use a gallery template"
description: "Pick a complete architecture template, paste a task-specific request into your coding agent, and get an edited diagram plus a saved project. Includes a local Studio path."
---

In the [Gallery](/gallery), use **Copy edit** to send a saved project and a change request to your [coding agent](/agent/skill). For a fresh layout, start with one of the YAML templates below. Paste its request into a chat with access to an empty local folder.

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
 zh_guide='''---
title: "把图库里的模板改成自己的架构图"
sidebarTitle: "使用图库模板"
description: "选择一份完整图源，下载到本地或复制修改要求交给 Agent，在 Studio 里检查保存的工程。"
---

[图库](/zh/gallery)上方的作品附带工程和修改要求。这里的进阶练习从 YAML 模板开始。选一个场景，把对应要求发给[装好绘图 Skill 的 Agent](/zh/agent/skill)。修改的是图上的设计，云资源不会发生变化。

## 手动打开模板

[安装 CLI](/zh/getting-started/01-install)，在下载目录打开终端。以租户隔离为例，先校验、生成预览，再开启本机编辑器。

```bash
isotopo validate tenant-isolation.yaml
isotopo render tenant-isolation.yaml ./out-saas
isotopo serve tenant-isolation.yaml
```

打开终端中显示的本地地址。Studio 会把接受的修改写回打开的文件。如果 Agent 返回的是 `.isotopo.json`，直接打开这份工程才能保留布局状态。[查看保存与恢复](/zh/guides/projects)。

'''
 for c in cases:
  zh_guide+=f'''<span id="{c['id']}" />

## {c['zh']['title']}

{c['zh']['question']} [查看案例](/zh{c['page']}) · [下载模板]({c['template']}) · [英文指令原文](https://raw.githubusercontent.com/NexusFox88/iso-topology/main/docs/assets/gallery/{c['id']}-agent.txt)

```text wrap
用 draw-iso-diagram 下载并读取这份图源
{BASE}{c['template']}
{c['zh']['request']}
保留原文件，检查连线，另存为可编辑工程并导出 SVG。
```

'''
 outputs['docs/zh/guides/start-from-gallery.mdx']=zh_guide.rstrip()+'\n'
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
