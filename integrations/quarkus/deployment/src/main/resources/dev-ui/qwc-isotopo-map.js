import { componentMap } from 'build-time-data'
import { connectionState } from 'connection-state'
import { ComponentMap } from './view.js'

class QwcIsotopoMap extends ComponentMap {
  connectedCallback() {
    this.mount(componentMap)
    this.observe = async () => {
      if (!connectionState.current.isConnected) return
      const version = (this.version = Date.now())
      try {
        // Build-time modules are immutable in the module cache after a dev-mode restart.
        const resource = new URL('../iso-topology-quarkus-data.js', import.meta.url)
        resource.searchParams.set('reload', version)
        const data = await import(resource.href)
        if (this.isConnected && this.version === version) this.refresh(data.componentMap)
      } catch {
        if (this.isConnected && this.version === version)
          this.notice('Could not refresh. Reload the Dev UI.')
      }
    }
    connectionState.addObserver(this.observe)
  }
  disconnectedCallback() {
    connectionState.removeObserver(this.observe)
    super.disconnectedCallback()
  }
}
customElements.define('qwc-isotopo-map', QwcIsotopoMap)
