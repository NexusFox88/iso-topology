import { boardImage, checkPresentation, slideImage } from './hosts.mjs'

const slide = document.body.dataset.host === 'slides'
const host = slide ? 'PowerPoint' : 'Miro'
const destination = slide ? 'slide' : 'board'
const root = document.querySelector('main')
root.innerHTML = `
<header><strong>iso-topology</strong><span>${host}</span></header>
<h1>Place a diagram</h1>
<p id="help">Choose a plan or isometric PNG from the <b>upload</b> folder. Check the labels before sharing.</p>
<label><span>Choose PNG</span><input aria-describedby="help" type="file" accept="image/png,.png"></label>
<p role="alert"></p>
<figure hidden>
  <section aria-label="Diagram preview"><img alt=""></section>
  <figcaption><strong></strong><button aria-pressed="false">Actual size</button></figcaption>
</figure>
<div hidden>
  <button>Insert a copy</button>
  <button>Refresh selected</button>
</div>
<p role="status"></p>
<a hidden>Download PNG ↓</a>`

const input = root.querySelector('input')
const figure = root.querySelector('figure')
const image = root.querySelector('img')
const link = root.querySelector('a')
const message = root.querySelector('[role=status]')
const error = root.querySelector('[role=alert]')
const actions = root.querySelector('div')
const [insert, refresh] = actions.querySelectorAll('button')
const zoom = figure.querySelector('button')
const viewport = figure.querySelector('section')
const hint = `Select one matching diagram on the ${destination} to refresh it. Keep a copy of any manual edits.`

function setZoom(expanded) {
  zoom.setAttribute('aria-pressed', String(expanded))
  zoom.textContent = expanded ? 'Fit to pane' : 'Actual size'
  viewport.classList.toggle('expanded', expanded)
  viewport.tabIndex = expanded ? 0 : -1
  if (expanded) {
    viewport.scrollLeft = (viewport.scrollWidth - viewport.clientWidth) / 2
    viewport.scrollTop = (viewport.scrollHeight - viewport.clientHeight) / 2
    viewport.focus({ preventScroll: true })
  }
}

zoom.onclick = () => setZoom(!viewport.classList.contains('expanded'))
viewport.onkeydown = (event) => {
  if (event.key === 'Escape') {
    setZoom(false)
    zoom.focus()
  }
}
const choose = root.querySelector('label span')
let item
let ready = false

function showActions() {
  actions.hidden = !ready || !item
  insert.disabled = refresh.disabled = actions.hidden || input.disabled
}

// Never queue host writes during startup. A late SDK can only enable the controls.
async function connect() {
  const unavailable = `Open this pane in ${host} with edit access. You can still preview and download the PNG.`
  message.textContent = `Connecting to ${host}…`
  const timer = setTimeout(() => {
    message.textContent = unavailable
  }, 5000)
  try {
    if (!(slide ? window.Office : window.miro)) {
      const sdk = document.querySelector('script[async]')
      await new Promise((resolve) => {
        sdk.addEventListener('load', resolve, { once: true })
        sdk.addEventListener('error', resolve, { once: true })
        // A failed async script may have fired its error before this module ran.
        if (document.readyState === 'complete') resolve()
        else window.addEventListener('load', resolve, { once: true })
      })
    }
    if (slide) {
      const info = await window.Office?.onReady()
      if (!info?.host || info.host !== Office.HostType.PowerPoint) throw Error(unavailable)
      checkPresentation(Office, window.PowerPoint)
    } else {
      if (!window.miro?.board?.createImage) throw Error(unavailable)
      // Calling a read method also tests whether the SDK has a parent board.
      await miro.board.getSelection()
    }
    ready = true
    message.textContent = item
      ? hint
      : 'Preview the image here before inserting it. Your project stays on this device.'
  } catch (reason) {
    message.textContent = slide && reason?.message ? reason.message : unavailable
  } finally {
    clearTimeout(timer)
    showActions()
  }
}

showActions()
connect()

input.onchange = async () => {
  if (input.disabled) return
  const file = input.files[0]
  if (!file) return
  input.value = ''
  item = null
  input.disabled = true
  showActions()
  setZoom(false)
  if (ready) message.textContent = ''
  choose.textContent = 'Choose PNG'
  error.textContent = ''
  link.hidden = figure.hidden = true
  link.removeAttribute('href')
  image.removeAttribute('src')
  try {
    const match = /^diagram-[0-9a-f]{12}-(plan|isometric)\.png$/.exec(file.name)
    if (!match || file.size > 4800000)
      throw Error('Choose a PNG from upload under 4.8 MB. Keep the original filename.')
    const reader = new FileReader()
    const url = await new Promise((resolve, reject) => {
      reader.onload = () => resolve(String(reader.result))
      reader.onerror = () => reject(Error('Cannot read this file.'))
      reader.readAsDataURL(file)
    })
    if (!url.startsWith('data:image/png;base64,iVBORw0KGgo')) throw Error('Choose a PNG.')
    image.src = url
    await image.decode()
    item = { file: file.name, url, aspect: image.naturalWidth / image.naturalHeight }
    link.href = url
    link.download = file.name
    image.alt = match[1] === 'plan' ? 'Wiring plan' : 'Isometric view'
    root.querySelector('figcaption strong').textContent = image.alt
    zoom.title = `${image.naturalWidth} × ${image.naturalHeight}`
    figure.title = file.name
    link.hidden = figure.hidden = false
    choose.textContent = 'Choose another PNG'
    if (ready) message.textContent = hint
  } catch (reason) {
    error.textContent = reason.message
  } finally {
    input.disabled = false
    showActions()
  }
}

async function place(update) {
  if (input.disabled || !ready || !item) return
  input.disabled = true
  showActions()
  message.textContent = update ? 'Checking the selection…' : 'Inserting a copy…'
  // A delayed write can still complete. Keep downloads available without enabling a second write.
  const timer = setTimeout(() => {
    message.textContent = `Still waiting for ${host}. Check the ${destination} before trying again.`
  }, 8000)
  try {
    if (slide) await slideImage(window.Office, window.PowerPoint, item, update)
    else await boardImage(window.miro.board, item, update)
    message.textContent = update
      ? 'Updated the selected picture.'
      : `Inserted a copy on the ${destination}. Select it to refresh later.`
  } catch (reason) {
    if (slide) {
      try {
        checkPresentation(window.Office, window.PowerPoint)
      } catch {
        ready = false
      }
    }
    message.textContent =
      (reason?.message || 'Check editor permissions.') + ' You can also insert the PNG manually.'
  } finally {
    clearTimeout(timer)
    input.disabled = false
    showActions()
  }
}

insert.onclick = () => place(false)
refresh.onclick = () => place(true)
