import { peopleRows, addPersonError, removePerson, MESSAGES } from './logic.js';

const form = document.getElementById('add-form');
const nameInput = document.getElementById('add-name');
const addError = document.getElementById('add-error');
const emptyMessage = document.getElementById('people-empty');
const list = document.getElementById('people-list');

async function setActive(id, active) {
  try {
    await fetch(`/api/people/${id}`, { method: 'PATCH', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ active }) });
  } finally {
    await load();
  }
}

async function remove(person) {
  addError.textContent = '';
  const result = await removePerson(person, (text) => window.confirm(text), fetch);
  if (result === 'failed') addError.textContent = MESSAGES.removeFailed;
  if (result !== 'cancelled') await load();
}

function render(people) {
  const view = peopleRows(people);
  emptyMessage.textContent = view.empty || '';
  list.replaceChildren(
    ...view.rows.map((row) => {
      const item = document.createElement('li');
      item.className = row.active ? '' : 'inactive';
      const name = document.createElement('span');
      const nameText = document.createElement('span');
      nameText.className = 'name';
      nameText.textContent = row.name;
      name.append(nameText);
      if (row.label) {
        const label = document.createElement('span');
        label.className = 'label';
        label.textContent = row.label;
        name.append(label);
      }
      const toggle = document.createElement('input');
      toggle.type = 'checkbox';
      toggle.checked = row.active;
      toggle.setAttribute('aria-label', `Ativa: ${row.name}`);
      toggle.addEventListener('change', () => setActive(row.id, toggle.checked));
      const removeButton = document.createElement('button');
      removeButton.type = 'button';
      removeButton.className = 'remove';
      removeButton.textContent = 'Remover';
      removeButton.addEventListener('click', () => remove(row));
      const actions = document.createElement('span');
      actions.className = 'actions';
      actions.append(toggle, removeButton);
      item.append(name, actions);
      return item;
    }),
  );
}

async function load() {
  try {
    const response = await fetch('/api/people');
    if (!response.ok) throw new Error(String(response.status));
    render(await response.json());
  } catch {
    emptyMessage.textContent = '';
    addError.textContent = MESSAGES.addFailed;
  }
}

form.addEventListener('submit', async (event) => {
  event.preventDefault();
  addError.textContent = '';
  try {
    const response = await fetch('/api/people', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ name: nameInput.value }) });
    if (response.status === 201) {
      nameInput.value = '';
      await load();
      return;
    }
    const data = await response.json().catch(() => null);
    addError.textContent = addPersonError(data && data.error);
  } catch {
    addError.textContent = addPersonError(null);
  }
});

await load();
