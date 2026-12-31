import { createHash } from 'node:crypto'
import { projectWithDigest } from './projection.js'
export { laneProject } from './projection.js'

const digest = (key) => createHash('sha256').update(key).digest('hex').slice(0, 12)
export function projectEvidence(analysis, names = {}) {
  return projectWithDigest(analysis, names, digest)
}
