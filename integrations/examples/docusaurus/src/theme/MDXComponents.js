import React, { useState, useRef, useEffect } from 'react'
import MDXComponents from '@theme-original/MDXComponents'
import Translate from '@docusaurus/Translate'
import styles from './network.module.css'

function NetworkFigure({ src, alternate, alt, view }) {
  const [compare, setCompare] = useState(false)
  const [ready, setReady] = useState(false)
  const dialog = useRef(null)
  useEffect(() => setReady(true), [])
  const image = compare ? alternate : src
  const top = compare ? view !== 'top' : view === 'top'
  return (
    <div className={styles.frame}>
      <div className={styles.bar}>
        <strong>
          {top ? (
            <Translate id="diagram.top">Plan</Translate>
          ) : (
            <Translate id="diagram.iso">Isometric</Translate>
          )}
        </strong>
        {ready && (
          <>
            <button type="button" onClick={() => setCompare(!compare)}>
              {top ? (
                <Translate id="diagram.showIso">Show rack</Translate>
              ) : (
                <Translate id="diagram.showTop">Show plan</Translate>
              )}
            </button>
            <button type="button" onClick={() => dialog.current.showModal()}>
              <Translate id="diagram.open">Enlarge</Translate>
            </button>
          </>
        )}
      </div>
      <img className={styles.image} src={image} alt={alt} loading="lazy" />
      {ready && (
        <dialog ref={dialog} className={styles.detail} aria-label={alt}>
          <form method="dialog">
            <button type="submit">
              <Translate id="diagram.close">Close</Translate>
            </button>
          </form>
          <img src={image} alt={alt} />
        </dialog>
      )}
    </div>
  )
}
export default { ...MDXComponents, NetworkFigure }
