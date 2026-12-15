import './style.css'
import { ListFiles } from '../wailsjs/go/main/App'

interface FileRow {
  id: number
  path: string
  user: string
  client: string
  mode: string
  locks: number
}

// Filter state
let searchQuery = ''
let searchScope = new Set(['path', 'user']) // default: search in path + user
let lockedOnly = false

// Debounce timer
let searchTimer: number | null = null

// State
let server = ''
let files: FileRow[] = []
let selected = new Set<number>()
let autoRefresh = false
let autoTimer: number | null = null
let autoInterval = 10

// DOM refs
const serverInput = document.querySelector<HTMLInputElement>('#serverInput')!
const refreshBtn = document.querySelector<HTMLButtonElement>('#refreshBtn')!
const autoToggle = document.querySelector<HTMLInputElement>('#autoToggle')!
const autoSelect = document.querySelector<HTMLSelectElement>('#autoInterval')!
const gridBody = document.querySelector<HTMLTableSectionElement>('#gridBody')!
const statusCounts = document.querySelector<HTMLSpanElement>('#statusCounts')!
const statusUpdated = document.querySelector<HTMLSpanElement>('#statusUpdated')!

// Search
const searchInput = document.querySelector<HTMLInputElement>('#searchInput')!
const searchClear = document.querySelector<HTMLButtonElement>('#searchClear')!
const scopeBtn = document.querySelector<HTMLButtonElement>('#scopeBtn')!
const scopeChips = document.querySelector<HTMLDivElement>('#scopeChips')!
const lockedToggle = document.querySelector<HTMLInputElement>('#lockedToggle')!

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
      <div class="ctx-title">Search in columns</div>
      ${cols.map(c => `
        <label class="ctx-item">
          <input type="checkbox" data-scope="${c}" ${searchScope.has(c) ? 'checked' : ''}>
          ${c.charAt(0).toUpperCase() + c.slice(1)}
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

// Scope menu handler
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

function renderScopeChips() {
  scopeChips.innerHTML = Array.from(searchScope).map(c => 
    `<span class="chip">${c.charAt(0).toUpperCase() + c.slice(1)}</span>`
  ).join('')
}

// Context menu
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

// Initial render
renderScopeChips()
renderGrid()

// Load files
async function loadFiles() {
  const srv = serverInput.value.trim()
  if (!srv) {
    alert('Enter server name or IP')
    return
  }
  server = srv

  refreshBtn.disabled = true
  refreshBtn.textContent = 'Loading...'

  try {
    files = await ListFiles(server)
    renderGrid()
    statusCounts.textContent = `${files.length} files`
    statusUpdated.textContent = `Updated: ${new Date().toLocaleTimeString()}`
  } catch (err) {
    alert(`Error: ${err}`)
  } finally {
    refreshBtn.disabled = false
    refreshBtn.textContent = 'Refresh'
  }
}

// Render grid
function renderGrid() {
  const filtered = getFilteredFiles()
  const tokens = searchQuery.trim().toLowerCase().split(/\s+/).filter(Boolean)
  
  gridBody.innerHTML = filtered.map(f => {
    const checked = selected.has(f.id) ? 'checked' : ''
    const selClass = selected.has(f.id) ? 'sel' : ''
    
    return `
      <tr class="${selClass}" data-id="${f.id}">
        <td><input type="checkbox" class="row-check" data-id="${f.id}" ${checked}></td>
        <td class="mono" title="${escapeHtml(f.path)}">${searchScope.has('path') ? highlightText(f.path, tokens) : escapeHtml(f.path)}</td>
        <td>${searchScope.has('user') ? highlightText(f.user, tokens) : escapeHtml(f.user)}</td>
        <td><span class="badge client">${searchScope.has('client') ? highlightText(f.client, tokens) : escapeHtml(f.client)}</span></td>
        <td><span class="badge ${f.mode === 'Write+Read' ? 'rw' : 'read'}">${searchScope.has('mode') ? highlightText(f.mode, tokens) : escapeHtml(f.mode)}</span></td>
        <td>${f.locks > 0 ? `<span class="badge locks">${f.locks}</span>` : '0'}</td>
      </tr>
    `
  }).join('')
  
  // Update status
  statusCounts.textContent = `${filtered.length} / ${files.length} files`
}

function getFilteredFiles(): FileRow[] {
  const query = searchQuery.trim().toLowerCase()
  const tokens = query ? query.split(/\s+/) : []
  
  return files.filter(f => {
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

// Auto-refresh toggle
function setAutoRefresh(on: boolean) {
  autoRefresh = on
  if (autoTimer) {
    clearInterval(autoTimer)
    autoTimer = null
  }
  if (on) {
    autoTimer = window.setInterval(() => {
      if (selected.size === 0) loadFiles()
    }, autoInterval * 1000)
  }
}

// Events
serverInput.addEventListener('keydown', e => {
  if (e.key === 'Enter') loadFiles()
})
refreshBtn.addEventListener('click', loadFiles)
autoToggle.addEventListener('change', e => setAutoRefresh((e.target as HTMLInputElement).checked))
autoSelect.addEventListener('change', e => {
  autoInterval = parseInt((e.target as HTMLSelectElement).value)
  if (autoRefresh) setAutoRefresh(true)
})
gridBody.addEventListener('click', e => {
  const check = (e.target as HTMLElement).closest('input.row-check') as HTMLInputElement | null
  if (check) {
    const id = parseInt(check.dataset.id!)
    if (check.checked) selected.add(id)
    else selected.delete(id)
    renderGrid()
  }
})

// Initial render
renderGrid()
statusCounts.textContent = '0 files'
statusUpdated.textContent = 'Updated: never'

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
  localStorage.setItem('smblens.colWidths', JSON.stringify(Object.fromEntries(colWidths)))
}

function loadColWidths() {
  const saved = localStorage.getItem('smblens.colWidths')
  if (saved) {
    const widths = JSON.parse(saved)
    for (const [col, width] of Object.entries(widths)) {
      const th = document.querySelector<HTMLElement>(`th[data-col="${col}"]`)
      if (th) {
        th.style.width = `${width}px`
        colWidths.set(col, width as number)
      }
    }
  }
}

loadColWidths()
initResize()