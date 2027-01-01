#!/usr/bin/env python3
"""Keep maintained documentation on the public domain.

Historical evaluation evidence is immutable and is not a current entry point.
Active media tracks live outside that evidence directory and are checked here.
"""
import json
from pathlib import Path
from zipfile import ZipFile
import re
from site_assets import URL, index, source
root = Path(__file__).resolve().parent.parent
docs = {*root.glob('README*.md'), *root.joinpath('docs').rglob('*'), root/'distribution/sync.py'}
entries = [root/name for name in (
    'llms.txt', 'llms-install.md', 'studio/studio.html', 'playground/index.html',
    'scripts/install.sh', 'scripts/install.ps1', 'distribution/mcpb/build.py',
    'distribution/mcpb/server.template.json', 'distribution/npm/README.md',
    'distribution/npm/package.json', 'tools/skill-distribution/README.md',
)]
entries.extend(root.glob('distribution/npm/bin/*.cjs'))
entries.extend(root.glob('skills/**/*.md'))
legacy = re.compile(r'iso-topology\.mintlify\.(?:site|app)\b', re.I)
editor = re.compile(r'nexusfox88\.github\.io', re.I)
# The optional browser exercises have their own deployed smoke tests.
# Static downloads must match the public allowlist and the checked-in file.
files = index()
for key in files:
    source(key, files)
download = re.compile(re.escape(URL) + r'([0-9a-f]{64}/[A-Za-z0-9._-]+)(?=[)"\s\']|$)')
pinned = re.compile(r'(?:raw\.githubusercontent\.com/|github\.com/|cdn\.jsdelivr\.net/gh/)NexusFox88/iso-topology(?:/(?:blob/|tree/|commit/)?|@)[a-f0-9]{7,40}\b', re.I)
exercises = {
    'agent-isometric-cloud-architecture': ('aws', '/assets/aws-agent/before.isotopo.json'),
    'open-source-architecture-diagram-tools': ('replica', '/assets/read-routing/primary.isotopo.json'),
}
allowed = {root/'docs/llms-full.txt': []}
failures = []
config = json.loads((root / "docs/docs.json").read_text(encoding="utf-8"))


def nav_pages(nodes):
    for node in nodes:
        if isinstance(node, str):
            yield node
        else:
            yield from nav_pages(node["pages"])


# Each article has a matching edition. The directory, sidebar and language
# switch must agree even when an article is moved between collections.
for language in config["navigation"]["languages"]:
    prefix = "" if language["language"] == "en" else "zh/"
    other = "zh/" if not prefix else ""
    tabs = [list(nav_pages(tab["groups"])) for tab in language["tabs"]]
    routes = [route for tab in tabs for route in tab]
    if len(set(routes)) != len(routes):
        failures.append(f"Multiple navigation entries for the same page in {prefix or 'en'}")
    for section, folder in [("blog", "articles"), ("integrations", "integrations")]:
        entry = prefix + section
        directory = (root / "docs" / (entry + ".mdx")).read_text(encoding="utf-8")
        links = set(re.findall(r'href="/([^"#]+)"', directory))
        tab = next((pages for pages in tabs if pages[0] == entry), [])
        if not tab:
            failures.append(f"{entry} must be the first page of a top-level tab")
        for path in (root / "docs" / prefix / folder).glob("*.md*"):
            route = prefix + folder + "/" + path.stem
            if route not in links or route not in tab:
                failures.append(f"{route} missing from {entry} directory or navigation")
            if section == "integrations":
                # Mintlify can omit <track> at runtime. The video must carry
                # the same two sources for home-workflow.js to restore them.
                for clip in re.findall(r'<video\b.*?</video>', path.read_text(encoding="utf-8"), re.S):
                    video = clip.split('>', 1)[0]
                    tracks = re.findall(r'<track\b[^>]+>', clip)
                    if not tracks:
                        continue
                    for code in ("en", "zh"):
                        urls = [m[1] for tag in tracks if f'srcLang="{code}"' in tag
                                if (m := re.search(r'\bsrc="([^"]+)"', tag))]
                        if len(urls) != 1 or f'data-caption-{code}="{urls[0]}"' not in video:
                            failures.append(f"{route} needs a matching {code} caption fallback")
                    if f'data-caption-default="{prefix.strip("/") or "en"}"' not in video:
                        failures.append(f"{route} needs a default caption matching the page language")
            if section == "blog":
                alternate = other + "articles/" + path.stem
                post = path.read_text(encoding="utf-8")
                if not (root / "docs" / (alternate + path.suffix)).is_file() or f'href="/{entry}"' not in post:
                    failures.append(f"{route} needs its {entry} link and matching edition {alternate}")

