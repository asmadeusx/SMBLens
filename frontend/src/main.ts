import './style.css'
import { ListFiles, CloseFiles, GetVersion, ExportCSV, GetJournalEntries, GetJournalStats, ExportJournalCSV, ExportJournalJSON, ExportJSON, GetRetentionDays, SetRetentionDays, ClearJournal, CheckForUpdate } from '../wailsjs/go/main/App'
import { t, getLang, setLang } from './i18n'


interface FileRow {
  id: number
  path: string
  user: string
  client: string
  mode: string
  locks: number
}

interface CloseResult {
  id: number
  path: string
  user: string
  success: boolean
  error?: string
  status: string
}

interface SkippedFile {
  id: number
  path: string
  user: string
  reason: string
}

interface CloseReport {
  closed: number
  failed: number
  skipped: number
  results: CloseResult[]
  skipped_files?: SkippedFile[]
  journal_error?: string
}

// State
let server = ''
let files: FileRow[] = []
let selected = new Set<string>()
let anchorKey: string | null = null
let renderedKeys: string[] = []
let loadSeq = 0
let loadInFlight = false
let closing = false
let autoRefresh = false
let autoTimer: number | null = null
let autoInterval = 10

function fileKey(f: Pick<FileRow, 'id' | 'path' | 'user'>): string {
  return JSON.stringify([f.id, f.path, f.user])
}

function readLS(key: string): string | null {
  try {
    return localStorage.getItem(key)
  } catch {
    return null
  }
}

function writeLS(key: string, value: string): void {
  try {
    localStorage.setItem(key, value)
  } catch {
    /* storage unavailable */
  }
}

// Filter state
let searchQuery = ''
let searchScope = new Set(['path', 'user'])
let lockedOnly = false

// Sort state
type SortCol = 'path' | 'user' | 'client' | 'mode' | 'locks'
type SortDir = 'asc' | 'desc'
let sortCol: SortCol | null = null
let sortDir: SortDir = 'asc'
let resizing = false
const SORT_KEY = 'smblens.sort'

// File-list windowing
let fileChunk = 500
let fileShown = 500
const FILE_PAGE_KEY = 'smblens.filePage'

// Debounce timer
let searchTimer: number | null = null

// DOM refs
const serverInput = document.querySelector<HTMLInputElement>('#serverInput')!
const refreshBtn = document.querySelector<HTMLButtonElement>('#refreshBtn')!
const autoToggle = document.querySelector<HTMLInputElement>('#autoToggle')!
const autoSelect = document.querySelector<HTMLSelectElement>('#autoInterval')!
const gridBody = document.querySelector<HTMLTableSectionElement>('#gridBody')!
const statusCounts = document.querySelector<HTMLSpanElement>('#statusCounts')!
const statusUpdated = document.querySelector<HTMLSpanElement>('#statusUpdated')!
const closeBtn = document.querySelector<HTMLButtonElement>('#closeBtn')!
const searchInput = document.querySelector<HTMLInputElement>('#searchInput')!
const searchClear = document.querySelector<HTMLButtonElement>('#searchClear')!
const scopeBtn = document.querySelector<HTMLButtonElement>('#scopeBtn')!
const scopeChips = document.querySelector<HTMLDivElement>('#scopeChips')!
const lockedToggle = document.querySelector<HTMLInputElement>('#lockedToggle')!
const appVersion = document.querySelector<HTMLSpanElement>('#appVersion')!
const themeToggle = document.querySelector<HTMLButtonElement>('#themeToggle')!
const langToggle = document.querySelector<HTMLButtonElement>('#langToggle')!
let lastUpdated: string | null = null
const exportBtn = document.querySelector<HTMLButtonElement>('#exportBtn')!
const exportJsonBtn = document.querySelector<HTMLButtonElement>('#exportJsonBtn')!
const filePageSel = document.querySelector<HTMLSelectElement>('#filePage')!
const filePager = document.querySelector<HTMLDivElement>('#filePager')!
const fileMoreBtn = document.querySelector<HTMLButtonElement>('#fileMore')!
const fileAllBtn = document.querySelector<HTMLButtonElement>('#fileAll')!
const hotkeysBtn = document.querySelector<HTMLButtonElement>('#hotkeysBtn')!
const journalBtn = document.querySelector<HTMLButtonElement>('#journalBtn')!

// Recent servers
const RECENT_KEY = 'smblens.recentServers'
const LAST_SERVER_KEY = 'smblens.lastServer'
const recentList = document.querySelector<HTMLDataListElement>('#recentServers')!

function getRecentServers(): string[] {
  try {
    const v = JSON.parse(readLS(RECENT_KEY) || '[]')
    return Array.isArray(v) ? v.filter((x: any) => typeof x === 'string') : []
  } catch {
    return []
  }
}

function renderRecentServers() {
  recentList.innerHTML = getRecentServers().map(s => `<option value="${escapeHtml(s)}"></option>`).join('')
}

function rememberServer(srv: string) {
  const list = getRecentServers().filter(s => s !== srv)
  list.unshift(srv)
  writeLS(RECENT_KEY, JSON.stringify(list.slice(0, 8)))
  writeLS(LAST_SERVER_KEY, srv)
  renderRecentServers()
}

interface LoadOptions {
  server?: string
  silent?: boolean
}

// Load files
async function loadFiles(opts: LoadOptions = {}) {
  if (closing) return
  const silent = opts.silent ?? false
  const srv = (opts.server ?? serverInput.value).trim()
  if (!srv) {
    if (!silent) alert(t('err_server_required'))
    return
  }
  if (silent && loadInFlight) return
  loadInFlight = true
  const seq = ++loadSeq

  if (!silent) {
    refreshBtn.disabled = true
    refreshBtn.textContent = t('loading')
  }

  try {
    const loaded = await ListFiles(srv)
    if (seq !== loadSeq) return
    const serverChanged = srv.toLowerCase() !== server.toLowerCase()
    files = loaded
    server = srv
    if (serverChanged) {
      selected.clear()
      anchorKey = null
    } else {
      const present = new Set(files.map(fileKey))
      for (const key of Array.from(selected)) {
        if (!present.has(key)) selected.delete(key)
      }
      if (anchorKey !== null && !present.has(anchorKey)) anchorKey = null
    }
    rememberServer(server)
    lastUpdated = new Date().toLocaleTimeString()
    renderGrid()
    statusUpdated.textContent = t('status_updated', { time: lastUpdated })
  } catch (err) {
    if (seq !== loadSeq) return
    if (silent) {
      statusUpdated.textContent = t('status_refresh_failed', { error: formatError(err) })
    } else {
      alert(`Error: ${formatError(err)}`)
    }
  } finally {
    if (seq === loadSeq) {
      loadInFlight = false
      if (!silent) {
        refreshBtn.disabled = false
        refreshBtn.textContent = t('btn_refresh')
      }
    }
  }
}

