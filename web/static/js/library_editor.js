(() => {
  const form = document.querySelector('[data-library-form]');
  if (!form) return;
  let dirty = form.dataset.unsaved === 'yes', submitting = false, uploading = false, active = null;
  const editors = [];
  form.addEventListener('input', () => { dirty = true; });
  for (const box of form.querySelectorAll('[data-library-editor]')) {
    const source = box.querySelector('[data-html-source]'), rich = box.querySelector('[data-rich]');
    const editor = { source, rich, changed: false, range: null };
    editors.push(editor); active ||= editor;
    source.hidden = true; rich.hidden = false;
    const toolbar = document.createElement('div'); toolbar.className = 'editor-toolbar';
    const remember = () => { const selection = getSelection(); if (selection.rangeCount && rich.contains(selection.anchorNode) && rich.contains(selection.focusNode)) editor.range = selection.getRangeAt(0).cloneRange(); };
    editor.restore = () => { rich.focus(); const selection = getSelection(); selection.removeAllRanges(); if (editor.range && rich.contains(editor.range.commonAncestorContainer)) selection.addRange(editor.range); else { const range = document.createRange(); range.selectNodeContents(rich); range.collapse(false); selection.addRange(range); } };
    editor.command = (name, value) => { editor.restore(); document.execCommand(name, false, value); dirty = editor.changed = true; remember(); };
    for (const [label, name, value] of [['Жирный','bold'],['Курсив','italic'],['Заголовок','formatBlock','h2'],['Подзаголовок','formatBlock','h3'],['Абзац','formatBlock','p'],['Список','insertUnorderedList'],['Ссылка','createLink']]) {
      const button = document.createElement('button'); button.type = 'button'; button.textContent = label;
      button.addEventListener('mousedown', e => e.preventDefault());
      button.addEventListener('click', () => { if (name !== 'createLink') return editor.command(name, value); const raw = prompt('Адрес ссылки'); if (!raw) return; try { const url = new URL(raw, location.origin); if (!['https:','http:','mailto:'].includes(url.protocol)) throw Error(); editor.command(name, raw); } catch { alert('Проверьте адрес ссылки.'); } });
      toolbar.append(button);
    }
    box.insertBefore(toolbar, rich);
    rich.addEventListener('focus', () => { active = editor; });
    rich.addEventListener('input', () => { dirty = editor.changed = true; });
    for (const event of ['keyup','mouseup','focusout']) rich.addEventListener(event, remember);
    rich.addEventListener('paste', e => { e.preventDefault(); editor.command('insertText', e.clipboardData.getData('text/plain')); });
    rich.addEventListener('drop', e => e.preventDefault());
    rich.addEventListener('click', e => { if (e.target.tagName === 'IMG') { const alt = prompt('Подпись для изображения (для доступности)', e.target.alt || ''); if (alt !== null) { e.target.alt = alt; dirty = editor.changed = true; } } });
  }
  document.addEventListener('submit', e => {
    if (uploading) { e.preventDefault(); return; }
    if (e.target !== form && dirty) { e.preventDefault(); alert('Сначала сохраните изменения. Объём и перевод относятся к сохранённому тексту.'); return; }
    if (e.target === form) for (const editor of editors) if (editor.changed) editor.source.value = editor.rich.innerHTML;
    submitting = true;
  });
  window.addEventListener('beforeunload', e => { if ((dirty || uploading) && !submitting) { e.preventDefault(); e.returnValue = ''; } });
  const preview = form.querySelector('[data-preview-button]');
  if (preview && form.dataset.previewUrl) {
    const dialog = document.querySelector('[data-preview-dialog]'), status = form.querySelector('[data-preview-status]');
    preview.hidden = false;
    dialog.querySelector('[data-preview-close]').addEventListener('click', () => dialog.close());
    dialog.querySelector('[data-preview-body]').addEventListener('click', e => { if (e.target.closest('a')) e.preventDefault(); });
    preview.addEventListener('click', async () => {
      if (uploading) { status.textContent = 'Дождитесь завершения загрузки.'; return; }
      preview.disabled = true; status.textContent = 'Подготовка предпросмотра…';
      try {
        for (const editor of editors) if (editor.changed) editor.source.value = editor.rich.innerHTML;
        const data = new URLSearchParams();
        for (const [key, value] of new FormData(form)) if (typeof value === 'string') data.append(key, value);
        const response = await fetch(form.dataset.previewUrl, {method:'POST',credentials:'same-origin',headers:{'X-CSRF-Token':form.elements.csrf_token.value},body:data});
        if (!response.ok) throw Error(await response.text());
        const page = await response.json();
        dialog.querySelector('[data-preview-title]').textContent = page.title;
        // This HTML is sanitized and rendered by the same server pipeline as the public page.
        dialog.querySelector('[data-preview-body]').innerHTML = page.body;
        dialog.showModal(); status.textContent = '';
      } catch (error) { status.textContent = error.message || 'Не удалось открыть предпросмотр.'; }
      finally { preview.disabled = false; }
    });
  }
  const panel = form.querySelector('[data-library-upload]'); if (!panel) return;
  panel.hidden = false;
  const input = panel.querySelector('[data-upload-file]'), button = panel.querySelector('[data-upload-button]'), status = panel.querySelector('[data-upload-status]'), output = panel.querySelector('[data-upload-result]');
  button.addEventListener('click', async () => {
    const file = input.files[0]; if (!file) { status.textContent = 'Выберите файл.'; return; }
    if (file.size > 30 * 1024 * 1024) { status.textContent = 'Файл больше 30 МБ.'; return; }
    uploading = true; input.disabled = button.disabled = true; status.textContent = 'Загрузка…';
    try {
      const data = new FormData(); data.append('file', file);
      const response = await fetch(form.dataset.uploadUrl || '/admin/library/upload', {method:'POST', credentials:'same-origin', headers:{'X-CSRF-Token':form.elements.csrf_token.value}, body:data});
      if (!response.ok) throw Error(await response.text());
      const asset = await response.json();
      const url = new URL(asset.url); if (url.protocol !== 'https:' || url.username || url.password) throw Error('Некорректная ссылка хранилища.');
      const link = document.createElement('a'); link.href = asset.url; link.textContent = file.name; link.target = '_blank'; link.rel = 'noopener'; output.replaceChildren(link);
      if (form.elements.kind.value === 'entry') {
        form.elements.url.value = asset.url; form.elements.format.value = asset.format; form.elements.size.value = asset.size;
        form.elements.document.value = ''; form.elements.entry_kind.value = asset.category === 'audio' ? 'audio' : 'file';
        if (!form.elements.title.value.trim()) form.elements.title.value = file.name;
      } else if (active) {
        active.restore(); const range = getSelection().getRangeAt(0); const node = document.createElement(asset.category === 'image' ? 'img' : 'a');
        if (asset.category === 'image') { node.src = asset.url; node.alt = file.name; node.loading = 'lazy'; } else { node.href = asset.url; node.textContent = file.name; }
        range.deleteContents(); range.insertNode(node); range.setStartAfter(node); range.collapse(true); active.range = range.cloneRange(); active.changed = true;
      }
      dirty = true; status.textContent = 'Файл добавлен в форму. Нажмите «Сохранить».';
    } catch (error) { status.textContent = error.message || 'Ошибка загрузки.'; }
    finally { uploading = false; input.disabled = button.disabled = false; input.value = ''; }
  });
})();
