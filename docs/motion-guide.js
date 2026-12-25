// Keep the transport below the drawing. Native controls cover Check on phones.
// With scripts disabled the original video and its controls remain available.
(() => {
  // Timings and translations from tools/motion/pack.py
  const cuesSQL = [
    [150, 950, "List the available tables.", "列出可用的数据表。"],
    [950, 1900, "Read the schema.", "读取表结构。"],
    [1900, 2850, "Draft the query.", "根据表结构起草 SQL。"],
    [2850, 4850, "Check the draft before execution.", "检查 SQL 草稿，暂不执行。"],
    [4850, 5750, "Run the checked query.", "将检查过的 SQL 发给数据库。"],
    [5750, 7400, "Return the answer.", "返回查询结果。"]
  ];
  // Reuse the registration if the docs shell executes this bundle again.
  const key = Symbol.for('iso-topology.motionGuide');
  if (window[key]) return;
  const mounted = window[key] = new WeakMap();
  const selector = 'video[data-sql-walkthrough]';
  function mount(video) {
    if (mounted.has(video)) {
      const existing = mounted.get(video);
      if (existing && video.nextElementSibling !== existing) video.after(existing);
      return;
    }
    if (!video.canPlayType('video/mp4')) return;
    mounted.set(video, null);
    const zh = location.pathname.startsWith('/zh/');
    const make = (tag, text) => {
      const el = document.createElement(tag);
      if (text) el.textContent = text;
      return el;
    };
    const bar = make('div');
    bar.className = 'iso-motion-guide';
    const toggle = make('button');
    const slider = make('input');
    slider.type = 'range';
    slider.min = slider.value = '0';
    slider.step = '0.01';
    slider.setAttribute('aria-label', zh ? '视频进度' : 'Video time');
    const clock = make('span');
    clock.setAttribute('aria-hidden', 'true');
    const full = make('a', zh ? '原片 ↗' : 'MP4 ↗');
    full.href = video.src;
    const cues = make('div');
    const caption = make('div');
    caption.className = 'iso-motion-caption';
    cues.className = 'iso-motion-seek';
    bar.append(caption, toggle, slider, clock, full, cues);
    const sync = () => {
      toggle.textContent = video.paused ? (zh ? '播放' : 'Play') : (zh ? '暂停' : 'Pause');
      slider.value = String(video.currentTime);
      clock.textContent = video.currentTime.toFixed(2) + ' s';
      slider.setAttribute('aria-valuetext', clock.textContent);
      const ms = Math.round(video.currentTime * 1000);
      const step = cuesSQL.find(([from, to]) => ms >= from && ms < to);
      const line = step ? step[zh ? 3 : 2] : video.getAttribute('aria-label');
      if (caption.textContent !== line) caption.textContent = line;
    };
    const inspect = at => {
      video.pause();
      video.currentTime = at;
      sync();
    };
    // Use the very same sampled instants as the SQL engineering download.
    for (const [at, name] of [[4.40, 'Check'], [5.42, 'Run SQL']]) {
      const cue = make('button', at.toFixed(2) + ' s · ' + name);
      cue.type = 'button';
      cue.onclick = () => inspect(at);
      cues.append(cue);
    }
    toggle.type = 'button';
    const fallback = () => {
      mounted.set(video, null);
      video.controls = true;
      bar.remove();
      video.removeEventListener('click', play);
    };
    function play() {
      if (video.paused) video.play().catch(error => {
        if (error.name !== 'AbortError') fallback();
      });
      else video.pause();
    }
    toggle.onclick = play;
    slider.oninput = () => inspect(slider.valueAsNumber);
    function ready() {
      if (!Number.isFinite(video.duration) || video.duration < 5.42 || !video.isConnected) return;
      slider.max = String(video.duration);
      sync();
      if (video.nextElementSibling?.classList.contains('iso-motion-guide')) return;
      mounted.set(video, bar);
      video.after(bar);
      video.controls = false;
      video.addEventListener('click', play);
      for (const event of ['timeupdate', 'play', 'pause', 'ended', 'seeked']) video.addEventListener(event, sync);
      video.addEventListener('error', fallback, {once: true});
    }
    if (video.readyState >= 1) ready();
    else video.addEventListener('loadedmetadata', ready, {once: true});
  }
  function scan() {
    // Mintlify can replace server-rendered video elements during hydration.
    // Remove controls belonging to discarded media before mounting a new one.
    document.querySelectorAll('.iso-motion-guide').forEach(bar => {
      if (mounted.get(bar.previousElementSibling) !== bar) bar.remove();
    });
    document.querySelectorAll(selector).forEach(mount);
  }
  new MutationObserver(records => {
    if (records.some(r => [...r.addedNodes, ...r.removedNodes].some(n => n.nodeType === 1))) scan();
  }).observe(document.documentElement, {subtree: true, childList: true});
  scan();
})();
