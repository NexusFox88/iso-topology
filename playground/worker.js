importScripts('wasm_exec.js');
const ready=(async()=>{
 const go=new Go();
 const compressed=typeof DecompressionStream==='function';
 const response=await fetch(compressed?'engine.wasm.gz':'engine.wasm');
 if(!response.ok)throw new Error('Could not download the drawing engine.');
 const bytes=compressed?await new Response(response.body.pipeThrough(new DecompressionStream('gzip'))).arrayBuffer():await response.arrayBuffer();
 const {instance}=await WebAssembly.instantiate(bytes,go.importObject);
 go.run(instance).catch(error=>postMessage({fatal:String(error)}));
 postMessage({ready:true});
})();
ready.catch(error=>postMessage({fatal:String(error)}));
onmessage=async({data})=>{
 try{await ready;const result=JSON.parse(globalThis.isotopoPlayground(JSON.stringify(data.request)));postMessage({id:data.id,result});}
 catch(error){postMessage({id:data.id,result:{error:String(error)}});}
};
