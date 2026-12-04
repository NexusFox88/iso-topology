import {downloadRuntime, generateAppearance} from './appearance-runtime.js';
let busy=false;
self.onmessage=async({data})=>{
 if(busy)return;busy=true;
 try{
  const program=data.program?new Uint8Array(data.program):await downloadRuntime();
  const result=await generateAppearance(program,data.request);
  self.postMessage({result},[result.glb]);
 }catch(error){self.postMessage({error:String(error?.message||error).slice(0,2048)});}
 finally{self.close();}
};