// Close files
async function closeSelected() {
  if (closing || selected.size === 0) return

  const selectedFiles = files.filter(f => selected.has(fileKey(f)))
  if (selectedFiles.length === 0) {
    selected.clear()
    anchorKey = null
    renderGrid()
    return
  }
  const totalLocks = selectedFiles.reduce((sum, f) => sum + f.locks, 0)
  const users = new Set(selectedFiles.map(f => f.user))

  const reason = await showConfirmModal(selectedFiles, users.size, totalLocks)
  if (reason === null) return

  const keys = selectedFiles.map(f => ({ id: f.id, path: f.path, user: f.user }))
  closing = true
  refreshBtn.disabled = true
  refreshBtn.textContent = t('closing')
  closeBtn.disabled = true
  let closed = false

  try {
    const report = await CloseFiles(server, keys, reason)
    showResultModal(report)
    closed = true
    selected.clear()
    anchorKey = null
  } catch (err) {
    alert(`Error: ${formatError(err)}`)
  } finally {
    closing = false
    refreshBtn.disabled = false
    refreshBtn.textContent = t('btn_refresh')
    closeBtn.disabled = selected.size === 0
  }
  if (closed) await loadFiles()
}

interface ModalEntry {
  overlay: HTMLElement
  close: () => void
}

const modalStack: ModalEntry[] = []

function openModal(overlay: HTMLElement, onClose?: () => void, initialFocus?: HTMLElement | null): () => void {
  const prevFocus = document.activeElement instanceof HTMLElement ? document.activeElement : null
  const dialog = overlay.querySelector<HTMLElement>('.modal')
  if (dialog) {
    dialog.setAttribute('role', 'dialog')
    dialog.setAttribute('aria-modal', 'true')
    dialog.tabIndex = -1
  }
  let closed = false
  const close = () => {
    if (closed) return
    closed = true
    const idx = modalStack.findIndex(m => m.overlay === overlay)
    if (idx >= 0) modalStack.splice(idx, 1)
    overlay.remove()
    if (onClose) onClose()
    if (prevFocus && document.contains(prevFocus)) prevFocus.focus()
  }
  modalStack.push({ overlay, close })
  document.body.appendChild(overlay)
  const target = initialFocus ?? dialog ?? overlay.querySelector<HTMLElement>('button, input, select')
  target?.focus()
  return close
}

function closeTopModal() {
  const top = modalStack[modalStack.length - 1]
  if (top) top.close()
}

function trapModalFocus(e: KeyboardEvent) {
  const top = modalStack[modalStack.length - 1]
  if (!top) return
  const focusables = Array.from(top.overlay.querySelectorAll<HTMLElement>(
    'button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), a[href], [tabindex]:not([tabindex="-1"])'
  )).filter(el => el.offsetParent !== null)
  if (focusables.length === 0) { e.preventDefault(); return }
  const first = focusables[0]
  const last = focusables[focusables.length - 1]
  const active = document.activeElement
  const dialog = top.overlay.querySelector<HTMLElement>('.modal')
  if (e.shiftKey) {
    if (!top.overlay.contains(active) || active === first || active === dialog) {
      e.preventDefault()
      last.focus()
    }
  } else if (!top.overlay.contains(active) || active === last) {
    e.preventDefault()
    first.focus()
  }
}

function showConfirmModal(files: FileRow[], userCount: number, totalLocks: number): Promise<string | null> {
  return new Promise(resolve => {
    const overlay = document.createElement('div')
    overlay.className = 'modal-overlay'
    const n = files.length
    overlay.innerHTML = `
      <div class="modal">
        <div class="modal-header"><h3>${t('close_title', { n, files: t('files', { n }) })}</h3></div>
        <div class="modal-body">
          <div class="modal-stats">
            <div class="stat"><div class="stat-value">${n}</div><div class="stat-label">${t('stat_files')}</div></div>
            <div class="stat"><div class="stat-value">${userCount}</div><div class="stat-label">${t('stat_users')}</div></div>
            <div class="stat ${totalLocks > 0 ? 'warn' : ''}"><div class="stat-value">${totalLocks}</div><div class="stat-label">${t('stat_locks')}</div></div>
          </div>
          ${totalLocks > 0 ? `<div class="modal-warn">⚠ ${t('warn_locks')}</div>` : ''}
          <div class="modal-file-list">
            ${files.slice(0, 10).map(f => `
              <div class="modal-file">
                <span class="modal-file-path" title="${escapeHtml(f.path)}">${escapeHtml(f.path)}</span>
                <span class="modal-file-user">${escapeHtml(f.user)}</span>
              </div>`).join('')}
            ${files.length > 10 ? `<div class="modal-file-more">${t('and_more', { n: files.length - 10 })}</div>` : ''}
          </div>
          <div class="modal-reason">
            <label>${t('reason_label')}</label>
            <input type="text" id="closeReason" placeholder="${t('reason_placeholder')}">
          </div>
        </div>
        <div class="modal-footer">
          <button class="btn" id="cancelClose">${t('btn_cancel')}</button>
          <button class="btn danger" id="confirmClose">${t('btn_confirm_close', { n, files: t('files', { n }) })}</button>
        </div>
      </div>`
    const reasonInput = overlay.querySelector<HTMLInputElement>('#closeReason')!
    const cancelBtn = overlay.querySelector<HTMLButtonElement>('#cancelClose')!
    const confirmBtn = overlay.querySelector<HTMLButtonElement>('#confirmClose')!
    let resolved = false
    let close = () => {}
    const finish = (value: string | null) => {
      if (resolved) return
      resolved = true
      resolve(value)
      close()
    }
    close = openModal(overlay, () => finish(null), reasonInput)
    cancelBtn.onclick = () => finish(null)
    confirmBtn.onclick = () => finish(reasonInput.value.trim())
    overlay.addEventListener('click', e => { if (e.target === overlay) finish(null) })
    reasonInput.addEventListener('keydown', e => {
      if (e.key === 'Enter') {
        e.preventDefault()
        finish(reasonInput.value.trim())
      }
    })
  })
}

function skipLabel(reason: string): string {
  const key = 'skip_' + reason
  const label = t(key)
  return label === key ? reason : label
}

