import {readFile, writeFile} from 'node:fs/promises';
import {templates} from '../playground/templates.js';
for(const [name,file] of [['service','readme-starter'],['cache','service-with-cache']]){
 const target=new URL(`../docs/assets/${file}.yaml`,import.meta.url);
 const source=templates[name].source;
 if(process.argv.includes('--check')){
  if(await readFile(target,'utf8')!==source)throw new Error(`Stale ${name} template: run node tools/gen-playground-docs.mjs`);
 }else await writeFile(target,source);
 console.log(`${name}: documentation download matches editable playground template`);
}
