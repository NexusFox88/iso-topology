// Use the project actually shown on the card, including its saved layout.
document.addEventListener('click', async event => {
  const button = event.target.closest?.('button[data-iso-copy]');
  if (!button || button.disabled) return;
  const zh = !!button.closest('[lang="zh"]');
  const card = button.closest('.iso-print');
  const command = button.closest('.iso-shell')?.querySelector('code');
  const project = card?.querySelector('a[download]')?.getAttribute('href');
  const task = card?.querySelector('.iso-change')?.textContent.trim();
  if (!command && (!task || !project)) return;
  const url = project && new URL(project, 'https://iso-topology.beauty').href;
  const text = command ? command.textContent : zh
    ? `请用 draw-iso-diagram 读取这份工程，另存副本后再修改。\n${url}\n${task}\n保留其他布局，核对连接，给我 SVG 和可编辑工程。`
    : `Use draw-iso-diagram to open this project and edit a copy.\n${url}\n${task}\nPreserve the rest of the layout. Check the connections and return the SVG and editable project.`;
  const label = button.textContent;
  const description = button.getAttribute('aria-label');
  const owner = card || button.closest('.iso-shell');
  owner.querySelector('.iso-copy-manual')?.remove();
  button.disabled = true;
  try {
    await navigator.clipboard.writeText(text);
    button.textContent = zh ? '已复制' : 'Copied';
  } catch {
    const field = document.createElement('textarea');
    field.className = 'iso-copy-manual';
    field.value = text;
    field.readOnly = true;
    field.rows = command ? 3 : 6;
    field.setAttribute('aria-label', zh ? '选中文本并复制' : 'Select and copy this text');
    owner.append(field);
    field.focus();
    field.select();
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