# Mintlify does not serve archives, captions or Mermaid source directly. Keep short
# download URLs working as new content-addressed versions are published.
redirects = config["redirects"]
# Retain public aliases for old links, but send new readers directly to the file.
asset_aliases = {r["source"]: r["destination"] for r in redirects if r["source"].startswith("/assets/")}
asset_link = re.compile(r"""(?:\]\(|(?:href|src)=["'])(?:https://iso-topology\.beauty)?(/assets/[^)"'?#\s]+)""")
for diagram in (root / "docs/assets/articles").rglob("*.mmd"):
    if diagram.relative_to(root).as_posix() not in files.values():
        failures.append(f"{diagram.name} needs a public Mermaid download")
for key, local in files.items():
    if not local.startswith("docs/assets/") or not local.endswith((".zip", ".vtt", ".mmd")):
        continue
    path = local.removeprefix("docs")
    targets = [r["destination"] for r in redirects if r["source"] == path]
    if targets != [URL + key]:
        failures.append(f"{path} needs exactly one redirect to {URL + key}")


walkthroughs = {
    **{f'guides/{slug}': pair for slug, pair in exercises.items()},
    'articles/edit-architecture-diagrams-with-ai': ('queue', '/assets/articles/queue-edit/before.isotopo.json'),
    'articles/switch-migration-wiring-diagram': ('store', '/assets/solutions/store-current.isotopo.json'),
    'examples/langchain-sql-agent': ('sql', '/assets/field-notes/langchain-sql-agent.isotopo.json'),
    'examples/langchain-multi-agent': ('team', '/assets/field-notes/langchain-multi-agent.isotopo.json'),
}
for slug, (example, fallback) in walkthroughs.items():
    url = f'https://nexusfox88.github.io/iso-topology/?example={example}'
    allowed[root/'docs/llms-full.txt'].append(url)
    for prefix in (('',) if example == 'store' else ('', 'zh')):
        guide = root/'docs'/prefix/f'{slug}.md'
        allowed[guide] = [url]
        text = guide.read_text(encoding='utf-8')
        if text.count(f']({url})') != 1 or f']({fallback})' not in text or not (root/'docs'/fallback.lstrip('/')).is_file():
            failures.append(f'{guide.relative_to(root)} needs its exercise and project fallback')

