// Offline Office exercise. Only the new Office directory contains a Git working tree.
import { execFileSync } from 'node:child_process'
import { createHash } from 'node:crypto'
import {
  readFileSync,
  writeFileSync,
  mkdirSync,
  lstatSync,
  realpathSync,
  constants,
  copyFileSync,
  readdirSync,
  existsSync,
  mkdtempSync,
  renameSync,
  rmSync,
} from 'node:fs'
import { join, dirname } from 'node:path'
import { fileURLToPath, pathToFileURL } from 'node:url'
import { tmpdir } from 'node:os'
import { propose } from './integrations/agent/c17.mjs'
import { blob, reviewCommits } from './integrations/action/run.js'

const root = dirname(fileURLToPath(import.meta.url))
const office = join(root, 'Office')
const template = join(root, 'template')
const path = 'Network/office.isotopo.json'
const doc = join(office, path)
const proposal = join(office, 'Network/proposal')
const original = readFileSync(join(root, 'docs/assets/office-network/before.isotopo.json'))
const exe = process.platform === 'win32' ? '.exe' : ''
const binary = join(root, 'bin/isotopo' + exe)
const server = join(root, 'bin/isotopo-mcp' + exe)
const policy = 'policy.json'
const sha = (bytes) => createHash('sha256').update(bytes).digest('hex')
const baseHash = sha(original)
const versions = JSON.parse(readFileSync(join(root, 'versions.json')))
const fresh = { flag: 'wx', mode: 0o600 }
const gitEnv = {
  PATH: process.env.PATH,
  HOME: root,
  LANG: 'C',
  // Git for Windows rejects Node's device namespace. Use the kit's empty config on every OS.
  GIT_CONFIG_GLOBAL: join(root, 'gitconfig'),
  SystemRoot: process.env.SystemRoot,
  TEMP: process.env.TEMP,
  TMP: process.env.TMP,
  GIT_CONFIG_NOSYSTEM: '1',
  GIT_TERMINAL_PROMPT: '0',
  GIT_NO_LAZY_FETCH: '1',
  GIT_AUTHOR_NAME: 'Office exercise',
  GIT_COMMITTER_NAME: 'Office exercise',
  GIT_AUTHOR_EMAIL: '',
  GIT_COMMITTER_EMAIL: '',
}
function git(args, options = {}) {
  return execFileSync(
    'git',
    [
      '-c',
      'core.hooksPath=/dev/null',
      '-c',
      'core.autocrlf=false',
      '-c',
      'core.fsmonitor=false',
      ...args,
    ],
    { cwd: office, stdio: ['pipe', 'pipe', 'pipe'], encoding: 'utf8', env: gitEnv, ...options },
  ).trim()
}
function check(ok, message) {
  if (!ok) throw Error(message)
}
function ordinary(p) {
  const info = lstatSync(p)
  check(
    realpathSync(p) === p && info.isFile() && info.size <= 2 * 1024 * 1024,
    'Use regular local files inside the exercise.',
  )
  return readFileSync(p)
}
function source() {
  check(
    realpathSync(office) === office &&
      lstatSync(join(office, '.git')).isDirectory() &&
      realpathSync(join(office, '.git')) === join(office, '.git'),
    'Open the original exercise directory.',
  )
  check(
    // Git and Node may use different Windows names for the same directory.
    // Ask Git whether this cwd is the worktree root without comparing path strings.
    git(['rev-parse', '--is-inside-work-tree']) === 'true' &&
      git(['rev-parse', '--show-prefix']) === '',
    'Unexpected working tree.',
  )
  check(
    git(['remote']) === '' && git(['branch', '--show-current']) === 'main',
    'Use a fresh offline exercise with no remotes.',
  )
  return ordinary(doc)
}
function clean(expected) {
  check(
    sha(source()) === expected,
    'The saved project has changed. Preserve your copy. Start again in a fresh unzip.',
  )
  check(
    !git(['status', '--porcelain', '--untracked-files=no']),
    'Review local edits first. The exercise will not discard changes.',
  )
  check(
    sha(ordinary(join(office, policy))) === versions.policy,
    'This exercise needs its original ticket policy.',
  )
}
// Only copy regular files into a fresh, private directory. Keep Unicode paths
// intact on Windows and never follow a symlink out of the extracted kit.
function copyTree(from, to) {
  check(lstatSync(from).isDirectory(), 'Expected a local directory.')
  for (const item of readdirSync(from, { withFileTypes: true })) {
    const src = join(from, item.name)
    const dest = join(to, item.name)
    if (item.isDirectory()) {
      mkdirSync(dest, { mode: 0o700 })
      copyTree(src, dest)
    } else {
      check(item.isFile(), 'Unpack a fresh copy without links or special files.')
      copyFileSync(src, dest, constants.COPYFILE_EXCL)
    }
  }
}
function setup() {
  execFileSync('git', ['--version'], { env: gitEnv })
  check(!existsSync(office), 'Office already exists. Open Current.html or unpack a fresh copy.')
  mkdirSync(office, { mode: 0o700 })
  copyTree(template, office)
  mkdirSync(dirname(doc), { recursive: true })
  writeFileSync(doc, original, fresh)
  writeFileSync(
    join(office, '.gitignore'),
    '.obsidian/\nNetwork/.cursor/\nNetwork/proposal/\nNetwork/office-draft*.isotopo.json\nNetwork/iso-views-*.json\n.DS_Store\n',
    fresh,
  )
  git(['init', '-q', '-b', 'main'])
  git(['add', '--', path, policy, '.gitignore', 'Cable schedule.md', 'Build 02.md', 'Rack view.md'])
  git(['commit', '-qm', 'C17 before the move · A08'])
  clean(baseHash)
  console.log('Open Office as a vault or in your IDE. Start with Cable schedule.md.')
  console.log('Only local Git history was created. Nothing was installed globally.')
  refresh()
}
function cursor() {
  clean(baseHash)
  const folder = dirname(doc)
  const cfg = join(folder, '.cursor')
  mkdirSync(cfg, { mode: 0o700 })
  const service = {
    command: process.execPath,
    args: [join(root, 'integrations/agent/lab.mjs'), '--guided', folder],
    env: { ISOTOPO_MCP_BINARY: server },
  }
  writeFileSync(
    join(cfg, 'mcp.json'),
    JSON.stringify({ mcpServers: { 'office-c17': service } }, null, 2) + '\n',
    fresh,
  )
  console.log(
    'Open Office/Network alone in Cursor. Inspect .cursor/mcp.json before enabling office-c17. Keep that file private.',
  )
}
async function preview() {
  clean(baseHash)
  const result = await propose({ path: doc, output: proposal, server, handoff: true })
  check(
    result.status === 'pending-review' && result.unchanged === 8 && !result.moved,
    'Review did not preserve the rest of the office.',
  )
  clean(baseHash)
  console.log(
    'Review the proposal in Office/Network/proposal/review.html. The shared project is still at A08.',
  )
}
function proposedCommit(base, bytes, scratch) {
  const env = { ...gitEnv, GIT_INDEX_FILE: join(scratch, 'review-index') }
  const id = git(['hash-object', '-w', '--stdin'], { input: bytes })
  git(['read-tree', base], { env })
  git(['update-index', '--add', '--cacheinfo', '100644,' + id + ',' + path], { env })
  const tree = git(['write-tree'], { env })
  return git(['commit-tree', tree, '-p', base], { input: 'C17 cable proposal\n' })
}
async function review(cmd) {
  clean(baseHash)
  const base = git(['rev-parse', 'HEAD'])
  let bytes = ordinary(join(proposal, 'candidate.isotopo.json'))
  if (cmd === 'mistake') {
    check(
      sha(bytes) === versions.approved,
      'Start the B07 exercise with the unchanged B08 proposal.',
    )
    bytes = Buffer.from(bytes.toString('utf8').replace('C17 · B08', 'C17 · B07'))
  }
  const scratch = mkdtempSync(join(tmpdir(), 'c17-git-'))
  try {
    const head = proposedCommit(base, bytes, scratch)
    check(git(['diff', '--name-only', base, head]) === path, 'Expected exactly one changed file.')
    const from = join(scratch, 'report')
    const { verdict } = await reviewCommits({
      root: office,
      base,
      head,
      project: path,
      policyPath: policy,
      binary,
      version: versions.cli,
      output: from,
    })
    const receipt = JSON.parse(readFileSync(join(from, 'receipt.json')))
    check(
      receipt.base === base &&
        receipt.head === head &&
        receipt.before === baseHash &&
        receipt.after === sha(bytes),
      'Review does not match this revision.',
    )
    const report = mkdtempSync(join(root, cmd === 'mistake' ? 'B07-' : 'Review-'))
    copyTree(from, report)
    console.log(pathToFileURL(join(report, 'index.html')).href)
    console.log(
      'Endpoint check:',
      receipt.endpointStatus,
      '· Ticket:',
      receipt.status,
      '· Unchanged routes:',
      receipt.unchanged,
    )
    if (verdict.status !== 'pass') {
      process.exitCode = 1
      console.error(receipt.problems.join('\n'))
      return
    }
    check(
      cmd !== 'mistake' &&
        receipt.status === 'pass' &&
        receipt.unchanged === 8 &&
        receipt.moved === 0 &&
        sha(bytes) === versions.approved,
      'Only the original approved B08 proposal can be applied.',
    )
    if (cmd !== 'accept') return
    clean(baseHash)
    check(
      git(['rev-parse', 'HEAD']) === base &&
        sha(ordinary(join(proposal, 'candidate.isotopo.json'))) === receipt.after,
      'The proposal or HEAD changed. Review again.',
    )
    git(['merge', '--ff-only', head])
    clean(versions.approved)
    console.log('Accepted locally. Refresh the notes.')
    refresh()
  } finally {
    rmSync(scratch, { recursive: true, force: true })
  }
}
function rollback() {
  clean(versions.approved)
  const head = git(['rev-parse', 'HEAD'])
  check(
    git(['diff', '--name-only', head + '^', head]) === path,
    'The last commit contains other changes.',
  )
  const previous = blob(git(['rev-parse', head + '^']), path, office)
  check(sha(previous) === baseHash, 'The previous revision is not A08.')
  git(['revert', '--no-edit', head])
  clean(baseHash)
  console.log('Restored A08 in a new local commit. Existing publications remain snapshots.')
  refresh()
}
function refresh() {
  try {
    publish()
  } catch (error) {
    throw Error(
      'Git saved this revision, but the site did not refresh. Check the error, then run node office.mjs publish. ' +
        error.message,
    )
  }
}
function pointer(name) {
  const href = name + '/index.html'
  return (
    '<!doctype html><html lang="en"><meta charset="utf-8"><title>Office network</title><meta http-equiv="refresh" content="0; url=' +
    href +
    '"><a href="' +
    href +
    '">Open this Office revision</a></html>'
  )
}
function publish() {
  const state = sha(source())
  check(
    state === versions.approved || state === baseHash,
    'Publish only the known revisions in this exercise.',
  )
  clean(state)
  const head = git(['rev-parse', 'HEAD'])
  const out = mkdtempSync(join(root, '.building-'))
  try {
    const snapshot = join(out, 'office.isotopo.json')
    const contents = blob(head, path, office)
    check(sha(contents) === state, 'Commit and working tree differ.')
    writeFileSync(snapshot, contents, fresh)
    for (const view of ['top', 'iso']) {
      const folder = join(out, view)
      execFileSync(binary, ['render', '--projection', view, snapshot, folder], { stdio: 'pipe' })
      const svg = readFileSync(join(folder, 'topology.svg'))
      check(
        sha(svg) === versions.views[state][view],
        'Unexpected ' + view + ' diagram. Check the installed version.',
      )
      writeFileSync(join(out, view + '.svg'), svg, fresh)
      rmSync(folder, { recursive: true })
    }
    const label = state === baseHash ? 'A08' : 'B08'
    const html = readFileSync(join(root, 'page.html'), 'utf8')
      .replaceAll('__LABEL__', label)
      .replaceAll('__COMMIT__', head)
    writeFileSync(join(out, 'index.html'), html, fresh)
    clean(state)
    check(git(['rev-parse', 'HEAD']) === head, 'HEAD moved during export.')
    const dest = join(root, 'Site-' + label + '-' + head.slice(0, 8))
    if (existsSync(dest)) {
      for (const f of ['index.html', 'office.isotopo.json', 'iso.svg', 'top.svg'])
        check(
          sha(ordinary(join(dest, f))) === sha(ordinary(join(out, f))),
          'A published file changed. Preserve the folder and move it aside before retrying.',
        )
    } else renameSync(out, dest)
    const link = join(root, 'Current.html')
    if (existsSync(link)) {
      const saved = ordinary(link).toString('utf8')
      const name = saved.match(/Site-(?:A08|B08)-[a-f0-9]{8}/)?.[0]
      check(
        name && pointer(name) === saved,
        'Current.html was edited. Move it aside before retrying.',
      )
    }
    const staging = mkdtempSync(join(root, '.link-'))
    try {
      writeFileSync(join(staging, 'redirect'), pointer(dest.slice(root.length + 1)), fresh)
      renameSync(join(staging, 'redirect'), link)
    } finally {
      rmSync(staging, { recursive: true, force: true })
    }
    console.log(pathToFileURL(join(dest, 'index.html')).href)
  } finally {
    rmSync(out, { recursive: true, force: true })
  }
}
const commands = {
  start: setup,
  cursor,
  propose: preview,
  review,
  mistake: review,
  accept: review,
  rollback,
  publish,
}
const action = process.argv[2]
try {
  check(
    process.platform + '-' + process.arch === versions.platform,
    'This download is for ' + versions.platform + '. Choose the kit for your computer.',
  )
  check(Number(process.versions.node.split('.')[0]) >= 22, 'Use Node.js 22 or later.')
  check(
    Object.hasOwn(commands, action) && process.argv.length === 3,
    'Choose one command: ' + Object.keys(commands).join(', '),
  )
  await commands[action](action)
} catch (e) {
  console.error(e.message)
  process.exitCode = 2
}
