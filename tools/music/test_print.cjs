const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const source = fs.readFileSync('web/static/js/music.js', 'utf8');
function setup() {
  const listeners = new Map();
  const button = {disabled: false, dataset: {loading: 'loading', error: 'error'}, addEventListener: (_, fn) => listeners.set('click', fn)};
  const status = {textContent: ''};
  let printed = 0;
  const image = () => { const events = {}; return {complete: false, naturalWidth: 0, events, addEventListener: (k, fn) => events[k] = fn, removeEventListener: k => delete events[k]}; };
  const pages = [image(), image()];
  vm.runInNewContext(source, {document: {querySelector: s => s === '[data-music-print]' ? button : status, querySelectorAll: () => pages}, window: {print: () => printed++}, setTimeout, clearTimeout});
  return {button, status, pages, click: () => listeners.get('click')(), printed: () => printed};
}
test('printing waits for every lazy page', async () => {
  const f = setup(); const pending = f.click();
  assert.equal(f.button.disabled, true); assert.equal(f.printed(), 0);
  f.pages[0].events.load(); await Promise.resolve(); assert.equal(f.printed(), 0);
  f.pages[1].events.load(); await pending;
  assert.equal(f.printed(), 1); assert.equal(f.button.disabled, false);
  assert.ok(f.pages.every(p => p.loading === 'eager'));
});
test('a broken page prevents an incomplete printout', async () => {
  const f = setup(); const pending = f.click();
  f.pages[0].events.error(); f.pages[1].events.load(); await pending;
  assert.equal(f.printed(), 0); assert.equal(f.status.textContent, 'error'); assert.equal(f.button.disabled, false);
});
