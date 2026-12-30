// Publisher for local, trusted project files. Builds immutable snapshots,
// then changes one relative pointer. The old snapshot stays usable.
import { createHash } from 'node:crypto'
import {
  readFileSync,
  writeFileSync,
  existsSync,
  mkdirSync,
  realpathSync,
  renameSync,
  symlinkSync,
  readlinkSync,
  unlinkSync,
  rmSync,
  mkdtempSync,
  cpSync,
  lstatSync,
  readdirSync,
} from 'node:fs'
import { resolve, dirname, relative, join, isAbsolute, sep } from 'node:path'
import { resolveBrand, brandStyle } from './website-brand.js'
import { compileWebsite, renderWebsite } from './website.js'
import { checkFacts } from './website-facts.js'
import {
  graphFromOutline,
  hubPorts,
  capabilityGraph,
} from './website-topology.js'
import { renderTopology } from './website-projection.js'
const sha = (bytes) => createHash('sha256').update(bytes).digest('hex')
const json = (obj) => JSON.stringify(obj, null, 2) + '\n'
const safeName = (k) =>
  typeof k === 'string' && /^[a-zA-Z0-9][a-zA-Z0-9._-]{0,96}$/.test(k)
const inside = (base, path) => {
  if (
    typeof path !== 'string' ||
    !path ||
    isAbsolute(path) ||
    /[:\\\0]/.test(path) ||
    path.split('/').includes('..')
  )
    throw Error('Invalid resource path ' + path)
  const file = resolve(base, path)
  if (
    !file.startsWith(base + sep) ||
    (existsSync(file) && !realpathSync(file).startsWith(base + sep))
  )
    throw Error('Outside resource root ' + path)
  return file
}
const xml = (s) =>
  String(s).replace(
    /[<>&"]/g,
    (x) => ({ '<': '&lt;', '>': '&gt;', '&': '&amp;', '"': '&quot;' })[x],
  )
const apiFiles = [
  'website.js',
  'website.css',
  'website-facts.js',
  'website-brand.js',
  'website-topology.js',
  'website-projection.js',
  'website-layout.js',
  'website-build.js',
  'package.json',
]
const here = (name) => readFileSync(new URL('./' + name, import.meta.url))
const compiler = () => sha(apiFiles.map((f) => sha(here(f))).join(':'))
function listing(root) {
  const files = {}
  function walk(dir) {
    for (const name of readdirSync(dir).sort()) {
      const path = join(dir, name),
        st = lstatSync(path)
      if (st.isSymbolicLink()) throw Error('Unexpected link in snapshot')
      if (st.isDirectory()) walk(path)
      else
        files[relative(root, path).split(sep).join('/')] = sha(
          readFileSync(path),
        )
    }
  }
  walk(root)
  return files
}
// Windows cannot rename a directory link over an existing directory link.
// A plain file also lets an unprivileged Windows user switch releases. Resolve
// the pointer once, then read and copy from that immutable release throughout.
function resolveSnapshot(root, entry) {
  const version = entry.isFile()
    ? readFileSync(root, 'utf8')
    : entry.isSymbolicLink()
      ? readlinkSync(root)
      : null
  if (!version || !/^[a-f0-9]{64}$/.test(version))
    throw Error('Invalid current snapshot')
  const directory = join(dirname(root), version)
  if (!lstatSync(directory).isDirectory())
    throw Error('Invalid snapshot directory')
  const manifest = verifyDirectory(directory)
  if (sha(json(manifest)) !== version) throw Error('Modified manifest')
  return { version, directory, manifest }
}

export function verifySite(root) {
  const entry = lstatSync(root)
  return entry.isDirectory()
    ? verifyDirectory(root)
    : resolveSnapshot(root, entry).manifest
}

function verifyDirectory(root) {
  const manifest = JSON.parse(readFileSync(join(root, 'manifest.json')))
  const files = listing(realpathSync(root))
  delete files['manifest.json']
  if (
    manifest.version !== 1 ||
    json(files) !== json(manifest.files) ||
    !Object.keys(files).length
  )
    throw Error('Incomplete or modified website snapshot')
  return manifest
}
function image(bytes, name) {
  const source = bytes.toString()
  if (
    !/^\s*(?:<!--[\s\S]*?-->\s*)*<svg[\s>]/i.test(source) ||
    /<(?:script|foreignObject|style|!DOCTYPE|!ENTITY|animate\w*|set)\b|\son[a-z]+\s*=|(?:href|src)\s*=\s*["'](?!#)|url\(\s*[^#]/i.test(
      source,
    )
  )
    throw Error('Expected self-contained SVG ' + name)
  return bytes.toString('base64')
}
function prepare(root, config, s) {
  const deps = { compiler: compiler() }
  const input = (file, optional = false) => {
    const path = inside(root, file)
    if (optional && !existsSync(path)) {
      deps[file] = 'missing'
      return null
    }
    const bytes = readFileSync(path)
    deps[file] = sha(bytes)
    return bytes
  }
  const load = (path) => JSON.parse(input(path))
  if (!Object.hasOwn(config.brands, s.brand))
    throw Error('Unknown brand ' + s.brand)
  const pack = load(config.brands[s.brand]),
    outline = load(s.outline),
    spec = load(s.bindings),
    project = input(s.project)
  if (JSON.parse(project).version !== 1) throw Error('Unsupported project')
  const reading = input(s.reading),
    original = input(s.original)
  const map = compileWebsite(outline, spec),
    graph = graphFromOutline(outline, map, s.stages)
  const resources = Object.create(null),
    fonts = Object.create(null),
    warnings = []
  const audit = s.facts ? checkFacts({ ...load(s.facts), map }) : null
  if (audit && audit.exit !== 0)
    throw Error('Website facts ' + audit.status + ' for ' + s.id)
  const anchors = [...reading.toString().matchAll(/<li data-node="([^"]+)"/g)]
  if (
    anchors.length !== outline.nodes.length ||
    anchors.some(
      ([_, id], i) =>
        id !==
        xml(outline.nodes[i].id)
          .replaceAll("'", '&#39;')
          .replaceAll('&quot;', '&#34;'),
    )
  )
    throw Error('Stale reading page for ' + s.id)
  if (s.integrity) {
    for (const file of [s.project, s.reading, s.outline, s.original]) {
      if (s.integrity[file] !== deps[file]) throw Error('Stale input ' + file)
    }
  }
  const assets = { ...config.assets, ...s.assets }
  for (const n of outline.nodes) {
    if (!Object.hasOwn(assets, n.id)) continue
    const entry = assets[n.id],
      raw = input(entry.file, !entry.required)
    if (raw)
      resources[n.id] = {
        data: 'data:image/svg+xml;base64,' + image(raw, entry.file),
        project: entry.project === true,
        mono: entry.mono === true,
      }
    else warnings.push('Using text for ' + n.id)
  }
  for (const [family, file] of Object.entries(config.fonts ?? {})) {
    const bytes = input(file, true)
    if (!bytes) {
      warnings.push('Using fallback for ' + family)
      continue
    }
    if (!/^[\w -]+$/.test(family) || bytes.toString('ascii', 0, 4) !== 'wOF2')
      throw Error('Invalid local font ' + family)
    fonts[family] = bytes
  }
  const key = sha(
    json({
      s,
      deps,
      fonts: config.fonts,
      assets: Object.fromEntries(
        outline.nodes.map((n) => [n.id, assets[n.id]]),
      ),
    }),
  )
  return {
    key,
    deps,
    warnings,
    emit(dir) {
      mkdirSync(dir, { recursive: true })
      const save = (name, content) => writeFileSync(join(dir, name), content)
      if (audit) save('facts.json', json(audit))
      save('ports.json', json(hubPorts(capabilityGraph(map))))
      save('view.json', json(map))
      save('graph.json', json(graph))
      save('outline.json', json(outline))
      save('bindings.json', json(spec))
      save('project.isotopo.json', project)
      save('topology.svg', original)
      mkdirSync(join(dir, 'reading'))
      save(
        'reading/index.html',
        reading
          .toString()
          .replace(
            /<li data-node="([^"]+)"/g,
            (_, id) => '<li id="node-' + id + '" data-node="' + id + '"',
          ),
      )
      let css = here('website.css').toString()
      for (const [family, font] of Object.entries(fonts)) {
        const name = sha(font) + '.woff2'
        save(name, font)
        css +=
          '@font-face{font-family:"' +
          family +
          '";font-display:swap;font-weight:100 900;src:url(' +
          name +
          ')}'
      }
      save('website.css', css)
      for (const mode of ['light', 'dark']) {
        const resolveTokens = (node) =>
          resolveBrand(pack, mode, {
            scene: s.tokens,
            variables: s.variables,
            node,
          })
        const brand = resolveTokens(),
          nodes = Object.fromEntries(
            Object.entries(s.nodes ?? {}).map(([id, v]) => {
              if (!outline.nodes.some((n) => n.id === id))
                throw Error('Unknown override ' + id)
              return [id, resolveTokens(v)]
            }),
          )
        const icons = Object.fromEntries(
          Object.entries(resources).map(([id, icon]) => {
            if (!icon.mono) return [id, icon]
            const svg = Buffer.from(icon.data.split(',')[1], 'base64')
              .toString()
              .replaceAll('currentColor', (nodes[id] ?? brand).tokens.quiet)
            return [
              id,
              {
                ...icon,
                data:
                  'data:image/svg+xml;base64,' +
                  Buffer.from(svg).toString('base64'),
              },
            ]
          }),
        )
        const style = brandStyle(brand)
        const data = {
          brand,
          icons,
          nodes,
          style,
          labels: s.labels,
          title: s.title,
        }
        save(mode + '.json', json(data))
        for (const view of ['plan', 'iso']) {
          const { svg, layout } = renderTopology(graph, { ...data, mode: view })
          save(mode + '-' + view + '.svg', svg)
          save(mode + '-' + view + '.json', json(layout))
          if (layout.issues.length)
            warnings.push(view + ' needs review. See reading/index.html')
        }
        const clone = structuredClone(map)
        for (const n of [...clone.items, ...clone.clients, clone.hub]) {
          if (!icons[n.id]) delete n.icon
          else {
            const fn = sha(icons[n.id].data) + '.svg'
            save(fn, Buffer.from(icons[n.id].data.split(',')[1], 'base64'))
            n.icon = '/' + fn
          }
        }
        for (const n of clone.items)
          n.href = '/reading/index.html#node-' + encodeURIComponent(n.id)
        const html = renderWebsite(clone)
          .replaceAll('href="/', 'href="./')
          .replaceAll('src="/', 'src="./')
        const vars = Object.entries(style)
          .map(([k, v]) => k + ':' + v)
          .join(';')
        const selectors = Object.entries(nodes)
          .map(([id, { tokens: n }]) => {
            const name = Array.from(
              id,
              (c) => '\\' + c.codePointAt(0).toString(16) + ' ',
            ).join('')
            return (
              '.iso-web [data-node="' +
              name +
              '"]{color:' +
              n.ink +
              ';--iw-muted:' +
              n.quiet +
              ';--iw-active:' +
              n.signal +
              ';font-weight:' +
              n.weight +
              '}'
            )
          })
          .join('')
        save(
          mode + '.html',
          '<!doctype html><meta charset="utf-8"><meta name="viewport" content="width=device-width"><title>' +
            xml(s.title ?? s.id) +
            '</title><link rel="stylesheet" href="website.css"><style>body{' +
            vars +
            ';font:var(--iso-size) var(--iso-font);background:var(--iso-paper);color:var(--iso-ink);max-width:72rem;margin:auto;padding:4vw}a{color:var(--iso-signal)} nav{display:flex;gap:20px;flex-wrap:wrap} .iso-web{font:var(--iso-weight) var(--iso-size)/1.45 var(--iso-font)}.iso-web ul{column-gap:var(--iso-gap)}.iso-web .iso-web-rail{stroke-width:var(--iso-stroke)}a:focus-visible{outline:2px solid var(--iso-focus)}' +
            selectors +
            '</style><h1>' +
            xml(s.title ?? s.id) +
            '</h1><nav><a href="' +
            mode +
            '-iso.svg">Isometric</a><a href="' +
            mode +
            '-plan.svg">Plan</a><a href="reading/index.html">Read connections</a><a href="project.isotopo.json" download>Project</a></nav>' +
            html,
        )
      }
      save(
        'index.html',
        '<!doctype html><meta charset="utf-8"><title>Views</title><a href="dark.html">Dark</a> · <a href="light.html">Light</a>',
      )
    },
  }
}
export function buildSite(file, output, { only, onStage } = {}) {
  const base = realpathSync(dirname(resolve(file))),
    config = JSON.parse(readFileSync(file))
  if (config.version !== 1 || !config.scenes?.length)
    throw Error('Expected project v1')
  const ids = config.scenes.map((s) => s.id)
  if (
    ids.some((k) =>
      ['index.html', 'manifest.json', '__proto__'].includes(k?.toLowerCase()),
    )
  )
    throw Error('Reserved scene name')
  if (
    !ids.every(safeName) ||
    new Set(ids.map((k) => k.toLowerCase())).size !== ids.length ||
    (only && !ids.includes(only))
  )
    throw Error('Invalid or duplicate scene')
  const root = resolve(output),
    current = join(root, 'current')
  mkdirSync(root, { recursive: true })
  const entry = lstatSync(current, { throwIfNoEntry: false })
  const snapshot = entry && resolveSnapshot(current, entry)
  const previous = snapshot?.manifest
  if (
    only &&
    previous &&
    Object.keys(previous.scenes).some((id) => !ids.includes(id))
  )
    throw Error('Removed scenes need a full build')
  if (only && !previous && ids.length > 1)
    throw Error('Build all scenes before updating a single scene')
  const stage = mkdtempSync(join(root, '.build-')),
    pending = stage + '.link'
  const scenes = {},
    rebuilt = []
  try {
    for (const s of config.scenes) {
      const target = join(stage, s.id),
        old = previous?.scenes[s.id]
      const plan = prepare(base, config, s)
      if (plan.key === old?.key) {
        cpSync(join(snapshot.directory, s.id), target, { recursive: true })
        scenes[s.id] = old
      } else {
        if (only && only !== s.id)
          throw Error('Other scene changed, run a full build: ' + s.id)
        plan.emit(target)
        scenes[s.id] = {
          key: plan.key,
          dependencies: plan.deps,
          warnings: plan.warnings,
        }
        rebuilt.push(s.id)
      }
      onStage?.(s.id)
    }
    writeFileSync(
      join(stage, 'index.html'),
      '<!doctype html><title>Projects</title>' +
        ids
          .map((id) => '<p><a href="' + id + '/index.html">' + id + '</a></p>')
          .join(''),
    )
    const manifest = { version: 1, scenes, files: listing(stage) }
    writeFileSync(join(stage, 'manifest.json'), json(manifest))
    verifySite(stage)
    const version = sha(json(manifest)),
      directory = join(root, version)
    if (!existsSync(directory)) renameSync(stage, directory)
    else if (
      lstatSync(directory).isSymbolicLink() ||
      sha(json(verifySite(directory))) !== version
    )
      throw Error('Invalid prior release')
    // Verify the immutable snapshot first and leave an identical pointer alone.
    if (snapshot?.version !== version) {
      if (process.platform === 'win32' || entry?.isFile())
        writeFileSync(pending, version, { flag: 'wx' })
      else symlinkSync(version, pending, 'dir')
      renameSync(pending, current)
    }
    return {
      version,
      previous: previous ? sha(json(previous)) : null,
      rebuilt,
      scenes,
    }
  } finally {
    rmSync(stage, { recursive: true, force: true })
    if (lstatSync(pending, { throwIfNoEntry: false })) unlinkSync(pending)
  }
}
