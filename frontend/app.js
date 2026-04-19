const API_BASE_URL = window.location.hostname === 'localhost'
  ? 'http://localhost:8080'
  : `${window.location.protocol}//${window.location.hostname}:8080`

const state = {
  token: localStorage.getItem('warehouse_token') || '',
  userId: localStorage.getItem('warehouse_user_id') || '',
  role: localStorage.getItem('warehouse_role') || '',
  items: [],
  history: [],
  editingId: '',
  selectedHistoryItemId: ''
}

const elements = {
  authForm: document.getElementById('auth-form'),
  userId: document.getElementById('user-id'),
  role: document.getElementById('role'),
  logoutButton: document.getElementById('logout-button'),
  sessionState: document.getElementById('session-state'),
  itemForm: document.getElementById('item-form'),
  itemFormTitle: document.getElementById('item-form-title'),
  cancelEditButton: document.getElementById('cancel-edit-button'),
  submitItemButton: document.getElementById('submit-item-button'),
  itemName: document.getElementById('item-name'),
  itemSKU: document.getElementById('item-sku'),
  itemQuantity: document.getElementById('item-quantity'),
  itemLocation: document.getElementById('item-location'),
  itemDescription: document.getElementById('item-description'),
  itemsSearch: document.getElementById('items-search'),
  historyItemId: document.getElementById('history-item-id'),
  historyAction: document.getElementById('history-action'),
  historyFrom: document.getElementById('history-from'),
  historyTo: document.getElementById('history-to'),
  applyFiltersButton: document.getElementById('apply-filters-button'),
  resetFiltersButton: document.getElementById('reset-filters-button'),
  refreshItemsButton: document.getElementById('refresh-items-button'),
  applyHistoryButton: document.getElementById('apply-history-button'),
  resetHistoryButton: document.getElementById('reset-history-button'),
  refreshHistoryButton: document.getElementById('refresh-history-button'),
  exportHistoryButton: document.getElementById('export-history-button'),
  itemsEmpty: document.getElementById('items-empty'),
  historyEmpty: document.getElementById('history-empty'),
  itemsTableBody: document.getElementById('items-table-body'),
  historyTableBody: document.getElementById('history-table-body')
}

elements.authForm.addEventListener('submit', handleLogin)
elements.logoutButton.addEventListener('click', handleLogout)
elements.itemForm.addEventListener('submit', handleItemSubmit)
elements.cancelEditButton.addEventListener('click', resetItemForm)
elements.applyFiltersButton.addEventListener('click', loadItems)
elements.resetFiltersButton.addEventListener('click', resetItemFilters)
elements.refreshItemsButton.addEventListener('click', loadItems)
elements.applyHistoryButton.addEventListener('click', loadHistory)
elements.resetHistoryButton.addEventListener('click', resetHistoryFilters)
elements.refreshHistoryButton.addEventListener('click', loadHistory)
elements.exportHistoryButton.addEventListener('click', exportHistory)

renderSession()
renderItems()
renderHistory()
loadItems()
if (canViewHistory()) {
  loadHistory()
}

async function handleLogin(event) {
  event.preventDefault()

  try {
    const payload = await request('/auth/token', {
      method: 'POST',
      body: {
        user_id: elements.userId.value.trim(),
        role: elements.role.value
      }
    })

    state.token = payload.token
    state.userId = elements.userId.value.trim()
    state.role = elements.role.value

    localStorage.setItem('warehouse_token', state.token)
    localStorage.setItem('warehouse_user_id', state.userId)
    localStorage.setItem('warehouse_role', state.role)

    renderSession()
    resetItemForm()
    await loadItems()
    if (canViewHistory()) {
      await loadHistory()
    } else {
      state.history = []
      renderHistory()
    }
  } catch (error) {
    alert(error.message)
  }
}

function handleLogout() {
  state.token = ''
  state.userId = ''
  state.role = ''
  state.editingId = ''
  state.history = []
  localStorage.removeItem('warehouse_token')
  localStorage.removeItem('warehouse_user_id')
  localStorage.removeItem('warehouse_role')
  renderSession()
  resetItemForm()
  renderHistory()
}

async function handleItemSubmit(event) {
  event.preventDefault()

  if (!canWrite()) {
    alert('Current role cannot modify items.')
    return
  }

  const payload = {
    name: elements.itemName.value.trim(),
    sku: elements.itemSKU.value.trim(),
    quantity: Number(elements.itemQuantity.value),
    location: elements.itemLocation.value.trim(),
    description: elements.itemDescription.value.trim()
  }

  try {
    if (state.editingId) {
      await request(`/items/${state.editingId}`, { method: 'PUT', body: payload, auth: true })
    } else {
      await request('/items', { method: 'POST', body: payload, auth: true })
    }

    resetItemForm()
    await loadItems()
    if (canViewHistory()) {
      await loadHistory()
    }
  } catch (error) {
    alert(error.message)
  }
}

