// Run after document.fonts.ready. This sampler never assumes a background
// under an image, translucent layer or gradient. Those need separate review.
export function measureWebsite(root) {
  function luminance(rgb) {
    const c = rgb.match(/^rgb\((\d+), (\d+), (\d+)\)$/)
    if (!c) return null
    const [r, g, b] = c.slice(1).map((x) => {
      const t = Number(x) / 255
      return t <= 0.04045 ? t / 12.92 : ((t + 0.055) / 1.055) ** 2.4
    })
    return r * 0.2126 + g * 0.7152 + b * 0.0722
  }
  function ratio(e, paint = 'color') {
    const color = luminance(getComputedStyle(e)[paint])
    if (color === null) return null
    let bg = null
    for (let n = e; n; n = n.parentElement) {
      const s = getComputedStyle(n)
      if (s.opacity !== '1' || s.filter !== 'none') return null
      if (bg === null) {
        if (s.backgroundImage !== 'none') return null
        if (s.backgroundColor === 'rgba(0, 0, 0, 0)') continue
        bg = luminance(s.backgroundColor)
        if (bg === null) return null
      }
    }
    return bg === null
      ? null
      : (Math.max(bg, color) + 0.05) / (Math.min(bg, color) + 0.05)
  }
  const box = root.getBoundingClientRect()
  const nodes = [...root.querySelectorAll('[data-node]')].map((el) => {
    const rect = el.getBoundingClientRect()
    const link = el.matches('a')
    const labels = [...el.querySelectorAll('span,code,strong')]
      .filter(
        (n) => n.textContent.trim() && !n.querySelector('span,code,strong'),
      )
      .map((n) => {
        const r = n.getBoundingClientRect()
        return {
          size: parseFloat(getComputedStyle(n).fontSize),
          minimum: n.tagName === 'CODE' ? 12 : 15,
          contrast: ratio(n),
          rect: [r.left, r.top, r.right, r.bottom],
          clip:
            !r.width ||
            !r.height ||
            r.left < box.left - 1 ||
            r.right > box.right + 1 ||
            n.scrollWidth > n.clientWidth + 1,
        }
      })
    const path = [...root.querySelectorAll('path[data-port]')].find(
      (p) => p.dataset.port === el.dataset.node,
    )
    let port = null
    let strokeContrast
    if (path && getComputedStyle(path.ownerSVGElement).display !== 'none') {
      const style = getComputedStyle(path)
      strokeContrast =
        style.strokeOpacity === '1' ? ratio(path, 'stroke') : null
      const start = path
        .getPointAtLength(0)
        .matrixTransform(path.getScreenCTM())
      const end = path
        .getPointAtLength(path.getTotalLength())
        .matrixTransform(path.getScreenCTM())
      const hub = root.querySelector('.iso-web-hub').getBoundingClientRect()
      const railBox = path.ownerSVGElement.getBoundingClientRect()
      port = Math.max(
        Math.abs(start.x - (link ? railBox.left : railBox.right)),
        Math.abs(start.y - (rect.top + rect.bottom) / 2),
        Math.abs(end.y - (hub.top + hub.bottom) / 2),
        Math.abs(end.x - (link ? hub.left : hub.right)),
      )
    }
    const rail = root.querySelector('.iso-web-rail')
    const expectsPort =
      rail &&
      getComputedStyle(rail).display !== 'none' &&
      !el.classList.contains('iso-web-hub')
    const disconnected =
      !!expectsPort &&
      (!path ||
        !path.getTotalLength() ||
        getComputedStyle(path).display === 'none' ||
        getComputedStyle(path).visibility === 'hidden' ||
        getComputedStyle(path).stroke === 'none' ||
        parseFloat(getComputedStyle(path).strokeWidth) === 0 ||
        getComputedStyle(path).opacity === '0')
    return {
      disconnected,
      strokeContrast,
      id: el.dataset.node,
      link,
      labels,
      port,
      width: rect.width,
      height: rect.height,
      focus:
        !link ||
        !!(
          el.hasAttribute('href') &&
          el.tabIndex >= 0 &&
          !el.closest('[inert]') &&
          getComputedStyle(el).visibility === 'visible'
        ),
    }
  })
  return {
    version: 1,
    width: box.width,
    overflow: root.scrollWidth - root.clientWidth,
    nodes,
  }
}

