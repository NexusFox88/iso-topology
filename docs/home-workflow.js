// Progressive enhancement of the real source, revision and report examples.
(() => {
  const mounted = new Map();
  // Replay the exact route geometry from two saved revisions. Both exports
  // share world coordinates but have different SVG origins and viewBoxes.
  function replay(before, after, revision, zh, on, signal, setRevision) {
    const edit = revision.closest('.iso-edit-demo');
    const labels = zh
      ? ['API 直连 Worker', '移除直连', '在空位插入 Queue', '接入 API', '连接 Worker', '重新打开项目，核对导出结果']
      : ['API calls Worker directly', 'Remove the direct path', 'Place Queue in the open space',
         'Connect API to Queue', 'Connect Queue to Worker', 'Reopen the project and compare exports'];
    function route(svg, from, to) {
      const line = svg.querySelector(`[data-from="${from}"][data-to="${to}"]`);
      const arrow = svg.querySelector('[data-layer="connector-overlay"]').children[Number(line.dataset.connector)];
      return {line, arrow, length: line.getTotalLength()};
    }
    const direct = route(before, 'api', 'worker');
    const inbound = route(after, 'api', 'queue');
    const outbound = route(after, 'queue', 'worker');
    const queue = [...after.querySelectorAll('[data-part-id="queue"]')];
    for (const key of ['line', 'arrow']) {
      const dx = Number(after.dataset.sceneTx) - Number(before.dataset.sceneTx);
      const dy = Number(after.dataset.sceneTy) - Number(before.dataset.sceneTy);
      direct[key].setAttribute('transform', `translate(${dx} ${dy})`);
      inbound[key].parentNode.append(direct[key]);
    }
    for (const edge of [direct, inbound, outbound]) {
      const guide = edge.line.cloneNode();
      for (const key of ['data-from','data-to','data-connector','data-route']) guide.removeAttribute(key);
      guide.classList.add('route-guide');
      edge.line.before(guide);
      edge.guide = guide;
    }
    after.setAttribute('aria-hidden', 'true');
    after.classList.add('iso-playback');
    const caption = document.createElement('span');
    const timeline = document.createElement('input');
    timeline.type = 'range';
    timeline.min = 0; timeline.max = 10000; timeline.step = 10;
    timeline.setAttribute('aria-label', zh ? '修改进度' : 'Edit timeline');
    const toggle = document.createElement('button');
    toggle.type = 'button';
    const strip = document.createElement('div');
    strip.className = 'iso-transport';
    strip.append(toggle, caption, timeline);
    revision.append(after, strip);
    const image = revision.querySelector('img');
    const changes = [...edit.querySelectorAll('.iso-revision-diff code span')];
    for (const [i,line] of changes.entries()) {
      line.setAttribute('role','button'); line.tabIndex = 0;
      const inspect = () => { time = [1750,5600,7350][i]; playing = false; sync(); };
      on(line,'click',inspect);
      on(line,'keydown', ev => {
        if (ev.key === 'Enter' || ev.key === ' ') { ev.preventDefault(); inspect(); }
      });
    }
    const motion = matchMedia('(prefers-reduced-motion: reduce)');
    let time = motion.matches ? 10000 : 0, last, frame, playing = !motion.matches, visible = false;
    function ink({line, arrow, length, guide}, fraction, highlight) {
      guide.style.opacity = fraction > 0 && fraction < 1 ? '.75' : '0';
      line.style.strokeDasharray = String(length);
      line.style.strokeDashoffset = String((1 - fraction) * length);
      line.style.opacity = fraction ? '1' : '0';
      arrow.style.opacity = fraction >= .998 ? '1' : '0';
      line.style.stroke = highlight || '';
      arrow.style.fill = highlight || '';
      line.style.strokeWidth = highlight ? '6' : '';
    }
    function draw() {
      const progress = (at, duration) => Math.max(0, Math.min(1, (time - at) / duration));
      const step = [1400, 2950, 4400, 5950, 7700].filter(t => t <= time).length;
      const version = step === 0 ? 'before' : step === 5 ? 'after' : 'change';
      if (revision.dataset.state !== version) {
        revision.dataset.state = version;
        setRevision(version);
      }
      if (caption.textContent !== labels[step]) caption.textContent = labels[step];
      timeline.value = time;
      timeline.setAttribute('aria-valuetext', labels[step]);
      timeline.style.setProperty('--progress', time / 100 + '%');
      const label = playing ? (zh ? '暂停' : 'Pause') :
        time >= 10000 ? (zh ? '重播' : 'Replay') : (zh ? '播放' : 'Play');
      if (toggle.textContent !== label) toggle.textContent = label;
      ink(direct, 1 - progress(1850, 1020), step === 1 ? '#FF937F' : '');
      const appear = progress(2950, 810);
      queue.forEach(node => {
        node.style.opacity = appear;
        node.style.translate = '0 ' + (-38 * (1 - appear) ** 2) + 'px';
      });
      ink(inbound, progress(4400, 1120), step === 3 ? '#86ffcf' : '');
      ink(outbound, progress(5950, 1250), step === 4 ? '#86ffcf' : '');
      changes.forEach((line, i) => {
        const start = [1, 3, 4][i];
        line.classList.toggle('is-current', step === start);
        line.classList.toggle('is-pending', step < start);
      });
      edit.classList.toggle('is-verified', step === 5);
    }
    function tick(now) {
      if (last !== null) time = Math.min(10000, time + now - last);
      last = now;
      if (time >= 10000) playing = false;
      draw();
      if (playing) frame = requestAnimationFrame(tick);
    }
    function sync() {
      cancelAnimationFrame(frame);
      last = null;
      draw();
      if (playing && visible && !document.hidden) frame = requestAnimationFrame(tick);
    }
    const observer = new IntersectionObserver(entries => {
      visible = entries[0].intersectionRatio >= .45;
      sync();
    }, {threshold: .45});
    observer.observe(revision);
    on(document, 'visibilitychange', sync);
    on(motion, 'change', () => {
      if (motion.matches) { playing = false; time = 10000; sync(); }
    });
    on(toggle, 'click', () => {
      if (time >= 10000) time = 0;
      playing = !playing;
      sync();
    });
    on(timeline, 'input', () => { playing = false; time = Number(timeline.value); sync(); });
    signal.addEventListener('abort', () => { observer.disconnect(); cancelAnimationFrame(frame); }, {once:true});
    sync();
    image.hidden = true;
    return name => {
      time = name === 'before' ? 0 : 10000;
      playing = false;
      sync();
    };
  }

  function mount(home) {
    const source = home.querySelector('.iso-source-demo');
    const revision = home.querySelector('.iso-revision-preview');
    if (!source || !revision || !window.isoWorkflowEvidence || !home.querySelector('.iso-studio-recording video') || mounted.has(home)) return;
    const evidence = window.isoWorkflowEvidence;
    const checks = evidence.checks;
    const urls = [];
    const abort = new AbortController();
    const on = (el, name, fn, options = {}) => el.addEventListener(name, fn, {...options, signal: abort.signal});
    const zh = home.lang === 'zh';
    const video = home.querySelector('.iso-studio-recording video');
    const screen = new IntersectionObserver(entries => {
      if (!entries[0].isIntersecting) video.pause();
    });
    screen.observe(video);
    abort.signal.addEventListener('abort', () => screen.disconnect(), {once:true});
    const note = home.querySelector('#routing-note');
    const label = home.querySelector('.iso-warning-label');
    if (note && label) {
      const toggle = document.createElement('button');
      toggle.className = label.className;
      toggle.textContent = label.textContent;
      toggle.type = 'button';
      toggle.setAttribute('aria-controls', note.id);
      toggle.setAttribute('aria-expanded', 'false');
      label.replaceWith(toggle);
      note.hidden = true;
      on(toggle, 'click', () => {
        note.hidden = !note.hidden;
        toggle.setAttribute('aria-expanded', String(!note.hidden));
      });
    }
    const canvas = source.querySelector('.iso-source-canvas');
    const choice = source.querySelector('select');
    choice.disabled = true;
    const revised = fetch('/assets/articles/queue-edit/after.svg', {signal: abort.signal})
      .then(r => { if (!r.ok) throw Error('Missing diagram'); return r.text(); }).then(text => {
      if (!home.isConnected || abort.signal.aborted) return;
      const svg = new DOMParser().parseFromString(text, 'image/svg+xml').documentElement;
      if (svg.localName !== 'svg') throw Error('Invalid diagram');
      return svg;
    });
    revised.then(svg => {
      if (!svg || !home.isConnected) return;
      // Only this repository's generated SVG is loaded; keep the native image fallback on failure.
      svg.setAttribute('role', 'img');
      svg.setAttribute('aria-label', zh ? '选中节点与源文件对应' : 'Selected node corresponds to the source excerpt');
      // The replay and source now share a page. Keep SVG clip and paint
      // references local to the inspector even when both views are visible.
      const ids = new Set([...svg.querySelectorAll('[id]')].map(n => n.id));
      for (const n of svg.querySelectorAll('*')) {
        if (n.id) n.id = 'inspect-' + n.id;
        for (const a of n.attributes) {
          if (a.value.startsWith('url(#') && ids.has(a.value.slice(5,-1))) a.value = a.value.replace('url(#','url(#inspect-');
        }
      }
      canvas.replaceChildren(document.importNode(svg, true));
      function choose(id) {
        if (!checks.excerpts[id]) return;
        source.querySelector('code').textContent = checks.excerpts[id];
        source.dataset.selected = id;
        choice.value = id;
        canvas.querySelectorAll('[data-part-id]').forEach(n => {
          n.classList.toggle('in-focus', n.dataset.partId === id);
          n.classList.toggle('selectable', Object.hasOwn(checks.excerpts, n.dataset.partId));
        });
        canvas.querySelectorAll('[data-connector]').forEach(n => { n.style.opacity = n.dataset.from === id || n.dataset.to === id ? '1' : '.35'; });
      }
      choice.disabled = false;
      on(choice, 'change', () => choose(choice.value));
      on(canvas, 'click', e => { const node = e.target.closest('[data-part-id]'); if (node) choose(node.dataset.partId); });
      choose('queue');
    }).catch(() => { /* The source excerpt, full source and native image remain readable. */ });
    const image = revision.querySelector('img');
    const project = revision.querySelector('[data-revision-project]');
    const buttons = [...revision.querySelectorAll('[data-revision]')];
    function setRevision(name) {
      buttons.forEach(item => item.setAttribute('aria-pressed', String(item.dataset.revision === name)));
      project.hidden = name === 'change';
      if (project.hidden) return;
      image.src = `/assets/articles/queue-edit/${name}.svg`;
      image.alt = name === 'before' ? (zh ? '修改前：API 直接连接 Worker。' : 'Before: API connects directly to Worker.') : (zh ? '修改后：API → Queue → Worker。' : 'After: API → Queue → Worker.');
      project.href = `https://raw.githubusercontent.com/NexusFox88/iso-topology/main/docs/assets/articles/queue-edit/${name}.isotopo.json`;
      project.textContent = name === 'before' ? (zh ? '原项目 ↓' : 'Original project ↓') : (zh ? '修改后项目 ↓' : 'Revised project ↓');
    }
    let selectRevision = setRevision;
    let manual;
    buttons.forEach(button => on(button, 'click', () => {
      manual = button.dataset.revision;
      selectRevision(manual);
    }));
    const original = fetch('/assets/articles/queue-edit/before.svg', {signal: abort.signal})
      .then(r => r.text()).then(text => new DOMParser().parseFromString(text, 'image/svg+xml').documentElement);
    Promise.all([original, revised]).then(([before, after]) => {
      if (!after || abort.signal.aborted || !home.isConnected) return;
      selectRevision = replay(document.importNode(before, true), document.importNode(after, true),
        revision, zh, on, abort.signal, setRevision);
      if (manual) selectRevision(manual);
    }).catch(() => { /* Native comparison and downloads remain usable. */ });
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
  // Some documentation renderers keep <source> but strip <track>.
  // Respect native tracks and the offline Studio replay's embedded captions.
  function restoreCaptions(video) {
    for (const lang of ['en', 'zh']) {
      if (video.querySelector('track[srclang="' + lang + '"]')) continue;
      const src = video.getAttribute('data-caption-' + lang);
      if (!src) continue;
      const track = document.createElement('track');
      track.kind = 'captions';
      track.srclang = lang;
      track.label = lang === 'zh' ? '中文' : 'English';
      track.default = video.getAttribute('data-caption-default') === lang;
      track.src = src;
      video.append(track);
    }
  }
  // Keep native playback available without JS, but show the entire diagram
  // until the visitor asks to play it. The control bar covers the last node.
  const previews = new WeakSet();
  function preview(button) {
    if (previews.has(button)) return;
    const video = button.parentElement.querySelector('video');
    if (!video || !video.paused || video.currentTime) return;
    previews.add(button);
    video.controls = false;
    button.hidden = false;
    function restore() {
      button.hidden = true;
      video.controls = true;
    }
    video.addEventListener('play', restore, {once:true});
    button.addEventListener('click', () => {
      restore();
      video.focus({preventScroll:true});
      video.play().catch(restore);
    }, {once:true});
  }
  function scan() {
    for (const [home, cleanup] of mounted) if (!home.isConnected) { cleanup(); mounted.delete(home); }
    document.querySelectorAll('.iso-workbench').forEach(mount);
    document.querySelectorAll('.iso-playback .iso-watch').forEach(preview);
    document.querySelectorAll('video[data-caption-en]').forEach(restoreCaptions);
  }
  let queued = false;
  new MutationObserver(() => {
    if (queued) return;
    queued = true; requestAnimationFrame(() => { queued = false; scan(); });
  }).observe(document.documentElement, {childList: true, subtree: true});
  window.addEventListener("iso-workflow-evidence-ready", scan);
  scan();
})();