# Keep the walkthrough and its editable evidence together in both READMEs.
# The browser exercises are optional and have separate smoke tests.
site = 'https://iso-topology.beauty'
cases = {
    **{f'guides/{slug}': f'docs{fallback}' for slug, (_, fallback) in exercises.items()},
    'solutions/office-network': 'docs/assets/office-network/office-network.isotopo.json',
    'solutions/data-center-network': 'docs/assets/solutions/fabric.isotopo.json',
    'guides/claude-code-architecture-diagram': 'docs/assets/claude-code/start.isotopo.json',
    'articles/edit-architecture-diagrams-with-ai': 'docs/assets/articles/queue-edit/after.isotopo.json',
    'examples/custom-logos': 'docs/assets/kite/kite.isotopo.json',
}
# A second project can share a tutorial but have a different starting state.
starts = {
    'guides/agent-isometric-cloud-architecture': ('md', '/assets/plates/aws-dual-az.isotopo.json'),
    'guides/claude-code-architecture-diagram': ('mdx', '/assets/read-routing/studio.isotopo.json'),
    'articles/edit-architecture-diagrams-with-ai': ('md', '/assets/articles/queue-edit/before.isotopo.json'),
}
gallery = (root/'docs/gallery.mdx').read_text(encoding='utf-8')
skill_readme = (root/'tools/skill-distribution/README.md').read_text(encoding='utf-8')
for slug, (suffix, project) in starts.items():
    if f']({site}{project})' not in skill_readme or f']({site}/{slug}' not in skill_readme:
        failures.append(f'Skill distribution needs the exercise and starting project for {slug}')
    if not re.search(r'href="/' + re.escape(slug) + r'(?:#[^"]+)?"', gallery):
        failures.append(f'Gallery needs a link to {slug}')
    for prefix in ('', 'zh/'):
        tutorial = root/'docs'/f'{prefix}{slug}.{suffix}'
        skill = (root/'docs'/prefix/'agent/skill.mdx').read_text(encoding='utf-8')
        if f']({project})' not in tutorial.read_text(encoding='utf-8') or not (root/'docs'/project[1:]).is_file():
            failures.append(f'{tutorial.name} needs the starting file {project}')
        if f']({project})' not in skill or f'](/{prefix}{slug}' not in skill:
            failures.append(f'{prefix}agent/skill needs the exercise and project for {slug}')

with ZipFile(root/'docs/assets/labs/reviewer-v2.zip') as kit:
    for folder, asset in [('reads', 'read-routing/studio'), ('queue', 'articles/queue-edit/before')]:
        if kit.read(f'{folder}/start.isotopo.json') != (root/f'docs/assets/{asset}.isotopo.json').read_bytes():
            failures.append(f'{folder} reviewer exercise differs from the published project')

readme_examples = {name for name, _ in exercises.values()} | {"queue"}
for readme in (root/'README.md', root/'README.zh-CN.md'):
    prefix = 'zh/' if readme.name == 'README.zh-CN.md' else ''
    text = readme.read_text(encoding='utf-8')
    for slug, project in cases.items():
        url = f'{site}/{prefix}{slug}'
        page = root/'docs'/prefix/slug
        if f']({url})' not in text or not any(page.with_suffix(ext).is_file() for ext in ('.md', '.mdx')):
            failures.append(f'{readme.name} needs a working case link to {url}')
        if f']({project})' not in text or not (root/project).is_file():
            failures.append(f'{readme.name} needs the editable project {project}')
    for _, project in starts.values():
        if f'](docs{project})' not in text:
            failures.append(f'{readme.name} needs the starting project {project}')
    for example in sorted(readme_examples):
        url = f'https://nexusfox88.github.io/iso-topology/?example={example}'
        if text.count(f']({url})') != 1:
            failures.append(f'{readme.name} needs exactly one {example} exercise link')
        allowed.setdefault(readme, []).append(url)

    for slug in ('kubernetes', 'network', 'aws', 'azure', 'gcp'):
        url = f'https://nexusfox88.github.io/iso-topology/{slug}/'
        if slug == 'aws':
            if prefix:
                url += '?lang=zh'
            case = f'{prefix}solutions/aws-multi-az'
            guide = root / f'docs/{case}.mdx'
            project = '/assets/plates/aws-dual-az.isotopo.json'
            for target in (f'{site}/{case}', 'docs' + project):
                if f']({target})' not in text:
                    failures.append(f'{readme.name} missing AWS example entry {target}')
            body = guide.read_text(encoding='utf-8')
            if body.count(f'href="{url}"') != 1 or f'href="{project}" download=' not in body:
                failures.append(f'{guide} needs the matching editor and project')
            allowed[guide] = [url]
            allowed[root/'docs/llms-full.txt'].append(url)
        if text.count(f']({url})') != 1:
            failures.append(f'{readme.name} needs exactly one {slug} editor link')
        allowed.setdefault(readme, []).append(url)

