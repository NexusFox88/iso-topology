#!/usr/bin/env node
import { readFileSync } from 'node:fs'
import { checkFacts } from './website-facts.js'
import { checkDisplay } from './website-display.js'
const [mode, file] = process.argv.slice(2)
if (mode === 'build' || mode === 'verify') {
  try {
    const { buildSite, verifySite } = await import('./website-build.js')
    if (!file || (mode === 'build' && !process.argv[4]))
      throw Error(
        'Expected build <manifest> <directory> [scene] or verify <snapshot>',
      )
    console.log(
      JSON.stringify(
        mode === 'build'
          ? buildSite(file, process.argv[4], { only: process.argv[5] })
          : verifySite(file),
        null,
        2,
      ),
    )
  } catch (error) {
    console.log(
      JSON.stringify({ status: 'unknown', exit: 2, reason: error.message }),
    )
    process.exitCode = 2
  }
} else
  try {
    if (!['facts', 'display'].includes(mode) || !file) throw Error()
    const data = JSON.parse(readFileSync(file, 'utf8'))
    const report =
      mode === 'facts' ? checkFacts(data) : checkDisplay(data, data.thresholds)
    console.log(JSON.stringify(report, null, 2))
    process.exitCode = report.exit
  } catch {
    console.log(
      JSON.stringify({
        version: 1,
        status: 'unknown',
        exit: 2,
        reason:
          'Expected isotopo-site facts|display <local.json> with valid input',
      }),
    )
    process.exitCode = 2
  }
