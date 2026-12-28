// Public Office exercise only. The reader never opens a user's project.
import { readFile } from 'node:fs/promises'
import { pathToFileURL } from 'node:url'

export const requestedLabel = 'C17 · B08'

export async function readTicket() {
  const ticket = JSON.parse(
    await readFile(new URL('../../docs/assets/office-network/ticket.json', import.meta.url), 'utf8'),
  )

  return {
    ticket,
    ticketId: 'C17',
    work: 'Move Build 02 eth0 from Access A jack 08 to Access B jack 08. Keep the other eight routes and all positions. The jack number is a label, not a geometric port.',
    currentLabel: 'C17 · A08',
    requestedLabel,
    mapping: {
      sw_a: 'Access A',
      sw_b: 'Access B',
      build: 'Build 02',
      nas: 'Network storage',
      core_a: 'Core A',
      core_b: 'Core B',
    },
    unchangedLinks: 8,
    keepStorageLinks: [
      { from: 'core_a.port-front', to: 'nas.port-back' },
      { from: 'core_b.port-right', to: 'nas.port-left' },
    ],
  }
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  const { ticket, currentLabel, mapping, unchangedLinks, keepStorageLinks } = await readTicket()
  const link = ({ from, to }) => from + ' → ' + to
  console.log('C17 · Move Build 02 from Access A to Access B\n')
  console.log(currentLabel, '  Remove ', link(ticket.connections.remove[0]))
  console.log(requestedLabel, '  Connect', link(ticket.connections.add[0]))
  console.log('\nKeep all device positions and the', unchangedLinks, 'other links, including both NAS links.')
  for (const edge of keepStorageLinks) {
    console.log(mapping[edge.from.split('.')[0]], '    ', link(edge))
  }
}
