import { run } from './run.js'
try {
  process.exitCode = await run(process.env)
} catch (error) {
  // Never log untrusted raw diagnostics as runner commands.
  console.error('Diagram review failed: ' + JSON.stringify(String(error.message).slice(0, 600)))
  process.exitCode = 2
}