# The first edit starts from the exact same four-node project everywhere.
trial = 'https://nexusfox88.github.io/iso-topology/?example=replica'
for prefix, readme in [('', 'README.md'), ('zh/', 'README.zh-CN.md')]:
    for page in [root/readme, root/'docs'/prefix/'index.mdx', root/'docs'/prefix/'quickstart.mdx']:
        target = f']({trial})' if page.name == 'quickstart.mdx' else f'href="{trial}"'
        content = page.read_text()
        if page == root/readme and target not in content.split('\n## ', 1)[0]:
            failures.append(f'{readme} needs the shared first edit in its introduction')
        if content.count(target) != 1:
            failures.append(f'{page.name} needs one direct trial entry')
        allowed.setdefault(page, []).append(trial)

# The service map and its two downloads are built together in the Pages job.
service_base = 'https://nexusfox88.github.io/iso-topology/service-map'
service_pages = {root/'docs/llms-full.txt': []}
for prefix, suffix in [('', '/'), ('zh/', '/zh.html')]:
    page = root / f'docs/{prefix}guides/website-map.mdx'
    url = service_base + suffix
    links = [url, service_base + '/service.isotopo.json', service_base + '.zip']
    content = page.read_text(encoding='utf-8')
    if f'src="{url}"' not in content or any(f']({link})' not in content for link in links):
        failures.append(f'{page} needs the live map and both downloads')
    allowed[page] = links
    allowed[root/'docs/llms-full.txt'].extend(links)
    service_pages[page] = [url]
    service_pages[root/'docs/llms-full.txt'].append(url)

# Only allow the published comparison matching each exercise.
lab = 'https://nexusfox88.github.io/claude-code-architecture-diagrams/'
for prefix, readme in [('', 'README.md'), ('zh/', 'README.zh-CN.md')]:
    pages = {
        root/readme: '',
        root/f'docs/{prefix}guides/claude-code-architecture-diagram.mdx': '',
        root/f'docs/{prefix}guides/preserve-diagram-layout.md': '',
        root/f'docs/{prefix}guides/agent-isometric-cloud-architecture.md': '#aws',
        root/f'docs/{prefix}articles/edit-architecture-diagrams-with-ai.md': '#office',
        root/f'docs/{prefix}examples/langchain-sql-agent.md': '#sql',
    }
    for page, fragment in pages.items():
        link = lab + fragment
        if f']({link})' not in page.read_text(encoding='utf-8'):
            failures.append(f'{page} needs the matching exercise {link}')
        allowed.setdefault(page, []).append(link)
        if page.parent != root:
            allowed[root/'docs/llms-full.txt'].append(link)

for path in sorted(docs.union(entries)):
    if not path.is_file() or path.suffix not in {'.md', '.mdx', '.txt', '.json', '.html', '.js', '.css', '.vtt', '.xml', '.py', '.ps1', '.sh', '.cjs'}:
        continue
    if path.is_relative_to(root/'docs/assets/evidence'):
        continue
    for n, line in enumerate(path.read_text(encoding='utf-8').splitlines(), 1):
        if path.suffix in {'.md', '.mdx', '.html'} and '/assets/' in line:
            for link in asset_link.findall(line):
                if link in asset_aliases:
                    failures.append(f'{path.relative_to(root)}:{n} link directly to {asset_aliases[link]}')
        for url in allowed.get(path, ()):
            line = line.replace(f']({url})', ']()')
            if url == trial or '/iso-topology/aws/' in url:
                line = line.replace(f'href="{url}"', '')
        if path in service_pages:
            for url in service_pages[path]:
                line = line.replace(f'src="{url}"', '')
            if line == f'curl -fL {service_base}.zip -o service-map.zip':
                continue
        if path == root/'docs/home-carousel.js':
            line = line.replace("a.href = 'https://nexusfox88.github.io/iso-topology/' + slug + '/';", '')
        line = download.sub(lambda m: '' if m[1] in files else m[0], line)
        if pinned.search(line) or URL in line or legacy.search(line) or (editor.search(line) and path in docs):
            failures.append(f'{path.relative_to(root)}:{n}')
if failures:
    raise SystemExit('Invalid documentation entry points:\n'+'\n'.join(failures))
print('README case links, editable projects and documentation hosts checked.')
