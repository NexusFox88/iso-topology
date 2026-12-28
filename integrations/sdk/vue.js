import { defineComponent, h, onMounted } from 'vue'
import { defineIsoDiagram } from './viewer.js'

export const IsoViewer = defineComponent({
  name: 'IsoViewer',
  props: {
    src: { type: String, required: true },
    assets: { type: String, required: true },
    poster: { type: String, required: true },
    alt: { type: String, required: true },
    projection: String,
    format: { type: String, default: 'project' },
    defer: { type: Boolean, default: true },
  },
  emits: ['update:projection', 'select', 'error', 'rendered'],
  setup(props, { emit }) {
    onMounted(() => defineIsoDiagram())
    return () =>
      h(
        'iso-diagram',
        {
          src: props.src,
          alt: props.alt,
          assets: props.assets,
          format: props.format,
          projection: props.projection,
          defer: props.defer ? '' : undefined,
          onProjectionrequest(e) {
            if (props.projection !== undefined) e.preventDefault()
            emit('update:projection', e.detail.view)
          },
          onSelectionchange: (e) => emit('select', e.detail.id),
          onDiagramerror: (e) => emit('error', e.detail.message),
          onRendered: (e) => emit('rendered', e.detail),
        },
        [
          h('img', {
            src: props.poster,
            alt: props.alt,
            style: { maxWidth: '100%', height: 'auto' },
          }),
        ],
      )
  },
})

import { bindPanel } from './panels.js'
import { onBeforeUnmount, shallowRef, watchEffect } from 'vue'
function panel(kind) {
  return defineComponent({
    name: kind === 'editor' ? 'IsoEditor' : 'IsoDiff',
    props: [
      'before',
      'after',
      'document',
      'version',
      'documentId',
      'engine',
      'assets',
      'projection',
      'commit',
      'readOnly',
      'discard',
    ],
    emits: ['session', 'guard', 'compared', 'step', 'error'],
    setup(props, { emit }) {
      const element = shallowRef(null)
      let controller, stop
      onMounted(() => {
        controller = bindPanel(element.value, kind)
        stop = watchEffect(() =>
          controller.update({
            ...props,
            onGuard: (value) => emit('guard', value),
            notify: (event) => emit('session', event),
            onError: (message) => emit('error', message),
            onCompared: (event) => emit('compared', event),
            onStep: (event) => emit('step', event),
          }),
        )
      })
      onBeforeUnmount(() => {
        stop?.()
        controller?.stop()
      })
      return () => h('iso-' + kind, { ref: element })
    },
  })
}
export const IsoEditor = panel('editor')
export const IsoDiff = panel('diff')
