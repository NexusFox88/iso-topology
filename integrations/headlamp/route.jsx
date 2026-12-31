import React from 'react'
import { registerRoute } from '@kinvolk/headlamp-plugin/lib'
import { component } from './viewer.mjs'
import { snapshots } from './demo.mjs'

registerRoute({
  path: '/checkout-diagrams',
  name: 'Checkout diagrams',
  exact: true,
  component: component(React, snapshots),
})
