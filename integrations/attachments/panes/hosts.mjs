const key = 'ISOTOPO_VIEW'

function title(file) {
  return file.endsWith('-plan.png') ? 'Wiring plan' : 'Isometric view'
}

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

/** @param {typeof miro.board} board */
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
  if (Math.abs(image.width / image.height / input.aspect - 1) > 0.01)
    throw Error('The image proportions changed. Insert a copy to compare.')
  // Updating the same item leaves annotations and neighboring objects in place.
  image.url = input.url
  await image.sync()
}

/**
 * @param {typeof Office} office
 * @param {typeof PowerPoint} powerpoint
 */
export async function slideImage(office, powerpoint, input, refresh) {
  check(input)
  if (!office.context.requirements.isSetSupported('PowerPointApi', '1.8'))
    throw Error('Image fills are unavailable here. Keep the original and insert a PNG manually.')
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
      if (Math.abs(shape.width / shape.height / input.aspect - 1) > 0.01)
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
