// Without this enhancement both drawings, their captions and downloads are visible.
// Delegate clicks because the manual swaps articles during client navigation.
(() => {
  document.documentElement.classList.add('iso-projections');
  // Production wraps images in its own zoom trigger. Capture the link
  // before that trigger opens a second lightbox underneath the SVG dialog.
  document.addEventListener('click', event => {
    const link = event.target.closest?.('.iso-drawing > a');
    if (link && link.closest('.iso-blueprint') && !event.defaultPrevented &&
        !event.metaKey && !event.ctrlKey && !event.altKey && !event.shiftKey &&
        window.HTMLDialogElement && HTMLDialogElement.prototype.showModal) {
      event.preventDefault();
      event.stopPropagation();
      enlarge(link);
      return;
    }
    const button = event.target.closest?.('.iso-blueprint button');
    if (!button) return;
    const sheet = button.closest('.iso-blueprint');
    const swap = sheet.querySelector('[data-swap]');
    const compare = sheet.querySelector('[data-pair]');
    const zh = sheet.lang === 'zh';
    if (button === swap) {
      const iso = sheet.classList.toggle('is-isometric');
      swap.textContent = iso ? (zh ? '切到平面图' : 'Show plan') : (zh ? '切到等距图' : 'Show isometric');
    } else if (button === compare) {
      const both = sheet.classList.toggle('is-paired');
      compare.setAttribute('aria-pressed', String(both));
      swap.disabled = both;
    }
  }, true);

  // Keep a direct SVG link available for opening, saving or printing.
  function enlarge(link) {
    const zh = link.closest('.iso-blueprint').lang === 'zh';
    const dialog = document.createElement('dialog');
    dialog.className = 'iso-enlarged';
    const img = new Image();
    img.alt = link.querySelector('img').alt;
    img.src = link.href;
    dialog.setAttribute('aria-label', img.alt);
    const bar = document.createElement('nav');
    const file = link.cloneNode(false);
    file.textContent = zh ? '原图 SVG ↗' : 'Open SVG ↗';
    const toggle = document.createElement('button');
    const close = document.createElement('button');
    close.textContent = zh ? '关闭' : 'Close';
    close.onclick = () => dialog.close();
    const stage = document.createElement('div');
    stage.tabIndex = 0;
    stage.append(img);
    function zoom(actual) {
      dialog.classList.toggle('is-actual', actual);
      toggle.textContent = actual ? (zh ? '适应窗口' : 'Fit') : (zh ? '实际大小' : 'Actual size');
      stage.scrollTo(0, 0);
    }
    toggle.onclick = () => zoom(!dialog.classList.contains('is-actual'));
    zoom(false);
    bar.append(file, toggle, close);
    dialog.append(bar, stage);
    dialog.onclose = () => dialog.remove();
    dialog.onclick = e => { if (e.target === dialog) dialog.close(); };
    document.body.append(dialog);
    dialog.showModal();
  }
})();
