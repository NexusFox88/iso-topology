// The binding owns a single acknowledged revision. Layout is a serialized
// value: a drag cannot mutate a request that has already left the editor.
// No DOM, timers, storage or transport are required here.
function createStudioBinding(file, initial, observe) {
  // A textarea exposes LF even when the file uses CRLF. Compare editor
  // values, but only adopt disk line endings from an accepted revision.
  function revision(raw) {
    return Object.freeze({...raw, source: raw.source.replace(/\r\n?/g, '\n')});
  }
  let baseline = revision(initial);
  let original = initial.source;

  function sourceForDisk(text) {
    if (text === baseline.source) return original;
    if (!original.includes('\r') || text.includes('\r')) return text;
    const endings = original.match(/\r\n?|\n/g);
    if (endings.every(e => e === endings[0])) return text.replace(/\n/g, endings[0]);
    // Retain mixed endings on either side of inserted/deleted lines.
    const old = baseline.source.split('\n'), next = text.split('\n');
    let tail = 0;
    while (tail < Math.min(old.length, next.length) && old.at(-1-tail) === next.at(-1-tail)) tail++;
    const offset = old.length - next.length;
    let line = 0;
    return text.replace(/\n/g, () => {
      const index = line++;
      return endings[index >= next.length - tail ? index + offset : index] ?? endings[0];
    });
  }
  let busy = false;
  let conflict = false;

  function differs(a, b) {
    return a.source !== b.source || a.layout !== b.layout;
  }

  async function sync({force = false, blocked, canSave, onWrite}) {
    if (busy || conflict || blocked()) return;
    const sent = Object.freeze({...observe()});
    const push = force || differs(sent, baseline);
    if (push && !canSave()) return;
    busy = true;
    try {
      if (push) {
        onWrite();
        const source = sourceForDisk(sent.source);
        const result = await file.write({...sent, source}, baseline.tag);
        if (result.conflict) conflict = true;
        if (result.error !== undefined) return result;
        // A newer draft may exist. Only acknowledge the submitted snapshot.
        original = source;
        baseline = revision({source, layout: result.layout, tag: result.tag});
        return {saved: true};
      }
      const disk = await file.read(baseline.tag);
      if (!disk || blocked()) return;
      const now = observe();
      // Text can return to its original value after an undo. Do not even
      // advance the file tag for a read superseded by that edit.
      if (sent.revision !== now.revision || differs(sent, now)) return;
      const next = revision(disk);
      const changed = differs(next, baseline);
      original = disk.source;
      baseline = next;
      return {changed};
    } finally {
      busy = false;
    }
  }

  return {
    sync,
    sourceForDisk,
    get baseline() { return baseline; },
    get conflict() { return conflict; },
    get busy() { return busy; },
    get dirty() { return differs(observe(), baseline); },
  };
}
