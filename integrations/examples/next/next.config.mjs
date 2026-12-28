export default {
  output: 'export',
  reactStrictMode: true,
  // This example rebuilds a file: dependency without bumping its package version.
  webpack(config) {
    config.cache = false
    return config
  },
}
