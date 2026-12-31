import { observePower, rail, motion } from './power.mjs'
export function defineCard(drawing, tag = 'iso-energy') {
  const ns = 'http://www.w3.org/2000/svg'
  if (customElements.get(tag)) return
  customElements.define(
    tag,
    class extends HTMLElement {
      constructor() {
        super()
        const root = this.attachShadow({ mode: 'open' })
        root.innerHTML = `<style>${motion}:host{display:block;font:15px/1.45 system-ui}section{padding:14px 16px 18px}svg{display:block;width:100%;background:#f7f9fc}p{display:flex;justify-content:space-between;gap:12px;border-bottom:1px solid #8797a853;padding:10px 0;margin:0;flex-wrap:wrap}b{font-variant-numeric:tabular-nums}</style><ha-card><svg role="img" aria-label="Power flow. Directions and readings below."><image/><g/></svg><section></section></ha-card>`
        const svg = root.querySelector('svg')
        svg.setAttribute('viewBox', drawing.box)
        const image = root.querySelector('image')
        for (const [k, v] of Object.entries({
          x: drawing.x,
          y: drawing.y,
          width: drawing.w,
          height: drawing.h,
          href: drawing.image,
        }))
          image.setAttribute(k, v)
      }
      setConfig(config) {
        if (
          !config?.sensors ||
          drawing.lines.some((l) => !/^sensor\.[a-z0-9_]+$/.test(config.sensors[l.id] || ''))
        )
          throw Error('Assign a sensor entity for each edge.')
        // Never show measurements from the previous entity mapping.
        this.config = { sensors: { ...config.sensors } }
        this.samples = []
        this.update()
      }
      set hass(h) {
        this.samples = drawing.lines.map(({ id }) => {
          const s = h.states?.[this.config?.sensors?.[id]]
          return [
            id,
            Date.parse(s?.last_updated),
            typeof s?.state === 'string' && s.state.trim() ? Number(s.state) : null,
            s?.attributes?.unit_of_measurement,
          ]
        })
        this.update()
      }
      connectedCallback() {
        this.update()
        this.timer = setInterval(() => this.update(), 5000)
      }
      disconnectedCallback() {
        clearInterval(this.timer)
      }
      getCardSize() {
        return 7
      }
      update() {
        const data = {
          fields: ['edge', 'time', 'power', 'unit'].map((name, i) => ({
            name,
            values: (this.samples || []).map((r) => r[i]),
          })),
        }
        const rows = observePower(drawing.lines, [data], Date.now(), { age: 120000, deadband: 1 })
        const signature = JSON.stringify(rows)
        if (signature === this.signature) return
        this.signature = signature
        const list = this.shadowRoot.querySelector('section'),
          layer = this.shadowRoot.querySelector('g')
        list.replaceChildren()
        layer.replaceChildren()
        for (const row of rows) {
          const p = document.createElement('p'),
            b = document.createElement('b')
          p.textContent = row.label
          b.textContent = row.value
          p.append(b)
          list.append(p)
          if (!row.direction) continue
          const path = document.createElementNS(ns, 'path')
          for (const [name, value] of Object.entries(rail(row))) path.setAttribute(name, value)
          layer.append(path)
        }
      }
    },
  )
}
