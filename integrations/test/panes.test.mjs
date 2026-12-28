import test from 'node:test'
import assert from 'node:assert/strict'
import { boardImage, slideImage } from '../attachments/panes/hosts.mjs'

const plan = {
  file: 'diagram-abcdef123456-plan.png',
  url: 'data:image/png;base64,iVBORw0KGgo=',
  aspect: 2,
}
const other = { ...plan, file: plan.file.replace('plan', 'isometric') }

test('Miro refreshes the same image, leaving board notes and other items alone', async () => {
  const key = {}
  const image = {
    type: 'image',
    id: 'original',
    rotation: 7,
    width: 760,
    height: 380,
    comments: ['leave this here'],
    async setMetadata(k, value) {
      key[k] = value
    },
    async getMetadata(k) {
      return key[k]
    },
    async getDataUrl(format) {
      assert.equal(format, 'original')
      return this.url
    },
    async sync() {
      this.writes = (this.writes ?? 0) + 1
    },
  }
  const board = {
    createImage: async (opts) => Object.assign(image, opts),
    getSelection: async () => [image],
    getById: async (id) => {
      assert.equal(id, image.id)
      return { ...image }
    },
  }
  await boardImage(board, plan, false)
  await assert.rejects(boardImage(board, other, true), /same project/)
  await assert.rejects(boardImage(board, { ...plan, aspect: 1 }, true), /proportions/)
  await boardImage(board, { ...plan, url: plan.url + 'next' }, true)
  assert.equal(image.url, plan.url + 'next')
  assert.equal(image.id, 'original')
  assert.equal(image.rotation, 7)
  assert.equal(image.writes, 1)
  await assert.rejects(boardImage({ ...board, getById: undefined }, plan, true), /cannot verify/)
  await assert.rejects(
    boardImage(
      { ...board, getSelection: async () => [{ ...image, width: undefined }] },
      plan,
      true,
    ),
    /proportions/,
  )
  assert.equal(image.writes, 1)
  const stale = { ...image }
  await assert.rejects(
    boardImage({ ...board, getById: async () => stale }, plan, true),
    /Could not confirm/,
  )
  assert.equal(image.writes, 2)
  assert.deepEqual(image.comments, ['leave this here'])
  await assert.rejects(
    boardImage({ getSelection: async () => [image, image] }, plan, true),
    /Select one/,
  )
  await assert.rejects(
    boardImage(
      {
        createImage: async () => {
          throw Error('forbidden')
        },
      },
      plan,
      false,
    ),
    /forbidden/,
  )
  await assert.rejects(
    boardImage({ getSelection: async () => [{ type: 'image' }] }, plan, true),
    /Select one/,
  )
})

test('PowerPoint checks API and shape tags before updating an existing picture fill', async () => {
  const tags = {}
  const writes = []
  let supported = false
  const shape = {
    lineFormat: {},
    tags: {
      add(k, v) {
        tags[k] = v
      },
      getItemOrNullObject(k) {
        return { load() {}, value: tags[k], isNullObject: !(k in tags) }
      },
    },
    fill: {
      setImage(data) {
        writes.push(data)
      },
    },
  }
  const office = {
    context: {
      requirements: {
        isSetSupported: (name, version) =>
          supported && name === 'PowerPointApi' && version === '1.8',
      },
    },
  }
  const slides = [
    {
      shapes: {
        addGeometricShape(type, options) {
          assert.equal(type, 'Rectangle')
          return Object.assign(shape, options)
        },
      },
    },
  ]
  const selected = [shape]
  const presentation = {
    getSelectedSlides: () => ({ load() {}, items: slides }),
    getSelectedShapes: () => ({ load() {}, items: selected }),
  }
  const ppt = {
    GeometricShapeType: { rectangle: 'Rectangle' },
    run: (cb) => cb({ sync() {}, presentation }),
  }
  await assert.rejects(slideImage(office, ppt, plan, true), /unavailable/)
  supported = true
  const reader = {
    DocumentMode: { ReadOnly: 0 },
    context: { ...office.context, document: { mode: 0 } },
  }
  await assert.rejects(slideImage(reader, ppt, plan, false), /read-only/)
  await assert.rejects(slideImage(reader, ppt, plan, true), /read-only/)
  await assert.rejects(slideImage(office, {}, plan, false), /Open this pane/)
  await assert.rejects(slideImage(office, ppt, plan, true), /same project/)
  assert.equal(writes.length, 0)
  await slideImage(office, ppt, plan, false)
  await assert.rejects(slideImage(office, ppt, other, true), /same project/)
  await assert.rejects(slideImage(office, ppt, { ...plan, aspect: 1 }, true), /proportions/)
  await slideImage(office, ppt, { ...plan, url: plan.url + 'next' }, true)
  selected.push(shape)
  await assert.rejects(slideImage(office, ppt, plan, true), /Select one/)
  assert.deepEqual(writes, ['iVBORw0KGgo=', 'iVBORw0KGgo=next'])
})