function showResultModal(report: CloseReport) {
  const overlay = document.createElement('div')
  overlay.className = 'modal-overlay'
  overlay.innerHTML = `
    <div class="modal">
      <div class="modal-header"><h3>${t('result_title')}</h3></div>
      <div class="modal-body">
        <div class="modal-stats">
          <div class="stat ok"><div class="stat-value">${report.closed}</div><div class="stat-label">${t('stat_closed')}</div></div>
          ${report.failed > 0 ? `<div class="stat err"><div class="stat-value">${report.failed}</div><div class="stat-label">${t('stat_failed')}</div></div>` : ''}
          ${report.skipped > 0 ? `<div class="stat warn"><div class="stat-value">${report.skipped}</div><div class="stat-label">${t('stat_skipped')}</div></div>` : ''}
        </div>
        ${report.journal_error ? `<div class="modal-warn">⚠ ${t('journal_write_error')}: ${escapeHtml(report.journal_error)}</div>` : ''}
        ${(report.results?.length ?? 0) > 0 ? `
          <div class="modal-result-list">
            ${(report.results ?? []).map(r => `
              <div class="modal-result ${r.success ? 'ok' : 'err'}">
                <span class="modal-result-icon">${r.success ? '✓' : '✗'}</span>
                <span class="modal-result-path" title="${escapeHtml(r.path)}">${escapeHtml(r.path)}</span>
                <span class="modal-result-user">${escapeHtml(r.user)}</span>
                ${r.error ? `<span class="modal-result-error">${escapeHtml(formatError(r.error))}</span>` : ''}
              </div>`).join('')}
          </div>` : ''}
        ${(report.skipped_files?.length ?? 0) > 0 ? `
          <div class="modal-result-list modal-skipped-list">
            ${(report.skipped_files ?? []).map(s => `
              <div class="modal-result skipped">
                <span class="modal-result-icon">⊘</span>
                <span class="modal-result-path" title="${escapeHtml(s.path)}">${escapeHtml(s.path)}</span>
                <span class="modal-result-user">${escapeHtml(s.user)}</span>
                <span class="modal-result-error">${escapeHtml(skipLabel(s.reason))}</span>
              </div>`).join('')}
          </div>` : ''}
      </div>
      <div class="modal-footer"><button class="btn primary" id="closeResult">${t('btn_ok')}</button></div>
    </div>`
  const okBtn = overlay.querySelector<HTMLButtonElement>('#closeResult')!
  const close = openModal(overlay, undefined, okBtn)
  okBtn.onclick = () => close()
  overlay.addEventListener('click', e => { if (e.target === overlay) close() })
}

function showDangerConfirm(title: string, message: string, confirmLabel: string): Promise<boolean> {
  return new Promise(resolve => {
    const overlay = document.createElement('div')
    overlay.className = 'modal-overlay'
    overlay.innerHTML = `
      <div class="modal">
        <div class="modal-header"><h3>${escapeHtml(title)}</h3></div>
        <div class="modal-body"><div class="modal-warn">⚠ ${escapeHtml(message)}</div></div>
        <div class="modal-footer">
          <button class="btn" id="dcCancel">${t('btn_cancel')}</button>
          <button class="btn danger" id="dcConfirm">${escapeHtml(confirmLabel)}</button>
        </div>
      </div>`
    const cancelBtn = overlay.querySelector<HTMLButtonElement>('#dcCancel')!
    const confirmBtn = overlay.querySelector<HTMLButtonElement>('#dcConfirm')!
    let resolved = false
    let close = () => {}
    const finish = (value: boolean) => {
      if (resolved) return
      resolved = true
      resolve(value)
      close()
    }
    close = openModal(overlay, () => finish(false), cancelBtn)
    cancelBtn.onclick = () => finish(false)
    confirmBtn.onclick = () => finish(true)
    overlay.addEventListener('click', e => { if (e.target === overlay) finish(false) })
  })
}

// Render grid
function renderGrid() {
  const all = getFilteredFiles()
  const rows = fileShown === Infinity ? all : all.slice(0, fileShown)
  renderedKeys = rows.map(fileKey)
  const tokens = searchQuery.trim().toLowerCase().split(/\s+/).filter(Boolean)

  gridBody.innerHTML = rows.map(f => {
    const key = fileKey(f)
    const checked = selected.has(key) ? 'checked' : ''
    const selClass = selected.has(key) ? 'sel' : ''

    return `
      <tr class="${selClass}" data-id="${f.id}">
        <td><input type="checkbox" class="row-check" data-id="${f.id}" aria-label="${escapeHtml(f.path)} — ${escapeHtml(f.user)}" ${checked}></td>
        <td class="mono" title="${escapeHtml(f.path)}">${searchScope.has('path') ? highlightText(f.path, tokens) : escapeHtml(f.path)}</td>
        <td>${searchScope.has('user') ? highlightText(f.user, tokens) : escapeHtml(f.user)}</td>
        <td><span class="badge client" title="${escapeHtml(f.client)}">${f.client ? (searchScope.has('client') ? highlightText(f.client, tokens) : escapeHtml(f.client)) : '—'}</span></td>
        <td><span class="badge ${f.mode === 'Write+Read' ? 'rw' : 'read'}">${searchScope.has('mode') ? highlightText(f.mode, tokens) : escapeHtml(f.mode)}</span></td>
        <td>${f.locks > 0 ? `<span class="badge locks">${f.locks}</span>` : '0'}</td>
      </tr>
    `
  }).join('')

  const shown = rows.length
  if (shown < all.length) {
    statusCounts.textContent = t('status_window', { shown, total: all.length })
  } else {
    statusCounts.textContent = shown === files.length
      ? t('status_files', { n: shown, files: t('files', { n: shown }) })
      : t('status_files_filtered', { shown, total: files.length, files: t('files', { n: files.length }) })
  }
  updateFilePager(all.length, shown)
  updateCloseButton()
}

function getFilteredFiles(): FileRow[] {
  const query = searchQuery.trim().toLowerCase()
  const tokens = query ? query.split(/\s+/) : []

  const filtered = files.filter(f => {
    if (lockedOnly && f.locks === 0) return false
    if (tokens.length === 0) return true

    return tokens.every(token => {
      for (const col of searchScope) {
        const text = getCellText(f, col).toLowerCase()
        if (text.includes(token)) return true
      }
      return false
    })
  })
  return applySort(filtered)
}

function getCellText(f: FileRow, col: string): string {
  switch (col) {
    case 'path': return f.path
    case 'user': return f.user
    case 'client': return f.client
    case 'mode': return f.mode
    case 'locks': return String(f.locks)
    default: return ''
  }
}

function loadSort() {
  try {
    const s = JSON.parse(readLS(SORT_KEY) || 'null')
    if (s && (s.col === null || ['path', 'user', 'client', 'mode', 'locks'].includes(s.col)) && (s.dir === 'asc' || s.dir === 'desc')) {
      sortCol = s.col
      sortDir = s.dir
    }
  } catch { /* ignore */ }
}

function saveSort() {
  writeLS(SORT_KEY, JSON.stringify({ col: sortCol, dir: sortDir }))
}

function applySort(rows: FileRow[]): FileRow[] {
  if (!sortCol) return rows
  const col = sortCol
  const dir = sortDir === 'asc' ? 1 : -1
  return rows.sort((a, b) => {
    if (col === 'locks') return (a.locks - b.locks) * dir
    const av = String(a[col])
    const bv = String(b[col])
    return av.localeCompare(bv, undefined, { sensitivity: 'base', numeric: true }) * dir
  })
}

function loadFilePage() {
  const v = parseInt(readLS(FILE_PAGE_KEY) || '500', 10)
  fileChunk = [50, 100, 500, 0].includes(v) ? v : 500
  fileShown = fileChunk === 0 ? Infinity : fileChunk
}

function saveFilePage() {
  writeLS(FILE_PAGE_KEY, String(fileChunk))
}

