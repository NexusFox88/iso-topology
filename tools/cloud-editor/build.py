"""Build shareable browser workspaces using the checked-in editable projects."""
from html import escape
from pathlib import Path
import json
import shutil
import subprocess
from string import Template

root = Path(__file__).resolve().parents[2]
out = root / "dist/playground"
here = Path(__file__).parent
pages = {
    'kubernetes': ('Kubernetes', 'Service and Pods', 'Trace a request from the client through the Service. Rename the Service and compare both views.', 'plates/kubernetes-request', 'service'),
    'aws': ('AWS', 'Two availability zones', 'Rename a service, then use Compare to check both views. Select Save project to download your copy.', 'plates/aws-dual-az', 'api_b'),
    'azure': ('Azure', 'Hub and spoke', 'Trace traffic through the VPN gateway and firewall to the app and data spokes.', 'plates/azure-hub', 'fw'),
    'gcp': ('Google Cloud', 'Regional traffic', 'Follow the global load balancer to the east and west APIs and their regional buckets.', 'plates/gcp-regions', 'api'),
    'network': ('Network', 'Office wiring', 'Follow cable C17 from the access switch to Build 02. Check both ends before moving it.', 'office-network/office-network', 'build'),
}
# Only link to walkthroughs that use the exact same editable file.
walkthroughs = {
    'plates/kubernetes-request': 'examples/kubernetes-architecture#edit-kubernetes-request',
    'plates/aws-dual-az': 'solutions/aws-multi-az',
    'plates/gcp-regions': 'guides/cloud-services#edit-gcp-regions',
    'office-network/office-network': 'solutions/office-network',
}
base = 'https://nexusfox88.github.io/iso-topology/'
for slug, (provider, title, task, asset, selected) in pages.items():
    dest = out / slug
    dest.mkdir(parents=True, exist_ok=True)
    for ext in ['png', 'isotopo.json']:
        shutil.copyfile(root / f'docs/assets/{asset}.{ext}', dest / ('start.' + ext))
    project = json.loads((dest / 'start.isotopo.json').read_bytes())
    request = dict(source=project['source'], previous=project['layout_state'], paired=True)
    previews = subprocess.check_output(
        ['go', 'run', './cmd/isotopo-playground', '--paired-preview'],
        cwd=root, input=json.dumps(request).encode())
    for view, svg in json.loads(previews).items():
        (dest / f'{view}.svg').write_text(svg)
    links = ' '.join(f'<a href="../{key}/">{entry[0]}</a>' for key, entry in pages.items() if key != slug)
    label = 'diagram' if slug == 'network' else 'architecture diagram'
    guide = ''
    if asset in walkthroughs:
        guide = (f' <a id="walkthrough" href="https://iso-topology.beauty/{walkthroughs[asset]}" '
                 'target="_blank" rel="noopener">View the example ↗</a>')
    page = Template((here / 'page.html').read_text()).substitute(
        name=provider, title=escape(title), task=escape(task), guide=guide, links=links, selected=selected,
        canonical=base+slug+'/', slug=slug, label=label)
    (dest / 'index.html').write_text(page)
for filename in ['editor.js','editor.css']:
    shutil.copyfile(here / filename, out / filename)
