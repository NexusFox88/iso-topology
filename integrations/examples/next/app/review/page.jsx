'use client'
import { useEffect, useState } from 'react'
import { IsoEditor, IsoDiff } from '@nexusfox88/iso-topology-sdk/react'
import { practice } from '../../office'

export default function Review() {
  const [host, setHost] = useState()
  const [mode, choose] = useState('')
  const [problem, report] = useState('')
  const [locked, lock] = useState(false)
  const [dirty, mark] = useState(false)
  const [version, setVersion] = useState('1')
  useEffect(() => {
    let active = true
    practice('/')
      .then((x) => {
        if (active) setHost(x)
      })
      .catch((e) => report(e.message))
    return () => {
      active = false
    }
  }, [])
  function changed(event) {
    if (event.type === 'saved') {
      report('')
      setVersion(event.version)
    }
  }
  const read = mode === 'Before'
  return (
    <main>
      <header>
        <b>Office network</b>
        <a href="/">Back to the rack</a>
      </header>
      <h1>Review cable C17</h1>
      <p>
        Compare both views, then try a change. This page keeps edits in memory until you reload.
      </p>
      <nav aria-label="Review tools">
        {['Compare', 'Edit', 'Before'].map((label) => (
          <button
            key={label}
            type="button"
            disabled={!host || dirty || label === mode}
            onClick={() => {
              choose(label)
              report('')
            }}
          >
            {label}
          </button>
        ))}
        {mode === 'Edit' && (
          <label>
            <input
              type="checkbox"
              checked={locked}
              onChange={(e) => {
                host.lock(e.target.checked)
                lock(e.target.checked)
              }}
            />{' '}
            Simulate a save conflict
          </label>
        )}
      </nav>
      <output>{problem || 'Revision ' + version}</output>
      {mode === 'Compare' && (
        <IsoDiff before={host.before} after={host.after} assets="/renderer/" onError={report} />
      )}
      {(mode === 'Edit' || read) && (
        <IsoEditor
          document={read ? host.before : host.after}
          documentId={read ? 'Baseline' : 'Office'}
          version={read ? '0' : version}
          readOnly={read}
          assets="/renderer/"
          commit={host.save}
          onGuard={mark}
          notify={changed}
          onError={report}
        />
      )}
    </main>
  )
}
