import { execFile } from 'node:child_process'
import { mkdtemp, readFile, rm, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import { join, isAbsolute } from 'node:path'
import { createClient, DiagramError, open } from './index.js'

export async function createNativeEngine({ binary = 'isotopo', version, timeout = 60000 } = {}) {
  if (!isAbsolute(binary) && binary !== 'isotopo')
    throw new DiagramError('invalidInput', 'Use an absolute path to isotopo.')
  const jobs = new Set()
  let disposed = false
  function run(args, { input, signal, allowed = [0], cwd } = {}) {
    return new Promise((resolve, reject) => {
      if (disposed || signal?.aborted)
        return reject(new DiagramError('cancelled', 'Request cancelled.'))
      const child = execFile(
        binary,
        args,
        {
          cwd: cwd ?? tmpdir(),
          encoding: 'utf8',
          timeout,
          windowsHide: true,
          maxBuffer: 32 * 1024 * 1024,
          signal,
          killSignal: 'SIGKILL',
        },
        (error, stdout, stderr) => {
          jobs.delete(child)
          if (disposed || signal?.aborted)
            return reject(new DiagramError('cancelled', 'Request cancelled.'))
          if (error && !allowed.includes(error.code))
            return reject(
              new DiagramError('runtimeFailed', stderr.trim().slice(0, 1500) || error.message),
            )
          resolve({ code: error?.code ?? 0, stdout })
        },
      )
      jobs.add(child)
      // Early exits (wrong version, cancellation) close stdin before large inputs finish.
      child.stdin?.on('error', (error) => {
        if (error.code !== 'EPIPE') reject(error)
      })
      child.stdin?.end(input)
    })
  }
  const raw = (await run(['version'])).stdout.trim()
  const actual = /^isotopo (\S+)$/.exec(raw)?.[1]
  if (!actual || (version && version !== actual))
    throw new DiagramError(
      'unsupported',
      'Expected isotopo ' + (version ?? 'CLI') + ', got ' + raw + '.',
    )
  const client = createClient({
    async send(request, signal) {
      const { stdout, code } = await run(['bridge'], {
        input: JSON.stringify(request),
        signal,
        allowed: [0, 2],
      })
      let reply
      try {
        reply = JSON.parse(stdout)
      } catch {
        throw new DiagramError('unsupported', 'Install an isotopo build with bridge protocol 1.')
      }
      if (code && !reply.error)
        throw new DiagramError('runtimeFailed', 'Bridge exited without a valid result.')
      return reply
    },
    dispose() {
      disposed = true
      for (const child of jobs) child.kill('SIGKILL')
    },
  })
  const capabilities = await client.capabilities()
  if (!capabilities?.operations?.includes('render'))
    throw new DiagramError('unsupported', 'This CLI does not support rendering.')
  async function compare(op, before, after, { expect, signal } = {}) {
    if (
      before.format !== 'project' ||
      after.format !== 'project' ||
      before.version !== 1 ||
      after.version !== 1
    )
      throw new DiagramError('unsupported', 'Compare two version 1 projects.')
    const dir = await mkdtemp(join(tmpdir(), 'isotopo-'))
    try {
      const paths = ['before.isotopo.json', 'after.isotopo.json']
      const args =
        op === 'motion'
          ? ['motion', 'changes', ...paths, 'replay', '--json']
          : [op, ...paths, '--json']
      for (const [index, doc] of [before, after].entries()) {
        const parsed = JSON.parse(open(doc.source).source)
        if (!['yaml', 'json'].includes(parsed.format ?? 'yaml'))
          throw new DiagramError('unsupported', 'Expected YAML or JSON.')
        await writeFile(join(dir, paths[index]), doc.source, { flag: 'wx' })
      }
      if (expect !== undefined) {
        await writeFile(join(dir, 'expect.json'), JSON.stringify(expect), { flag: 'wx' })
        args.push('--expect', 'expect.json')
      }
      const { stdout, code } = await run(args, {
        cwd: dir,
        signal,
        allowed: op === 'verify' ? [0, 1] : [0],
      })
      const result = JSON.parse(stdout)
      if (op === 'verify' && result.status !== (code === 0 ? 'pass' : 'violation'))
        throw new DiagramError('runtimeFailed', 'Policy result did not match exit code.')
      if (op !== 'motion') return result
      const files = {}
      for (const path of [
        'player.html',
        'diagram.motion.svg',
        'diagram.svg',
        'before.svg',
        'steps.txt',
        'manifest.json',
        'review.json',
      ])
        files[path] = await readFile(join(dir, 'replay', path), 'utf8')
      return { manifest: result, files }
    } finally {
      await rm(dir, { recursive: true, force: true })
    }
  }
  return {
    ...client,
    version: actual,
    async capabilities(options) {
      const c = await client.capabilities(options)
      return { ...c, operations: [...c.operations, 'review', 'verify', 'animateChanges'] }
    },
    review: (a, b, { signal } = {}) => compare('review', a, b, { signal }),
    verify: (a, b, expect, { signal } = {}) => compare('verify', a, b, { expect, signal }),
    animateChanges: (a, b, { signal } = {}) => compare('motion', a, b, { signal }),
  }
}
