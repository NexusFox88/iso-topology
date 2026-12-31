import { json } from '../plates/io.mjs'
import { analyze } from './formats.mjs'
import assert from 'node:assert/strict'
const files = process.argv.slice(2)
assert.equal(files.length, 4, 'Provide AutoGen, Google ADK, LangGraph and OpenAI Agents fixture paths.')
const records = (await Promise.all(files.map(json))).flatMap((x) => analyze('langfuse', x).events)
assert.equal(new Set(records.map((e) => e.key)).size, 21)
assert.equal(records.filter((e) => e.parent).length, 17)
assert.equal(new Set(records.map((e) => e.to)).size, 16)
console.log('21 instances · 17 parent links · 16 labels')
