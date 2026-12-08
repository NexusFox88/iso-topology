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
    const slides = [{title: title.textContent, src: image.src,
      alt: image.alt, href: art.href, description: caption.textContent,
      page: links[0].href, source: links[2].href, edit: edit.href, color: art.style.background || '#0B0B0E'},
      ...works.map(work => ({
        title: work.querySelector('h3 a').textContent.replace('↗', '').trim(),
        src: work.querySelector('img').src, alt: work.querySelector('img').alt,
        href: work.querySelector('.iso-work-art').href,
        description: work.querySelector('.iso-work-copy > p').textContent,
        page: work.querySelector('h3 a').href,
        source: work.querySelector('.iso-work-actions a:nth-child(2)').href,
        edit: work.querySelector('.iso-work-actions a:nth-child(3)').href,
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
      const thumb = element('img', ''); thumb.src = slide.src; thumb.alt = ''; thumb.loading = 'lazy';
      thumb.width = 100; thumb.height = 64; thumb.style.background = slide.color;
      b.append(thumb, element('span', '', slide.title));
      on(b, 'click', () => select(i, true)); picker.append(b); return b;
    });
    hero.append(picker);
    const status = element('span', 'iso-carousel-status');
    status.setAttribute('aria-live', 'polite'); status.setAttribute('aria-atomic', 'true'); hero.append(status);
    hero.classList.add('iso-carousel');
    hero.setAttribute('aria-roledescription', zh ? '轮播' : 'carousel');
    hero.setAttribute('aria-label', zh ? '架构图作品精选' : 'Selected architecture diagrams');
    const intro = home.querySelector('.iso-dev-intro');
    const promptPanel = element('section', 'iso-agent-prompt');
    promptPanel.id = 'home-agent-prompt';
    promptPanel.setAttribute('aria-label', zh ? '用 Agent 修改当前作品' : 'Edit this example with your agent');
    const promptLabel = element('span', 'iso-agent-prompt-label', zh ? '用你的 Agent 试一试' : 'Try with your agent');
    const promptCode = element('pre', 'iso-agent-prompt-code');
    const promptText = element('code', 'iso-agent-prompt-text');
    promptCode.tabIndex = 0;
    promptCode.setAttribute('aria-label', zh ? '可复制的完整提示词' : 'Full prompt to copy');
    promptCode.append(promptText);
    const copy = button(zh ? '复制提示词' : 'Copy prompt', zh ? '复制提示词' : 'Copy prompt');
    const promptActions = element('div', 'iso-agent-prompt-actions');
    promptActions.append(promptLabel, copy);
    const promptStatus = element('span', 'iso-agent-prompt-status');
    promptStatus.setAttribute('aria-live', 'polite');
    const fallback = element('textarea', 'iso-agent-prompt-fallback');
    fallback.readOnly = true; fallback.hidden = true;
    fallback.setAttribute('aria-label', zh ? '选择并复制完整提示词' : 'Select and copy the full prompt');
    const promptFooter = element('div', 'iso-agent-prompt-footer');
    const manual = element('a', '', zh ? '手动安装 ↗' : 'Manual setup ↗');
    manual.href = intro.querySelector('.iso-dev-manual').href;
    const proof = element('a', '', zh ? '看一次真实编辑 →' : 'See a real edit →');
    proof.href = '#iso-edit-title';
    promptFooter.append(manual, proof);
    promptPanel.append(promptActions, promptCode, fallback, promptStatus, promptFooter);
    const start = intro.querySelector('.iso-primary');
    on(start, 'click', event => {
      if (!home.classList.contains('iso-home-has-prompt')) return;
      event.preventDefault(); event.stopPropagation();
      auto = false; schedule();
      promptPanel.scrollIntoView({block: 'center', behavior: 'instant'}); promptCode.focus({preventScroll: true});
    }, {capture: true});
    const roomy = window.matchMedia('(min-width: 1000px) and (min-height: 720px)');
    const placePrompt = () => { if (roomy.matches) intro.append(promptPanel); else hero.after(promptPanel); };
    on(roomy, 'change', placePrompt); placePrompt();
    let prompts = window.isoHomepagePrompts || {};
    function updatePrompt() {
      const slide = slides[current];
      const id = new URL(slide.edit).hash.slice(1);
      const entry = prompts[id];
      promptPanel.dataset.case = id;
      home.classList.toggle('iso-home-has-prompt', !!entry);
      promptText.textContent = entry ? (zh ? entry.prompt_zh : entry.prompt)
        : (zh ? '打开“模板说明”，获取当前模板的提示词。' : 'Open “Template guide” for this template’s prompt.');
      const text = promptText.textContent;
      const url = text.match(/https:\/\/\S+/);
      if (url) {
        promptText.replaceChildren(document.createTextNode(text.slice(0, url.index)),
          element('span', 'iso-agent-prompt-url', url[0]),
          document.createTextNode(text.slice(url.index + url[0].length)));
      }
      promptCode.scrollTop = 0;
      copy.disabled = !entry;
      copy.textContent = zh ? '复制提示词' : 'Copy prompt';
      promptStatus.textContent = ''; fallback.hidden = true; fallback.value = '';
    }
    on(window, 'iso-home-prompts-ready', () => { prompts = window.isoHomepagePrompts || {}; updatePrompt(); });
    on(copy, 'click', async () => {
      auto = false; schedule();
      const id = promptPanel.dataset.case;
      const entry = prompts[id];
      if (!entry) return;
      const text = promptText.textContent;
      try {
        await navigator.clipboard.writeText(text);
        if (abort.signal.aborted || promptPanel.dataset.case !== id) return;
        copy.textContent = zh ? '已复制 ✓' : 'Copied ✓';
        promptStatus.textContent = zh ? '完整提示词已复制，可以粘贴给 Agent。' : 'Full prompt copied. Paste it into your agent.';
      } catch {
        if (abort.signal.aborted || promptPanel.dataset.case !== id) return;
        copy.textContent = zh ? '请手动复制' : 'Copy manually';
        fallback.value = text; fallback.hidden = false; fallback.focus(); fallback.select();
        promptStatus.textContent = zh ? '未能访问剪贴板，请手动复制已选中的提示词。' : 'Clipboard unavailable. Copy the selected prompt manually.';
      }
    });
    on(promptPanel, 'focusin', () => { auto = false; schedule(); });
    on(promptPanel, 'mouseenter', () => { promptHover = true; schedule(); });
    on(promptPanel, 'mouseleave', () => { promptHover = false; schedule(); });
    // Size the entire player, including its controls, inside the initial viewport.
    // Document coordinates keep scrolling from changing the artwork's size.
    const fit = () => {
      if (!hero.isConnected) return;
      const viewport = window.visualViewport?.height || window.innerHeight;
      const top = hero.getBoundingClientRect().top + window.scrollY;
      const height = Math.max(0, Math.floor(viewport - top - 16));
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
    let current = 0, auto = !motion.matches, hover = hero.matches(':hover'), visible = false, promptHover = false, timer;
    function schedule() {
      clearTimeout(timer);
      play.textContent = auto ? 'Ⅱ' : '▷';
      play.setAttribute('aria-label', auto ? (zh ? '暂停自动轮播' : 'Pause slideshow') : (zh ? '播放作品轮播' : 'Play slideshow'));
      if (auto && !hover && !promptHover && visible && !document.hidden) {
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
      updatePrompt();
      title.textContent = slide.title;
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
    mounted.set(home, () => { clearTimeout(timer); abort.abort(); observer.disconnect(); resize.disconnect(); });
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
