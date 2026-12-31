import { observePower, motion, rail } from '../energy/power.mjs'
import { observe } from './status.js'

const marks = {
  alarm: ['!', 'Alarm', '#ad2c11'],
  unknown: ['?', 'Unknown', '#4c5361'],
  ok: ['✓', 'OK', '#096450'],
}
export function createPanel(React, drawing) {
  const el = React.createElement
  return function Diagram({ data, width, height, timeRange }) {
    const [now, tick] = React.useState(Date.now)
    React.useEffect(() => {
      const timer = setInterval(() => tick(Date.now()), 1000)
      return () => clearInterval(timer)
    }, [])
    const records = React.useMemo(
      () =>
        observe(
          drawing.nodes,
          data.error || data.errors?.length || data.state === 'Error' ? [] : data.series,
          now,
        ),
      [data, now],
    )
    const power = drawing.lines?.length > 0
    const compact = width < 650
    const layers = [],
      rows = []
    if (power) {
      const end = Number(timeRange?.to)
      const live = typeof timeRange?.raw?.to === 'string' && timeRange.raw.to === 'now'
      const at = live || !Number.isFinite(end) ? now : end
      const frames = data.error || data.errors?.length || data.state === 'Error' ? [] : data.series
      const lines = observePower(drawing.lines, frames, at, {
        deadband: 1,
        since: Number(timeRange?.from) || 0,
      })
      layers.push(el('style', { key: 'motion' }, motion))
      for (const row of lines) {
        rows.push(
          el(
            'p',
            {
              key: row.id,
              style: { display: 'flex', gap: 10, justifyContent: 'space-between', flexWrap: 'wrap' },
            },
            row.label,
            el('b', null, row.value),
          ),
        )
        if (row.direction) {
          const props = rail(row)
          layers.push(
            el('path', {
              key: row.id,
              d: row.d,
              fill: 'none',
              stroke: props.stroke,
              strokeWidth: 7,
              strokeLinecap: 'round',
              strokeDasharray: '9 27',
              className: props.class,
            }),
          )
        }
      }
    }
    for (const { id, state, stamp, stale } of power ? [] : records) {
      const [glyph, title, color] = marks[state]
      const point = drawing.anchor[id]
      if (point)
        layers.push(
          el(
            'g',
            { key: id, transform: 'translate(' + point[0] + ' ' + point[1] + ')' },
            el('circle', { r: 51, fill: color, stroke: 'white', strokeWidth: 7 }),
            el(
              'text',
              { fontSize: 68, fill: 'white', fontWeight: 700, textAnchor: 'middle', y: 23 },
              glyph,
            ),
          ),
        )
      const time =
        stamp === undefined
          ? 'No sample'
          : new Date(stamp).toISOString().slice(0, 19).replace('T', ' ') + ' UTC'
      rows.push(
        el(
          'div',
          {
            key: id,
            style: {
              padding: '6px 0',
              display: 'grid',
              gridTemplateColumns: '26px 1fr auto',
              gap: '2px',
              alignItems: 'center',
              borderBottom: '1px solid #8995a744',
            },
          },
          el(
            'b',
            { style: { background: color, color: 'white', textAlign: 'center', width: 21 } },
            glyph,
          ),
          el('strong', null, drawing.labels[id] || id),
          el('span', null, title),
          el(
            'small',
            { style: { gridColumn: '2 / -1', fontVariantNumeric: 'tabular-nums' } },
            (stale ? 'Stale · ' : '') + time,
          ),
        ),
      )
    }
    return el(
      'div',
      {
        style: {
          height,
          width,
          overflow: 'auto',
          display: compact ? 'block' : 'grid',
          gridTemplateColumns: 'minmax(0,1fr) 245px',
          gap: 12,
          alignItems: 'center',
          padding: 4,
        },
      },
      el(
        'svg',
        {
          viewBox: drawing.box,
          width: '100%',
          role: 'img',
          'aria-label': power
            ? 'Power flow. Directions in the readings.'
            : 'Network status. See device list for sample times.',
          style: { display: 'block' },
        },
        el('image', {
          href: drawing.image,
          x: drawing.x,
          y: drawing.y,
          width: drawing.w,
          height: drawing.h,
        }),
        ...layers,
      ),
      el(
        'div',
        { style: { font: '14px/1.35 system-ui' } },
        el('strong', null, power ? 'Power flow' : 'Device status'),
        el('div', { style: { fontSize: 12, marginTop: 2 } }, 'Samples expire after 60 seconds.'),
        ...rows,
      ),
    )
  }
}
