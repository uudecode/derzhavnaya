(() => {
    'use strict';
    const dialog = document.getElementById('gallery-lightbox');
    const links = Array.from(document.querySelectorAll('[data-gallery-photo]'));
    // Original image links remain usable without JavaScript or dialog support.
    if (!dialog || typeof dialog.showModal !== 'function' || !links.length) return;
    const image = dialog.querySelector('[data-lightbox-image]');
    const caption = dialog.querySelector('[data-lightbox-caption]');
    const counter = dialog.querySelector('[data-lightbox-counter]');
    const status = dialog.querySelector('[data-lightbox-status]');
    const original = dialog.querySelector('[data-lightbox-original]');
    const previous = dialog.querySelector('[data-lightbox-previous]');
    const next = dialog.querySelector('[data-lightbox-next]');
    const stage = dialog.querySelector('[data-lightbox-stage]');
    let index = 0;
    let opener;
    let request = 0;
    let touch;
    let pointerTarget;
    let swiped = false;
    previous.disabled = next.disabled = links.length < 2;

    function show(position) {
        index = (position + links.length) % links.length;
        const link = links[index];
        const thumbnail = link.querySelector('img');
        const text = link.closest('figure').querySelector('figcaption');
        const currentRequest = ++request;
        image.hidden = true;
        image.removeAttribute('src');
        image.alt = thumbnail.alt;
        const photoLang = thumbnail.lang || link.closest('[lang]')?.lang || '';
        image.lang = photoLang;
        caption.textContent = text ? text.textContent.trim() : '';
        caption.lang = text?.lang || photoLang;
        caption.hidden = !caption.textContent;
        counter.textContent = `${index + 1} / ${links.length}`;
        original.href = link.href;
        status.textContent = dialog.dataset.loading;
        // A separate loader prevents a late response for the previous photo
        // from replacing the current photo after rapid navigation.
        const loader = new Image();
        loader.onload = () => {
            if (currentRequest !== request || !dialog.open) return;
            image.src = link.href;
            image.hidden = false;
            status.textContent = '';
        };
        loader.onerror = () => {
            if (currentRequest === request && dialog.open) status.textContent = dialog.dataset.error;
        };
        loader.src = link.href;
    }

    links.forEach((link, position) => {
        link.setAttribute('aria-haspopup', 'dialog');
        link.addEventListener('click', event => {
            if (event.button !== 0 || event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) return;
            event.preventDefault();
            opener = link;
            dialog.showModal();
            document.documentElement.classList.add('gallery-lightbox-open');
            show(position);
        });
    });
    dialog.querySelector('[data-lightbox-close]').addEventListener('click', () => dialog.close());
    previous.addEventListener('click', () => show(index - 1));
    next.addEventListener('click', () => show(index + 1));
    dialog.addEventListener('keydown', event => {
        if (event.altKey || event.ctrlKey || event.metaKey || event.shiftKey) return;
        if (event.key === 'ArrowLeft' || event.key === 'ArrowRight') {
            event.preventDefault();
            show(index + (event.key === 'ArrowRight' ? 1 : -1));
        }
    });
    dialog.addEventListener('pointerdown', event => { pointerTarget = event.target; swiped = false; });
    dialog.addEventListener('click', event => {
        if (!swiped && pointerTarget === event.target && (event.target === dialog || event.target === stage)) dialog.close();
    });
    stage.addEventListener('touchstart', event => {
        touch = event.touches.length === 1 ? {x: event.touches[0].clientX, y: event.touches[0].clientY, time: Date.now()} : null;
    }, {passive: true});
    stage.addEventListener('touchend', event => {
        if (!touch || event.touches.length || event.changedTouches.length !== 1) { touch = null; return; }
        const dx = event.changedTouches[0].clientX - touch.x;
        const dy = event.changedTouches[0].clientY - touch.y;
        if (Math.abs(dx) > 60 && Math.abs(dx) > Math.abs(dy) * 1.5 && Date.now() - touch.time < 800) {
            swiped = true;
            show(index + (dx < 0 ? 1 : -1));
        }
        touch = null;
    }, {passive: true});
    stage.addEventListener('touchcancel', () => { touch = null; }, {passive: true});
    dialog.addEventListener('close', () => {
        ++request;
        touch = null;
        image.removeAttribute('src');
        document.documentElement.classList.remove('gallery-lightbox-open');
        if (opener) opener.focus({preventScroll: true});
    });
})();
