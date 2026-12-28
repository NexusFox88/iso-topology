import remarkTopology from '@nexusfox88/iso-topology-sdk/remark'

export default {
  title: 'Office network',
  url: 'https://example.org',
  baseUrl: '/manual/',
  trailingSlash: true,
  i18n: { defaultLocale: 'en', locales: ['en', 'zh-Hans'] },
  onBrokenLinks: 'throw',
  presets: [
    [
      'classic',
      {
        blog: false,
        docs: {
          routeBasePath: '/',
          lastVersion: 'current',
          versions: { current: { label: 'Current' }, '1.0': { label: '1.0' } },
          remarkPlugins: [
            [remarkTopology, { binary: process.env.ISOTOPO_BINARY, component: 'NetworkFigure' }],
          ],
        },
      },
    ],
  ],
  themeConfig: {
    navbar: {
      title: 'Office network',
      items: [
        { type: 'docsVersionDropdown', position: 'right' },
        { type: 'localeDropdown', position: 'right' },
      ],
    },
  },
}
