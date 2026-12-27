import { boardImage, slideImage } from './hosts.mjs'

const slide = document.body.dataset.host === 'slides'
const root = document.querySelector('main')
root.innerHTML = `
<header>iso-topology</header>
<h1>Place a diagram</h1>
<p>Choose one PNG from the <b>upload</b> folder. Only the image goes into your ${slide ? 'slide' : 'board'}.</p>
<label>Choose PNG<input type="file" accept="image/png"></label>
<figure hidden><img alt="Selected diagram"><figcaption></figcaption></figure>
<div><button disabled>Insert a copy</button><button disabled>Refresh selected</button></div>
<p role="status">Refresh replaces the selected picture. Keep a copy of any manual edits.</p>
<a hidden>Download PNG</a>`
const input = root.querySelector('input')
const figure = root.querySelector('figure')
const image = root.querySelector('img')
const link = root.querySelector('a')
const message = root.querySelector('[role=status]')
const buttons = root.querySelectorAll('button')

let item
function busy(value) {
  input.disabled = value
  for (const button of buttons) button.disabled = value || !item
}
input.onchange = async () => {
  item = null
  busy(true)
  link.hidden = figure.hidden = true
  try {
    const file = input.files[0]
    if (
      !file ||
      file.size > 4800000 ||
      !/^diagram-[0-9a-f]{12}-(plan|isometric)\.png$/.test(file.name)
    )
      throw Error('Choose a PNG from upload under 4.8 MB.')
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
    root.querySelector('figcaption').textContent = file.name
    link.hidden = figure.hidden = false
    message.textContent = 'Refresh replaces the selected picture. Keep a copy of any manual edits.'
  } catch (error) {
    message.textContent = error.message
  } finally {
    busy(false)
  }
}
buttons.forEach((button, index) => {
  button.onclick = async () => {
    busy(true)
    message.textContent = 'Waiting for the editor…'
    try {
      if (slide) {
        if (!window.Office || !window.PowerPoint) throw Error('Open this pane in PowerPoint.')
        await Office.onReady()
        await slideImage(Office, PowerPoint, item, index === 1)
      } else {
        if (!window.miro) throw Error('Open this panel in Miro.')
        await boardImage(miro.board, item, index === 1)
      }
      message.textContent = index ? 'Updated the selected picture.' : 'Inserted a linked copy.'
    } catch (error) {
      message.textContent =
        (error.message || 'Check editor permissions.') +
        ' Check the result before retrying. You can also insert the downloaded PNG manually.'
    } finally {
      busy(false)
    }
  }
})