function updateFilePager(total: number, shown: number) {
  const need = shown < total
  filePager.hidden = !need
  if (need) fileMoreBtn.textContent = t('pager_more', { n: fileChunk })
}

function updateCloseButton() {
  closeBtn.disabled = closing || selected.size === 0
  closeBtn.textContent = selected.size > 0
    ? t('close_btn', { n: selected.size })
    : t('btn_close_selected')
}

function updateSelectionUI() {
  const trs = gridBody.querySelectorAll<HTMLTableRowElement>('tr[data-id]')
  trs.forEach((tr, i) => {
    const key = renderedKeys[i]
    if (!key) return
    const isSelected = selected.has(key)
    tr.classList.toggle('sel', isSelected)
    const cb = tr.querySelector<HTMLInputElement>('input.row-check')
    if (cb) cb.checked = isSelected
  })
  updateCloseButton()
}

function applySortIndicators() {
  document.querySelectorAll<HTMLTableCellElement>('th[data-col]').forEach(th => {
    const col = th.dataset.col!
    let ind = th.querySelector<HTMLSpanElement>('.sort-ind')
    if (!ind) {
      ind = document.createElement('span')
      ind.className = 'sort-ind'
      th.appendChild(ind)
    }
    if (col === sortCol) {
      ind.textContent = sortDir === 'asc' ? '▲' : '▼'
      th.setAttribute('aria-sort', sortDir === 'asc' ? 'ascending' : 'descending')
      th.title = t('sort_title_' + sortDir)
    } else {
      ind.textContent = ''
      th.removeAttribute('aria-sort')
      th.title = t('sort_title_none')
    }
  })
}

function toggleSort(col: string) {
  if (sortCol !== col) { sortCol = col as SortCol; sortDir = 'asc' }
  else if (sortDir === 'asc') { sortDir = 'desc' }
  else { sortCol = null; sortDir = 'asc' }
  saveSort()
  applySortIndicators()
  renderGrid()
}

function initSort() {
  document.querySelectorAll<HTMLTableCellElement>('th[data-col]').forEach(th => {
    const col = th.dataset.col!
    if (col === 'check') return
    th.tabIndex = 0
    th.addEventListener('click', e => {
      if (resizing) return
      if ((e.target as HTMLElement).closest('.resize-handle')) return
      toggleSort(col)
    })
    th.addEventListener('keydown', e => {
      if (e.key === 'Enter' || e.key === ' ') {
        e.preventDefault()
        toggleSort(col)
      }
    })
  })
}

function highlightText(text: string, tokens: string[]): string {
  if (tokens.length === 0) return escapeHtml(text)
  const lower = text.toLowerCase()
  let result = ''
  let pos = 0

  while (pos < text.length) {
    let bestIdx = -1
    let bestToken = ''

    for (const token of tokens) {
      const idx = lower.indexOf(token, pos)
      if (idx >= 0 && (bestIdx < 0 || idx < bestIdx)) {
        bestIdx = idx
        bestToken = token
      }
    }

    if (bestIdx < 0) {
      result += escapeHtml(text.slice(pos))
      break
    }

    result += escapeHtml(text.slice(pos, bestIdx))
    result += `<mark>${escapeHtml(text.slice(bestIdx, bestIdx + bestToken.length))}</mark>`
    pos = bestIdx + bestToken.length
  }

  return result
}

function escapeHtml(text: string): string {
  return text.replace(/[&<>"']/g, c => ({
    '&': '&amp;',
    '<': '&lt;',
    '>': '&gt;',
    '"': '&quot;',
    "'": '&#39;'
  }[c]!))
}

// Map "… win32 code N" to localized text; unknown code -> original string.
function formatError(err: unknown): string {
  const s = String(err)
  const m = s.match(/win32 code (\d+)$/)
  if (!m) return s
  const key = 'winerr_' + m[1]
  const loc = t(key)
  return loc === key ? s : `${loc} (${m[1]})`
}

// Auto-refresh toggle
function setAutoRefresh(on: boolean) {
  autoRefresh = on
  if (autoTimer) {
    clearInterval(autoTimer)
    autoTimer = null
  }
  if (on) {
    autoTimer = window.setInterval(() => {
      if (server) loadFiles({ server, silent: true })
    }, autoInterval * 1000)
  }
}

// Column resize
const MIN_COL_WIDTH = 60
const colWidths = new Map<string, number>()

function initResize() {
  const ths = document.querySelectorAll<HTMLTableCellElement>('th[data-col]')
  ths.forEach(th => {
    const handle = document.createElement('div')
    handle.className = 'resize-handle'
    th.appendChild(handle)

    let startX = 0
    let startWidth = 0

    handle.addEventListener('mousedown', e => {
      e.preventDefault()
      e.stopPropagation()
      startX = e.clientX
      startWidth = th.offsetWidth
      handle.classList.add('active')
      resizing = true

      const onMouseMove = (e: MouseEvent) => {
        const newWidth = Math.max(MIN_COL_WIDTH, startWidth + (e.clientX - startX))
        th.style.width = `${newWidth}px`
        colWidths.set(th.dataset.col!, newWidth)
      }

      const onMouseUp = () => {
        handle.classList.remove('active')
        document.removeEventListener('mousemove', onMouseMove)
        document.removeEventListener('mouseup', onMouseUp)
        saveColWidths()
        setTimeout(() => { resizing = false }, 0)
      }

      document.addEventListener('mousemove', onMouseMove)
      document.addEventListener('mouseup', onMouseUp)
    })

    handle.addEventListener('dblclick', () => {
      th.style.width = ''
      colWidths.delete(th.dataset.col!)
      saveColWidths()
    })
  })
}

function saveColWidths() {
  writeLS('smblens.colWidths', JSON.stringify(Object.fromEntries(colWidths)))
}

function loadColWidths() {
  const saved = readLS('smblens.colWidths')
  if (!saved) return
  try {
    const widths = JSON.parse(saved)
    if (!widths || typeof widths !== 'object') return
    const allowed = ['path', 'user', 'client', 'mode', 'locks']
    for (const [col, width] of Object.entries(widths)) {
      if (!allowed.includes(col) || typeof width !== 'number' || !Number.isFinite(width)) continue
      const clamped = Math.min(2000, Math.max(MIN_COL_WIDTH, width))
      const th = document.querySelector<HTMLElement>(`th[data-col="${col}"]`)
      if (th) {
        th.style.width = `${clamped}px`
        colWidths.set(col, clamped)
      }
    }
  } catch {
    /* ignore corrupted storage */
  }
}

function renderScopeChips() {
  scopeChips.innerHTML = Array.from(searchScope).map(c =>
    `<span class="chip">${t('scope_' + c)}</span>`
  ).join('')
}

