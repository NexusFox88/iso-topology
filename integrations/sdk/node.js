import { execFile } from 'node:child_process'
import { mkdtemp, readFile, readdir, rm, writeFile } from 'node:fs/promises'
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
  // Only write fixed filenames in a fresh directory. No caller-supplied path
  // crosses the process boundary, including filenames in an inventory.
  async function handoff(inputs, args, signal, folder) {
    const dir = await mkdtemp(join(tmpdir(), 'isotopo-'))
    try {
      for (const [name, text] of Object.entries(inputs)) {
        if (typeof text !== 'string' || !text.trim())
          throw new DiagramError('invalidInput', 'Expected text for ' + name)
        await writeFile(join(dir, name), text, { flag: 'wx', mode: 0o600 })
      }
      const { stdout } = await run(args, {
        cwd: dir, signal, allowed: args[0] === 'drift' ? [0, 1] : [0],
      })
      if (!folder) return JSON.parse(stdout)
      const files = {}
      for (const item of await readdir(join(dir, folder), { withFileTypes: true })) {
        if (!item.isFile() || !/^[a-zA-Z0-9_.-]+$/.test(item.name))
          throw new DiagramError('runtimeFailed', 'Unexpected handoff output.')
        files[item.name] = await readFile(join(dir, folder, item.name), 'utf8')
      }
      return files
    } finally {
      await rm(dir, { recursive: true, force: true })
    }
  }
  function network(source, { move, failure, focus, signal } = {}) {
    const args = ['network', 'render', 'rack.network.yaml', 'out']
    if (failure !== undefined) args.push('--failure', failure)
    if (focus !== undefined) args.push('--focus', focus)
    if (move) args.push('--move', move.cable, move.from, move.to)
    return handoff({ 'rack.network.yaml': source }, args, signal, 'out')
  }
  function views(doc, spec, { signal } = {}) {
    const name = 'source.isotopo.json'
    return handoff({ [name]: open(doc.source).source, 'views.yaml': spec },
      ['bundle', name, 'out', '--views', 'views.yaml'], signal, 'out')
  }
  function drift(doc, bindings, { kubernetes, terraform, signal } = {}) {
    const name = doc.format === 'project' ? 'source.isotopo.json' : 'source.' + doc.format
    if (!['project', 'yaml', 'json'].includes(doc.format))
      throw new DiagramError('invalidInput', 'Expected a diagram document.')
    const args = ['drift', name, 'bindings.yaml']
    const inputs = { [name]: doc.source, 'bindings.yaml': bindings }
    if (kubernetes !== undefined) {
      inputs['manifest.yaml'] = kubernetes
      args.push('--kubernetes', 'manifest.yaml')
    }
    if (terraform !== undefined) {
      inputs['show.json'] = terraform
      args.push('--terraform', 'show.json')
    }
    return handoff(inputs, args, signal)
  }
  return {
    ...client,
    network, views, drift,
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
