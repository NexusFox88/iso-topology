// Progressive enhancement of the real source, revision and report examples.
(() => {
  const mounted = new Map();
  function mount(home) {
    const source = home.querySelector('.iso-source-demo');
    const revision = home.querySelector('.iso-revision-preview');
    if (!source || !revision || !window.isoWorkflowEvidence || !home.querySelector('.iso-studio-recording video') || mounted.has(home)) return;
    const evidence = window.isoWorkflowEvidence;
    const checks = evidence.checks;
    const urls = [];
    const abort = new AbortController();
    const on = (el, name, fn) => el.addEventListener(name, fn, {signal: abort.signal});
    const zh = home.lang === 'zh';
    const canvas = source.querySelector('.iso-source-canvas');
    const choices = [...source.querySelectorAll('[data-source-id]')];
    choices.forEach(b => { b.disabled = true; });
    fetch('/assets/articles/queue-edit/after.svg', {signal: abort.signal})
      .then(r => { if (!r.ok) throw Error('Missing diagram'); return r.text(); }).then(text => {
      if (!home.isConnected || abort.signal.aborted) return;
      const svg = new DOMParser().parseFromString(text, 'image/svg+xml').documentElement;
      if (svg.localName !== 'svg') return;
      // Only this repository's generated SVG is loaded; keep the native image fallback on failure.
      svg.setAttribute('role', 'img');
      svg.setAttribute('aria-label', zh ? '选中节点与源文件对应' : 'Selected node corresponds to the source excerpt');
      canvas.replaceChildren(document.importNode(svg, true));
      function choose(id) {
        if (!checks.excerpts[id]) return;
        source.querySelector('code').textContent = checks.excerpts[id];
        source.dataset.selected = id;
        choices.forEach(b => b.setAttribute('aria-pressed', String(b.dataset.sourceId === id)));
        canvas.querySelectorAll('[data-part-id]').forEach(n => { n.style.opacity = n.dataset.partId === id ? '1' : '.48'; });
        canvas.querySelectorAll('[data-connector]').forEach(n => { n.style.opacity = n.dataset.from === id || n.dataset.to === id ? '1' : '.35'; });
      }
      choices.forEach(b => { b.disabled = false; on(b, 'click', () => choose(b.dataset.sourceId)); });
      on(canvas, 'click', e => { const node = e.target.closest('[data-part-id]'); if (node) choose(node.dataset.partId); });
      choose('queue');
    }).catch(() => { /* The source excerpt, full source and native image remain readable. */ });
    const image = revision.querySelector('img');
    const project = revision.querySelector('[data-revision-project]');
    const buttons = [...revision.querySelectorAll('[data-revision]')];
    buttons.forEach(b => on(b, 'click', () => {
      const name = b.dataset.revision;
      image.src = `/assets/articles/queue-edit/${name}.svg`;
      image.alt = name === 'before' ? (zh ? '修改前：API 直接连接 Worker。' : 'Before: API connects directly to Worker.') : (zh ? '修改后：API → Queue → Worker。' : 'After: API → Queue → Worker.');
      project.href = `https://raw.githubusercontent.com/NexusFox88/iso-topology/main/docs/assets/articles/queue-edit/${name}.isotopo.json`;
      buttons.forEach(item => item.setAttribute('aria-pressed', String(item === b)));
    }));
    // The selected URL belongs to the native link, not the framework's original handler.
    project.addEventListener('click', event => event.stopPropagation(), {capture: true, signal: abort.signal});
    home.querySelectorAll('.iso-workflow-section a').forEach(link => {
      const filename = new URL(link.href).pathname.split('/').pop();
      if (!(filename in evidence.files) && !link.hasAttribute('data-revision-project')) return;
      link.addEventListener('click', event => {
        if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
        const name = new URL(link.href).pathname.split('/').pop();
        if (!(name in evidence.files)) return;
        event.preventDefault(); event.stopImmediatePropagation();
        const type = name.endsWith('.json') ? 'application/json' : 'text/plain';
        const url = URL.createObjectURL(new Blob([evidence.files[name]], {type}));
        urls.push(url);
        const download = document.createElement('a'); download.href = url; download.download = name;
        document.body.append(download); download.click(); download.remove();
      }, {capture: true, signal: abort.signal});
    });
    const video = home.querySelector('.iso-studio-recording video');
    video.querySelectorAll('track').forEach(track => track.remove());
    for (const [lang, text] of Object.entries(evidence.captions)) {
      const track = document.createElement('track');
      track.kind = 'captions'; track.srclang = lang; track.label = lang === 'zh' ? '中文' : 'English';
      track.default = lang === (zh ? 'zh' : 'en');
      const url = URL.createObjectURL(new Blob([text], {type: 'text/vtt'}));
      urls.push(url); track.src = url; video.append(track);
    }
    mounted.set(home, () => { abort.abort(); urls.forEach(url => URL.revokeObjectURL(url)); });
  }
  function scan() {
    for (const [home, cleanup] of mounted) if (!home.isConnected) { cleanup(); mounted.delete(home); }
    document.querySelectorAll('.iso-home').forEach(mount);
  }
  let queued = false;
  new MutationObserver(() => {
    if (queued) return;
    queued = true; requestAnimationFrame(() => { queued = false; scan(); });
  }).observe(document.documentElement, {childList: true, subtree: true});
  window.addEventListener("iso-workflow-evidence-ready", scan);
  scan();
})();
