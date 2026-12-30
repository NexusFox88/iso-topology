// The setup command stays selectable when clipboard access is unavailable.
document.addEventListener('click', async event => {
  const button = event.target.closest?.('button[data-iso-copy]');
  if (!button || button.disabled) return;
  const command = button.parentElement.querySelector('code');
  const zh = button.closest('[lang]')?.lang === 'zh';
  const label = button.textContent;
  const description = button.getAttribute('aria-label');
  button.disabled = true;
  try {
    await navigator.clipboard.writeText(command.textContent);
    button.textContent = zh ? '已复制' : 'Copied';
  } catch {
    const range = document.createRange();
    range.selectNodeContents(command);
    const selection = window.getSelection();
    selection.removeAllRanges();
    selection.addRange(range);
    button.textContent = zh ? '已选中' : 'Selected';
  } finally {
    button.setAttribute('aria-label', button.textContent);
    setTimeout(() => {
      button.setAttribute('aria-label', description);
      button.textContent = label;
      button.disabled = false;
    }, 1800);
  }
});
