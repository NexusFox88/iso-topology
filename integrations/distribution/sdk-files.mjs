// The npm tarball and the standalone kit must contain the same public files.
export function verifyPackedFiles(manifest, files) {
  const expected = new Set([...manifest.files, 'README.md', 'package.json'])
  const allowed = /^(?:[a-z-]+\.(?:js|d\.ts)|website\.css|LICENSE|package\.json|protocol\.schema\.json|README\.md)$/
  for (const { path } of files) {
    if (!expected.delete(path) || !allowed.test(path))
      throw Error('Unexpected package file ' + path)
  }
  if (expected.size) throw Error('Missing SDK file: ' + [...expected].join(', '))
}