// Events
serverInput.addEventListener('keydown', e => {
  if (e.key === 'Enter') loadFiles()
})
refreshBtn.addEventListener('click', () => loadFiles())
autoToggle.addEventListener('change', e => setAutoRefresh((e.target as HTMLInputElement).checked))
autoSelect.addEventListener('change', e => {
  autoInterval = parseInt((e.target as HTMLSelectElement).value)
  if (autoRefresh) setAutoRefresh(true)
})

function toggleSelect(key: string) {
  if (selected.has(key)) selected.delete(key)
  else selected.add(key)
}

function selectRange(targetKey: string) {
  if (anchorKey === null) { toggleSelect(targetKey); anchorKey = targetKey; return }
  const a = renderedKeys.indexOf(anchorKey)
  const b = renderedKeys.indexOf(targetKey)
  if (a === -1 || b === -1) { toggleSelect(targetKey); anchorKey = targetKey; return }
  const lo = Math.min(a, b), hi = Math.max(a, b)
  for (let i = lo; i <= hi; i++) selected.add(renderedKeys[i])
}

gridBody.addEventListener('click', e => {
  const tr = (e.target as HTMLElement).closest('tr[data-id]') as HTMLTableRowElement | null
  if (!tr) return
  const id = parseInt(tr.dataset.id!)
  const file = files.find(f => f.id === id)
  if (!file) return
  const key = fileKey(file)
  const me = e as MouseEvent
  const check = (e.target as HTMLElement).closest('input.row-check') as HTMLInputElement | null

  if (me.shiftKey) {
    if (check) e.preventDefault()
    selectRange(key)
    updateSelectionUI()
    return
  }
  if (me.ctrlKey || me.metaKey) {
    if (check) e.preventDefault()
    toggleSelect(key)
    anchorKey = key
    updateSelectionUI()
    return
  }
  if (check) {
    if (check.checked) selected.add(key)
    else selected.delete(key)
    anchorKey = key
    updateSelectionUI()
    return
  }
  anchorKey = key
})

searchInput.addEventListener('input', e => {
  clearTimeout(searchTimer!)
  searchTimer = window.setTimeout(() => {
    searchQuery = (e.target as HTMLInputElement).value
    searchClear.style.display = searchQuery ? 'inline-flex' : 'none'
    renderGrid()
  }, 200)
})

searchClear.addEventListener('click', () => {
  searchInput.value = ''
  searchQuery = ''
  searchClear.style.display = 'none'
  renderGrid()
  searchInput.focus()
})

scopeBtn.addEventListener('click', () => {
  const cols = ['path', 'user', 'client', 'mode', 'locks']
  const html = `
    <div class="ctx-menu">
      <div class="ctx-title">${t('search_scope_title')}</div>
      ${cols.map(c => `
        <label class="ctx-item">
          <input type="checkbox" data-scope="${c}" ${searchScope.has(c) ? 'checked' : ''}>
          ${t('scope_' + c)}
        </label>
      `).join('')}
    </div>
  `
  showContextMenu(html, scopeBtn)
})

lockedToggle.addEventListener('change', e => {
  lockedOnly = (e.target as HTMLInputElement).checked
  renderGrid()
})

closeBtn.addEventListener('click', closeSelected)

exportBtn.addEventListener('click', async () => {
  const rows = getFilteredFiles()
  if (rows.length === 0) {
    alert(t('export_none'))
    return
  }
  try {
    const path = await ExportCSV(rows)
    if (path) {
      alert(t('export_ok', { n: rows.length, path }))
    }
  } catch (err) {
    alert(`Error: ${formatError(err)}`)
  }
})

exportJsonBtn.addEventListener('click', async () => {
  const rows = getFilteredFiles()
  if (rows.length === 0) {
    alert(t('export_none'))
    return
  }
  try {
    const path = await ExportJSON(rows)
    if (path) {
      alert(t('export_ok', { n: rows.length, path }))
    }
  } catch (err) {
    alert(`Error: ${formatError(err)}`)
  }
})

filePageSel.addEventListener('change', () => {
  fileChunk = parseInt(filePageSel.value, 10)
  fileShown = fileChunk === 0 ? Infinity : fileChunk
  saveFilePage()
  renderGrid()
})
fileMoreBtn.addEventListener('click', () => { fileShown += fileChunk; renderGrid() })
fileAllBtn.addEventListener('click', () => {
  fileChunk = 0; fileShown = Infinity; filePageSel.value = '0'
  saveFilePage(); renderGrid()
})

document.addEventListener('click', e => {
  const scopeCheck = (e.target as HTMLElement).closest('input[data-scope]') as HTMLInputElement | null
  if (scopeCheck) {
    const col = scopeCheck.dataset.scope!
    if (scopeCheck.checked) searchScope.add(col)
    else {
      searchScope.delete(col)
      if (searchScope.size === 0) {
        searchScope.add(col)
        scopeCheck.checked = true
      }
    }
    renderScopeChips()
    renderGrid()
    hideContextMenu()
  }
})

function showContextMenu(html: string, anchor: HTMLElement) {
  hideContextMenu()
  const menu = document.createElement('div')
  menu.id = 'ctxMenu'
  menu.className = 'ctx-menu-wrapper'
  menu.innerHTML = html
  document.body.appendChild(menu)

  const rect = anchor.getBoundingClientRect()
  menu.style.left = `${rect.left}px`
  menu.style.top = `${rect.bottom + 4}px`
}

function hideContextMenu() {
  const menu = document.getElementById('ctxMenu')
  if (menu) menu.remove()
}

// Journal
let journalCache: any[] = []
let journalTokens: string[] = []
let journalServers = new Set<string>()
let journalChunk = 30
let journalShown = 30
const JOURNAL_PAGE_KEY = 'smblens.journalPage'

function loadJournalPage() {
  const v = parseInt(readLS(JOURNAL_PAGE_KEY) || '30', 10)
  journalChunk = [5, 15, 30, 100].includes(v) ? v : 30
  journalShown = journalChunk
}

function saveJournalPage() {
  writeLS(JOURNAL_PAGE_KEY, String(journalChunk))
}

function updateJournalPager(overlay: HTMLElement, total: number, shown: number) {
  const pager = overlay.querySelector<HTMLDivElement>('#journalPager')!
  const need = shown < total
  pager.hidden = !need
  if (need) overlay.querySelector<HTMLButtonElement>('#journalMore')!.textContent = t('pager_more', { n: journalChunk })
}

