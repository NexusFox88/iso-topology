import assert from 'node:assert/strict';
import {readFile} from 'node:fs/promises';
import {Worker} from 'node:worker_threads';
import {boundMemory,digest,generateAppearance,runtimeSHA256,limits} from '../playground/appearance-runtime.js';
import {generateNodeAppearance} from '../playground/appearance-client.js';
import {parseAppearanceDesign,appearanceDesignRequest} from '../playground/appearance-design.js';
const design={name:'KV bridge',recipe:{format:'node-craft-v1',runtime_sha256:runtimeSHA256,code:'box(1, 2, 3)',brief:'Two compute islands'}};
assert.deepEqual(parseAppearanceDesign(JSON.stringify(design)),{name:'KV bridge',recipe:'box(1, 2, 3)',brief:'Two compute islands'});
for(const value of [null,{}, {...design,recipe:{...design.recipe,runtime_sha256:'other'}}, {...design,recipe:{...design.recipe,code:'x'.repeat(limits.recipe+1)}}])assert.throws(()=>parseAppearanceDesign(JSON.stringify(value)));
assert.throws(()=>parseAppearanceDesign('x'.repeat(128*1024+1)));
assert.throws(()=>parseAppearanceDesign('not json'));
const agentRequest=appearanceDesignRequest({node:'kv',label:'KV cache',brief:'Shared memory',source:'nodes: {}'});
assert.ok(agentRequest.includes(runtimeSHA256)&&agentRequest.includes('nodes: {}')&&agentRequest.includes('Shared memory'));
assert.throws(()=>appearanceDesignRequest({node:'kv',brief:'',source:'nodes: {}'}));
const nativeContract=await readFile(new URL('../internal/nodecraft/runtime.go',import.meta.url),'utf8');
assert.equal(nativeContract.match(/const RuntimeSHA256 = "([^"]+)"/)[1],runtimeSHA256);
assert.equal(Number(nativeContract.match(/const MemoryPages = (\d+)/)[1]),limits.pages);
const head=[0,97,115,109,1,0,0,0];
const memoryModule=(declaration)=>new Uint8Array([...head,5,declaration.length,...declaration,7,10,1,6,109,101,109,111,114,121,2,0]);
for(const declaration of [[1,0,1],[1,1,1,4]]){
 const patched=boundMemory(memoryModule(declaration),2);
 const {instance}=await WebAssembly.instantiate(patched,{});
 assert.equal(instance.exports.memory.grow(1),1);
 assert.throws(()=>instance.exports.memory.grow(1),RangeError);
}
// Preserve an upstream maximum that is stricter than our own cap.
const strict=await WebAssembly.instantiate(boundMemory(memoryModule([1,1,1,1]),2));
assert.throws(()=>strict.instance.exports.memory.grow(1),RangeError);
for(const declaration of [[2,0,1,0,1],[1,2,1,2],[1,4,1],[1,0,3],[1,1,2,1],[1,0,1,0]])assert.throws(()=>boundMemory(memoryModule(declaration),2));
for(const bytes of [new Uint8Array(),new Uint8Array(head),new Uint8Array([...head,5,100,1]),new Uint8Array([...head,5,128,128,128,128,16])])assert.throws(()=>boundMemory(bytes));
await assert.rejects(generateAppearance(new Uint8Array([0]),{recipe:'x'}),/integrity/);
for(const request of [{recipe:''},{recipe:'x'.repeat(limits.recipe+1)},{recipe:'\ud800'},{recipe:'x',brief:'汉'.repeat(2000)},{recipe:'x',name:'汉'.repeat(100)}])await assert.rejects(generateAppearance(new Uint8Array([0]),request),/text/);
await assert.rejects(generateNodeAppearance({recipe:'x'},{program:new ArrayBuffer(limits.program+1)}),/runtime/);
await assert.rejects(generateNodeAppearance({recipe:'x'.repeat(limits.recipe+1)}),/text/);
class DeadWorker {
 static instances=[];
 constructor(){this.dead=false;DeadWorker.instances.push(this);}
 postMessage(){}
 terminate(){this.dead=true;}
}
const a=new AbortController(),b=new AbortController();
const first=generateNodeAppearance({recipe:'a'},{signal:a.signal,WorkerClass:DeadWorker});
const second=generateNodeAppearance({recipe:'b'},{signal:b.signal,WorkerClass:DeadWorker});
const rejectedFirst=assert.rejects(first,{name:'AbortError'}),rejectedSecond=assert.rejects(second,{name:'AbortError'});
await assert.rejects(generateNodeAppearance({recipe:'third'},{WorkerClass:DeadWorker}),/Two/);
a.abort();b.abort();await Promise.all([rejectedFirst,rejectedSecond]);
assert.ok(DeadWorker.instances.every(w=>w.dead));
await assert.rejects(generateNodeAppearance({recipe:'x'},{WorkerClass:DeadWorker,timeout:5}),/exceeded/);
assert.ok(DeadWorker.instances.at(-1).dead);
class BrokenWorker {constructor(){throw Error('worker unavailable');}}
await assert.rejects(generateNodeAppearance({recipe:'x'},{WorkerClass:BrokenWorker}),/unavailable/);
class InvalidWorker extends DeadWorker {postMessage(){queueMicrotask(()=>this.onmessage({data:{result:{glb:'invalid'}}}));}}
await assert.rejects(generateNodeAppearance({recipe:'x'},{WorkerClass:InvalidWorker}),/Invalid/);
// Exercise cancellation against a real busy isolated worker, not an idle mock.
class BusyWorker {
 constructor(){this.inner=new Worker('while(true){}',{eval:true});}
 postMessage(){}
 terminate(){this.inner.terminate();}
}
await assert.rejects(generateNodeAppearance({recipe:'x'},{WorkerClass:BusyWorker,timeout:50}),/exceeded/);
// Adapter uses the actual browser worker entry, with Node transport shims only.
class ActualWorker {
 constructor(url){
  const code=`const {parentPort}=await import('node:worker_threads');globalThis.self={postMessage:(data,transfer)=>parentPort.postMessage(data,transfer),close:()=>parentPort.close()};await import(${JSON.stringify(url.href)});parentPort.on('message',data=>self.onmessage({data}));`;
  this.inner=new Worker(new URL('data:text/javascript,'+encodeURIComponent(code)));
  this.inner.on('message',data=>this.onmessage?.({data}));this.inner.on('error',e=>this.onerror?.(e));
 }
 postMessage(data){this.inner.postMessage(data);}
 terminate(){this.inner.terminate();}
}
if(process.env.ISOTOPO_NODE_RUNTIME){
 const program=new Uint8Array(await readFile(process.env.ISOTOPO_NODE_RUNTIME));
 assert.equal(await digest(program),runtimeSHA256);
 const bounded=await WebAssembly.instantiate(boundMemory(program),{});
 assert.throws(()=>bounded.instance.exports.memory.grow(limits.pages),RangeError);
 assert.equal(await digest(program),runtimeSHA256,'host modified original verified bytes');
 const catalog=await readFile(new URL('../internal/nodecraft/catalog_generated.go',import.meta.url),'utf8');
 for(const name of ['gateway','accelerator','vector-index']){
  const recipe=await readFile(new URL(`../internal/nodecraft/presets/${name}.pipe`,import.meta.url),'utf8');
  const result=await generateNodeAppearance({recipe,name,brief:'Browser-generated geometry'},{program:program.buffer,WorkerClass:ActualWorker});
  const line=catalog.split('\n').find(line=>line.includes(`"${name}":`));
  const expected=line.match(/SHA256: "([a-f0-9]+)"/)[1];
  assert.equal(await digest(result.glb),expected,`${name}: native/browser geometry mismatch`);
  assert.equal(result.recipe.code,recipe);assert.equal(result.recipe.runtime_sha256,runtimeSHA256);
 }
 const customHashes=new Set();
 for(const name of ['prefill-blades','decode-lanes','prefix-pages','kv-fabric']){
  const recipe=await readFile(new URL(`../development/visual-benchmarks/data-ai/recipes/${name}.pipe`,import.meta.url),'utf8');
  const built=await generateNodeAppearance({recipe,name},{program:program.buffer,WorkerClass:ActualWorker});
  customHashes.add(await digest(built.glb));
  if(name==='kv-fabric'){
   const changed=recipe.replace('box(4, 2.7, 0.15','box(5, 2.7, 0.15');
   assert.notEqual(changed,recipe);
   const revised=await generateNodeAppearance({recipe:changed,name},{program:program.buffer,WorkerClass:ActualWorker});
   assert.notEqual(await digest(revised.glb),await digest(built.glb),'changed geometry recipe returned a fixed model');
  }
 }
 assert.equal(customHashes.size,4,'architecture-specific recipes collapsed to one fixed appearance');
 await assert.rejects(generateNodeAppearance({recipe:'not_a_model()'},{program:program.buffer,WorkerClass:ActualWorker}));
 const recipe=await readFile(new URL('../internal/nodecraft/presets/service.pipe',import.meta.url),'utf8');
 const recovered=await generateNodeAppearance({recipe},{program:program.buffer,WorkerClass:ActualWorker});
 assert.ok(recovered.glb.byteLength>0);
 console.log('Actual runtime: three native/browser geometry hashes match; four custom architectures and geometry revision differ; fresh generation after failure passed.');
}else console.log('Actual-runtime gate skipped: set ISOTOPO_NODE_RUNTIME to the pinned program.');
console.log('Browser appearance memory, input, cancellation, deadline, quota and worker isolation checks passed.');
