import test from 'node:test'
import assert from 'node:assert/strict'
import { mkdtemp, mkdir, readFile, writeFile, rm, copyFile } from 'node:fs/promises'
import { createHash } from 'node:crypto'
import { execFileSync } from 'node:child_process'
import { tmpdir } from 'node:os'
import { join, basename, resolve } from 'node:path'
import { createNativeEngine } from '../sdk/node.js'
import { blob, run } from '../action/run.js'

const binary = resolve(process.env.ISOTOPO_BINARY ?? './isotopo')
const version = execFileSync(binary, ['version'], { encoding: 'utf8' }).trim().split(' ')[1]
const fixture = (name) =>
  readFile(new URL('../../docs/assets/office-network/' + name, import.meta.url), 'utf8')
const original = await fixture('before.isotopo.json')
const approved = await fixture('office-network.isotopo.json')
const wrong = await fixture('wrong.isotopo.json')
const moved = JSON.parse(approved)
moved.layout_state.positions.build.x += 40
const cases = [
  ['unchanged', original, 1, 'violation'],
  ['approved', approved, 0, 'pass'],
  ['nas', wrong, 1, 'violation'],
  ['b07', approved.replace('C17 · B08', 'C17 · B07'), 1, 'pass'],
  ['moved', JSON.stringify(moved), 1, 'pass'],
]

test('native runtime: version pinning, project fidelity, atomic drafts and cancellation', async (t) => {
  const dir = await mkdtemp(join(tmpdir(), 'path with spaces '))
  t.after(() => rm(dir, { recursive: true, force: true }))
  const local = join(dir, basename(binary))
  await copyFile(binary, local)
  await assert.rejects(createNativeEngine({ binary: local, version: '0.0.1' }), {
    code: 'unsupported',
  })
  const engine = await createNativeEngine({ binary: local, version })
  t.after(() => engine.dispose())
  const ref = engine.open(approved)
  assert.equal(
    (await engine.render(ref, { projection: 'top' })).svg,
    (await fixture('office-network-flat.svg')).replaceAll('\r\n', '\n'),
  )
  assert.equal(
    (await engine.render(ref)).svg,
    (await fixture('office-network.svg')).replaceAll('\r\n', '\n'),
  )
  const rename = { kind: 'set-field', target: 'node', id: 'build', fields: { label: 'Runner 02' } }
  const next = await engine.edit(ref, [rename])
  assert.match(next.source, /Runner 02/)
  assert.deepEqual(
    JSON.parse(next.source).layout_state.positions,
    JSON.parse(approved).layout_state.positions,
  )
  await assert.rejects(engine.edit(ref, [rename, { ...rename, id: 'missing' }]))
  assert.equal(ref.source, approved)
  await assert.rejects(engine.render(ref, { signal: AbortSignal.abort() }), { code: 'cancelled' })
  const newer = engine.open('{"version":2,"someNewField":42}')
  assert.equal(newer.readOnly, true)
  await assert.rejects(engine.edit(newer, [rename]), { code: 'unsupported' })
  await assert.rejects(engine.render(ref, { projection: 'flat' }), {
    code: 'invalidInput',
    path: 'projection',
  })
  await assert.rejects(engine.verify(ref, ref, { unknownRule: true }))
  const src = '# keep\r\n' + JSON.parse(approved).source.replaceAll('\n', '\r\n')
  const note = engine.open(src, { format: 'yaml', origin: 'block' })
  assert.equal(note.source, src)
  assert.ok((await engine.render(note)).svg)
  const fromLink = engine.open(src, { format: 'yaml', origin: 'reference' })
  await assert.rejects(engine.edit(fromLink, [rename]), { code: 'unsupported' })
  engine.dispose()
  await assert.rejects(engine.render(ref), { code: 'cancelled' })
})

test('native runtime works without PATH and rejects failed bridge processes', async (t) => {
  const dir = await mkdtemp(join(tmpdir(), 'local bridge '))
  t.after(() => rm(dir, { recursive: true, force: true }))
  // Run the actual CLI without access to package runners. Then use Node as a
  // portable failing CLI, with its version and bridge scripts in the child cwd.
  const sdk = new URL('../sdk/node.js', import.meta.url).href
  await writeFile(join(dir, 'version'), "console.log('isotopo test')")
  await writeFile(join(dir, 'bridge'), "console.error('bridge failed'); process.exit(7)")
  const check = `
    import assert from 'node:assert/strict'
    import { readFileSync } from 'node:fs'
    import { createNativeEngine } from ${JSON.stringify(sdk)}
    const engine = await createNativeEngine({ binary: process.argv[1], version: process.argv[2] })
    try {
      const ref = engine.open(readFileSync(0, 'utf8'))
      assert.match((await engine.render(ref)).svg, /<svg/)
    } finally {
      engine.dispose()
    }
    await assert.rejects(createNativeEngine(), { code: 'runtimeFailed' })
    await assert.rejects(createNativeEngine({ binary: process.execPath, version: 'test' }), {
      code: 'runtimeFailed',
      message: 'bridge failed',
    })
  `
  execFileSync(process.execPath, ['--input-type=module', '-e', check, binary, version], {
    cwd: dir,
    input: approved,
    env: { PATH: dir, TEMP: dir, TMP: dir, TMPDIR: dir, SystemRoot: process.env.SystemRoot },
    timeout: 30000,
  })
})

