(() => {
  const form = document.querySelector('[data-talk-form]'); if (!form) return;
  let dirty = false, submitting = false;
  const fields = [];
  for (const block of form.querySelectorAll('[data-talk-field]')) {
    const rich = block.querySelector('[data-talk-rich]'), source = block.querySelector('[data-talk-source]'), toolbar = block.querySelector('[data-talk-toolbar]');
    const field = {rich, source, changed: false}; fields.push(field);
    source.hidden = true; rich.hidden = toolbar.hidden = false;
    let range = null;
    const remember = () => { const s = getSelection(); if (s.rangeCount && rich.contains(s.anchorNode) && rich.contains(s.focusNode)) range = s.getRangeAt(0).cloneRange(); };
    const command = (name, value = null) => { rich.focus(); const s = getSelection(); if (range && rich.contains(range.commonAncestorContainer)) { s.removeAllRanges(); s.addRange(range); } document.execCommand(name, false, value); field.changed = dirty = true; remember(); };
    for (const event of ['keyup', 'mouseup', 'focusout']) rich.addEventListener(event, remember);
    rich.addEventListener('input', () => { field.changed = dirty = true; });
    rich.addEventListener('paste', e => { e.preventDefault(); remember(); command('insertText', e.clipboardData.getData('text/plain')); });
    rich.addEventListener('drop', e => e.preventDefault());
    toolbar.addEventListener('mousedown', e => { if (e.target.closest('button')) e.preventDefault(); });
    toolbar.addEventListener('click', e => { const b = e.target.closest('[data-command]'); if (b) command(b.dataset.command); });
  }
  form.addEventListener('input', () => { dirty = true; });
  form.addEventListener('submit', () => { for (const f of fields) if (f.changed) f.source.value = f.rich.innerHTML; submitting = true; });
  window.addEventListener('beforeunload', e => { if (dirty && !submitting) { e.preventDefault(); e.returnValue = ''; } });
})();
