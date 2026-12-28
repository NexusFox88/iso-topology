// A material changes only paint. Saved layout, size, ports and authored bends survive.
import { readFile } from 'node:fs/promises'
import { parseDocument, parse } from 'yaml'
import { projectFields } from '../sdk/project.js'

export const materials = ['glass', 'block', 'blueprint', 'paper', 'rack']
const tones = {
  glass: ['#06152B', '#ADDCFF', '#91F5D0', '#FFC383', '#EBF8FF', 2],
  block: ['#FFF7DB', '#769EFF', '#44DDB8', '#FF7039', '#17131F', 7],
  blueprint: ['#0B335D', '#88C9FF', '#82F3FB', '#FFCE6F', '#E0F2FF', 3],
  paper: ['#F4EEE1', '#4D6485', '#187878', '#AD4A17', '#403721', 3],
}
export async function paint(input, name) {
  if (!materials.includes(name)) throw Error('Choose a known material.')
  if (name === 'rack') return input
  const { value, replace } = projectFields(input)
  const doc = parseDocument(value.source)
  if (doc.errors.length) throw doc.errors[0]
  const parts = ['nodes', 'scene', 'parts']
  const links = ['nodes', 'scene', 'connectors']
  const paper =
    name === 'paper'
      ? parse(await readFile(new URL('../../themes/handdrawn-paper.yaml', import.meta.url), 'utf8'))
          .theme.roles
      : null
  const [bg, a, b, hot, ink, width] = tones[name]
  doc.setIn(['canvas', 'background'], bg)
  if (name === 'blueprint' || paper) {
    doc.setIn(['canvas', 'grid'], 'iso')
    doc.setIn(['canvas', 'gridColor'], paper ? '#DFD6C3' : '#1C4A77')
    doc.setIn(['canvas', 'gridStep'], 48)
  }
  doc.getIn(parts).items.forEach((node, i) => {
    const id = node.get('id')
    const tint = id === 'build' ? hot : id.endsWith('_b') ? b : id.endsWith('_a') ? a : ink
    const text = { ...node.getIn(['style', 'text']).toJSON(), color: ink }
    let style
    if (paper) {
      const role = paper[id === 'build' ? 'hero' : id.endsWith('_a') ? 'tray' : 'chip']
      style = { ...role, text: { ...text, color: role.text.color }, stroke: { color: tint, width } }
    } else if (name === 'block') {
      style = {
        text,
        palette: { top: tint === ink ? '#FFFFFF' : tint, left: '#1F1830', right: '#FFFDE8' },
        stroke: { color: ink, width },
        effects: { cornerRadius: 0 },
      }
    } else if (name === 'blueprint') {
      style = {
        text: { ...text, color: tint },
        stroke: { color: tint, width },
        palette: { top: '#114274', left: '#0A2D52', right: '#103966' },
      }
    } else {
      style = {
        text,
        stroke: { color: tint, width },
        palette: { top: '#203853', left: '#132B49', right: '#375878' },
        effects: { cornerRadius: 14, faceSplit: true, opacity: 0.85 },
        faces: {
          top: {
            fill: {
              kind: 'linearGradient',
              projected: true,
              angle: 32,
              stops: [
                { offset: 0, color: '#102C47' },
                { offset: 1, color: tint === hot ? '#813C21' : tint === b ? '#16615C' : '#28528C' },
              ],
            },
          },
        },
      }
    }
    doc.setIn([...parts, i, 'style'], style)
  })
  doc.getIn(links).items.forEach((edge, i) => {
    const active = edge.get('to').startsWith('build.')
    const tint = active
      ? hot
      : edge.get('to').includes('_b.') || edge.get('from').includes('_b.')
        ? b
        : a
    const stroke = {
      width: active ? 10 : name === 'block' ? 8 : 5,
      color: name === 'block' && !active ? ink : tint,
    }
    if (name === 'blueprint' && !active) stroke.dash = '14 6'
    doc.setIn([...links, i, 'stroke'], stroke)
    if (active) {
      doc.setIn([...links, i, 'labelBg'], name === 'block' ? ink : hot)
      doc.setIn([...links, i, 'labelColor'], name === 'block' || paper ? '#FFFFFF' : '#192439')
    }
  })
  return replace({ source: doc.toString({ lineWidth: 0 }) })
}
