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
  gridBody.innerHTML = files.map(f => {
    const checked = selected.has(f.id) ? 'checked' : ''
    const selClass = selected.has(f.id) ? 'sel' : ''
    return `
      <tr class="${selClass}" data-id="${f.id}">
        <td><input type="checkbox" class="row-check" data-id="${f.id}" ${checked}></td>
        <td class="mono" title="${f.path}">${f.path}</td>
        <td>${f.user}</td>
        <td><span class="badge client">${f.client}</span></td>
        <td><span class="badge ${f.mode === 'Write+Read' ? 'rw' : 'read'}">${f.mode}</span></td>
        <td>${f.locks > 0 ? `<span class="badge locks">${f.locks}</span>` : '0'}</td>
      </tr>
    `
  }).join('')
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