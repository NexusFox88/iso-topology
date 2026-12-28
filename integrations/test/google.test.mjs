import test from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { runInNewContext } from 'node:vm'
import { createHash } from 'node:crypto'

const script = readFileSync(new URL('../attachments/google/Code.gs', import.meta.url), 'utf8')
const file = 'diagram-012345abcdef-plan.png'
const png = (id) => {
  const bytes = Buffer.alloc(60, id)
  bytes.set([137, 80, 78, 71, 13, 10, 26, 10, 0, 0, 0, 13, 73, 72, 68, 82])
  bytes.writeUInt32BE(840, 16)
  bytes.writeUInt32BE(540, 20)
  return bytes.toString('base64')
}

function fixture(host) {
  const state = { elements: ['opening', 'closing'], selected: [], notes: 'Customer notes' }
  const properties = new Map()
  let nextId = 0
  const parent = {
    getType: () => 'paragraph',
    asParagraph: () => parent,
    getChildIndex: (node) => state.elements.indexOf(node),
    insertInlineImage: insert,
  }
  function insert(index, blob) {
    const item = {
      blob,
      width: blob.getBytes().readUInt32BE(16),
      height: blob.getBytes().readUInt32BE(20),
      getType: () => 'inline',
      getPageElementType: () => 'image',
      getBlob() {
        return this.blob
      },
      getParent: () => parent,
      getWidth() {
        return this.width
      },
      getHeight() {
        return this.height
      },
      setWidth(w) {
        this.width = w
        return this
      },
      setHeight(h) {
        this.height = h
        return this
      },
      getAltTitle() {
        return this.title
      },
      getTitle() {
        return this.title
      },
      setAltTitle(value) {
        this.title = value
        return this
      },
      setTitle(value) {
        this.title = value
        return this
      },
      getAltDescription: () => 'Access switch',
      alt: 'Access switch',
      getLinkUrl: () => state.link,
      getLink: () => state.link,
      getDescription() {
        return this.alt
      },
      setDescription(value) {
        this.alt = value
        return this
      },
      setAltDescription(value) {
        this.alt = value
        return this
      },
      asInlineImage() {
        return this
      },
      asImage() {
        return this
      },
      replace(next, crop) {
        assert.equal(crop, false)
        this.alt = null
        this.blob = next
        return this
      },
      removeFromParent() {
        state.elements.splice(parent.getChildIndex(this), 1)
      },
    }
    state.elements.splice(index, 0, item)
    return item
  }
  const doc = {
    getCursor: () => ({ insertInlineImage: (blob) => insert(1, blob) }),
    getPageWidth: () => 720,
    getPageHeight: () => 405,
    getSelection: () => ({
      getRangeElements: () => state.selected.map((node) => ({ getElement: () => node })),
      getPageElementRange: () => ({ getPageElements: () => state.selected }),
      getCurrentPage: () => ({
        getPageType: () => 'slide',
        insertImage: (blob) => insert(1, blob),
      }),
    }),
  }
  const context = {
    DocumentApp: {
      getActiveDocument: () => doc,
      ElementType: { INLINE_IMAGE: 'inline', PARAGRAPH: 'paragraph' },
    },
    SlidesApp: {
      getActivePresentation: () => doc,
      PageElementType: { IMAGE: 'image' },
      PageType: { SLIDE: 'slide' },
    },
    LockService: { getDocumentLock: () => ({ tryLock: () => !state.busy, releaseLock() {} }) },
    PropertiesService: {
      getDocumentProperties: () => ({
        getProperty: (key) => properties.get(key),
        setProperty(key, value) {
          if (state.failOnce) {
            state.failOnce = false
            throw Error('write denied')
          }
          properties.set(key, value)
        },
      }),
    },
    Utilities: {
      getUuid: () => String(++nextId).padStart(8, '0'),
      base64Encode: (data) => data.toString('base64'),
      base64Decode: (str) => Buffer.from(str, 'base64'),
      newBlob: (bytes) => ({ getBytes: () => bytes }),
      DigestAlgorithm: { SHA_256: 'sha256' },
      computeDigest: (alg, bytes) => createHash(alg).update(bytes).digest(),
    },
  }
  runInNewContext(script.replace("const HOST = 'docs'", "const HOST = '" + host + "'"), context)
  return { state, apply: context.applyDiagram }
}

for (const host of ['docs', 'slides']) {
  test(host + ' only refreshes a matching selected image', () => {
    const { state, apply } = fixture(host)
    assert.throws(() => apply(file, 'garbage', 'insert'), /PNG/)
    apply(file, png(1), 'insert')
    const first = state.elements[1]
    assert.throws(() => apply(file, png(2), 'refresh'), /Select one/)
    state.selected = [first, first]
    assert.throws(() => apply(file, png(2), 'refresh'), /Select one/)
    state.selected = [first]
    assert.throws(() => apply(file.replace('plan', 'isometric'), png(2), 'refresh'), /another view/)
    state.link = 'https://example.com/'
    assert.throws(() => apply(file, png(2), 'refresh'), /link/)
    state.link = null
    first.height *= 2
    assert.throws(() => apply(file, png(2), 'refresh'), /proportions/)
    first.height /= 2
    state.busy = true
    assert.throws(() => apply(file, png(2), 'refresh'), /in progress/)
    state.busy = false
    state.failOnce = true
    assert.throws(() => apply(file, png(2), 'refresh'), /write denied/)
    assert.equal(state.elements[1], first)
    assert.equal(first.alt, 'Access switch')
    assert.equal(first.blob.getBytes().toString('base64'), png(1))
    apply(file, png(2), 'refresh')
    const next = state.elements[1]
    assert.equal(next.blob.getBytes().toString('base64'), png(2))
    assert.deepEqual(state.elements, ['opening', next, 'closing'])
    assert.equal(state.notes, 'Customer notes')
    assert.equal(next.alt, 'Access switch')
    if (host === 'docs')
      assert.deepEqual([next.width, next.height, next.alt], [420, 270, 'Access switch'])
    next.blob = { getBytes: () => Buffer.from('manual edit') }
    state.selected = [next]
    assert.throws(() => apply(file, png(3), 'refresh'), /changed/)
  })

  test(host + ' keeps the other projection when refreshing a selected Office picture', () => {
    const { state, apply } = fixture(host)
    const isoFile = file.replace('plan', 'isometric')
    const office = (suffix) => readFileSync(
      new URL('../../docs/assets/office-network/office-network' + suffix + '.png', import.meta.url),
    ).toString('base64')
    const plan = office('-flat')
    const iso = office('')
    apply(file, plan, 'insert')
    apply(isoFile, iso, 'insert')
    const [, first, second] = state.elements
    state.selected = [second]
    assert.throws(() => apply(file, iso, 'refresh'), /proportions/)
    assert.equal(second.getBlob().getBytes().toString('base64'), plan)
    apply(file, plan, 'refresh')
    assert.equal(state.elements[1], first)
    assert.equal(first.getBlob().getBytes().toString('base64'), iso)
    assert.equal(state.elements.length, 4)
    assert.equal(state.notes, 'Customer notes')
  })
}
