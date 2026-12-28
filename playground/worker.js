importScripts('wasm_exec.js');

// The build pins every request to the bytes of both engines. Unbuilt files
// use normal HTTP caching so a local rebuild cannot reuse an older binary.
const build = 'development';
async function start(name) {
  const go = new Go();
  const compressed = typeof DecompressionStream === 'function';
  const path = name + (compressed ? '.wasm.gz' : '.wasm');
  const pinned = build !== 'development';
  const stage = (label) => postMessage({stage:label, at:performance.timeOrigin + performance.now()});
  stage(name === 'engine' ? 'Loading advanced layout' : 'Downloading engine');
  const response = await fetch(pinned ? path+'?v='+build : path, {cache:pinned?'force-cache':'default'});
  if (!response.ok) throw new Error('Could not download the drawing engine.');
  const input = await response.arrayBuffer();
  stage('Preparing engine');
  // Some hosts already decode .gz responses through Content-Encoding.
  const bytes = compressed && new Uint8Array(input)[0] === 0x1f
    ? await new Response(new Blob([input]).stream().pipeThrough(new DecompressionStream('gzip'))).arrayBuffer()
    : input;
  stage('Starting WebAssembly');
  const {instance} = await WebAssembly.instantiate(bytes, go.importObject);
  const previous = globalThis.isotopoPlayground;
  const running = go.run(instance);
  if (typeof globalThis.isotopoPlayground !== 'function' || previous === globalThis.isotopoPlayground) {
    await Promise.race([running, Promise.resolve()]);
    throw new Error('The rendering engine failed to start.');
  }
  running.catch(error => postMessage({fatal:String(error)}));
  stage('Engine ready');
}

let active = start('lite');
const fail = error => postMessage({fatal:String(error)});
active.then(() => postMessage({ready:true}), fail);
let advanced;
onmessage = async ({data}) => {
  const invoke = () => JSON.parse(globalThis.isotopoPlayground(JSON.stringify(data.request)));
  try {
    await active;
    let result = invoke();
    if (result.needsFullEngine) {
      // Several edits may arrive while loading. Replay the original request,
      // including its layout state. The UI accepts only the current revision.
      active = advanced ??= start('engine');
      await active;
      result = invoke();
      if (result.needsFullEngine) throw new Error('Advanced layout unavailable.');
    }
    postMessage({id:data.id, result});
  } catch (error) { fail(error); }
};
