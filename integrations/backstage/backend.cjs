const { createBackendPlugin, coreServices } = require('@backstage/backend-plugin-api')
const { catalogServiceRef } = require('@backstage/plugin-catalog-node')
const { stringifyEntityRef } = require('@backstage/catalog-model')
const { topologyHandler } = require('./handler.cjs')

exports.createTopologyPlugin = function createTopologyPlugin({ load }) {
  return createBackendPlugin({
    pluginId: 'iso-topology',
    register(env) {
      env.registerInit({
        deps: {
          httpRouter: coreServices.httpRouter,
          httpAuth: coreServices.httpAuth,
          catalog: catalogServiceRef,
        },
        async init({ httpRouter, httpAuth, catalog }) {
          httpRouter.use(topologyHandler({ httpAuth, catalog, stringifyEntityRef, load }))
        },
      })
    },
  })
}