async function showJournal() {
  if (modalStack.length > 0) return
  journalCache = []
  journalTokens = []
  journalServers.clear()
  const overlay = document.createElement('div')
  overlay.className = 'modal-overlay'
  overlay.innerHTML = `
    <div class="modal journal-modal">
      <div class="modal-header">
        <div class="journal-header">
          <h3>${t('journal_title')}</h3>
          <div class="journal-stats" id="journalStats"></div>
        </div>
      </div>
      <div class="modal-body">
        <div class="journal-filter">
          <label>${t('journal_filter_server')}:</label>
          <select id="journalServerFilter">
            <option value="">${t('journal_all_servers')}</option>
          </select>
          <label>${t('journal_retention')}:</label>
          <select id="journalRetention">
            <option value="7">7</option>
            <option value="30">30</option>
            <option value="90">90</option>
            <option value="0">${t('journal_retention_never')}</option>
          </select>
          <select id="journalPage" title="${t('page_size_title')}">
            <option value="5">5</option>
            <option value="15">15</option>
            <option value="30" selected>30</option>
            <option value="100">100</option>
          </select>
          <div class="field grow">
            <input id="journalSearch" placeholder="${t('journal_search_placeholder')}" spellcheck="false">
          </div>
        </div>
        <div class="journal-list" id="journalList">
          <div class="journal-empty">${t('journal_loading')}</div>
        </div>
        <div class="pager" id="journalPager" hidden>
          <button class="btn" id="journalMore"></button>
          <button class="btn" id="journalAll">${t('pager_all')}</button>
        </div>
      </div>
      <div class="modal-footer">
        <button class="btn danger" id="journalClearBtn">${t('journal_clear_all')}</button>
        <span class="sp"></span>
        <button class="btn" id="journalExportCsv">${t('journal_export_csv')}</button>
        <button class="btn" id="journalExportJson">${t('journal_export_json')}</button>
        <button class="btn primary" id="closeJournal">${t('btn_ok')}</button>
      </div>
    </div>
  `
  const closeJournalBtn = overlay.querySelector<HTMLButtonElement>('#closeJournal')!
  const close = openModal(overlay, undefined, closeJournalBtn)

  closeJournalBtn.onclick = () => close()
  overlay.addEventListener('click', e => { if (e.target === overlay) close() })

  await loadJournalStats(overlay)
  await loadJournalEntries('', overlay)

  const serverFilter = overlay.querySelector<HTMLSelectElement>('#journalServerFilter')!
  serverFilter.addEventListener('change', async e => {
    const server = (e.target as HTMLSelectElement).value
    await loadJournalEntries(server, overlay)
  })

  const searchEl = overlay.querySelector<HTMLInputElement>('#journalSearch')!
  searchEl.addEventListener('input', () => {
    journalTokens = searchEl.value.trim().toLowerCase().split(/\s+/).filter(Boolean)
    renderJournalList(overlay)
  })

  const pageEl = overlay.querySelector<HTMLSelectElement>('#journalPage')!
  pageEl.value = String(journalChunk)
  pageEl.addEventListener('change', () => {
    journalChunk = parseInt(pageEl.value, 10)
    journalShown = journalChunk
    saveJournalPage()
    renderJournalList(overlay)
  })
  overlay.querySelector<HTMLButtonElement>('#journalMore')!.onclick = () => {
    journalShown += journalChunk
    renderJournalList(overlay)
  }
  overlay.querySelector<HTMLButtonElement>('#journalAll')!.onclick = () => {
    journalShown = Infinity
    renderJournalList(overlay)
  }

  // Retention
  const retentionEl = overlay.querySelector<HTMLSelectElement>('#journalRetention')!
  try {
    const days = await GetRetentionDays()
    if (![...retentionEl.options].some(o => o.value === String(days))) {
      const opt = document.createElement('option')
      opt.value = String(days)
      opt.textContent = String(days)
      retentionEl.appendChild(opt)
    }
    retentionEl.value = String(days)
  } catch (err) {
    console.error('Failed to load retention:', err)
  }
  retentionEl.addEventListener('change', async () => {
    const days = parseInt(retentionEl.value, 10)
    try {
      const removed = await SetRetentionDays(days)
      if (removed > 0) alert(t('journal_purged', { n: removed }))
      await loadJournalStats(overlay)
      await loadJournalEntries(serverFilter.value, overlay)
    } catch (err) {
      alert(`Error: ${formatError(err)}`)
    }
  })

  // Clear entire journal
  overlay.querySelector<HTMLButtonElement>('#journalClearBtn')!.onclick = async () => {
    let total = 0
    try {
      total = (await GetJournalStats()).total_ops
    } catch {
      /* ignore */
    }
    if (total === 0) {
      alert(t('journal_no_entries'))
      return
    }
    if (!(await showDangerConfirm(t('journal_clear_all'), t('journal_clear_confirm', { n: total }), t('journal_clear_all')))) return
    try {
      const removed = await ClearJournal()
      alert(t('journal_cleared', { n: removed }))
      journalCache = []
      journalTokens = []
      journalServers.clear()
      searchEl.value = ''
      serverFilter.innerHTML = `<option value="">${t('journal_all_servers')}</option>`
      serverFilter.value = ''
      renderJournalList(overlay)
      await loadJournalStats(overlay)
    } catch (err) {
      alert(`Error: ${formatError(err)}`)
    }
  }

  // Export (CSV / JSON)
  const exportJournal = async (format: 'csv' | 'json') => {
    const server = serverFilter.value
    const entries = await GetJournalEntries(server, 0)
    if (entries.length === 0) {
      alert(t('journal_no_entries'))
      return
    }
    try {
      const path = format === 'csv' ? await ExportJournalCSV(server) : await ExportJournalJSON(server)
      if (path) alert(t('journal_export_ok', { path }))
    } catch (err) {
      alert(`Error: ${formatError(err)}`)
    }
  }
  overlay.querySelector<HTMLButtonElement>('#journalExportCsv')!.onclick = () => exportJournal('csv')
  overlay.querySelector<HTMLButtonElement>('#journalExportJson')!.onclick = () => exportJournal('json')
}

async function loadJournalStats(overlay: HTMLElement) {
  try {
    const stats = await GetJournalStats()
    const statsEl = overlay.querySelector('#journalStats')!
    statsEl.innerHTML = `
      <div class="stat"><div class="stat-value">${stats.total_ops}</div><div class="stat-label">${t('journal_stat_ops')}</div></div>
      <div class="stat ok"><div class="stat-value">${stats.total_closed}</div><div class="stat-label">${t('journal_stat_closed')}</div></div>
      <div class="stat err"><div class="stat-value">${stats.total_failed}</div><div class="stat-label">${t('journal_stat_failed')}</div></div>
      <div class="stat warn"><div class="stat-value">${stats.total_skipped}</div><div class="stat-label">${t('journal_stat_skipped')}</div></div>
    `
  } catch (err) {
    console.error('Failed to load journal stats:', err)
  }
}

async function loadJournalEntries(server: string, overlay: HTMLElement) {
  const listEl = overlay.querySelector('#journalList')!
  listEl.innerHTML = `<div class="journal-empty">${t('journal_loading')}</div>`
  journalShown = journalChunk

  try {
    const entries = await GetJournalEntries(server, 0)
    journalCache = entries ?? []

    if (journalCache.length === 0) {
      listEl.innerHTML = `<div class="journal-empty">${t('journal_no_entries')}</div>`
      return
    }

    // Populate server filter (accumulate so options survive server filtering)
    journalCache.forEach((e: any) => journalServers.add(e.server))
    const filterEl = overlay.querySelector<HTMLSelectElement>('#journalServerFilter')!
    const currentVal = filterEl.value
    filterEl.innerHTML = `<option value="">${t('journal_all_servers')}</option>` +
      Array.from(journalServers).sort().map(s => {
        const safe = escapeHtml(s)
        return `<option value="${safe}" ${s === currentVal ? 'selected' : ''}>${safe}</option>`
      }).join('')

    renderJournalList(overlay)
  } catch (err) {
    listEl.innerHTML = `<div class="journal-empty">${t('journal_error')}: ${escapeHtml(formatError(err))}</div>`
  }
}

