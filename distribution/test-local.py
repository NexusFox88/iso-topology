#!/usr/bin/env python3
"""Build a real host fixture, pack/install the npm launcher, exercise offline cache and integrity."""
import hashlib,json,os,pathlib,platform,shutil,subprocess,sys,tarfile,tempfile,zipfile
repo=pathlib.Path(__file__).resolve().parent.parent
version=json.loads((repo/'distribution/release.json').read_text(encoding='utf-8'))['version']
system={'Darwin':'darwin','Linux':'linux','Windows':'windows'}[platform.system()]
arch='arm64' if platform.machine().lower() in ('arm64','aarch64') else 'amd64'
with tempfile.TemporaryDirectory(prefix='isotopo-package-test-') as wd:
 root=pathlib.Path(wd);native=root/'native';native.mkdir();suffix='.exe' if system=='windows' else ''
 names=['isotopo'+suffix,'isotopo-mcp'+suffix]
 for name in names:subprocess.run(['go','build','-ldflags=-X main.buildVersion='+version,'-o',str(native/name),'./cmd/'+name.removesuffix('.exe')],cwd=repo,check=True)
 archive=root/f'isotopo_{version}_{system}_{arch}.{("zip" if system=="windows" else "tar.gz")}'
 if system=='windows':
  with zipfile.ZipFile(archive,'w') as f:
   for name in names:f.write(native/name,name)
 else:
  with tarfile.open(archive,'w:gz') as f:
   for name in names:f.add(native/name,name)
 sha=lambda file:hashlib.sha256(file.read_bytes()).hexdigest()
 if system!='windows':
  mock=root/'mock-bin';mock.mkdir();checks=root/'checksums.txt';checks.write_text(sha(archive)+'  '+archive.name+'\n')
  curl=mock/'curl'
  curl.write_text('#!/bin/sh\nwhile [ "$#" -gt 0 ]; do case "$1" in -o) output="$2"; shift 2;; https:*) url="$1"; shift;; *) shift;; esac; done\ncase "$url" in */checksums.txt) cp "'+str(checks)+'" "$output";; *) cp "'+str(archive)+'" "$output";; esac\n')
  curl.chmod(0o755);native_install=root/'native install';test_env={**os.environ,'PATH':str(mock)+os.pathsep+os.environ['PATH']}
  install=['sh',str(repo/'scripts/install.sh'),'--dir',str(native_install),'--version',version]
  subprocess.run(install,env=test_env,check=True)
  subprocess.run([str(native_install/'isotopo'),'doctor'],check=True)
  subprocess.run(install,env=test_env,check=True) # upgrade/reinstall into same directory
  before=sha(native_install/'isotopo');checks.write_text('0'*64+'  '+archive.name+'\n')
  result=subprocess.run(install,env=test_env,capture_output=True,text=True)
  assert result.returncode!=0 and sha(native_install/'isotopo')==before
  print('PASS: native clean install, path with spaces, reinstall, checksum rejection without altering existing install')
 package=root/'package';shutil.copytree(repo/'distribution/npm',package)
 meta={'version':version,'platforms':{f'{system}-{arch}':{'asset':archive.name,'sha256':sha(archive),'binaries':{name:sha(native/name) for name in names}}}}
 (package/'release.json').write_text(json.dumps(meta));shutil.copy(repo/'LICENSE',package/'LICENSE')
 npm='npm.cmd' if system=='windows' else 'npm'
 packed=json.loads(subprocess.check_output([npm,'pack','--json','--ignore-scripts'],cwd=package,text=True))[0]['filename']
 prefix=root/'installed';subprocess.run([npm,'install','--prefix',str(prefix),'--ignore-scripts','--no-audit','--no-fund',str(package/packed)],check=True)
 pkg=json.loads((package/'package.json').read_text(encoding='utf-8'))['name'];installed=prefix/'node_modules'/pkg
 # Only the test process replaces fetch; production has no URL/mirror bypass.
 loader=root/'fixture.cjs';loader.write_text("global.fetch=async()=>({ok:true,arrayBuffer:async()=>require('node:fs').readFileSync("+json.dumps(str(archive))+ ")});")
 env={**os.environ,'ISOTOPO_CACHE_DIR':str(root/'cache'),'NODE_OPTIONS':'--require '+json.dumps(str(loader))}
 cli=['node',str(installed/'bin/isotopo.cjs')];mcp=['node',str(installed/'bin/isotopo-mcp.cjs')]
 subprocess.run([sys.executable,str(repo/'distribution/smoke.py'),'--cli',*cli,'--mcp',*mcp,'--version',version],env=env,check=True)
 # Exercise npm's executable inference, not just the known launcher file. Registry
 # consumers use npx <package>; a package with two unmatched bin names fails here.
 npx='npx.cmd' if system=='windows' else 'npx'
 subprocess.run([sys.executable,str(repo/'distribution/smoke.py'),'--cli-json',json.dumps([npx,'--yes','--package=file:'+str(package/packed),'isotopo']),'--mcp-json',json.dumps([npx,'--yes','file:'+str(package/packed)]),'--version',version],env={**env,'npm_config_cache':str(root/'npm-cache')},check=True)
 loader.write_text("global.fetch=async()=>{throw new Error('offline')};")
 subprocess.run([*cli,'doctor'],env=env,check=True) # Verified cache must work offline.
 binary=root/'cache'/version/f'{system}-{arch}'/names[0];binary.write_text('corrupted')
 result=subprocess.run([*cli,'version'],env=env,capture_output=True,text=True);assert result.returncode!=0 and not result.stdout
 # Corrupt archive must never execute even with valid cached sibling.
 loader.write_text("global.fetch=async()=>({ok:true,arrayBuffer:async()=>Buffer.from('invalid')});")
 result=subprocess.run([*cli,'version'],env=env,capture_output=True,text=True);assert result.returncode!=0 and 'checksum mismatch' in result.stderr
 print('PASS: npm tarball install, cached offline operation, corrupt cache rejection, corrupt download rejection')
