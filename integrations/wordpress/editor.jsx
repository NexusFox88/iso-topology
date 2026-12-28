import metadata from './block.json'
import { publicProject } from './links.js'

const { Button, Placeholder, TextControl, PanelBody, Notice } = wp.components
const { useBlockProps, InspectorControls } = wp.blockEditor
const { useState, useRef, useEffect } = wp.element
const renderer = new URL('renderer.js', document.currentScript.src).href

function ProjectLink({ project, onChange }) {
  const [draft, setDraft] = useState('')
  const href = publicProject(draft)
  if (project)
    return (
      <div>
        <a href={publicProject(project)}>Download project</a>
        <Button
          style={{ display: 'block', marginTop: 8 }}
          variant="link"
          isDestructive
          onClick={() => onChange('')}
        >
          Remove link
        </Button>
      </div>
    )
  return (
    <div>
      <TextControl
        label="Public project URL (optional)"
        value={draft}
        onChange={setDraft}
        help="Only link a public HTTPS .isotopo.json file. Anyone reading the post can download it."
      />
      <Button variant="secondary" disabled={!href} onClick={() => onChange(href)}>
        Add download link
      </Button>
    </div>
  )
}

function Edit({ attributes, setAttributes, clientId, isSelected }) {
  const { url, alt, project } = attributes
  const [file, choose] = useState(null)
  const [view, select] = useState('iso')
  const [preview, show] = useState(null)
  const [problem, warn] = useState('')
  const [busy, uploading] = useState(false)
  const input = useRef()
  const active = useRef()
  const ready = preview && preview.file === file && preview.view === view
  const src = ready ? preview.url : url
  const props = useBlockProps()

  useEffect(() => {
    warn('')
    show(null)
    if (!file) return
    if (file.size > 2097152) {
      warn('Choose a project under 2 MiB.')
      return
    }
    const controller = new AbortController()
    let local
    import(renderer)
      .then(({ picture }) => picture(file, view, controller.signal))
      .then((blob) => {
        if (controller.signal.aborted) return
        local = URL.createObjectURL(blob)
        show({ file, view, blob, url: local })
      })
      .catch(() => {
        if (!controller.signal.aborted)
          warn('Cannot preview this project. Check the file in Studio or choose a smaller diagram.')
      })
    return () => {
      controller.abort()
      if (local) URL.revokeObjectURL(local)
    }
  }, [file, view])

  useEffect(() => () => active.current?.abort(), [])
  async function upload() {
    if (!ready || active.current) return
    const controller = new AbortController()
    active.current = controller
    uploading(true)
    warn('')
    try {
      const data = new FormData()
      data.append('file', preview.blob, 'architecture-' + view + '.png')
      const media = await wp.apiFetch({
        path: '/wp/v2/media',
        method: 'POST',
        body: data,
        signal: controller.signal,
      })
      if (controller.signal.aborted) return
      const current = wp.data.select('core/block-editor').getBlockAttributes(clientId)
      if (!current || current.url !== url || current.project !== project)
        return warn(
          'The block changed during upload. Your image is in Media Library. Reopen this block.',
        )
      if (media.mime_type !== 'image/png' || !/^https?:\/\//i.test(media.source_url))
        throw Error('No PNG returned.')
      setAttributes({ url: media.source_url, project: '' })
      choose(null)
    } catch {
      if (!controller.signal.aborted)
        warn('Could not add the PNG. Check your Media Library permissions or download the preview.')
    } finally {
      active.current = null
      if (!controller.signal.aborted) uploading(false)
    }
  }

  const picker = (
    <Button
      variant={url || file ? 'tertiary' : 'primary'}
      disabled={busy}
      onClick={() => input.current.click()}
    >
      {url || file ? 'Change project' : 'Choose project'}
    </Button>
  )
  return (
    <div {...props}>
      <input
        hidden
        ref={input}
        type="file"
        accept=".isotopo.json,application/json"
        onChange={(event) => {
          const next = event.target.files[0]
          event.target.value = ''
          if (next && !busy) choose(next)
        }}
      />
      <InspectorControls>
        <PanelBody title="Architecture diagram">
          <TextControl
            label="Alternative text"
            value={alt}
            onChange={(alt) => setAttributes({ alt })}
          />
          {url && !file && (
            <ProjectLink project={project} onChange={(project) => setAttributes({ project })} />
          )}
        </PanelBody>
      </InspectorControls>
      {!file && !url && (
        <Placeholder
          icon="networking"
          label="Architecture diagram"
          instructions="Preview an .isotopo.json file on this device. Only the PNG goes to WordPress."
        >
          {picker}
        </Placeholder>
      )}
      {file && (
        <div style={{ display: 'flex', flexWrap: 'wrap', alignItems: 'center', gap: 4 }}>
          {['iso', 'top'].map((mode) => (
            <Button
              key={mode}
              isPressed={view === mode}
              disabled={busy}
              onClick={() => select(mode)}
            >
              {mode === 'iso' ? 'Isometric' : 'Plan'}
            </Button>
          ))}
          <span role="status" style={{ marginLeft: 'auto', fontSize: 13 }}>
            {busy ? 'Uploading PNG…' : ready ? 'Local preview' : problem ? '' : 'Rendering…'}
          </span>
        </div>
      )}
      {src && (!file || ready) && (
        <img style={{ display: 'block', width: '100%' }} src={src} alt={alt} />
      )}
      {problem && (
        <Notice status="error" isDismissible={false}>
          {problem}
        </Notice>
      )}
      {file && ready && (
        <p style={{ fontSize: 13 }}>
          The image will be public in Media Library. Your project stays here.
          {project && ' Replacing this image also removes the previous download link.'}
        </p>
      )}
      {(file || (url && isSelected)) && (
        <div style={{ display: 'flex', flexWrap: 'wrap', gap: 8, alignItems: 'center' }}>
          {ready && (
            <Button variant="primary" disabled={busy} onClick={upload}>
              {url ? 'Replace with PNG' : 'Insert PNG'}
            </Button>
          )}
          {ready && (
            <a style={{ fontSize: 13, marginLeft: 'auto' }} download="diagram.png" href={src}>
              Download PNG
            </a>
          )}
          {picker}
          {file && (
            <Button disabled={busy} onClick={() => choose(null)}>
              Cancel
            </Button>
          )}
          {!file && project && <a href={publicProject(project)}>Download project</a>}
        </div>
      )}
    </div>
  )
}

wp.blocks.registerBlockType(metadata.name, {
  ...metadata,
  edit: Edit,
  save({ attributes: { url, alt, project } }) {
    const props = useBlockProps.save()
    if (!url) return null
    return (
      <figure {...props}>
        <a href={url} aria-label={alt || 'Open full-size diagram'}>
          <img
            src={url}
            alt={alt}
            style={{ display: 'block', maxWidth: '100%', width: '100%', height: 'auto' }}
          />
        </a>
        {publicProject(project) && (
          <figcaption>
            <a href={publicProject(project)}>Download project</a>
          </figcaption>
        )}
      </figure>
    )
  },
})
