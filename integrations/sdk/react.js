'use client'
import { createElement as h, useRef, useEffect } from 'react'
import { defineIsoDiagram } from './viewer.js'

export function IsoViewer({
  src,
  assets,
  alt,
  poster,
  projection,
  format = 'project',
  defer = true,
  onProjectionChange,
  onSelect,
  onError,
  onRendered,
}) {
  const ref = useRef(null)
  useEffect(() => {
    const element = ref.current
    const events = {
      projectionrequest(e) {
        if (projection !== undefined) e.preventDefault()
        onProjectionChange?.(e.detail.view)
      },
      selectionchange: (e) => onSelect?.(e.detail.id),
      diagramerror: (e) => onError?.(e.detail.message),
      rendered: (e) => onRendered?.(e.detail),
    }
    for (const [name, fn] of Object.entries(events)) element.addEventListener(name, fn)
    defineIsoDiagram()
    return () => {
      for (const [name, fn] of Object.entries(events)) element.removeEventListener(name, fn)
    }
  }, [projection, onProjectionChange, onSelect, onError, onRendered])
  return h(
    'iso-diagram',
    { ref, src, alt, assets, format, projection, defer: defer ? '' : undefined },
    h('img', { src: poster, alt, style: { maxWidth: '100%', height: 'auto' } }),
  )
}

import { bindPanel } from './panels.js'

function panel(kind) {
  return function DiagramPanel(props) {
    const element = useRef(null)
    const controller = useRef(null)
    useEffect(() => {
      const adapter = bindPanel(element.current, kind)
      controller.current = adapter
      return () => adapter.stop()
    }, [])
    useEffect(() => {
      controller.current.update(props)
    })
    return h('iso-' + kind, { ref: element, className: props.className, style: props.style })
  }
}

export const IsoEditor = panel('editor')
export const IsoDiff = panel('diff')
