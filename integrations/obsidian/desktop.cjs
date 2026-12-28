// A synced desktop plugin may still be loaded during mobile emulation.
// Keep Node imports and the bundled WASM behind the platform check.
const { Platform, Plugin } = require('obsidian')
module.exports = Platform.isMobile ? Plugin : require('./main.js').default
