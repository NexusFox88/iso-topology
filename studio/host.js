// Resolve fetch at call time. The standalone playground can provide its
// own transport and need not connect to an isotopo serve process.
function studioRequest(url, options) {
  return fetch(url, options);
}

// Only the native Studio binding can write the served file. A raw source
// uses its original bytes. A project carries its own layout history.
function studioHTTPFile(request, format, project) {
  function layoutOf(data) {
    if (!data.layout_state || typeof data.layout_state !== 'object' || Array.isArray(data.layout_state)) {
      throw Error('Missing project layout');
    }
    return JSON.stringify(data.layout_state);
  }
  return {
    async read(tag) {
      const response = await request('/api/source');
      if (!response.ok) return;
      const raw = await response.text();
      const data = project ? JSON.parse(raw) : {source: raw};
      if (typeof data.source !== 'string') throw Error('Missing project source');
      return {
        source: data.source,
        layout: project ? layoutOf(data) : 'null',
        tag: response.headers.get('ETag') || tag,
      };
    },
    async write({source, layout}, tag) {
      const headers = tag ? {'If-Match': tag} : {};
      let body = source;
      if (project) {
        headers['Content-Type'] = 'application/json';
        body = JSON.stringify({source, previous: JSON.parse(layout), reflow: false});
      }
      const response = await request('/api/save?format=' + encodeURIComponent(format),
        {method: 'POST', headers, body});
      if (!response.ok) {
        // A lost response body must not turn a precondition failure into a retry.
        const message = await response.text().catch(() => '');
        return {conflict: response.status === 412, error: message.trim() || 'HTTP ' + response.status};
      }
      return {
        layout: project ? layoutOf(await response.json()) : layout,
        tag: response.headers.get('ETag') || tag,
      };
    },
  };
}

// Local storage can be unavailable (private browsing, disabled storage,
// or quota limits). It is recovery only, never a successful file save.
function studioDraftStore(key, project, storage) {
  return {
    read() {
      try {
        const text = storage().getItem(key);
        return text && project ? JSON.parse(text) : text;
      } catch (_) { return null; }
    },
    write(value) {
      try { storage().setItem(key, project ? JSON.stringify(value) : value); } catch (_) {}
    },
    clear() {
      try { storage().removeItem(key); } catch (_) {}
    },
  };
}
