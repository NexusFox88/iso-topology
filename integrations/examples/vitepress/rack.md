<script setup>
import {ref} from 'vue'
import {withBase} from 'vitepress'
import {IsoViewer} from '@nexusfox88/iso-topology-sdk/vue'
const projection=ref('iso')
const selected=ref('')
</script>

# Inspect the rack view

Select Build 02 to see which device serves it. Switch views to check the same connection from above.

<IsoViewer v-model:projection="projection" @select="selected=$event"
  :src="withBase('/office-network.isotopo.json')" :assets="withBase('/renderer/')"
  :poster="withBase('/office-network.svg')" alt="C17 connects Access B to Build 02" />

<output>{{ projection }} {{ selected }}</output>

[Back to the wiring plan](./index.md)

[Review the change](./review.md)
