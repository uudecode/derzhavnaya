(() => {
  'use strict';
  const button = document.querySelector('[data-music-print]');
  if (!button) return;
  const status = document.querySelector('[data-print-status]');
  const pages = [...document.querySelectorAll('.music-score img')];
  button.addEventListener('click', async () => {
    button.disabled = true;
    status.textContent = button.dataset.loading;
    try {
      await Promise.all(pages.map(img => new Promise((resolve, reject) => {
        img.loading = 'eager';
        if (img.complete) { img.naturalWidth ? resolve() : reject(); return; }
        let timer;
        const done = (ok) => {
          clearTimeout(timer);
          img.removeEventListener('load', loaded);
          img.removeEventListener('error', failed);
          ok ? resolve() : reject();
        };
        const loaded = () => done(true), failed = () => done(false);
        img.addEventListener('load', loaded);
        img.addEventListener('error', failed);
        timer = setTimeout(failed, 30000);
      })));
      status.textContent = '';
      window.print();
    } catch {
      status.textContent = button.dataset.error;
    } finally {
      button.disabled = false;
    }
  });
})();
