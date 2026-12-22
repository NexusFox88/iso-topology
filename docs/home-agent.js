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
    const promptLabel = element('span', 'iso-agent-prompt-label', zh ? '发给你的 Coding Agent' : 'Paste into your coding agent');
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
    manual.href = intro.querySelector('.iso-dev-manual').getAttribute('href');
    const proof = element('a', '', zh ? '看一次真实编辑 →' : 'See a real edit →');
    proof.href = '#iso-edit-title';
    promptFooter.append(manual, proof);
    promptPanel.append(promptActions, promptCode, fallback, promptStatus, promptFooter);
    const start = intro.querySelector('.iso-primary');
    on(start, 'click', event => {
      if (!home.classList.contains('iso-home-has-prompt')) return;
      event.preventDefault(); event.stopPropagation();
      promptPanel.scrollIntoView({block: 'center', behavior: 'instant'}); promptCode.focus({preventScroll: true});
    }, {capture: true});
    const roomy = window.matchMedia('(min-width: 1000px) and (min-height: 720px)');
    const placePrompt = () => { if (roomy.matches) intro.append(promptPanel); else hero.after(promptPanel); };
    on(roomy, 'change', placePrompt); placePrompt();
    const lines = [...source.querySelectorAll('.line')];
    promptText.textContent = (lines.length ? lines.map(line => line.textContent).join('\n') : source.textContent).trim();
    const text = promptText.textContent;
    const url = text.match(/https:\/\/\S+/);
    if (url) {
      promptText.replaceChildren(document.createTextNode(text.slice(0, url.index)),
        element('span', 'iso-agent-prompt-url', url[0]),
        document.createTextNode(text.slice(url.index + url[0].length)));
    }
    home.classList.add('iso-home-has-prompt');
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
