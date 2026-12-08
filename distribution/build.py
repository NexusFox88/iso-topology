#!/usr/bin/env python3
"""Package the exact GoReleaser archives into npm and MCPB artifacts."""
import argparse, hashlib, json, pathlib, shutil, subprocess, tarfile, zipfile
p=argparse.ArgumentParser();p.add_argument('--archives',type=pathlib.Path,required=True);p.add_argument('--output',type=pathlib.Path,required=True);a=p.parse_args()
root=pathlib.Path(__file__).resolve().parent.parent
config=json.loads((root/'distribution/release.json').read_text(encoding='utf-8'));version=config['version']
metadata=json.loads((root/'distribution/mcpb/server.template.json').read_text(encoding='utf-8'))
out=a.output.resolve();out.mkdir(parents=True,exist_ok=True)
def sha(data): return hashlib.sha256(data).hexdigest()
checks={line.split()[1]:line.split()[0] for line in (a.archives/'checksums.txt').read_text(encoding='utf-8').splitlines()}
manifest={'version':version,'platforms':{}}
bundle=out/'mcpb';bundle.mkdir(exist_ok=True)
shutil.copy(root/'distribution/mcpb/launcher.cjs',bundle/'launcher.cjs')
shutil.copy(root/'LICENSE',bundle/'LICENSE');shutil.copytree(root/'LICENSES',bundle/'LICENSES',dirs_exist_ok=True)
for system in ['darwin','linux','windows']:
 for arch in ['amd64','arm64']:
  ext='zip' if system=='windows' else 'tar.gz';name=f'isotopo_{version}_{system}_{arch}.{ext}'
  file=a.archives/name;data=file.read_bytes();assert sha(data)==checks[name],name
  names=[x+('.exe' if system=='windows' else '') for x in ['isotopo','isotopo-mcp']]
  if ext=='zip':
   with zipfile.ZipFile(file) as z: binaries={n:z.read(n) for n in names}
  else:
   with tarfile.open(file) as z: binaries={n:z.extractfile(n).read() for n in names}
  manifest['platforms'][f'{system}-{arch}']={'asset':name,'sha256':sha(data),'binaries':{n:sha(d) for n,d in binaries.items()}}
  target=bundle/'bin'/f'{system}-{arch}'/names[1];target.parent.mkdir(parents=True,exist_ok=True);target.write_bytes(binaries[names[1]]);target.chmod(0o755)
(bundle/'manifest.json').write_text(json.dumps({
 'manifest_version':'0.3','name':'iso-topology','display_name':'iso-topology','version':version,
 'description':metadata['description'],
 'author':{'name':'iso-topology contributors'},'license':'Apache-2.0',
 'repository':{'type':'git','url':'https://github.com/NexusFox88/iso-topology'},
 'server':{'type':'node','entry_point':'launcher.cjs','mcp_config':{'command':'node','args':['${__dirname}/launcher.cjs']}},
 'compatibility':{'platforms':['darwin','linux','win32'],'runtimes':{'node':'>=18'}}},indent=2)+'\n')
(bundle/'provenance.json').write_text(json.dumps(manifest,indent=2)+'\n')
artifact=out/f'iso-topology-mcp-{version}.mcpb'
with zipfile.ZipFile(artifact,'w',zipfile.ZIP_DEFLATED) as z:
 for f in sorted(bundle.rglob('*')):
  if f.is_file(): z.write(f,str(f.relative_to(bundle)))
metadata['version']=version;metadata['packages']=[
 {'registryType':'mcpb','identifier':f'https://github.com/NexusFox88/iso-topology/releases/download/v{version}/{artifact.name}','fileSha256':sha(artifact.read_bytes()),'transport':{'type':'stdio'}},
 {'registryType':'npm','registryBaseUrl':'https://registry.npmjs.org','identifier':config['npmName'],'version':version,'runtimeHint':'npx','runtimeArguments':[{'type':'named','name':'--yes'}],'transport':{'type':'stdio'}}]
(out/'server.json').write_text(json.dumps(metadata,indent=2)+'\n')
(out/'mcp-config.json').write_text(json.dumps({'mcpServers':{'isotopo':{'command':'npx','args':['--yes',config['npmName']+'@'+version]}}},indent=2)+'\n')
(out/'distribution.json').write_text(json.dumps(manifest,indent=2)+'\n')
(out/'mcpb-checksums.txt').write_text(f'{sha(artifact.read_bytes())}  {artifact.name}\n')
npm=out/'npm';shutil.copytree(root/'distribution/npm',npm,dirs_exist_ok=True)
(npm/'release.json').write_text(json.dumps(manifest,indent=2)+'\n')
shutil.copy(root/'LICENSE',npm/'LICENSE');shutil.copytree(root/'LICENSES',npm/'LICENSES',dirs_exist_ok=True)
package=json.loads((npm/'package.json').read_text(encoding='utf-8'));assert package['version']==version and package['name']==config['npmName']
assert package['mcpName']==metadata['name']
# npx infers the executable from the unscoped package name when several bins exist.
assert package['bin'][package['name'].split('/')[-1]]=='bin/isotopo-mcp.cjs'
packed=json.loads(subprocess.check_output(['npm','pack','--json','--ignore-scripts'],cwd=npm,text=True))[0]['filename']
tarball=out/f'iso-topology-{version}.tgz';shutil.move(npm/packed,tarball)
(out/'npm-checksums.txt').write_text(f'{sha(tarball.read_bytes())}  {tarball.name}\n')
for name in ['install.sh','install.ps1']: shutil.copy(root/'scripts'/name,out/name)
print(out)
