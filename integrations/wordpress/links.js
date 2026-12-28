export function publicProject(value) {
  if (typeof value !== 'string' || !/^https:\/\/[^\s?#]+\.isotopo\.json$/i.test(value)) return ''
  try {
    const url = new URL(value)
    return url.username || url.password || !url.pathname.endsWith('.isotopo.json') ? '' : url.href
  } catch {
    return ''
  }
}
