// Host-owned ABI adapter. The separately licensed generator is verified before
// execution; no generator implementation is copied into this module.
export const runtimeSHA256 = 'a899888f3be36e9f636aae9c8dd52ff0c703d9c8b361ee88929643bcb9f4d2af';
export const runtimeURL = 'https://raw.githubusercontent.com/wrong-nebula/forma/afa9ca56b33616542f741b6ebda256ad27cc92d1/wasm/forma.wasm';
export const limits = Object.freeze({program:2<<20, recipe:64<<10, result:8<<20, pages:2048, brief:4096});
const encoder = new TextEncoder();
const decoder = new TextDecoder('utf-8',{fatal:true});
export async function digest(bytes) {
 return Array.from(new Uint8Array(await crypto.subtle.digest('SHA-256',bytes)), x=>x.toString(16).padStart(2,'0')).join('');
}
function uleb(n) { const out=[]; do {let v=n%128;n=Math.floor(n/128);out.push(v|(n?128:0));}while(n);return out; }
// Browser engines cannot impose a maximum on a module-defined memory after
// instantiation. Set that maximum in the verified module's memory declaration.
// Instructions, data and all other sections remain byte-identical. Fail closed
// on memory64/shared/multiple/imported memories or an unsupported declaration.
export function boundMemory(bytes, pages=limits.pages) {
 if (!(bytes instanceof Uint8Array) || bytes.length<8 || !Number.isInteger(pages)||pages<1||pages>limits.pages ||
     ![0,97,115,109,1,0,0,0].every((v,i)=>bytes[i]===v)) throw Error('Invalid node appearance runtime.');
 let at=8, found=false;const chunks=[bytes.slice(0,8)];
 const read=(end)=>{let n=0,mul=1;for(let i=0;i<5;i++){if(at>=end)throw Error('Truncated runtime section.');const v=bytes[at++];if(i===4 && v>15)throw Error('Invalid runtime integer.');n+=(v&127)*mul;if(!(v&128))return n;mul*=128;}throw Error('Invalid runtime integer.');};
 while(at<bytes.length){const start=at,id=bytes[at++],size=read(bytes.length),end=at+size;if(end>bytes.length)throw Error('Truncated runtime section.');
  if(id===5){if(found)throw Error('Multiple runtime memories.');found=true;
   if(read(end)!==1)throw Error('Expected one runtime memory.');
   const flags=read(end),initial=read(end);if(flags!==0&&flags!==1)throw Error('Unsupported runtime memory.');
   const maximum=flags===1?read(end):pages;if(at!==end||initial>pages||maximum<initial)throw Error('Invalid runtime memory limit.');
   const payload=[1,1,...uleb(initial),...uleb(Math.min(pages,maximum))];chunks.push(new Uint8Array([5,...uleb(payload.length),...payload]));
  }else chunks.push(bytes.slice(start,end));
  at=end;
 }
 if(!found)throw Error('Runtime memory is missing.');
 const result=new Uint8Array(chunks.reduce((n,c)=>n+c.length,0));let offset=0;for(const c of chunks){result.set(c,offset);offset+=c.length;}return result;
}
export async function downloadRuntime() {
 const response=await fetch(runtimeURL,{credentials:'omit',referrerPolicy:'no-referrer'});
 if(!response.ok||!response.body)throw Error('Could not download the node appearance runtime.');
 const reader=response.body.getReader(),chunks=[];let size=0;
 try{while(true){const {done,value}=await reader.read();if(done)break;size+=value.byteLength;if(size>limits.program)throw Error('Node appearance runtime exceeds its size limit.');chunks.push(value);}}
 catch(error){await reader.cancel().catch(()=>{});throw error;}finally{reader.releaseLock();}
 const bytes=new Uint8Array(size);let offset=0;for(const c of chunks){bytes.set(c,offset);offset+=c.length;}return bytes;
}
function textBytes(value, maximum, required=false) {
 if(typeof value!=='string'||value.length>maximum)throw Error('Invalid node appearance text.');
 const bytes=encoder.encode(value);
 if(bytes.length>maximum||(required&&!bytes.length)||decoder.decode(bytes)!==value)throw Error('Invalid node appearance text.');
 return bytes;
}
// Call only inside a disposable worker. The owning window enforces the deadline
// by terminating that worker, including synchronous guest loops and compilation.
export function validateRequest(request) {
 if(!request||typeof request!=='object')throw Error('Invalid node appearance request.');
 const recipe=textBytes(request.recipe,limits.recipe,true);
 textBytes(request.name??'',256);textBytes(request.brief??'',limits.brief);
 return recipe;
}
export async function generateAppearance(program, request) {
 const recipe=validateRequest(request);
 if(!(program instanceof Uint8Array)||!program.length||program.length>limits.program||await digest(program)!==runtimeSHA256)throw Error('Node appearance runtime integrity check failed.');
 const module=await WebAssembly.compile(boundMemory(program));
 if(WebAssembly.Module.imports(module).length)throw Error('Node appearance runtime requested host access.');
 const {exports:e}=await WebAssembly.instantiate(module,{});
 if(!(e.memory instanceof WebAssembly.Memory))throw Error('Runtime memory is missing.');
 const call=(name,...args)=>{if(typeof e[name]!=='function')throw Error('Incomplete node appearance runtime.');const n=e[name](...args);if(!Number.isInteger(n))throw Error('Invalid node appearance result.');return n>>>0;};
 const readResult=()=>{const p=call('forma_result_ptr'),n=call('forma_result_len'),failed=call('forma_result_is_err');
  if(n>limits.result||p>e.memory.buffer.byteLength||n>e.memory.buffer.byteLength-p)throw Error('Node appearance result exceeds its size limit.');
  const raw=new Uint8Array(e.memory.buffer,p,n);if(failed)throw Error(decoder.decode(raw.slice(0,2048)));return raw.slice();};
 const session=call('forma_session_new'),p=call('forma_alloc',recipe.length);
 if(p>e.memory.buffer.byteLength||recipe.length>e.memory.buffer.byteLength-p)throw Error('Node appearance allocation failed.');
 new Uint8Array(e.memory.buffer,p,recipe.length).set(recipe);
 call('forma_session_eval',session,p,recipe.length,0,1);
 const observed=JSON.parse(decoder.decode(readResult()));if(observed.ok===false)throw Error('Node appearance recipe rejected.');
 if(typeof e.forma_dealloc==='function')e.forma_dealloc(p,recipe.length);
 call('forma_session_export_scene',session);
 const glb=readResult();
 // The Go asset decoder remains authoritative for geometry, material and
 // aggregate resource validation before a result can enter the source document.
 return {glb:glb.buffer,name:request.name??'',recipe:{format:'node-craft-v1',code:request.recipe,runtime_sha256:runtimeSHA256,brief:request.brief??''}};
}