export function checkDisplay(
  input,
  {
    primary = 15,
    secondary = 12,
    contrast = 4.5,
    hit = 44,
    lineContrast = 3,
    tolerance = 1,
  } = {},
) {
  const issues = []
  const add = (id, field, actual, expected, fix, unknown = false) =>
    issues.push({
      id,
      field,
      actual,
      expected,
      fix,
      status: unknown ? 'unknown' : 'violation',
    })
  if (
    input?.version !== 1 ||
    !Array.isArray(input.nodes) ||
    !input.nodes.length ||
    ![primary, secondary, contrast, hit, lineContrast, tolerance].every(
      (n) => Number.isFinite(n) && n >= 0,
    ) ||
    !Number.isFinite(input.width) ||
    !(input.width > 0) ||
    !Number.isFinite(input.overflow)
  )
    add(
      'page',
      'measurement',
      null,
      'rendered page',
      'Collect the page at the requested width',
      true,
    )
  else {
    if (input.overflow > 0)
      add('page', 'overflow', input.overflow, 0, 'Stack groups at this width')
    const rects = []
    const ids = new Set()
    for (const n of input.nodes) {
      if (
        !n.id ||
        ids.has(n.id) ||
        !n.labels?.length ||
        !Number.isFinite(n.height) ||
        !Number.isFinite(n.width)
      )
        add(
          n.id,
          'measurement',
          null,
          'unique visible node',
          'Check the rendered DOM',
          true,
        )
      ids.add(n.id)
      if (n.disconnected)
        add(n.id, 'port', 'missing', 'visible strand', 'Restore connection')
      if (n.link && n.focus !== true)
        add(n.id, 'focus', n.focus, true, 'Restore native link focus')
      if (n.link && Math.min(n.width, n.height) < hit)
        add(
          n.id,
          'hit',
          Math.min(n.width, n.height),
          hit,
          'Increase link padding',
        )
      if (
        !n.disconnected &&
        n.port != null &&
        (!Number.isFinite(n.strokeContrast) || n.strokeContrast < lineContrast)
      )
        add(
          n.id,
          'lineContrast',
          n.strokeContrast,
          lineContrast,
          'Check the visible stroke against its background',
          !Number.isFinite(n.strokeContrast),
        )
      if (n.port != null && !Number.isFinite(n.port))
        add(n.id, 'port', null, tolerance, 'Measure the visible path', true)
      if (n.port != null && n.port > tolerance)
        add(
          n.id,
          'port',
          n.port,
          tolerance,
          'Align ports to the visible row center',
        )
      for (const l of n.labels ?? []) {
        if (
          !Number.isFinite(l.size) ||
          !Number.isFinite(l.minimum) ||
          !Array.isArray(l.rect) ||
          !l.rect.every(Number.isFinite) ||
          l.rect.length !== 4
        ) {
          add(n.id, 'label', null, 'geometry', 'Measure all text', true)
          continue
        }
        const min = l.minimum === 12 ? secondary : primary
        if (l.size < min)
          add(
            n.id,
            'size',
            l.size,
            min,
            'Increase type size or stack the group',
          )
        if (l.clip) add(n.id, 'clip', true, false, 'Wrap long text')
        if (!Number.isFinite(l.contrast) || l.contrast < contrast)
          add(
            n.id,
            'contrast',
            l.contrast,
            contrast,
            'Check text against its composited background',
            !Number.isFinite(l.contrast),
          )
        const [x, y, r, b] = l.rect
        for (const [other, [x2, y2, r2, b2]] of rects)
          if (
            Math.min(r, r2) - Math.max(x, x2) > 1 &&
            Math.min(b, b2) - Math.max(y, y2) > 1
          )
            add(n.id, 'overlap', other, null, 'Separate label boxes')
        rects.push([n.id, l.rect])
      }
    }
    for (const id of input.required ?? [])
      if (!ids.has(id) && !input.alternatives?.includes(id))
        add(
          id,
          'coverage',
          false,
          true,
          'Provide a visible link to an equivalent reading entry',
        )
  }
  const exit = issues.some((x) => x.status === 'unknown')
    ? 2
    : issues.length
      ? 1
      : 0
  return {
    version: 1,
    status: ['pass', 'violation', 'unknown'][exit],
    width: input?.width,
    exit,
    issues,
  }
}
