// The static homepage is the fallback and single source for all slide content.
(() => {
  const mounted = new Map();
  function mount(home) {
    const hero = home.querySelector('.iso-system-hero');
    const works = [...home.querySelectorAll('.iso-work')];
    if (!hero || !works.length || mounted.has(home)) return;
    const zh = home.lang === 'zh';
    const art = hero.querySelector('.iso-system-art');
    const image = art.querySelector('img');
    const title = hero.querySelector('.iso-system-bar strong');
    const edit = hero.querySelector('.iso-system-bar > a');
    const caption = hero.querySelector('.iso-system-caption > p');
    const links = [...hero.querySelectorAll('.iso-system-caption > div > a')];
    // Keep authored paths portable across previews and the legacy host.
    const slides = [{title: title.textContent, src: image.src, width: Number(image.getAttribute('width')), height: Number(image.getAttribute('height')),
      alt: image.alt, href: art.getAttribute('href'), description: caption.textContent,
      page: links[0].getAttribute('href'), source: links[2].getAttribute('href'), edit: edit.getAttribute('href'), color: art.style.background || '#0B0B0E'},
      ...works.map(work => ({
        title: work.querySelector('h3 a').textContent.replace('↗', '').trim(),
        width: Number(work.querySelector('img').getAttribute('width')),
        height: Number(work.querySelector('img').getAttribute('height')),
        src: work.querySelector('img').src, alt: work.querySelector('img').alt,
        href: work.querySelector('.iso-work-art').getAttribute('href'),
        description: work.querySelector('.iso-work-copy > p').textContent,
        page: work.querySelector('h3 a').getAttribute('href'),
        source: work.querySelector('.iso-work-actions a:nth-child(2)').getAttribute('href'),
        edit: work.querySelector('.iso-work-actions a:nth-child(3)').getAttribute('href'),
        color: work.querySelector('.iso-work-art').style.background,
      }))];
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
    const count = element('span', 'iso-carousel-count');
    const previous = button(zh ? '上一张作品' : 'Previous diagram', '←');
    const next = button(zh ? '下一张作品' : 'Next diagram', '→');
    const play = button('', ''); play.className = 'iso-carousel-play';
    controls.append(count, previous, play, next);
    hero.querySelector('.iso-system-bar').append(controls);
    edit.classList.add('iso-carousel-edit');
    edit.textContent = zh ? '模板说明 ↗' : 'Template guide ↗';
    hero.querySelector('.iso-system-caption > div').append(edit);
    links[0].textContent = zh ? '架构说明' : 'Details';
    links[1].textContent = zh ? '看大图 ↗' : 'Full size ↗';
    links[2].textContent = zh ? '下载图源 ↓' : 'Source ↓';
    const picker = element('div', 'iso-carousel-picker');
    picker.setAttribute('role', 'group'); picker.setAttribute('aria-label', zh ? '选择作品' : 'Choose a diagram');
    const thumbs = slides.map((slide, i) => {
      const b = button((zh ? '查看：' : 'Show: ') + slide.title, '');
      b.textContent = slide.title;
      on(b, 'click', () => select(i, true)); picker.append(b); return b;
    });
    hero.append(picker);
    const status = element('span', 'iso-carousel-status');
    status.setAttribute('aria-live', 'polite'); status.setAttribute('aria-atomic', 'true'); hero.append(status);
    hero.classList.add('iso-carousel');
    hero.setAttribute('aria-roledescription', zh ? '轮播' : 'carousel');
    hero.setAttribute('aria-label', zh ? '架构图作品精选' : 'Selected architecture diagrams');
    // Size the entire player, including its controls, inside the initial viewport.
    // Document coordinates keep scrolling from changing the artwork's size.
    const fit = () => {
      if (!hero.isConnected) return;
      const viewport = window.visualViewport?.height || window.innerHeight;
      const top = hero.getBoundingClientRect().top + window.scrollY;
      const height = Math.max(0, Math.floor(viewport - top - 8));
      const value = `${height}px`;
      if (hero.style.getPropertyValue('--iso-player-height') !== value) {
        hero.style.setProperty('--iso-player-height', value);
      }
    };
    const resize = new ResizeObserver(fit);
    resize.observe(home.querySelector('.iso-dev-intro'));
    on(window, 'resize', fit);
    if (window.visualViewport) on(window.visualViewport, 'resize', fit);
    document.fonts.ready.then(fit);
    fit();
    const motion = window.matchMedia('(prefers-reduced-motion: reduce)');
    const stage = hero.closest('.iso-stage');
    const accents = {
      'langchain-agent-loop': '#7ac7ff', 'clickhouse-hub': '#faff69',
      'duckdb-workbench': '#141414', 'e2b-code-lab': '#ff642d',
      'daytona-dev-workspace': '#58baff', 'deepseek-tool-loop': '#3156df',
      'posthog-event-factory': '#153969'
    };
    const root = document.documentElement;
    let current = 0, auto = false, hover = hero.matches(':hover'), visible = false, timer;
    function schedule() {
      clearTimeout(timer);
      play.textContent = auto ? 'Ⅱ' : '▷';
      play.setAttribute('aria-label', auto ? (zh ? '暂停自动轮播' : 'Pause slideshow') : (zh ? '播放作品轮播' : 'Play slideshow'));
      if (auto && !hover && visible && !document.hidden) {
        timer = setTimeout(() => {
          if (image.complete && image.naturalWidth) select(current + 1, false);
          else schedule();
        }, 6500);
      }
    }
    function select(index, manual) {
      current = (index + slides.length) % slides.length;
      if (manual) auto = false;
      const slide = slides[current];
      // Extend the actual SVG canvas to the edges of the spread.
      stage.style.setProperty('--paper', slide.color);
      const [red, green, blue] = slide.color.match(/\d+/g).map(Number);
      const light = 0.213*red + 0.715*green + 0.072*blue > 170;
      stage.classList.toggle('iso-paper-light', light);
      stage.dataset.art = slide.href.split('/').pop().split('.')[0];
      stage.style.setProperty('--accent', accents[stage.dataset.art] || (light ? '#162b32' : '#9eeddb'));
      root.style.setProperty('--gallery-paper', slide.color);
      root.style.setProperty('--gallery-ink', light ? '#171b21' : '#d9eafa');
      title.textContent = slide.title;
      image.width = slide.width;
      image.height = slide.height;
      image.src = slide.src; image.removeAttribute('srcset'); image.alt = slide.alt;
      art.href = slide.href; art.style.background = slide.color;
      art.setAttribute('aria-label', (zh ? '打开大图：' : 'Open full-size diagram: ') + slide.title);
      caption.textContent = slide.description; edit.href = slide.edit;
      links[0].href = slide.page; links[1].href = slide.href; links[2].href = slide.source;
      count.textContent = `${String(current + 1).padStart(2, '0')} / ${slides.length}`;
      thumbs.forEach((b, i) => b.setAttribute('aria-pressed', String(i === current)));
      // Scroll only the thumbnail rail, never the page or keyboard focus.
      const b = thumbs[current];
      picker.scrollTo({left: b.offsetLeft - picker.offsetLeft - (picker.clientWidth - b.clientWidth) / 2, behavior: 'instant'});
      if (manual) status.textContent = `${current + 1} / ${slides.length}: ${slide.title}`;
      schedule();
    }
    on(previous, 'click', () => select(current - 1, true));
    on(next, 'click', () => select(current + 1, true));
    on(play, 'click', () => { auto = !auto; schedule(); });
    on(hero, 'mouseenter', () => { hover = true; schedule(); });
    on(hero, 'mouseleave', () => { hover = false; schedule(); });
    on(hero, 'focusin', event => { if (event.target !== play) { auto = false; schedule(); } });
    on(hero, 'keydown', event => {
      if (event.altKey || event.metaKey || event.ctrlKey) return;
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
    on(motion, 'change', () => { if (motion.matches) auto = false; schedule(); });
    const observer = new IntersectionObserver(entries => { visible = entries[0].isIntersecting; schedule(); }, {threshold: 0.15});
    observer.observe(hero);
    mounted.set(home, () => {
      root.style.removeProperty('--gallery-paper');
      root.style.removeProperty('--gallery-ink');
      clearTimeout(timer);
      abort.abort();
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