function renderJournalList(overlay: HTMLElement) {
  const listEl = overlay.querySelector('#journalList')!
  const filtered = journalCache.filter((e: any) => {
    if (journalTokens.length === 0) return true
    const haystack = [
      e.server, e.reason, e.operator,
      ...(e.items ?? []).map((i: any) => `${i.path} ${i.user}`)
    ].join(' ').toLowerCase()
    return journalTokens.every((tok: string) => haystack.includes(tok))
  })

  if (filtered.length === 0) {
    listEl.innerHTML = `<div class="journal-empty">${journalTokens.length ? t('journal_no_match') : t('journal_no_entries')}</div>`
    updateJournalPager(overlay, 0, 0)
    return
  }

  const rows = journalShown === Infinity ? filtered : filtered.slice(0, journalShown)
  listEl.innerHTML = rows.map((e: any) => {
    const time = new Date(e.ts).toLocaleString()
    const reason = e.reason || t('journal_no_reason')
    const itemsHtml = (e.items ?? []).map((item: any) => {
      const icon = item.status === 'closed' ? '✓' : item.status === 'failed' ? '✗' : '⊘'
      const iconClass = item.status === 'closed' ? 'ok' : item.status === 'failed' ? 'err' : 'warn'
      const errorHtml = item.error ? `<span class="journal-item-error">${escapeHtml(formatError(item.error))}</span>` : ''
      return `
        <div class="journal-item">
          <span class="journal-item-icon ${iconClass}">${icon}</span>
          <span class="journal-item-path" title="${escapeHtml(item.path)}">${highlightText(item.path, journalTokens)}</span>
          <span class="journal-item-user">${highlightText(item.user, journalTokens)}</span>
          ${errorHtml}
        </div>
      `
    }).join('')

    return `
      <div class="journal-entry" data-id="${escapeHtml(String(e.ts ?? ''))}" tabindex="0" aria-expanded="false">
        <div class="journal-entry-header">
          <span class="journal-entry-time">${time}</span>
          <span class="journal-entry-server">${highlightText(e.server, journalTokens)}</span>
          <span class="journal-entry-reason" title="${escapeHtml(reason)}">${highlightText(reason, journalTokens)}</span>
          <div class="journal-entry-counts">
            <span class="ok">${e.closed}✓</span>
            ${e.failed > 0 ? `<span class="err">${e.failed}✗</span>` : ''}
            ${e.skipped > 0 ? `<span class="warn">${e.skipped}⊘</span>` : ''}
          </div>
        </div>
        <div class="journal-entry-details">
          ${itemsHtml}
        </div>
      </div>
    `
  }).join('')

  updateJournalPager(overlay, filtered.length, rows.length)

  listEl.querySelectorAll<HTMLElement>('.journal-entry').forEach(el => {
    const toggle = () => {
      const expanded = el.classList.toggle('expanded')
      el.setAttribute('aria-expanded', String(expanded))
    }
    el.addEventListener('click', toggle)
    el.addEventListener('keydown', e => {
      if (e.key === 'Enter' || e.key === ' ') {
        e.preventDefault()
        toggle()
      }
    })
  })
}

journalBtn.addEventListener('click', showJournal)

// Initial render
loadColWidths()
loadSort()
loadFilePage()
filePageSel.value = String(fileChunk)
loadJournalPage()
initResize()
initSort()
applySortIndicators()
renderScopeChips()
renderGrid()
renderRecentServers()
const lastServer = readLS(LAST_SERVER_KEY)
if (lastServer && !serverInput.value) serverInput.value = lastServer

// Load version + check for updates
interface UpdateInfo {
  current: string
  latest: string
  url: string
  available: boolean
}

const updateBadge = document.querySelector<HTMLSpanElement>('#updateBadge')!
const UPDATE_CACHE_KEY = 'smblens.updateCache'
const UPDATE_TTL_MS = 12 * 60 * 60 * 1000
const RELEASES_PREFIX = 'https://github.com/asmadeusx/SMBLens/'
let currentUpdate: UpdateInfo | null = null

function isUpdateInfo(v: any): v is UpdateInfo {
  return !!v && typeof v.current === 'string' && typeof v.latest === 'string' &&
    typeof v.url === 'string' && typeof v.available === 'boolean'
}

function loadUpdateCache(version: string): UpdateInfo | null {
  try {
    const raw = readLS(UPDATE_CACHE_KEY)
    if (!raw) return null
    const c = JSON.parse(raw)
    if (!c || typeof c.checkedAt !== 'number' || !isUpdateInfo(c.result)) return null
    if (c.result.current !== version || Date.now() - c.checkedAt > UPDATE_TTL_MS) return null
    return c.result
  } catch {
    return null
  }
}

function saveUpdateCache(result: UpdateInfo) {
  writeLS(UPDATE_CACHE_KEY, JSON.stringify({ checkedAt: Date.now(), result }))
}

function renderUpdateBadge(upd: UpdateInfo) {
  updateBadge.hidden = false
  if (upd.available) {
    const url = upd.url.startsWith(RELEASES_PREFIX) ? upd.url : `${RELEASES_PREFIX}releases/latest`
    updateBadge.className = 'update-badge new'
    updateBadge.textContent = t('update_available')
    updateBadge.title = `${t('update_got_to_release')} v${upd.latest}`
    updateBadge.onclick = () => (window as any).runtime.BrowserOpenURL(url)
  } else {
    updateBadge.className = 'update-badge ok'
    updateBadge.textContent = t('update_uptodate')
    updateBadge.title = ''
    updateBadge.onclick = null
  }
}

async function initVersionInfo() {
  let v = ''
  try {
    v = await GetVersion()
  } catch {
    appVersion.textContent = 'v?'
    return
  }
  appVersion.textContent = `v${v}`
  let upd = loadUpdateCache(v)
  if (!upd) {
    try {
      upd = await CheckForUpdate()
      if (isUpdateInfo(upd)) saveUpdateCache(upd)
    } catch {
      upd = null
    }
  }
  if (upd && isUpdateInfo(upd)) {
    currentUpdate = upd
    renderUpdateBadge(upd)
  }
}

initVersionInfo()

// Theme management
type Theme = 'dark' | 'light'

const THEME_ICONS: Record<Theme, string> = {
  dark: '<svg class="ic" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z"/></svg>',
  light: '<svg class="ic" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="4"/><path d="M12 2v2M12 20v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M2 12h2M20 12h2M4.93 19.07l1.41-1.41M17.66 6.34l1.41-1.41"/></svg>'
}

