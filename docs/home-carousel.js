// The static homepage is the fallback and single source for all slide content.
(() => {
  const mounted = new Map();
  // Mintlify serves plain text reliably. Preserve the real project extension
  // when saving from either the exhibition or the gallery.
  document.addEventListener('click', async event => {
    const link = event.target.closest?.('a[download][href$=".isotopo.json.txt"]');
    if (!link || link.origin !== location.origin || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
    event.stopPropagation();
    event.preventDefault();
    const href = link.href;
    try {
      const response = await fetch(href);
      if (!response.ok) throw Error('Project unavailable');
      const text = await response.text();
      if (!JSON.parse(text).source) throw Error('Not a project');
      const a = document.createElement('a');
      a.download = href.split('/').pop().slice(0, -4);
      a.href = URL.createObjectURL(new Blob([text], {type: 'application/json'}));
      document.body.append(a);
      a.click();
      a.remove();
      setTimeout(() => URL.revokeObjectURL(a.href), 60000);
    } catch {
      location.assign(href);
    }
  }, true);
  document.addEventListener('change', event => {
    const select = event.target.closest?.('.iso-filters select');
    if (!select) return;
    const gallery = select.closest('.iso-gallery');
    const filter = select.value;
    let count = 0;
    gallery.querySelectorAll('.iso-print').forEach(item => {
      item.hidden = filter !== 'All' && item.dataset.category !== filter;
      if (!item.hidden) count++;
    });
    gallery.querySelector('.iso-filters [aria-live]').textContent = count + (count === 1 ? ' project' : ' projects');
  });
  function mount(home) {
    const hero = home.querySelector('.iso-system-hero');
    if (!hero || mounted.has(home)) return;
    const zh = home.lang === 'zh';
    const stage = hero.closest('.iso-stage');
    const art = hero.querySelector('.iso-system-art');
    const image = art.querySelector('img');
    const title = hero.querySelector('.iso-system-bar strong');
    const edit = hero.querySelector('.iso-carousel-edit');
    const order = ['databricks', 'duckdb', 'azure-jobs', 'clickhouse', 'langchain', 'aws-dual-az', 'snowflake', 'gcp-sensors', 'kubernetes-request'];
    const works = order.map(id => home.querySelector(`[data-work="${id}"]`));
    if (works.some(w => !w)) return;
    function slide(name, anchor, project) {
      const img = anchor.querySelector('img');
      return {title: name, src: img.src, width: Number(img.getAttribute('width')), height: Number(img.getAttribute('height')),
        alt: img.alt, href: anchor.getAttribute('href'), project: project.getAttribute('href'), color: anchor.style.background};
    }
    const slides = [slide(title.textContent, art, edit), ...works.map(w =>
      slide(w.querySelector('h3 a').textContent.replace('↗', '').trim(), w.querySelector('.iso-work-art'), w.querySelector('a[download]')))];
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
    const choose = button(zh ? '选择作品' : 'Choose diagram', '');
    choose.className = 'iso-browse';
    choose.setAttribute('aria-expanded', 'false');
    title.replaceWith(choose);
    choose.append(element('span','',zh ? '示例' : 'Example'), title);
    controls.append(previous, play, next);
    hero.querySelector('.iso-system-bar').append(controls);
    const picker = element('div', 'iso-carousel-picker');
    picker.setAttribute('role', 'group'); picker.setAttribute('aria-label', zh ? '选择作品' : 'Choose a diagram');
    const thumbs = slides.map((slide, i) => {
      const b = button((zh ? '查看：' : 'Show: ') + slide.title, '');
      const mini = element('img', '');
      mini.alt = '';
      mini.src = slide.src.replace(/\.svg$/, '.thumb.png');
      mini.style.background = slide.color;
      b.append(mini, element('span', '', slide.title));
      on(b, 'click', () => select(i, true)); picker.append(b); return b;
    });
    picker.hidden = true;
    const gallery = home.querySelector('.iso-view-all');
    const all = element('a', 'iso-gallery-link', zh ? '打开完整作品库 ↗' : 'Browse all examples ↗');
    all.href = gallery.href;
    picker.append(all);
    hero.append(picker);
    function browse(open) {
      picker.hidden = !open;
      choose.setAttribute('aria-expanded', String(open));
      if (open) { auto = false; schedule(); thumbs[current].focus({preventScroll: true}); }
    }
    on(choose, 'click', () => browse(picker.hidden));
    on(document, 'pointerdown', event => {
      if (!picker.hidden && !picker.contains(event.target) && !choose.contains(event.target)) browse(false);
    });
    on(hero, 'keydown', event => {
      if (event.key === 'Escape' && !picker.hidden) { browse(false); choose.focus(); }
    });
    const change = button('', '');
    change.className = 'iso-change';
    change.removeAttribute('aria-label');
    change.hidden = true;
    art.after(change);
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
      art.classList.toggle('still', !canAdvance());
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
    const mobile = matchMedia('(max-width: 620px)');
    let rendered, dispatch, queued = true, paintId = 0;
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
    function sizeDrawing() {
      if (dispatch?.anchor && rendered?.isConnected) {
        // The narrow view is the exact API → Queue → Worker path.
        rendered.setAttribute('viewBox', mobile.matches ? '-18 146 902 894' : dispatch.full);
        const anchor = dispatch.anchor.matrixTransform(rendered.getScreenCTM());
        const origin = hero.getBoundingClientRect();
        change.style.left = (anchor.x - origin.left) + 'px';
        change.style.top = (anchor.y - origin.top) + 'px';
      }
    }
    const resize = new ResizeObserver(sizeDrawing);
    resize.observe(art);
    on(mobile, 'change', sizeDrawing);
    function version(keepQueue) {
      queued = keepQueue;
      const file = keepQueue ? 'dispatch' : 'direct';
      art.href = '/assets/plates/' + file + '.svg';
      edit.href = '/assets/plates/' + file + '.isotopo.json.txt';
      edit.download = file + '.isotopo.json';
      rendered.classList.toggle('is-direct', !keepQueue);
      change.textContent = keepQueue ? (zh ? '移除队列' : 'Remove queue') : (zh ? '插入队列' : 'Add a queue');
      change.dataset.add = String(!keepQueue);
      const desc = keepQueue ? (zh ? 'API → 队列 → Worker' : 'API → Queue → Worker') : 'API → Worker';
      art.setAttribute('aria-label', (zh ? '打开大图：' : 'Open diagram: ') + desc);
      status.textContent = desc;
    }
    on(change, 'click', () => { auto = false; schedule(); version(!queued); });
    function prepareQueue(svg, before) {
      const dx = Number(svg.dataset.sceneTx) - Number(before.dataset.sceneTx);
      const dy = Number(svg.dataset.sceneTy) - Number(before.dataset.sceneTy);
      const old = before.querySelector('[data-from="api"][data-to="worker"]');
      const overlay = '[data-layer="connector-overlay"]';
      const arrow = before.querySelector(overlay).children[Number(old.dataset.connector)];
      for (const item of [old, arrow]) {
        const copy = document.importNode(item, true);
        copy.setAttribute('transform', 'translate(' + dx + ' ' + dy + ')');
        copy.classList.add('direct-link');
        svg.querySelector('[data-layer="'+item.parentNode.dataset.layer+'"]').append(copy);
      }
      for (const path of svg.querySelectorAll('[data-from]')) {
        const marker = svg.querySelector(overlay).children[Number(path.dataset.connector)];
        const via = path.dataset.from === 'queue' || path.dataset.to === 'queue';
        if (!path.classList.contains('direct-link')) {
          for (const el of [marker,path]) el.classList.add(via ? 'queue-link' : 'side-link');
        }
        // A travelling highlight follows the submitted path. Its solid base
        // remains visible even when the scene is paused mid-frame.
        const pulse = path.cloneNode();
        pulse.removeAttribute('data-connector');
        pulse.setAttribute('pathLength','100');
        pulse.classList.add('iso-flow');
        path.after(pulse);
      }
      dispatch = {full:svg.getAttribute('viewBox')};
      svg.classList.add('dispatch-drawing');
    }
    // Change title, project and full-size links together with the visible SVG.
    // A slow download must never offer a different file from the drawing.
    function showLinks(index) {
      const slide = slides[index];
      title.textContent = slide.title;
      choose.setAttribute('aria-label', slide.title + (zh ? '，选择作品' : ', choose diagram'));
      edit.title = zh ? '下载可编辑项目' : 'Download editable project';
      edit.setAttribute('aria-label', edit.title + ' · ' + slide.title);
      image.width = slide.width;
      image.height = slide.height;
      image.src = slide.src; image.removeAttribute('srcset'); image.alt = slide.alt;
      art.href = slide.href; art.style.background = slide.color;
      art.dataset.work = slide.href.split('/').pop().slice(0, -4);
      art.setAttribute('aria-label', (zh ? '打开大图：' : 'Open full-size diagram: ') + slide.title);
      edit.href = slide.project;
      edit.download = slide.project.split('/').pop().slice(0, -4);
    }
    async function draw(index) {
      const id = ++paintId;
      const slide = slides[index];
      try {
        const [original, before] = await Promise.all([artwork(slide.href), index ? null : artwork('/assets/plates/direct.svg')]);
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
        dispatch = null;
        if (!index) prepareQueue(svg, before);
        showLinks(index);
        svg.dataset.plate = art.dataset.work;
        replaceDrawing(svg);
        art.classList.add('on-paper');
        change.hidden = !!index;
        if (!index) {
          const node = svg.querySelector('[data-part-id="queue"]');
          const box = node.getBBox();
          // Ignore the transient entrance animation when placing the control.
          const relative = svg.getCTM().inverse().multiply(node.parentNode.getCTM())
            .multiply(node.transform.baseVal.getItem(0).matrix);
          dispatch.anchor = new DOMPoint(box.x + box.width/2, box.y + box.height).matrixTransform(relative);
          sizeDrawing();
          version(true);
        }
      } catch {
        if (paintId === id) {
          showLinks(index);
          finishFade();
          rendered?.remove(); rendered = null;
          art.classList.remove('on-paper');
          change.hidden = true;
        }
      }
    }
    function select(index, manual) {
      current = (index + slides.length) % slides.length;
      if (manual) auto = false;
      if (!picker.hidden) { browse(false); choose.focus({preventScroll:true}); }
      thumbs.forEach((b, i) => b.setAttribute('aria-pressed', String(i === current)));
      if (manual) status.textContent = slides[current].title;
      change.hidden = true;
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
    on(play, 'click', () => { browse(false); hover = false; auto = !auto; schedule(); });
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
      if (!hero.contains(event.target) && !picker.contains(event.target)) return;
      if (event.altKey || event.metaKey || event.ctrlKey) return;
      if (!picker.hidden) {
        const pos = thumbs.indexOf(event.target);
        if (pos >= 0 && ['ArrowLeft','ArrowRight'].includes(event.key)) {
          event.preventDefault();
          thumbs[(pos + (event.key === 'ArrowLeft' ? -1 : 1) + slides.length) % slides.length].focus();
        }
        return;
      }
      const target = {ArrowLeft: current - 1, ArrowRight: current + 1, Home: 0, End: slides.length - 1}[event.key];
      if (target !== undefined) { event.preventDefault(); select(target, true); }
    });
    let touch, suppressClick = false;
    on(art, 'pointerdown', event => {
      suppressClick = false;
      if (event.pointerType === 'touch') touch = {x: event.clientX, y: event.clientY};
    });
    on(art, 'pointerup', event => {
      if (!touch) return;
      const dx = event.clientX - touch.x, dy = event.clientY - touch.y; touch = null;
      if (Math.abs(dx) > 45 && Math.abs(dx) > Math.abs(dy) * 1.5) {
        suppressClick = true; select(current + (dx < 0 ? 1 : -1), true);
      }
    });
    on(art, 'pointercancel', () => { touch = null; });
    // Mintlify's React links retain their original href in their click handler.
    // Use the browser's native link action for the currently selected slide,
    // including modifier clicks, instead of bubbling to that stale handler.
    on(hero, 'click', event => {
      const anchor = event.target.closest('a');
      if (!anchor || !hero.contains(anchor)) return;
      if (suppressClick && anchor === art) { event.preventDefault(); suppressClick = false; }
      event.stopPropagation();
    }, {capture: true});
    on(document, 'visibilitychange', schedule);
    on(motion, 'change', () => {
      if (motion.matches) { auto = false; finishFade(); }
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
    select(0, false);
  }
  function scan() {
    for (const [home, cleanup] of mounted) {
      if (!home.isConnected) { cleanup(); mounted.delete(home); }
    }
    document.querySelectorAll('.iso-home').forEach(mount);
  }
  // Mintlify may load this script before the custom page has hydrated.
  let queued = false;
  new MutationObserver(() => {
    if (queued) return;
    queued = true; requestAnimationFrame(() => { queued = false; scan(); });
  }).observe(document.documentElement, {childList: true, subtree: true});
  scan();
})();
