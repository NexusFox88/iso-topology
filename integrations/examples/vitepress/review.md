---
layout: page
---

<script setup>
import {shallowRef,ref,onMounted} from 'vue'
import {withBase} from 'vitepress'
import {IsoEditor,IsoDiff} from '@nexusfox88/iso-topology-sdk/vue'
import {practice} from './office'
const host=shallowRef()
const locked=ref(false)
const version=ref('1'), mode=ref(''), problem=ref(''), dirty=ref(false)
const assets=withBase('/renderer/')
onMounted(async()=>{
  try{host.value=await practice(withBase('/'))}catch(e){problem.value=e.message}
})
function changed(event){
  if(event.type==='saved'){
    version.value=event.version
    problem.value=''
  }
}
</script>

<main class="exercise">
<a :href="withBase('/')">Office network</a>
<h1>Review cable C17</h1>
<p>Compare both views, then try a change. This page keeps edits in memory until you reload.</p>
<nav aria-label="Review tools">
<button v-for="label in ['Compare','Edit','Before']" :key="label" type="button" :disabled="!host||dirty||label===mode" @click="mode=label;problem=''">{{label}}</button>
<label v-if="mode==='Edit'"><input type="checkbox" v-model="locked" @change="host.lock($event.target.checked)" /> Simulate a save conflict</label>
</nav>
<output>{{problem||'Revision '+version}}</output>
<IsoDiff v-if="mode==='Compare'" :before="host.before" :after="host.after" :assets="assets" @error="problem=$event"/>
<IsoEditor v-if="mode==='Before'||mode==='Edit'" :document="mode==='Before'?host.before:host.after" :document-id="mode==='Before'?'Baseline':'Office'" :version="mode==='Before'?'0':version" :read-only="mode==='Before'" :assets="assets" :commit="host.save" @guard="dirty=$event" @session="changed" @error="problem=$event"/>
</main>

<style scoped>
.exercise{max-width:1140px;margin:2rem auto;padding:0 4vw}
h1{font-weight:600;font-size:1.65rem;margin:1.5rem 0}
nav{display:flex;align-items:center;flex-wrap:wrap;gap:1rem;margin:1rem 0}
nav button{padding:6px 14px;border:1px solid var(--vp-c-divider)}
button:disabled{opacity:.6}
output{display:block;margin:10px 0}
</style>
