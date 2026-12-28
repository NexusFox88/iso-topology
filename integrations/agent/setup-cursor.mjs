// Start with an empty folder. Never merge settings into an existing workspace.
import { access, constants, mkdir, readFile, realpath, stat, writeFile } from 'node:fs/promises'
import { delimiter, isAbsolute, join, resolve } from 'node:path'
import { fileURLToPath, pathToFileURL } from 'node:url'

async function executable(binary) {
  const name = process.platform === 'win32' ? 'isotopo-mcp.exe' : 'isotopo-mcp'
  const candidates = binary
    ? [resolve(binary)]
    : (process.env.PATH || '').split(delimiter).filter(isAbsolute).map((dir) => join(dir, name))
  for (const file of candidates) {
    try {
      if (!(await stat(file)).isFile()) continue
      await access(file, constants.X_OK)
      return await realpath(file)
    } catch (error) {
      if (!['ENOENT', 'ENOTDIR', 'EACCES'].includes(error.code)) throw error
    }
  }
  throw Error('Cannot find isotopo-mcp. Pass the path to the native executable after the new folder.')
}

export async function setup(folder, binary, ...extra) {
  if (!folder || extra.length) throw Error('Usage: node setup-cursor.mjs NEW_FOLDER [ISOTOPO_MCP]')
  const root = resolve(folder)
  const sample = await readFile(
    new URL('../../docs/assets/office-network/before.isotopo.json', import.meta.url),
  )
  const server = {
    command: process.execPath,
    args: [fileURLToPath(new URL('lab.mjs', import.meta.url)), '--guided', root],
    env: { ISOTOPO_MCP_BINARY: await executable(binary) },
  }
  const config = { mcpServers: { 'office-c17': server } }
  try {
    await mkdir(root, { mode: 0o700 })
  } catch (error) {
    if (error.code === 'EEXIST') throw Error('That path already exists. Choose a new folder.')
    throw error
  }
  const options = { flag: 'wx', mode: 0o600 }
  await writeFile(join(root, 'office.isotopo.json'), sample, options)
  await mkdir(join(root, '.cursor'), { mode: 0o700 })
  await writeFile(join(root, '.cursor', 'mcp.json'), JSON.stringify(config, null, 2) + '\n', options)
  console.log('Open this folder in Cursor:', root)
  console.log('Review .cursor/mcp.json and enable office-c17 for this project.')
  console.log('Ask: Use only office-c17. Read the ticket. If it moves Build 02 from A08 to B08, preview it and show the review and replay links.')
}

if (process.argv[1] && pathToFileURL(process.argv[1]).href === import.meta.url) {
  setup(...process.argv.slice(2)).catch((error) => {
    console.error(error.message)
    process.exitCode = 1
  })
}
