// Homepage onboarding is independent of the artwork carousel.
// The localized page owns the prompt; its static copy remains usable without JS.
(() => {
  const mounted = new Map();
  function mount(home) {
    const source = home.querySelector('.iso-home-prompt-source code');
    const hero = home.querySelector('.iso-system-hero');
    if (!source?.textContent.trim() || !hero || mounted.has(home)) return;
    const zh = home.lang === 'zh';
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
    const intro = home.querySelector('.iso-dev-intro');
    const promptPanel = element('section', 'iso-agent-prompt');
    promptPanel.id = 'home-agent-prompt';
    promptPanel.setAttribute('aria-label', zh ? '用 Agent 开始绘图' : 'Start drawing with your agent');
    const preview = element('details', 'iso-prompt-preview');
    preview.append(element('summary', '', zh ? '查看提示词' : 'View prompt'));
    const promptCode = element('pre', 'iso-agent-prompt-code');
    const promptText = element('code', 'iso-agent-prompt-text');
    promptCode.tabIndex = 0;
    promptCode.setAttribute('aria-label', zh ? '可复制的完整提示词' : 'Full prompt to copy');
    promptCode.append(promptText);
    const copy = button(zh ? '复制完整提示词' : 'Copy full prompt', zh ? '复制完整提示词' : 'Copy full prompt');
    const promptActions = element('div', 'iso-agent-prompt-actions');
    const proof = element('a', '', zh ? '看 34 秒演示' : 'Watch demo · 34s');
    proof.href = '#diagram-workflow';
    proof.dataset.workflowLink = 'demo';
    promptActions.append(copy, proof);
    preview.append(promptCode);
    const promptStatus = element('span', 'iso-agent-prompt-status');
    promptStatus.setAttribute('aria-live', 'polite');
    const fallback = element('textarea', 'iso-agent-prompt-fallback');
    fallback.readOnly = true; fallback.hidden = true;
    fallback.setAttribute('aria-label', zh ? '选择并复制完整提示词' : 'Select and copy the full prompt');
    const manual = element('a', '', zh ? '手动安装 ↗' : 'Manual setup ↗');
    manual.href = intro.querySelector('.iso-dev-manual').getAttribute('href');
    const clients = element('a', 'iso-agent-clients');
    clients.href = zh ? '/zh/guides/agent-clients' : '/agent/clients';
    clients.title = zh ? '查看 Agent 接入方式' : 'See agent setup instructions';
    clients.append(element('span', 'iso-client-label', zh ? '支持的编程助手' : 'Works well with'));
    const marks = element('span', 'iso-client-list');
    for (const [name, icon] of [
      ['Claude Code', 'claudecode-color'], ['Codex', 'codex-color'],
      ['Cursor', 'cursor'], ['Antigravity CLI', 'antigravity-color']
    ]) {
      const item = element('span', 'iso-client');
      const logo = element('img', 'iso-client-logo');
      logo.src = '/assets/agents/' + icon + '.svg';
      logo.width = logo.height = 20;
      logo.alt = '';
      item.append(logo, name);
      if (marks.childElementCount) marks.append(' ');
      marks.append(item);
    }
    clients.append(marks);
    preview.append(manual);
    const compatibility = element('div', 'iso-compatibility');
    compatibility.append(clients, preview);
    promptPanel.append(promptActions, promptStatus, fallback, compatibility);
    intro.append(promptPanel);
    const lines = [...source.querySelectorAll('.line')];
    promptText.textContent = (lines.length ? lines.map(line => line.textContent).join('\n') : source.textContent).trim();
    home.classList.add('iso-home-has-prompt');
    const film = home.querySelector('.iso-film');
    const video = film?.querySelector('video');
    if (video) {
      const chapters = [...film.querySelectorAll('[data-seek]')];
      function playAt(event, seconds) {
        if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
        event.preventDefault();
        event.stopPropagation();
        video.currentTime = seconds;
        video.play().catch(() => { /* Native controls remain available. */ });
        const rect = video.getBoundingClientRect();
        if (rect.top < 115 || rect.bottom > innerHeight) video.scrollIntoView({block: 'center'});
      }
      on(proof, 'click', e => playAt(e, 0));
      for (const link of chapters) on(link, 'click', e => playAt(e, Number(link.dataset.seek)), {capture:true});
      on(video, 'timeupdate', () => {
        const active = chapters.filter(link => Number(link.dataset.seek) <= video.currentTime).pop();
        for (const link of chapters) {
          if (link === active) link.setAttribute('aria-current', 'time');
          else link.removeAttribute('aria-current');
        }
      });
      const observer = new IntersectionObserver(entries => {
        if (entries[0].intersectionRatio < .2) video.pause();
      }, {threshold: .2});
      observer.observe(video);
      abort.signal.addEventListener('abort', () => observer.disconnect(), {once:true});
    }
    on(copy, 'click', async () => {
      fallback.hidden = true; fallback.value = ''; promptStatus.textContent = '';
      const text = promptText.textContent;
      try {
        await navigator.clipboard.writeText(text);
        if (abort.signal.aborted) return;
        copy.textContent = zh ? '已复制 ✓' : 'Copied ✓';
        promptStatus.textContent = zh ? '完整提示词已复制，可以粘贴给 Agent。' : 'Full prompt copied. Paste it into your agent.';
      } catch {
        if (abort.signal.aborted) return;
        copy.textContent = zh ? '请手动复制' : 'Copy manually';
        fallback.value = text; fallback.hidden = false; fallback.focus(); fallback.select();
        promptStatus.textContent = zh ? '未能访问剪贴板，请手动复制已选中的提示词。' : 'Clipboard unavailable. Copy the selected prompt manually.';
      }
    });
    mounted.set(home, () => { abort.abort(); });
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
