import { createRoot } from 'react-dom/client'
import { IsoViewer } from '@nexusfox88/iso-topology-sdk/react'

createRoot(document.getElementById('root')).render(
  <IsoViewer
    assets="./renderer/"
    poster="./office-network.svg"
    src="./office-network.isotopo.json"
    alt="C17 runs from Access B to Build 02"
  />,
)