test('PR gate: trusted base only, candidate remains a blob, no credentials', async (t) => {
  const dir = await mkdtemp(join(tmpdir(), 'diagram workflow '))
  t.after(() => rm(dir, { recursive: true, force: true }))
  const repo = join(dir, 'source')
  await mkdir(repo)
  function git(...args) {
    return execFileSync('git', args, {
      cwd: repo,
      encoding: 'utf8',
      env: {
        ...process.env,
        GIT_CONFIG_GLOBAL: process.platform === 'win32' ? 'NUL' : '/dev/null',
        GIT_CONFIG_NOSYSTEM: '1',
      },
    }).trim()
  }
  git('init', '-q')
  git('config', 'core.autocrlf', 'false')
  const PROJECT = 'network plan.isotopo.json'
  const POLICY = 'rules.json'
  const snapshot = async (source) => {
    await writeFile(join(repo, PROJECT), source)
    git('read-tree', '--empty')
    git('add', '.')
    return git('write-tree')
  }
  await copyFile(new URL('./c17.policy.json', import.meta.url), join(repo, POLICY))
  const BASE_SHA = await snapshot(original)
  await writeFile(join(repo, POLICY), '{}')
  const env = {
    BASE_SHA,
    PROJECT,
    POLICY,
    BINARY: binary,
    VERSION: version,
    GITHUB_WORKSPACE: repo,
    RUNNER_TEMP: dir,
  }
  assert.throws(() => blob(BASE_SHA, '../outside', repo))
  assert.throws(() => blob('HEAD', PROJECT, repo))
  // A symlink can point at the very same blob as a regular file. No filesystem
  // symlink privileges are needed to check the distinction on Windows.
  const oid = git('rev-parse', BASE_SHA + ':' + PROJECT)
  git('update-index', '--add', '--cacheinfo', '120000', oid, PROJECT)
  const linked = git('write-tree')
  assert.throws(() => blob(linked, PROJECT, repo), /regular file/)
  assert.throws(() => blob(BASE_SHA, 'missing.json', repo), /regular file/)
  await assert.rejects(run({ ...env, HEAD_SHA: linked }), /regular file/)
  await assert.rejects(
    run({ ...env, HEAD_SHA: BASE_SHA, RUNNER_TEMP: dir + '\n' }),
    /runner directory/,
  )
  for (const [name, source, expected, endpoint] of cases) {
    await t.test(name, async () => {
      const HEAD_SHA = await snapshot(source)
      // A different on-disk file must not affect either side.
      await writeFile(join(repo, PROJECT), 'not a project')
      const GITHUB_OUTPUT = join(dir, name + '.out')
      const code = await run({
        ...env,
        HEAD_SHA,
        GITHUB_OUTPUT,
        GITHUB_STEP_SUMMARY: join(dir, name + '.md'),
      })
      const output = (await readFile(GITHUB_OUTPUT, 'utf8')).split('\n')[0].slice(10)
      const verdict = JSON.parse(await readFile(join(output, 'result.json'), 'utf8'))
      assert.deepEqual(JSON.parse(await readFile(join(output, 'receipt.json'), 'utf8')), {
        base: env.BASE_SHA,
        head: HEAD_SHA,
        ...verdict,
      })
      assert.equal(code, expected)
      assert.equal(verdict.endpointStatus, endpoint)
      assert.equal(verdict.status, expected ? 'violation' : 'pass')
      if (name === 'b07') assert.match(verdict.problems.join(' '), /B08/)
      if (name === 'moved') assert.match(verdict.problems.join(' '), /layout/)
      if (name === 'approved') {
        assert.equal(verdict.unchanged, 8)
        assert.equal(
          await readFile(join(output, 'after-iso.svg'), 'utf8'),
          (await fixture('office-network.svg')).replaceAll('\r\n', '\n'),
        )
        assert.equal(
          await readFile(join(output, 'after-top.svg'), 'utf8'),
          (await fixture('office-network-flat.svg')).replaceAll('\r\n', '\n'),
        )
        assert.match(await readFile(join(output, 'player.html'), 'utf8'), /<html/)
      }
      if (process.env.ISOTOPO_EVIDENCE) {
        const { cp } = await import('node:fs/promises')
        const dest = join(process.env.ISOTOPO_EVIDENCE, name)
        await cp(output, dest, { recursive: true, force: false, errorOnExist: true })
        await writeFile(join(dest, 'case.isotopo.json'), source)
        await writeFile(join(dest, 'sha256'), createHash('sha256').update(source).digest('hex'))
      }
    })
  }
  await assert.rejects(run({ ...env, HEAD_SHA: await snapshot('{') }), { code: 'invalidInput' })
})
