import sha from 'js-sha256'

// Read local files by exact basename. Only the SVG and compact revision
// metadata leave the picker. No source text is stored in the document.
export function readHandoff(files, file, reference) {
  if (!['plan.svg', 'isometric.svg'].includes(file)) throw Error('Choose a view.')
  const svg = files[file]
  if (!svg) throw Error('Include ' + file + '.')
  const layerId = 'iso-topology/' + file
  const svgSha256 = sha.sha256(svg)
  const project = files['project.isotopo.json']
  const manifest = files['layers.json']
  if (!project || !manifest) return { svg, layerId, svgSha256 }
  const data = JSON.parse(manifest)
  const sourceSha256 = sha.sha256(project)
  const matches = data.frames?.filter(f => f.file === file && f.layerId === layerId)
  if (data.version !== 1 || data.source !== 'project.isotopo.json' ||
      data.sourceSha256 !== sourceSha256 || matches?.length !== 1 ||
      matches[0].sourceSha256 !== sourceSha256 || matches[0].svgSha256 !== svgSha256) {
    throw Error('The files are from different exports. Choose one complete folder.')
  }
  if (!/^[a-zA-Z0-9][a-zA-Z0-9._/-]{0,95}$/.test(reference)) {
    throw Error('Give the project a stable name, such as office-network.')
  }
  const base = files['baseline.isotopo.json']
  return { svg, layerId, svgSha256, reference, sourceSha256, previous: base && sha.sha256(base) }
}
