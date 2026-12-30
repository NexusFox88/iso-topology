// Homepage onboarding is independent of the artwork carousel.
// The localized page owns the prompt; its static copy remains usable without JS.
(() => {
  const mounted = new Map();
  const element = (tag, className, text) => {
    const el = document.createElement(tag); el.className = className;
    if (text) el.textContent = text;
    return el;
  };
  // Switch between saved projects. Publish the image, caption and download
  // links together, only after the new image has decoded.
  function mountExamples(home, on, zh) {
    const route = home.querySelector('.iso-route');
    const zones = home.querySelector('.iso-zones');
    if (!route || !zones) return;
    function sheet(section) {
      const art = section.querySelector('.iso-sheet');
      const project = section.querySelector('a[download$=".isotopo.json"]');
      const svg = section.querySelector('a[download$=".svg"]');
      const folder = new URL('.', art.href).pathname;
      // Mintlify's router retains the original URL when an anchor changes.
      on(section, 'click', event => {
        if (event.target.closest('a.iso-sheet,a[download]')) event.stopPropagation();
      }, {capture:true});
      const message = element('p', 'iso-sheet-error');
      message.setAttribute('role', 'status');
      section.append(message);
      let pending = 0;
      return async (id, alt, update) => {
        const request = ++pending;
        const img = new Image();
        img.src = folder + id + '.svg';
        img.alt = alt;
        section.setAttribute('aria-busy', 'true');
        message.textContent = '';
        try {
          await img.decode();
        } catch {
          if (request === pending) {
            message.textContent = zh ? '图片加载失败，请重试。' : 'Could not load the diagram. Try again.';
            section.removeAttribute('aria-busy');
            return false;
          }
          return;
        }
        if (!home.isConnected || request !== pending) return;
        const previous = art.querySelector('img');
        art.replaceChildren(img);
        if (previous.complete && !matchMedia('(prefers-reduced-motion: reduce)').matches) {
          previous.alt = '';
          art.append(previous);
          const fade = previous.animate([{opacity: 1}, {opacity: 0}], {duration: 240});
          fade.onfinish = () => previous.remove();
        }
        art.href = img.src;
        project.href = folder + id + '.isotopo.json';
        project.download = id + '.isotopo.json';
        if (svg) { svg.href = img.src; svg.download = id + '.svg'; }
        update();
        section.removeAttribute('aria-busy');
        return true;
      };
    }
    const showRoute = sheet(route);
    const move = route.querySelector('.iso-route-controls button');
    const lines = route.querySelector('.iso-route-lines');
    const heading = route.querySelector('.iso-route-review > span');
    const summary = route.querySelector('[aria-live]');
    const original = {
      heading: heading.textContent, label: move.textContent, alt: route.querySelector('img').alt, summary: summary.textContent,
      lines: [...lines.children]
    };
    const task = zh
      ? '打开 primary.isotopo.json，只把 Reports 的读取目标从 Primary 改为 Replica。保留订单写入、主从同步和四个节点的位置。另存为 replica.isotopo.json，检查差异并导出 SVG。'
      : 'Open primary.isotopo.json. Move only the Reports read from Primary to Replica. Preserve order writes, replication and all four positions. Save as replica.isotopo.json, review the diff and export SVG.';
    const copy = element('button', '', zh ? '复制修改要求' : 'Copy task');
    copy.type = 'button';
    copy.setAttribute('aria-live', 'polite');
    const label = copy.textContent;
    const fallback = element('p', 'iso-route-task', task);
    fallback.hidden = true;
    route.querySelector('.iso-route-resources').prepend(copy);
    route.querySelector('.iso-route-review').append(fallback);
    on(copy, 'click', async () => {
      try {
        await navigator.clipboard.writeText(task);
        copy.textContent = zh ? '已复制' : 'Copied';
        setTimeout(() => { copy.textContent = label; }, 1800);
      } catch {
        fallback.hidden = false;
        window.getSelection()?.selectAllChildren(fallback);
      }
    });
    move.hidden = false;
    let changed = false;
    on(move, 'click', async () => {
      changed = !changed;
      const alt = zh ? '订单写入主库，主库同步到副本，报表从副本读取。'
        : 'Orders writes to Primary. Reports reads from Replica. Replication is unchanged.';
      const shown = await showRoute(changed ? 'replica' : 'primary', changed ? alt : original.alt, () => {
        route.toggleAttribute('data-edited', changed);
        move.textContent = changed ? (zh ? '撤销修改' : 'Undo change') : original.label;
        heading.textContent = changed ? 'replica.isotopo.json' : original.heading;
        if (changed) {
          lines.replaceChildren(
            element('span', 'iso-route-old', '- reports.port-back → primary.port-front'),
            element('span', 'iso-route-new', '+ reports.port-right → replica.port-front')
          );
          summary.textContent = zh ? '已切到副本。订单仍写入主库，主库仍同步到副本。' : 'Reports now reads from Replica. Orders still writes to Primary, and replication is unchanged.';
        } else {
          lines.replaceChildren(...original.lines);
          summary.textContent = original.summary;
        }
      });
      if (shown === false) changed = route.hasAttribute('data-edited');
    });

    const showZones = sheet(zones);
    const controls = zones.querySelector('.iso-zone-switches');
    const [distribution, outage] = controls.querySelectorAll('button');
    const count = zones.querySelector('.iso-zone-foot strong');
    const result = zones.querySelector('.iso-zone-foot p span');
    const names = zones.querySelectorAll('.iso-zone-key b');
    const frames = ['01-concentrated', '02-zone-a-down', '03-distributed', '04-zone-a-down'];
    controls.hidden = false;
    // Retain both inputs if the visitor changes placement and outage in
    // quick succession. The labels and files still reflect the visible frame.
    const selected = new Set();
    for (const toggle of [distribution, outage]) {
      on(toggle, 'click', async () => {
        if (selected.has(toggle)) selected.delete(toggle);
        else selected.add(toggle);
        const even = selected.has(distribution);
        const down = selected.has(outage);
        const frame = (even ? 2 : 0) + Number(down);
        const a = even ? 4 : 8;
        const b = even ? 4 : 2;
        const alt = zh ? ('A 区 ' + a + ' 个 Pod' + (down ? ' 下线' : '') + '，B、C 区各 ' + b + ' 个。')
          : (a + ' pods in A' + (down ? ' are offline' : '') + ', ' + b + ' each in B and C.');
        const shown = await showZones(frames[frame], alt, () => {
          distribution.setAttribute('aria-checked', String(even));
          outage.setAttribute('aria-checked', String(down));
          zones.toggleAttribute('data-outage', down);
          names[0].textContent = down ? (zh ? '离线' : 'Offline') : a;
          names[1].textContent = names[2].textContent = b;
          count.textContent = (down ? 12 - a : 12) + ' / 12';
          result.textContent = down
            ? (zh ? '个 Pod 仍在线，尚未重新调度。' : 'pods remain before rescheduling.')
            : (even ? (zh ? '个 Pod 在线，每区 4 个。' : 'pods online. Four in each zone.')
              : (zh ? '个 Pod 在线，其中 8 个都在 A 区。' : 'pods online. Eight share zone A.'));
        });
        if (shown === false) {
          selected.clear();
          for (const button of [distribution, outage]) {
            if (button.getAttribute('aria-checked') === 'true') selected.add(button);
          }
        }
      });
    }
  }

  function mount(home) {
    const source = home.querySelector('.iso-home-prompt-source code');
    const hero = home.querySelector('.iso-system-hero');
    if (!source?.textContent.trim() || !hero || mounted.has(home)) return;
    const zh = home.lang === 'zh';
    const abort = new AbortController();
    const on = (node, event, callback, options = {}) => node.addEventListener(event, callback, {...options, signal: abort.signal});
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
    const trial = element('a', '', zh ? '试改一条线 ↓' : 'Try an edit ↓');
    trial.href = '#try-an-edit';
    promptActions.append(copy, trial);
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
    const setup = element('a', 'iso-manual-link', zh ? '手动安装 ↗' : 'Install ↗');
    setup.href = manual.href;
    preview.append(manual);
    const compatibility = element('div', 'iso-compatibility');
    compatibility.append(clients, preview, setup);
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
    const paste = button(copy.getAttribute('aria-label'), copy.textContent);
    async function copyPrompt() {
      fallback.hidden = true; fallback.value = ''; promptStatus.textContent = '';
      const text = promptText.textContent;
      try {
        await navigator.clipboard.writeText(text);
        if (abort.signal.aborted) return;
        paste.textContent = copy.textContent = zh ? '已复制 ✓' : 'Copied ✓';
        promptStatus.textContent = zh ? '完整提示词已复制，可以粘贴给 Agent。' : 'Full prompt copied. Paste it into your agent.';
      } catch {
        if (abort.signal.aborted) return;
        paste.textContent = copy.textContent = zh ? '请手动复制' : 'Copy manually';
        fallback.value = text; fallback.hidden = false; fallback.focus(); fallback.select();
        promptStatus.textContent = zh ? '未能访问剪贴板，请手动复制已选中的提示词。' : 'Clipboard unavailable. Copy the selected prompt manually.';
      }
    }
    on(copy, 'click', copyPrompt);
    on(paste, 'click', copyPrompt);
    mountExamples(home, on, zh);
    const install = home.querySelector('.iso-install');
    if (install) {
      const command = install.querySelector('span');
      const copyInstall = button(zh ? '复制安装命令' : 'Copy install command', zh ? '复制' : 'Copy');
      on(copyInstall, 'click', async () => {
        try {
          await navigator.clipboard.writeText(command.textContent);
          copyInstall.textContent = zh ? '已复制 ✓' : 'Copied ✓';
        } catch {
          const range = document.createRange();
          range.selectNodeContents(command);
          const selection = window.getSelection();
          selection.removeAllRanges();
          selection.addRange(range);
          copyInstall.textContent = zh ? '手动复制' : 'Copy manually';
        }
      });
      install.append(copyInstall);
      home.querySelector('.iso-start-links').prepend(paste);
    }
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
