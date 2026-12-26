'use client'
import { useState } from 'react'
import { IsoViewer } from '@nexusfox88/iso-topology-sdk/react'

export default function Network() {
  const [projection, setProjection] = useState('iso')
  const [selected, setSelected] = useState('')
  const [visible, setVisible] = useState(true)
  return (
    <main>
      <header>
        <b>Network field guide</b>
        <span>Office LAN　/　C17</span>
      </header>
      <article>
        <h1>Where does Build 02 connect?</h1>
        <p>
          Follow the orange cable to Access B. Check jack 08 in the plan, then switch to the rack
          view to see where the server sits.
        </p>
        {visible && (
          <IsoViewer
            src="/office-network.isotopo.json"
            assets="/renderer/"
            poster="/office-network.svg"
            alt="Build 02 connects to Access B through C17 on jack 08."
            projection={projection}
            onProjectionChange={setProjection}
            onSelect={setSelected}
          />
        )}
        <footer>
          <output>
            {projection === 'top' ? 'Plan' : 'Isometric'}
            {selected ? ' · ' + selected : ''}
          </output>
          <button
            onClick={() => {
              setSelected('')
              setVisible(!visible)
            }}
          >
            {visible ? 'Close diagram' : 'Open diagram'}
          </button>
          <a href="/review.html">Review the change</a>
          <a href="/office-network.isotopo.json" download>
            Download project ↓
          </a>
        </footer>
      </article>
    </main>
  )
}
