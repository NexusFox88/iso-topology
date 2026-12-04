import {readFile, writeFile} from 'node:fs/promises';
import {templates} from '../playground/templates.js';
const target=new URL('../docs/assets/readme-starter.yaml',import.meta.url);
const source=templates.service.source;
if(process.argv.includes('--check')){
 if(await readFile(target,'utf8')!==source)throw new Error('Stale README template: run node tools/gen-playground-docs.mjs');
 console.log('README download matches the editable playground starter');
}else{
 await writeFile(target,source);
 console.log('Generated docs/assets/readme-starter.yaml');
}
