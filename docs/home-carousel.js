// The static homepage is the fallback and single source for all slide content.
(() => {
  const mounted = new Map();
  // Key by the actual file, never by vendor. Other diagrams from the same
  // vendor can have entirely different nodes and saved positions.
  const editors = new Map([
    ['/assets/plates/kubernetes-request.isotopo.json', 'kubernetes'],
    ['/assets/plates/aws-dual-az.isotopo.json', 'aws'],
    ['/assets/plates/azure-hub.isotopo.json', 'azure'],
    ['/assets/plates/gcp-regions.isotopo.json', 'gcp'],
    ['/assets/office-network/office-network.isotopo.json', 'network']
  ]);
  function editorLink(project, label) {
    const slug = editors.get(project);
    if (!slug) return null;
    const a = document.createElement('a');
    a.className = 'iso-open-editor';
    a.href = 'https://nexusfox88.github.io/iso-topology/' + slug + '/';
    a.target = '_blank';
    a.rel = 'noopener';
    a.textContent = label + ' ↗';
    return a;
  }
  function addGalleryLinks(gallery) {
    initFilters(gallery);
    const zh = gallery.lang === 'zh';
    for (const actions of gallery.querySelectorAll('.iso-print-actions:not([data-editor-checked])')) {
      const file = actions.querySelector('a[download]');
      if (!file) continue;
      actions.dataset.editorChecked = '';
      const link = editorLink(file.pathname, zh ? '在线编辑' : 'Edit online');
      if (link) actions.append(link);
    }
    addOfficeLink(gallery.querySelector('.iso-collection-intro'), zh);
  }
  function addOfficeLink(row, zh) {
    if (!row || row.querySelector('.iso-open-editor')) return;
    row.append(editorLink('/assets/office-network/office-network.isotopo.json',
      zh ? '改接 C17' : 'Rewire C17'));
  }
  // Use the native download action for same-origin Studio projects. Keep
  // the framework router from overriding the selected file.
  document.addEventListener('click', event => {
    const link = event.target.closest?.('a[download][href$=".isotopo.json"]');
    if (link?.origin === location.origin) event.stopPropagation();
  }, true);
  function initFilters(gallery) {
    const row = gallery.querySelector('.iso-filters');
    if (!row || row.dataset.ready) return;
    const search = row.querySelector('input');
    const [category, task] = row.querySelectorAll('select');
    const reset = row.querySelector('button');
    if (!search || !task || !reset) return;
    row.dataset.ready = 'true';
    const key = 'iso-gallery:' + gallery.lang;
    const items = Array.from(gallery.querySelectorAll('.iso-print'), item => ({
      item, text: [item.dataset.name, item.dataset.category, item.textContent].join(' ').toLowerCase()
    }));
    function filter() {
      const terms = search.value.toLowerCase().trim().split(/\s+/);
      let count = 0;
      for (const {item, text} of items) {
        item.hidden = (category.value !== 'All' && item.dataset.category !== category.value) ||
          (task.value !== 'All' && item.dataset.task !== task.value) ||
          !terms.every(term => text.includes(term));
        if (!item.hidden) count++;
      }
      row.querySelector('[aria-live]').textContent = gallery.lang === 'zh'
        ? count + ' 个项目' : count + (count === 1 ? ' project' : ' projects');
      reset.disabled = !search.value && category.value === 'All' && task.value === 'All';
      try {
        sessionStorage.setItem(key, JSON.stringify([search.value, category.value, task.value]));
      } catch { /* Browsing without storage still supports filtering. */ }
    }
    try {
      const saved = JSON.parse(sessionStorage.getItem(key));
      if (Array.isArray(saved)) {
        search.value = saved[0] || '';
        for (const [i, select] of [category, task].entries()) {
          if ([...select.options].some(o => o.value === saved[i+1])) select.value = saved[i+1];
        }
      }
    } catch { /* Use defaults. */ }
    search.addEventListener('input', filter);
    row.addEventListener('change', filter);
    reset.addEventListener('click', () => {
      search.value = '';
      category.value = task.value = 'All';
      filter();
      search.focus();
    });
    filter();
  }
  function mount(home) {
    const hero = home.querySelector('.iso-system-hero');
    if (!hero || mounted.has(home)) return;
    const zh = home.lang === 'zh';
    const stage = hero.closest('.iso-stage');
    const art = hero.querySelector('.iso-system-art');
    const image = art.querySelector('img');
    const title = hero.querySelector('.iso-system-bar strong');
    const caption = hero.querySelector('.iso-plate-caption');
    const edit = hero.querySelector('.iso-carousel-edit');
    const note = caption.parentElement;
    addOfficeLink(home.querySelector('[data-office-editor]')?.parentElement, zh);
    const logos = new Map([
      ['kubernetes-request', 'kubernetes'], ['langchain', 'langchain'], ['aws-dual-az', 'aws'],
      ['duckdb', 'duckdb'], ['azure-hub', 'azure'], ['clickhouse', 'clickhouse'],
      ['gcp-regions', 'googlecloud'], ['databricks', 'databricks'], ['snowflake', 'snowflake']
    ]);
    const first = art.pathname.split('/').pop().replace(/\.svg$/, '');
    if (!logos.has(first)) return;
    const works = [...logos.keys()].filter(id => id !== first)
      .map(id => home.querySelector(`[data-work="${id}"]`));
    if (works.some(w => !w)) return;
    function slide(name, anchor, project, description) {
      const img = anchor.querySelector('img');
      return {title: name, description, src: img.src, width: Number(img.getAttribute('width')), height: Number(img.getAttribute('height')),
        alt: img.alt, href: anchor.getAttribute('href'), project: project.getAttribute('href'), color: anchor.style.background};
    }
    const slides = [slide(title.textContent, art, edit, caption.textContent), ...works.map(w =>
      slide(w.querySelector('h3 a').textContent.replace('↗', '').trim(), w.querySelector('.iso-work-art'), w.querySelector('a[download]'), w.querySelector('p').textContent))];
    const abort = new AbortController();
    const on = (node, event, callback, options = {}) => node.addEventListener(event, callback, {...options, signal: abort.signal});
    const element = (tag, className, text) => {
      const el = document.createElement(tag); el.className = className;
      if (text) el.textContent = text;
      return el;
    };
    const button = (label, text) => {
      const el = element('button', '', text); el.type = 'button'; el.setAttribute('aria-label', label); return el;
    };
    const controls = element('div', 'iso-carousel-controls');

    const previous = button(zh ? '上一张作品' : 'Previous diagram', zh ? '上一张' : 'Previous');
    const next = button(zh ? '下一张作品' : 'Next diagram', zh ? '下一张' : 'Next');
    const play = button('', ''); play.className = 'iso-carousel-play';
    const bar = hero.querySelector('.iso-system-bar');
    edit.textContent = zh ? '下载项目' : 'Download project';
    const picker = element('div', 'iso-carousel-picker');
    picker.setAttribute('role', 'group');
    picker.setAttribute('aria-label', zh ? '选择架构图' : 'Choose a diagram');
    const marks = slides.map((slide, i) => {
      const key = logos.get(i ? works[i-1].dataset.work : first);
      const b = button((zh ? '查看：' : 'Show: ') + slide.title, '');
      b.title = slide.title;
      b.dataset.mark = key;
      const imageMark = ['aws', 'azure', 'googlecloud'].includes(key);
      const logo = element(imageMark ? 'img' : 'i', 'iso-mark');
      if (imageMark) {
        logo.alt = '';
        logo.src = '/assets/vendors/' + key + '-color.svg';
      } else {
        logo.style.setProperty('--logo', 'url("/assets/icons/si-' + key + '.svg")');
      }
      b.append(logo, element('span', '', slide.title));
      on(b, 'click', () => select(i, true));
      picker.append(b);
      return b;
    });
    title.replaceWith(picker);
    previous.title = previous.textContent;
    next.title = next.textContent;
    controls.append(previous, play, next);
    const gallery = home.querySelector('.iso-view-all');
    const all = element('a', 'iso-gallery-link');
    all.href = gallery.href;
    all.title = zh ? '浏览全部作品' : 'Browse all diagrams';
    all.setAttribute('aria-label', all.title);
    bar.prepend(controls);
    bar.append(all);
    // Keep one accessible button per example. Move a mark by one circuit
    // while it is beyond the faded edges, so the last slide loops to the first.
    function alignLogos(previousIndex = current) {
      const gap = parseFloat(getComputedStyle(picker).columnGap);
      let length = 0;
      const centers = marks.map(mark => {
        const width = mark.offsetWidth;
        length += width + gap;
        return length - gap - width / 2;
      });
      const wrap = x => x - length * Math.round(x / length);
      const shift = wrap(centers[current] - centers[previousIndex]);
      marks.forEach((mark, i) => {
        const x = wrap(centers[i] - centers[current]);
        mark.style.left = `calc(50% + ${x}px)`;
        mark.getAnimations().filter(a => a.id === 'logo-shift').forEach(a => a.cancel());
        if (shift && !motion.matches) {
          mark.animate({translate: [shift + 'px', '0px']}, {...fade, id:'logo-shift'});
        }
      });
    }
    const status = element('span', 'iso-carousel-status');
    status.setAttribute('aria-live', 'polite'); status.setAttribute('aria-atomic', 'true'); hero.append(status);
    hero.classList.add('iso-carousel');
    hero.setAttribute('aria-roledescription', zh ? '轮播' : 'carousel');
    hero.setAttribute('aria-label', zh ? '架构图作品精选' : 'Selected architecture diagrams');
    const motion = window.matchMedia('(prefers-reduced-motion: reduce)');
    const interval = 2500;
    const fade = {duration: 420, easing: 'ease-in-out'};
    let current = 0, auto = !motion.matches, hover = false, visible = false, timer, cycle = 0;
    let readyToPlay = false;
    function canAdvance() {
      return auto && visible && !hover && !document.hidden;
    }
    function schedule() {
      const turn = ++cycle;
      clearTimeout(timer);
      const action = auto ? (zh ? '暂停' : 'Pause') : (zh ? '播放' : 'Play');
      if (play.textContent !== action) play.textContent = action;
      play.dataset.paused = String(!auto);
      play.title = action;
      play.setAttribute('aria-label', auto ? (zh ? '暂停自动轮播' : 'Pause slideshow') : (zh ? '播放作品轮播' : 'Play slideshow'));
      if (!readyToPlay || !canAdvance()) return;
      // Load and parse just the next drawing during the current hold.
      // Never replace a visible slide with a loading frame on slow networks.
      const index = (current + 1) % slides.length;
      const ready = artwork(slides[index].href).catch(() => null);
      timer = setTimeout(async () => {
        const svg = await ready;
        if (turn !== cycle || !canAdvance()) return;
        if (svg) select(index, false);
        else { auto = false; schedule(); }
      }, interval);
    }
    // Present the exported artwork on the page. The project and original SVG
    // stay intact for download. Only local, generated diagrams are inlined.
    const originals = new Map();
    function artwork(path) {
      if (!originals.has(path)) originals.set(path, fetch(path, {signal:abort.signal}).then(async res => {
        if (!res.ok) throw Error(path);
        const svg = new DOMParser().parseFromString(await res.text(), 'image/svg+xml').documentElement;
        if (svg.localName !== 'svg') throw Error(path);
        return svg;
      }).catch(err => { originals.delete(path); throw err; }));
      return originals.get(path);
    }
    let rendered, paintId = 0;
    let outgoing;
    function finishFade() {
      outgoing?.remove();
      outgoing = null;
      rendered?.getAnimations().forEach(animation => animation.cancel());
    }
    function replaceDrawing(svg) {
      finishFade();
      const old = rendered;
      rendered = svg;
      art.prepend(svg);
      if (!old) return;
      if (motion.matches || old.dataset.plate === svg.dataset.plate) {
        old.remove();
        return;
      }
      // Both drawings share the stationary grid. Only the current one accepts input.
      outgoing = old;
      old.style.pointerEvents = 'none';
      const leaving = old.animate({opacity: [1, 0]}, {...fade, fill:'forwards'});
      svg.animate({opacity: [0, 1]}, fade);
      leaving.onfinish = () => {
        old.remove();
        if (outgoing === old) outgoing = null;
      };
    }
    const resize = new ResizeObserver(() => alignLogos());
    resize.observe(picker);
    marks.forEach(mark => resize.observe(mark));
    // Change title, project and full-size links together with the visible SVG.
    // A slow download must never offer a different file from the drawing.
    function showLinks(index) {
      const slide = slides[index];
      const link = editorLink(slide.project, zh ? '编辑这张 ' + slide.title + ' 图' : 'Edit this ' + slide.title + ' diagram');
      caption.textContent = slide.description;
      note.querySelector('.iso-open-editor')?.remove();
      if (link) note.append(link);
      // Preserve this drawing across a language switch in the same tab.
      try { sessionStorage.setItem('iso-last-art', JSON.stringify({zh, project: slide.project})); } catch {}
      edit.title = zh ? '下载可编辑项目' : 'Download editable project';
      edit.setAttribute('aria-label', edit.title + ' · ' + slide.title);
      image.width = slide.width;
      image.height = slide.height;
      image.src = slide.src; image.removeAttribute('srcset'); image.alt = slide.alt;
      art.href = slide.href; art.style.background = slide.color;
      art.dataset.work = slide.href.split('/').pop().slice(0, -4);
      art.setAttribute('aria-label', (zh ? '打开大图：' : 'Open full-size diagram: ') + slide.title);
      edit.href = slide.project;
      edit.download = slide.project.split('/').pop();
    }
    async function draw(index) {
      const id = ++paintId;
      const slide = slides[index];
      try {
        const original = await artwork(slide.href);
        if (abort.signal.aborted || paintId !== id) return;
        const svg = document.importNode(original, true);
        // During the fade two SVGs may use the same local paint server names.
        const prefix = 'hero-' + id + '-';
        for (const node of svg.querySelectorAll('[id]')) node.id = prefix + node.id;
        for (const node of svg.querySelectorAll('[fill^="url"],[stroke^="url"],[filter],[mask],[clip-path]')) {
          for (const attr of node.attributes) {
            if (attr.value.startsWith('url(#')) attr.value = attr.value.replace('url(#', 'url(#' + prefix);
          }
        }
        svg.setAttribute('aria-hidden','true');
        svg.querySelector('[data-layer="canvas-bg"]')?.remove();
        showLinks(index);
        svg.dataset.plate = art.dataset.work;
        replaceDrawing(svg);
        art.classList.add('on-paper');
      } catch {
        if (paintId === id) {
          showLinks(index);
          finishFade();
          rendered?.remove(); rendered = null;
          art.classList.remove('on-paper');
        }
      }
    }
    function select(index, manual) {
      const previousIndex = current;
      current = (index + slides.length) % slides.length;
      if (manual) auto = false;
      marks.forEach((b, i) => {
        b.setAttribute('aria-pressed', String(i === current));
        b.tabIndex = i === current ? 0 : -1;
      });
      alignLogos(previousIndex);
      if (manual) status.textContent = slides[current].title;
      draw(current).then(() => {
        // Give the initial drawing its full interval even on a cold connection.
        if (!readyToPlay && !abort.signal.aborted) {
          readyToPlay = true;
          schedule();
        }
      });
      schedule();
    }
    on(previous, 'click', () => select(current - 1, true));
    on(next, 'click', () => select(current + 1, true));
    on(play, 'click', () => { hover = false; auto = !auto; schedule(); });
    // Only pause for an intentional visit. A pointer parked over the artwork
    // as the page loads should not silently disable the first rotation.
    on(hero, 'pointermove', event => {
      if (event.pointerType === 'mouse' && !hover && event.target !== play) {
        hover = true;
        schedule();
      }
    });
    on(hero, 'pointerleave', () => { hover = false; schedule(); });
    on(stage, 'click', event => {
      if (event.target.closest('.iso-agent-prompt, .iso-primary')) {
        auto = false;
        schedule();
      }
    }, {capture: true});
    on(stage, 'focusin', event => {
      if (event.target !== play) { auto = false; schedule(); }
    });
    on(stage, 'keydown', event => {
      if (!hero.contains(event.target) || event.altKey || event.metaKey || event.ctrlKey) return;
      const target = {ArrowLeft: current - 1, ArrowRight: current + 1, Home: 0, End: slides.length - 1}[event.key];
      if (target === undefined) return;
      event.preventDefault();
      select(target, true);
      if (picker.contains(event.target)) marks[current].focus({preventScroll: true});
    });
    let touch, suppressClick = false;
    on(picker, 'pointerdown', () => { auto = false; schedule(); });
    on(hero, 'pointerdown', event => {
      if (!picker.contains(event.target) && !art.contains(event.target)) return;
      suppressClick = false;
      if (event.pointerType === 'touch') touch = {x: event.clientX, y: event.clientY};
    });
    on(hero, 'pointerup', event => {
      if (!touch) return;
      const dx = event.clientX - touch.x, dy = event.clientY - touch.y; touch = null;
      if (Math.abs(dx) > 45 && Math.abs(dx) > Math.abs(dy) * 1.5) {
        suppressClick = true; select(current + (dx < 0 ? 1 : -1), true);
      }
    });
    on(hero, 'pointercancel', () => { touch = null; });
    // Mintlify's React links retain their original href in their click handler.
    // Use the browser's native link action for the currently selected slide,
    // including modifier clicks, instead of bubbling to that stale handler.
    on(hero, 'click', event => {
      if (suppressClick && (picker.contains(event.target) || art.contains(event.target))) {
        suppressClick = false;
        event.preventDefault();
        event.stopPropagation();
        return;
      }
      const anchor = event.target.closest('a');
      if (!anchor || !hero.contains(anchor)) return;
      event.stopPropagation();
    }, {capture: true});
    on(document, 'visibilitychange', schedule);
    on(motion, 'change', () => {
      if (motion.matches) { auto = false; finishFade(); alignLogos(); }
      schedule();
    });
    const observer = new IntersectionObserver(entries => { visible = entries[0].intersectionRatio >= 0.25; schedule(); }, {threshold: 0.25});
    observer.observe(hero);
    mounted.set(home, () => {
      cycle++;
      clearTimeout(timer);
      abort.abort();
      finishFade();
      observer.disconnect();
      resize.disconnect();
    });
    let start = 0;
    try {
      const last = JSON.parse(sessionStorage.getItem('iso-last-art'));
      if (last && last.zh !== zh) {
        start = Math.max(0, slides.findIndex(slide => slide.project === last.project));
        if (start) auto = false;
      }
    } catch { /* Storage can be disabled. */ }
    select(start, false);
  }
  function scan() {
    for (const [home, cleanup] of mounted) {
      if (!home.isConnected) { cleanup(); mounted.delete(home); }
    }
    document.querySelectorAll('.iso-home').forEach(mount);
    document.querySelectorAll('.iso-print-grid').forEach(grid => addGalleryLinks(grid.closest('.iso-gallery')));
  }
  // Mintlify may load this script before the custom page has hydrated.
  let queued = false;
  new MutationObserver(() => {
    if (queued) return;
    queued = true; requestAnimationFrame(() => { queued = false; scan(); });
  }).observe(document.documentElement, {childList: true, subtree: true});
  scan();
})();
