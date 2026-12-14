document.addEventListener('click', (event) => {
 const button = event.target.closest('button');
 if (!button) return;
 if (button.hasAttribute('data-schedule-print')) window.print();
 if (button.hasAttribute('data-remove-service')) button.closest('.schedule-service-row').remove();
 if (button.hasAttribute('data-add-service')) {
  const rows = document.querySelector('[data-service-rows]');
  if (rows.children.length >= 20) return;
  const row = document.createElement('div');
  row.className = 'schedule-service-row';
  row.innerHTML = '<label>Время<input type="time" name="service_time"></label><label>Служба<input name="service_name" maxlength="500" list="service-names"></label><button type="button" data-remove-service>Убрать</button>';
  rows.append(row); row.querySelector('input').focus();
 }
});
