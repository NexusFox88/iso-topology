import { createElement } from 'react'
import { websiteTree } from './website.js'

// No effects, shadow DOM or worker. Custom render functions stay on the
// host's side of the server/client boundary.
export function WebsiteMap({ map, ...options }) {
  return websiteTree(createElement, map, options)
}
