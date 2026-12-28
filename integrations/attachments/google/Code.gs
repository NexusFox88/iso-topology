/**
 * @OnlyCurrentDoc
 * Set HOST to 'slides' when this is bound to a presentation.
 */
const HOST = 'docs'

function onOpen() {
  const ui = HOST === 'docs' ? DocumentApp.getUi() : SlidesApp.getUi()
  ui.createMenu('Diagram').addItem('Insert or refresh a PNG', 'chooseDiagram').addToUi()
}

function chooseDiagram() {
  const ui = HOST === 'docs' ? DocumentApp.getUi() : SlidesApp.getUi()
  ui.showModalDialog(HtmlService.createHtmlOutputFromFile('Picker').setWidth(620).setHeight(540), 'Diagram')
}

function fingerprint_(image) {
  const bytes = image.getBlob().getBytes()
  return Utilities.base64Encode(Utilities.computeDigest(Utilities.DigestAlgorithm.SHA_256, bytes))
}

function applyDiagram(file, encoded, mode) {
  if (
    !/^diagram-[0-9a-f]{12}-(plan|isometric)\.png$/.test(file) ||
    typeof file !== 'string' ||
    typeof encoded !== 'string' ||
    encoded.length > 6500000 ||
    !['insert', 'refresh'].includes(mode)
  )
    throw Error('Choose a PNG from the upload folder.')
  const bytes = Utilities.base64Decode(encoded)
  // Apps Script bytes are signed. Read the PNG header before touching the selection.
  if (bytes.length < 57 ||
      ![137, 80, 78, 71, 13, 10, 26, 10, 0, 0, 0, 13, 73, 72, 68, 82]
        .every((b, i) => (bytes[i] & 255) === b))
    throw Error('Expected PNG data.')
  function dimension(offset) {
    const size = bytes.slice(offset, offset + 4).reduce((n, b) => n * 256 + (b & 255), 0)
    if (!size || size > 1920) throw Error('Choose a PNG from the upload folder.')
    return size
  }
  const aspect = dimension(16) / dimension(20)
  const blob = Utilities.newBlob(bytes, 'image/png', file)
  const lock = LockService.getDocumentLock()
  if (!lock || !lock.tryLock(3000)) throw Error('A diagram update is in progress. Try again.')
  try {
    const props = PropertiesService.getDocumentProperties()
    const isDoc = HOST === 'docs'
    const doc = isDoc && DocumentApp.getActiveDocument()
    const deck = !isDoc && SlidesApp.getActivePresentation()
    if (mode === 'insert') {
      const title =
        (file.endsWith('-plan.png') ? 'Wiring plan' : 'Isometric view') +
        ' · ' +
        Utilities.getUuid().slice(0, 8)
      let image
      try {
        if (isDoc) {
          const cursor = doc.getCursor()
          if (!cursor) throw Error('Place the cursor in an empty paragraph.')
          image = cursor.insertInlineImage(blob)
          if (!image) throw Error('Choose an editable paragraph.')
          const factor = Math.min(1, 420 / image.getWidth())
          const height = Math.round(image.getHeight() * factor)
          image
            .setWidth(Math.round(image.getWidth() * factor))
            .setHeight(height)
            .setAltTitle(title)
        } else {
          const page = deck.getSelection().getCurrentPage()
          if (page?.getPageType() !== SlidesApp.PageType.SLIDE)
            throw Error('Select a regular slide.')
          const width = deck.getPageWidth(),
            height = deck.getPageHeight()
          image = page.insertImage(blob, width * 0.05, height * 0.15, width * 0.9, height * 0.8)
          image.setTitle(title)
        }
        props.setProperty(title, JSON.stringify({ file, hash: fingerprint_(image) }))
      } catch (error) {
        if (image) 'removeFromParent' in image ? image.removeFromParent() : image.remove()
        throw error
      }
      return 'Inserted. Select the image to refresh it later.'
    }
    function verify(image, title) {
      const record = title && JSON.parse(props.getProperty(title) || 'null')
      if (record?.file !== file || record.hash !== fingerprint_(image))
        throw Error('This image has changed or belongs to another view. Insert a copy instead.')
      const ratio = image.getWidth() / image.getHeight()
      if (!Number.isFinite(ratio) || Math.abs(ratio / aspect - 1) > 0.01)
        throw Error('The picture proportions changed. Insert a copy to compare.')
      return record
    }
    if (isDoc) {
      const picked = doc.getSelection()?.getRangeElements()
      const item = picked?.length === 1 && picked[0].getElement()
      if (!item || item.getType() !== DocumentApp.ElementType.INLINE_IMAGE)
        throw Error('Select one linked image.')
      const image = item.asInlineImage()
      const title = image.getAltTitle()
      const record = verify(image, title)
      const parent = image.getParent()
      if (parent.getType() !== DocumentApp.ElementType.PARAGRAPH || image.getLinkUrl())
        throw Error('Only unlinked images in ordinary paragraphs can be refreshed.')
      const fresh = parent.asParagraph().insertInlineImage(parent.getChildIndex(image), blob)
      try {
        fresh.setWidth(image.getWidth()).setHeight(image.getHeight()).setAltTitle(title)
        if (image.getAltDescription()) fresh.setAltDescription(image.getAltDescription())
        props.setProperty(title, JSON.stringify({ file, hash: fingerprint_(fresh) }))
        image.removeFromParent()
      } catch (error) {
        fresh.removeFromParent()
        props.setProperty(title, JSON.stringify(record))
        throw error
      }
    } else {
      const picked = deck.getSelection()?.getPageElementRange()?.getPageElements()
      const item = picked?.length === 1 && picked[0]
      if (!item || item.getPageElementType() !== SlidesApp.PageElementType.IMAGE)
        throw Error('Select one linked image.')
      const image = item.asImage()
      const title = image.getTitle()
      verify(image, title)
      if (image.getLink()) throw Error('This picture has a link. Insert a copy instead.')
      const description = image.getDescription()
      const original = image.getBlob()
      const fresh = image.replace(blob, false)
      try {
        fresh.setTitle(title)
        if (description) fresh.setDescription(description)
        props.setProperty(title, JSON.stringify({ file, hash: fingerprint_(fresh) }))
      } catch (error) {
        const restored = fresh.replace(original, false).setTitle(title)
        if (description) restored.setDescription(description)
        throw error
      }
    }
    return 'Updated the selected image. Check both endpoints.'
  } finally {
    lock.releaseLock()
  }
}
