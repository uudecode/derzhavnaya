(() => {
  const form = document.querySelector('[data-album-form], [data-photo-form]'); if (!form) return;
  let dirty = false, textDirty = false, submitting = false, uploading = false, range = null;
  const rich = form.querySelector('[data-gallery-rich]'), source = form.querySelector('[data-gallery-source]'), toolbar = form.querySelector('[data-gallery-toolbar]');
  form.addEventListener('input', () => { dirty = true; });
  if (rich) {
    source.hidden = true; rich.hidden = toolbar.hidden = false;
    const remember = () => { const s = getSelection(); if (s.rangeCount && rich.contains(s.anchorNode) && rich.contains(s.focusNode)) range = s.getRangeAt(0).cloneRange(); };
    const command = (name, value) => { rich.focus(); const s = getSelection(); s.removeAllRanges(); if (range && rich.contains(range.commonAncestorContainer)) s.addRange(range); else { const r = document.createRange(); r.selectNodeContents(rich); r.collapse(false); s.addRange(r); } document.execCommand(name, false, value); dirty = textDirty = true; remember(); };
    rich.addEventListener('input', () => { textDirty = true; });
    for (const event of ['keyup', 'mouseup', 'focusout']) rich.addEventListener(event, remember);
    toolbar.addEventListener('mousedown', e => { if (e.target.closest('button')) e.preventDefault(); });
    toolbar.addEventListener('click', e => { const b = e.target.closest('[data-command]'); if (b) command(b.dataset.command, b.dataset.value || null); });
    toolbar.querySelector('[data-link]').addEventListener('click', () => { const raw = prompt('Адрес ссылки (https://… или /gallery/…)'); if (!raw) return; try { const u = new URL(raw, location.origin); if (!['https:', 'http:', 'mailto:'].includes(u.protocol)) throw Error(); command('createLink', raw); } catch { alert('Проверьте адрес ссылки.'); } });
    rich.addEventListener('paste', e => { e.preventDefault(); command('insertText', e.clipboardData.getData('text/plain')); });
    rich.addEventListener('drop', e => e.preventDefault());
  }
  document.addEventListener('submit', e => {
    if (uploading) { e.preventDefault(); return; }
    if (e.target !== form && dirty && !confirm('Есть несохранённые изменения. Продолжить без их сохранения?')) { e.preventDefault(); return; }
    if (e.target === form && textDirty) source.value = rich.innerHTML;
    submitting = true;
  });
  window.addEventListener('beforeunload', e => { if ((dirty || uploading) && !submitting) { e.preventDefault(); e.returnValue = ''; } });
  const panel = document.querySelector('[data-gallery-upload]'); if (!panel) return;
  panel.hidden = false;
  const files = panel.querySelector('[data-gallery-files]'), button = panel.querySelector('[data-gallery-upload-button]'), status = panel.querySelector('[data-gallery-status]'), results = panel.querySelector('[data-gallery-results]'), refresh = panel.querySelector('[data-gallery-refresh]');
  button.addEventListener('click', async () => {
    if (dirty) { status.textContent = 'Сначала сохраните изменения альбома, затем загрузите фотографии.'; return; }
    const selected = Array.from(files.files);
    if (!selected.length || selected.length > 30) { status.textContent = 'Выберите от 1 до 30 фотографий.'; return; }
    uploading = true; button.disabled = files.disabled = true; let added = 0;
    try {
      for (let i = 0; i < selected.length; i++) {
        const file = selected[i], li = document.createElement('li'); results.append(li);
        status.textContent = `Загрузка ${i + 1} из ${selected.length}…`;
        try {
          if (!['image/jpeg', 'image/png', 'image/webp'].includes(file.type) || file.size > 40 * 1024 * 1024) throw Error('Выберите JPEG, PNG или WebP размером до 40 МБ.');
          const bitmap = await createImageBitmap(file), scale = Math.min(1, 2560 / Math.max(bitmap.width, bitmap.height)), canvas = document.createElement('canvas');
          canvas.width = Math.max(1, Math.round(bitmap.width * scale)); canvas.height = Math.max(1, Math.round(bitmap.height * scale));
          canvas.getContext('2d').drawImage(bitmap, 0, 0, canvas.width, canvas.height); bitmap.close();
          const mime = file.type === 'image/png' ? 'image/png' : 'image/jpeg';
          const prepared = await new Promise(resolve => canvas.toBlob(resolve, mime, 0.94)); canvas.width = canvas.height = 1;
          if (!prepared || prepared.size > 10 * 1024 * 1024) throw Error('Не удалось уменьшить файл до 10 МБ. Попробуйте JPEG.');
          const data = new FormData(); data.append('photo', prepared, mime === 'image/png' ? 'photo.png' : 'photo.jpg');
          const response = await fetch(`/admin/gallery/${panel.dataset.albumId}/upload`, {method: 'POST', credentials: 'same-origin', headers: {'X-CSRF-Token': form.elements.csrf_token.value}, body: data});
          if (!response.ok) throw Error(await response.text());
          const result = await response.json(); if (!Number.isSafeInteger(result.id) || result.id < 1) throw Error('Не удалось подтвердить загрузку; проверьте список фотографий.');
          const link = document.createElement('a'); link.href = `/admin/gallery/photo/${result.id}`; link.textContent = 'добавить подпись'; li.append(`${file.name} — добавлено; `, link); added++;
        } catch (e) { li.textContent = `${file.name} — ${e.message || 'ошибка загрузки'}`; }
      }
      status.textContent = `Добавлено ${added} из ${selected.length}. Можно перейти к подписям или обновить список фотографий.`;
    } finally { uploading = false; button.disabled = files.disabled = false; files.value = ''; refresh.hidden = false; }
  });
})();