async function loadItems() {
  try {
    const payload = await request(`/items${buildQuery({
      search: elements.itemsSearch.value.trim()
    })}`, { auth: Boolean(state.token) })
    state.items = payload.items || []
    renderItems()
  } catch (error) {
    if (state.token) {
      alert(error.message)
    }
    state.items = []
    renderItems()
  }
}

async function loadHistory() {
  if (!canViewHistory()) {
    state.history = []
    renderHistory()
    return
  }

  try {
    const payload = await request(`/history${buildQuery({
      item_id: elements.historyItemId.value.trim(),
      action: elements.historyAction.value,
      from: toISO(elements.historyFrom.value),
      to: toISO(elements.historyTo.value)
    })}`, { auth: true })
    state.history = payload.history || []
    renderHistory()
  } catch (error) {
    alert(error.message)
  }
}

async function deleteItem(itemId) {
  if (!canDelete()) {
    alert('Current role cannot delete items.')
    return
  }

  if (!window.confirm('Delete this item?')) {
    return
  }

  try {
    await request(`/items/${itemId}`, { method: 'DELETE', auth: true })
    if (state.editingId === itemId) {
      resetItemForm()
    }
    await loadItems()
    await loadHistory()
  } catch (error) {
    alert(error.message)
  }
}

function startEdit(item) {
  if (!canWrite()) {
    alert('Current role cannot edit items.')
    return
  }

  state.editingId = item.id
  elements.itemFormTitle.textContent = 'Edit item'
  elements.submitItemButton.textContent = 'Save changes'
  elements.cancelEditButton.classList.remove('hidden')
  elements.itemName.value = item.name
  elements.itemSKU.value = item.sku
  elements.itemQuantity.value = item.quantity
  elements.itemLocation.value = item.location
  elements.itemDescription.value = item.description
  window.scrollTo({ top: 0, behavior: 'smooth' })
}

function resetItemForm() {
  state.editingId = ''
  elements.itemFormTitle.textContent = 'Add item'
  elements.submitItemButton.textContent = 'Create item'
  elements.cancelEditButton.classList.add('hidden')
  elements.itemName.value = ''
  elements.itemSKU.value = ''
  elements.itemQuantity.value = '0'
  elements.itemLocation.value = ''
  elements.itemDescription.value = ''
}

function resetItemFilters() {
  elements.itemsSearch.value = ''
  loadItems()
}

function resetHistoryFilters() {
  elements.historyItemId.value = ''
  elements.historyAction.value = ''
  elements.historyFrom.value = ''
  elements.historyTo.value = ''
  loadHistory()
}

function selectItemHistory(itemId) {
  elements.historyItemId.value = itemId
  loadHistory()
}

function exportHistory() {
  if (!canViewHistory()) {
    alert('Current role cannot access history.')
    return
  }

  const query = buildQuery({
    item_id: elements.historyItemId.value.trim(),
    action: elements.historyAction.value,
    from: toISO(elements.historyFrom.value),
    to: toISO(elements.historyTo.value)
  })

  fetchHistoryExport(query).catch((error) => {
    alert(error.message)
  })
}

function renderSession() {
  if (!state.token) {
    elements.sessionState.textContent = 'No active session.'
    elements.itemForm.querySelectorAll('input, textarea, button').forEach((node) => {
      if (node !== elements.cancelEditButton) {
        node.disabled = true
      }
    })
    elements.role.value = state.role || 'admin'
    return
  }

  elements.userId.value = state.userId
  elements.role.value = state.role
  elements.itemForm.querySelectorAll('input, textarea, button').forEach((node) => {
    node.disabled = !canWrite()
  })
  elements.cancelEditButton.disabled = !canWrite()
  elements.sessionState.innerHTML = `
    <strong>${escapeHtml(state.userId)}</strong><br />
    role: <span class="badge badge-${escapeHtml(state.role)}">${escapeHtml(state.role)}</span>
  `
}

