/** @typedef {{file:string, url:string, aspect:number}} Diagram */
const key = 'ISOTOPO_VIEW'

/** @param {string} file */
function title(file) {
  return file.endsWith('-plan.png') ? 'Wiring plan' : 'Isometric view'
}

/**
 * @param {{width:number,height:number}} shape
 * @param {Diagram} input
 */
function matchesAspect(shape, input) {
  return (
    shape.width > 0 &&
    shape.height > 0 &&
    Math.abs(shape.width / shape.height / input.aspect - 1) <= 0.01
  )
}

/** @param {Diagram} input */
function check(input) {
  if (
    !/^diagram-[0-9a-f]{12}-(plan|isometric)\.png$/.test(input.file) ||
    !input.url.startsWith('data:image/png;base64,iVBORw0KGgo') ||
    !Number.isFinite(input.aspect) ||
    input.aspect <= 0 ||
    input.aspect > 100
  )
    throw Error('Choose an original PNG from the upload folder.')
}

/**
 * @param {typeof miro.board} board
 * @param {Diagram} input
 * @param {boolean} refresh
 */
export async function boardImage(board, input, refresh) {
  check(input)
  if (!refresh) {
    const image = await board.createImage({ url: input.url, title: title(input.file), width: 760 })
    try {
      await image.setMetadata(key, input.file)
    } catch {
      throw Error('The picture was inserted without a refresh link. Keep it as a static copy.')
    }
    return
  }
  const items = await board.getSelection()
  const image = items.length === 1 && items[0]
  if (
    !image ||
    image.type !== 'image' ||
    !('url' in image) ||
    (await image.getMetadata(key)) !== input.file
  )
    throw Error('Select one picture inserted from the same project and view.')
  if (!matchesAspect(image, input))
    throw Error('The image proportions changed. Insert a copy to compare.')
  // Updating the same item leaves annotations and neighboring objects in place.
  // Some SDK versions accept an assignment without updating the board.
  // Re-read the original, never use the locally modified proxy as proof.
  if (typeof board.getById !== 'function' || typeof image.getDataUrl !== 'function')
    throw Error('This board cannot verify image updates. Insert a separate copy instead.')
  image.url = input.url
  await image.sync()
  const saved = await board.getById(image.id)
  if (
    saved.type !== 'image' ||
    saved.id !== image.id ||
    !('getDataUrl' in saved) ||
    (await saved.getDataUrl('original')) !== input.url
  )
    throw Error('Could not confirm the new image. Check the board before trying again.')
}

/**
 * @param {typeof Office} office
 * @param {typeof PowerPoint} powerpoint
 */
export function checkPresentation(office, powerpoint) {
  const mode = office.context.document?.mode
  if (mode != null && mode === office.DocumentMode?.ReadOnly)
    throw Error('This presentation is read-only. Share the PNG with an editor.')
  if (!office.context.requirements.isSetSupported('PowerPointApi', '1.8'))
    throw Error('Image fills are unavailable here. Keep the original and insert a PNG manually.')
  if (typeof powerpoint?.run !== 'function')
    throw Error('Open this pane in PowerPoint to edit the slide.')
}

/**
 * @param {typeof Office} office
 * @param {typeof PowerPoint} powerpoint
 * @param {Diagram} input
 * @param {boolean} refresh
 */
export async function slideImage(office, powerpoint, input, refresh) {
  check(input)
  checkPresentation(office, powerpoint)
  await powerpoint.run(async (context) => {
    const presentation = context.presentation
    const encoded = input.url.split(',')[1]
    if (refresh) {
      const selected = presentation.getSelectedShapes()
      selected.load('items/width,items/height')
      await context.sync()
      if (selected.items.length !== 1) throw Error('Select one diagram shape.')
      const shape = selected.items[0]
      const tag = shape.tags.getItemOrNullObject(key)
      tag.load('value')
      await context.sync()
      if (tag.isNullObject || tag.value !== input.file)
        throw Error('Select a diagram inserted from the same project and view.')
      if (!matchesAspect(shape, input))
        throw Error('The shape proportions changed. Insert a copy to compare.')
      shape.fill.setImage(encoded)
    } else {
      const slides = presentation.getSelectedSlides()
      slides.load('items/id')
      await context.sync()
      if (slides.items.length !== 1) throw Error('Select one slide.')
      const width = Math.min(560, 290 * input.aspect)
      const shape = slides.items[0].shapes.addGeometricShape(
        powerpoint.GeometricShapeType.rectangle,
        { left: 40, top: 66, width, height: width / input.aspect },
      )
      shape.name = title(input.file)
      shape.lineFormat.visible = false
      shape.fill.setImage(encoded)
      shape.tags.add(key, input.file)
    }
    await context.sync()
  })
}
