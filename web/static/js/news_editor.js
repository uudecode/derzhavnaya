(() => {
  const form = document.querySelector('[data-news-form]'); if (!form) return;
  const rich = form.querySelector('[data-news-rich]'), source = form.querySelector('[data-news-source]');
  const toolbar = form.querySelector('[data-news-toolbar]'), panel = form.querySelector('[data-photo-panel]');
  const file = form.querySelector('[data-photo-file]'), alt = form.querySelector('[data-photo-alt]'), remove = form.querySelector('[data-photo-remove]'), status = form.querySelector('[data-upload-status]');
  let dirty = false, textDirty = false, submitting = false, uploading = false, selectedImage = null, range = null;
  source.hidden = true; rich.hidden = toolbar.hidden = panel.hidden = false;
  function changed() { dirty = textDirty = true; }
  function remember() { const s = getSelection(); if (s.rangeCount && rich.contains(s.anchorNode) && rich.contains(s.focusNode)) range = s.getRangeAt(0).cloneRange(); }
  function restore() { rich.focus(); const s = getSelection(); s.removeAllRanges(); if (range && rich.contains(range.commonAncestorContainer)) s.addRange(range); else { const r = document.createRange(); r.selectNodeContents(rich); r.collapse(false); s.addRange(r); } }
  function command(name, value) { remember(); restore(); document.execCommand(name, false, value); remember(); changed(); }
  function deselect() { if (selectedImage) selectedImage.removeAttribute('data-selected'); selectedImage = null; remove.hidden = true; }
  rich.addEventListener('input', changed);
  for (const event of ['keyup', 'mouseup', 'focusout']) rich.addEventListener(event, remember);
  form.addEventListener('input', () => { dirty = true; });
  toolbar.addEventListener('mousedown', e => { if (e.target.closest('button')) e.preventDefault(); });
  toolbar.addEventListener('click', e => { const b = e.target.closest('[data-command]'); if (b) command(b.dataset.command, b.dataset.value || null); });
  toolbar.querySelector('[data-link]').addEventListener('click', () => {
    const raw = prompt('Адрес ссылки (https://… или /news/…)'); if (!raw) return;
    try { const u = new URL(raw, location.origin); if (!['https:', 'http:', 'mailto:'].includes(u.protocol)) throw Error(); command('createLink', raw); } catch { status.textContent = 'Проверьте адрес ссылки.'; }
  });
  rich.addEventListener('paste', e => { e.preventDefault(); command('insertText', e.clipboardData.getData('text/plain')); });
  rich.addEventListener('drop', e => { e.preventDefault(); status.textContent = 'Для фотографии используйте кнопку выбора файла ниже.'; });
  rich.addEventListener('click', e => { deselect(); if (e.target.tagName === 'IMG') { selectedImage = e.target; selectedImage.dataset.selected = ''; alt.value = selectedImage.alt; remove.hidden = false; } });
  alt.addEventListener('input', () => { if (selectedImage) { selectedImage.alt = alt.value; changed(); } });
  remove.addEventListener('click', () => { if (selectedImage) { selectedImage.remove(); deselect(); changed(); } });
  file.addEventListener('change', async () => {
    const photo = file.files[0]; if (!photo) return;
    if (photo.size > 10 * 1024 * 1024) { status.textContent = 'Файл больше 10 МБ.'; file.value = ''; return; }
    uploading = true; file.disabled = true; status.textContent = 'Подготавливаю фотографию…';
    try {
      // Resize on the editor's device, before uploading to the small web pod.
      // createImageBitmap applies camera orientation before canvas strips EXIF.
      const bitmap = await createImageBitmap(photo);
      const scale = Math.min(1, 1600 / Math.max(bitmap.width, bitmap.height));
      const canvas = document.createElement('canvas');
      canvas.width = Math.max(1, Math.round(bitmap.width * scale)); canvas.height = Math.max(1, Math.round(bitmap.height * scale));
      canvas.getContext('2d').drawImage(bitmap, 0, 0, canvas.width, canvas.height); bitmap.close();
      const kind = photo.type === 'image/png' ? 'image/png' : 'image/jpeg';
      const prepared = await new Promise(resolve => canvas.toBlob(resolve, kind, 0.88));
      canvas.width = canvas.height = 1;
      if (!prepared) throw new Error('Не удалось подготовить фотографию. Попробуйте JPEG или PNG.');
      status.textContent = 'Загружаю фотографию…';
      const data = new FormData(); data.append('photo', prepared, kind === 'image/png' ? 'photo.png' : 'photo.jpg');
      const response = await fetch('/admin/news/upload', {method: 'POST', credentials: 'same-origin', headers: {'X-CSRF-Token': form.elements.csrf_token.value}, body: data});
      if (!response.ok) throw new Error(await response.text());
      const result = await response.json(); const u = new URL(result.url); if (u.protocol !== 'https:') throw new Error('Неверный адрес фотографии');
      restore(); const s = getSelection(), r = s.getRangeAt(0), img = document.createElement('img'); img.src = result.url; img.alt = alt.value;
      r.deleteContents(); r.insertNode(img); r.setStartAfter(img); r.collapse(true); s.removeAllRanges(); s.addRange(r); remember(); changed();
      status.textContent = 'Фотография добавлена. Сохраните новость.';
    } catch (e) { status.textContent = e.message || 'Загрузка не удалась.'; }
    finally { uploading = false; file.disabled = false; file.value = ''; }
  });
  form.addEventListener('submit', e => { if (uploading) { e.preventDefault(); status.textContent = 'Дождитесь загрузки фотографии.'; return; } deselect(); if (textDirty) source.value = rich.innerHTML; submitting = true; });
  window.addEventListener('beforeunload', e => { if ((dirty || uploading) && !submitting) { e.preventDefault(); e.returnValue = ''; } });
})();