function renderItems() {
  elements.itemsTableBody.innerHTML = ''
  elements.itemsEmpty.classList.toggle('hidden', state.items.length !== 0)

  state.items.forEach((item) => {
    const row = document.createElement('tr')
    row.innerHTML = `
      <td>${escapeHtml(item.name)}</td>
      <td>${escapeHtml(item.sku)}</td>
      <td>${escapeHtml(String(item.quantity))}</td>
      <td>${escapeHtml(item.location)}</td>
      <td>
        <div class="actions">
          <button type="button" class="ghost-button" data-action="history">View history</button>
          <button type="button" class="ghost-button" data-action="edit">Edit</button>
          <button type="button" class="danger-button" data-action="delete">Delete</button>
        </div>
      </td>
    `

    row.querySelector('[data-action="history"]').addEventListener('click', () => selectItemHistory(item.id))
    row.querySelector('[data-action="edit"]').addEventListener('click', () => startEdit(item))
    row.querySelector('[data-action="delete"]').addEventListener('click', () => deleteItem(item.id))

    row.querySelector('[data-action="edit"]').disabled = !canWrite()
    row.querySelector('[data-action="delete"]').disabled = !canDelete()
    row.querySelector('[data-action="history"]').disabled = !canViewHistory()

    elements.itemsTableBody.appendChild(row)
  })
}

function renderHistory() {
  elements.historyTableBody.innerHTML = ''
  elements.historyEmpty.classList.toggle('hidden', state.history.length !== 0 || !canViewHistory())

  if (!canViewHistory()) {
    elements.historyEmpty.classList.remove('hidden')
    elements.historyEmpty.textContent = 'Current role cannot access history.'
    return
  }

  elements.historyEmpty.textContent = 'No history records found.'

  state.history.forEach((record) => {
    const row = document.createElement('tr')
    row.innerHTML = `
      <td>${escapeHtml(formatDate(record.changed_at))}</td>
      <td>${escapeHtml(record.action)}</td>
      <td>${escapeHtml(`${record.actor_id} (${record.actor_role})`)}</td>
      <td><pre>${escapeHtml(formatJSON(record.old_data))}</pre></td>
      <td><pre>${escapeHtml(formatJSON(record.new_data))}</pre></td>
    `
    elements.historyTableBody.appendChild(row)
  })
}

async function request(path, options = {}) {
  const headers = {
    'Content-Type': 'application/json',
    ...(options.headers || {})
  }

  if (options.auth) {
    if (!state.token) {
      throw new Error('Login first.')
    }
    headers.Authorization = `Bearer ${state.token}`
  }

  const response = await fetch(`${API_BASE_URL}${path}`, {
    method: options.method || 'GET',
    headers,
    body: options.body ? JSON.stringify(options.body) : undefined
  })

  if (options.expectBlob) {
    if (!response.ok) {
      throw new Error(`request failed with status ${response.status}`)
    }
    return response.blob()
  }

  const contentType = response.headers.get('content-type') || ''
  const payload = contentType.includes('application/json') ? await response.json() : null

  if (!response.ok) {
    throw new Error(payload?.error || `request failed with status ${response.status}`)
  }

  return payload
}

function buildQuery(params) {
  const searchParams = new URLSearchParams()

  Object.entries(params).forEach(([key, value]) => {
    if (value !== '' && value !== null && value !== undefined) {
      searchParams.set(key, value)
    }
  })

  const query = searchParams.toString()
  return query ? `?${query}` : ''
}

async function fetchHistoryExport(query) {
  const response = await fetch(`${API_BASE_URL}/history/export${query}`, {
    headers: {
      Authorization: `Bearer ${state.token}`
    }
  })

  if (!response.ok) {
    const payload = await response.json().catch(() => null)
    throw new Error(payload?.error || `request failed with status ${response.status}`)
  }

  const blob = await response.blob()
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = 'history.csv'
  document.body.appendChild(link)
  link.click()
  link.remove()
  URL.revokeObjectURL(url)
}

function toISO(value) {
  return value ? new Date(value).toISOString() : ''
}

function formatDate(value) {
  return new Date(value).toLocaleString()
}

function formatJSON(value) {
  if (!value) {
    return '-'
  }

  if (typeof value === 'string') {
    try {
      return JSON.stringify(JSON.parse(value), null, 2)
    } catch {
      return value
    }
  }

  return JSON.stringify(value, null, 2)
}

function canWrite() {
  return state.role === 'admin' || state.role === 'manager'
}

function canDelete() {
  return state.role === 'admin'
}

function canViewHistory() {
  return state.role === 'admin'
}

function escapeHtml(value) {
  return String(value)
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;')
    .replaceAll('"', '&quot;')
    .replaceAll("'", '&#039;')
}
