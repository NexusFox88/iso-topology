import { open } from '@nexusfox88/iso-topology-sdk'

// In-memory host for the examples. Only the host can advance a version.
// Closing or refreshing the page resets the exercise.
export async function practice(base) {
  const [before, after] = await Promise.all(
    ['before', 'office-network'].map(async (name) => {
      const file = await fetch(base + name + '.isotopo.json')
      if (!file.ok) throw Error('Could not load ' + name)
      return open(await file.text())
    }),
  )
  let current = after,
    version = '1',
    locked = false
  return {
    before,
    get after() {
      return current
    },
    get version() {
      return version
    },
    lock(value) {
      locked = value
    },
    async save(request) {
      if (
        locked ||
        request.documentId !== 'Office' ||
        request.expectedVersion !== version ||
        request.expectedSource !== current.source
      )
        return null
      current = open(request.source)
      version = String(Number(version) + 1)
      return version
    },
  }
}
