// The frontend supplies a catalog identity, never a path, URL or file name.
// A removed and recreated entity must not inherit its predecessor's project.
function topologyHandler({ httpAuth, catalog, stringifyEntityRef, load }) {
  return async function topology(req, res) {
    res.setHeader('Cache-Control', 'private, no-store')
    res.setHeader('X-Content-Type-Options', 'nosniff')
    const deny = () => res.writeHead(404).end()
    if (req.method !== 'GET') return deny()
    if (!/^\/(views|project)\?/.test(req.url)) return deny()
    const url = new URL(req.url, 'http://catalog.local')
    const ref = url.searchParams.get('ref')
    const uid = url.searchParams.get('uid')
    if (!['/views', '/project'].includes(url.pathname) || !ref || !uid ||
        ref.length > 512 || uid.length > 128) return deny()

    let entity, credentials
    try {
      credentials = await httpAuth.credentials(req, { allow: ['user'] })
      entity = await catalog.getEntityByRef(ref, { credentials })
      if (!entity || entity.metadata.uid !== uid || stringifyEntityRef(entity) !== ref) return deny()
    } catch {
      return deny()
    }
    try {
      const snapshot = await load(entity, credentials)
      if (!snapshot) return res.writeHead(204).end()
      if (snapshot.uid !== uid || snapshot.ref !== ref) return deny()
      res.setHeader('Content-Type', 'application/json; charset=utf-8')
      if (url.pathname === '/project') {
        if (!snapshot.revision || url.searchParams.get('revision') !== snapshot.revision) {
          return res.writeHead(409).end()
        }
        res.setHeader('Content-Disposition', 'attachment; filename="diagram.isotopo.json"')
        return res.end(snapshot.project)
      }
      const { revision, plan, iso, changes } = snapshot
      return res.end(JSON.stringify({ uid, ref, revision, plan, iso, changes }))
    } catch {
      // Storage errors can include sensitive paths. Never forward their text.
      return res.writeHead(503).end()
    }
  }
}
module.exports = { topologyHandler }
