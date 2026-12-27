// The binding owns a single acknowledged revision. Layout is a serialized
// value: a drag cannot mutate a request that has already left the editor.
// No DOM, timers, storage or transport are required here.
function createStudioBinding(file, initial, observe) {
  let baseline = Object.freeze({...initial});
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
        const result = await file.write(sent, baseline.tag);
        if (result.conflict) conflict = true;
        if (result.error !== undefined) return result;
        // A newer draft may exist. Only acknowledge the submitted snapshot.
        baseline = Object.freeze({source: sent.source, layout: result.layout, tag: result.tag});
        return {saved: true};
      }
      const disk = await file.read(baseline.tag);
      if (!disk || blocked()) return;
      const now = observe();
      // Text can return to its original value after an undo. Do not even
      // advance the file tag for a read superseded by that edit.
      if (sent.revision !== now.revision || differs(sent, now)) return;
      const changed = differs(disk, baseline);
      baseline = Object.freeze({...disk});
      return {changed};
    } finally {
      busy = false;
    }
  }

  return {
    sync,
    get baseline() { return baseline; },
    get conflict() { return conflict; },
    get busy() { return busy; },
    get dirty() { return differs(observe(), baseline); },
  };
}