function applyTheme(theme: Theme, persist = true) {
  const effective = theme === 'light' ? 'light' : 'dark'
  document.body.classList.toggle('light', effective === 'light')
  if (persist) writeLS('smblens.theme', effective)
  themeToggle.innerHTML = THEME_ICONS[effective]
  const label = t(effective === 'light' ? 'theme_light' : 'theme_dark')
  themeToggle.title = label
  themeToggle.setAttribute('aria-label', label)
}

function loadTheme() {
  const saved = readLS('smblens.theme')
  if (saved === 'light' || saved === 'dark') {
    applyTheme(saved, false)
    return
  }
  const prefersLight = typeof window.matchMedia === 'function' &&
    window.matchMedia('(prefers-color-scheme: light)').matches
  applyTheme(prefersLight ? 'light' : 'dark', false)
}

themeToggle.addEventListener('click', () => {
  const current: Theme = document.body.classList.contains('light') ? 'light' : 'dark'
  applyTheme(current === 'dark' ? 'light' : 'dark')
})

// Hotkeys
document.addEventListener('keydown', e => {
  if (modalStack.length > 0) {
    if (e.key === 'Escape') {
      e.preventDefault()
      closeTopModal()
      return
    }
    if (e.key === 'Tab') trapModalFocus(e)
    return
  }
  // Ignore if typing in input/select
  if (e.target instanceof HTMLInputElement || e.target instanceof HTMLTextAreaElement || e.target instanceof HTMLSelectElement) {
    if (e.key === 'Escape') {
      (e.target as HTMLElement).blur()
      hideContextMenu()
    }
    return
  }

  if (e.key === 'F5') {
    e.preventDefault()
    loadFiles()
    return
  }
  if (e.key === 'Delete') {
    if (selected.size > 0) {
      e.preventDefault()
      closeSelected()
    }
    return
  }
  if ((e.ctrlKey || e.metaKey) && !e.altKey) {
    if (e.code === 'KeyF') {
      e.preventDefault()
      searchInput.focus()
      searchInput.select()
      return
    }
    if (e.code === 'KeyA') {
      e.preventDefault()
      const filtered = getFilteredFiles()
      filtered.forEach(f => selected.add(fileKey(f)))
      updateSelectionUI()
      return
    }
    if (e.code === 'KeyJ') {
      e.preventDefault()
      showJournal()
      return
    }
  }
  if (e.key === 'Escape') {
    e.preventDefault()
    hideContextMenu()
    // Clear search
    if (searchQuery) {
      searchInput.value = ''
      searchQuery = ''
      searchClear.style.display = 'none'
      renderGrid()
    }
    return
  }
  if (e.key === '?' && !e.ctrlKey && !e.metaKey && !e.altKey) {
    e.preventDefault()
    showHotkeysHelp()
  }
})

function showHotkeysHelp() {
  if (modalStack.length > 0) return
  const overlay = document.createElement('div')
  overlay.className = 'modal-overlay'
  overlay.innerHTML = `
    <div class="modal">
      <div class="modal-header">
        <h3>${t('hotkeys_title')}</h3>
      </div>
      <div class="modal-body">
        <div class="hotkeys-list">
          <div class="hotkey-row">
            <kbd>F5</kbd>
            <span>${t('hotkey_refresh')}</span>
          </div>
          <div class="hotkey-row">
            <kbd>Ctrl+F</kbd>
            <span>${t('hotkey_search')}</span>
          </div>
          <div class="hotkey-row">
            <kbd>Delete</kbd>
            <span>${t('hotkey_close_selected')}</span>
          </div>
          <div class="hotkey-row">
            <kbd>Ctrl+A</kbd>
            <span>${t('hotkey_select_all')}</span>
          </div>
          <div class="hotkey-row">
            <kbd>Ctrl+Click</kbd>
            <span>${t('hint_ctrl_click')}</span>
          </div>
          <div class="hotkey-row">
            <kbd>Shift+Click</kbd>
            <span>${t('hint_shift_click')}</span>
          </div>
          <div class="hotkey-row">
            <kbd>Ctrl+J</kbd>
            <span>${t('hotkey_journal')}</span>
          </div>
          <div class="hotkey-row">
            <kbd>Esc</kbd>
            <span>${t('hotkey_close_modal_clear_search')}</span>
          </div>
          <div class="hotkey-row">
            <kbd>?</kbd>
            <span>${t('hotkey_show_help')}</span>
          </div>
        </div>
      </div>
      <div class="modal-footer">
        <button class="btn primary" id="closeHotkeys">${t('btn_ok')}</button>
      </div>
    </div>
  `
  const closeBtn = overlay.querySelector<HTMLButtonElement>('#closeHotkeys')!
  const close = openModal(overlay, undefined, closeBtn)
  closeBtn.onclick = () => close()
  overlay.addEventListener('click', e => { if (e.target === overlay) close() })
}

loadTheme()

// Language
function applyLang() {
  const l = getLang()
  document.documentElement.lang = l
  document.querySelectorAll<HTMLElement>('[data-i18n]').forEach(el => {
    el.textContent = t(el.dataset.i18n!)
  })
  document.querySelectorAll<HTMLInputElement>('[data-i18n-placeholder]').forEach(el => {
    el.placeholder = t(el.dataset.i18nPlaceholder!)
  })
  langToggle.textContent = l.toUpperCase()
  langToggle.title = t('btn_lang')
  langToggle.setAttribute('aria-label', t('btn_lang'))
  exportBtn.title = t('btn_export')
  exportBtn.setAttribute('aria-label', t('btn_export'))
  exportJsonBtn.title = t('btn_export_json')
  exportJsonBtn.setAttribute('aria-label', t('btn_export_json'))
  filePageSel.title = t('page_size_title')
  hotkeysBtn.title = t('btn_hotkeys')
  hotkeysBtn.setAttribute('aria-label', t('btn_hotkeys'))
  journalBtn.setAttribute('aria-label', t('btn_journal'))
  serverInput.setAttribute('aria-label', t('label_server'))
  searchInput.setAttribute('aria-label', t('label_search'))
  searchClear.setAttribute('aria-label', t('btn_clear_search'))
  const theme: Theme = document.body.classList.contains('light') ? 'light' : 'dark'
  const themeLabel = t(theme === 'light' ? 'theme_light' : 'theme_dark')
  themeToggle.title = themeLabel
  themeToggle.setAttribute('aria-label', themeLabel)
  renderScopeChips()
  renderGrid()
  statusUpdated.textContent = lastUpdated ? t('status_updated', { time: lastUpdated }) : t('status_never')
  journalBtn.title = t('btn_journal')
  applySortIndicators()
  if (!updateBadge.hidden && currentUpdate) {
    renderUpdateBadge(currentUpdate)
  }
}

langToggle.addEventListener('click', () => {
  setLang(getLang() === 'en' ? 'ru' : 'en')
  applyLang()
})
hotkeysBtn.addEventListener('click', showHotkeysHelp)
applyLang()