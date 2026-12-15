# SMBLens

**SMB open files viewer and closer for Windows administrators.**

A lightweight desktop tool to view and close open files on SMB file servers — a modern replacement for the classic "Open Files" MMC snap-in (`fsmgmt.msc`).

![SMBLens screenshot](https://raw.githubusercontent.com/asmadeusx/SMBLens/main/docs/screenshot.png)

## Features

- **Real-time file list** — view all open files on a remote SMB server with path, user, client type, open mode, and lock count
- **Safe close with revalidation** — files are rechecked against a fresh snapshot before closing; gone/stale entries are skipped automatically
- **Search and filters** — multi-token search across columns (path, user, client, mode, locks), "locked only" filter, column scope selector
- **Bulk close** — select multiple files, confirm with stats (files/users/locks), optional reason field for audit
- **Auto-refresh** — configurable interval (5/10/30s) to keep the list live
- **Resizable columns** — drag column borders to adjust width; double-click to reset; widths persist across sessions
- **Light/dark theme** — toggle between themes; preference saved locally
- **RU/EN localization** — full Russian and English UI with correct pluralization
- **CSV export** — export filtered view with UTF-8 BOM (Excel-compatible)
- **Keyboard shortcuts** — F5, Ctrl+F, Delete, Ctrl+A, Esc, ?
- **Portable** — single exe, no installation required

## Requirements

- **Windows 10/11** (amd64)
- **Administrator privileges** — the tool requires elevation to call `NetFileEnum`/`NetFileClose` on remote servers
- **Network access** to the target SMB server (ports 445/TCP, 135/TCP for RPC)
- **Administrative rights on the target server** — the account running SMBLens must be a local admin on the file server

## Installation

### From GitHub Release

1. Go to [Releases](https://github.com/asmadeusx/SMBLens/releases)
2. Download `SMBLens.exe` from the latest release
3. Run as Administrator (right-click → "Run as administrator")

### From source

```powershell
# Prerequisites
# - Go 1.22+
# - Node.js 20+
# - Wails CLI v2.17.2
```

```powershell
git clone https://github.com/asmadeusx/SMBLens.git
cd SMBLens
```

# Install Wails CLI
```powershell
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.2
```

# Build
```powershell
wails build
```

# Run
```powershell
.\build\bin\SMBLens.exe
```

# Usage

- Launch SMBLens.exe as Administrator
- Enter the target server's DNS name or IP (e.g., FPR-HOST)
- Click Refresh or press F5
- Browse the list of open files
- To close files:
- - Select one or more files (checkboxes or Ctrl+A)
- - Click Close selected or press Delete
- - Confirm in the modal (optionally add a reason)
- - Review the result (closed/failed/skipped)

# Search

- Type keywords separated by spaces (e.g., Маркетинг xlsx)
- By default searches in Path and User columns
- Click Scope to change which columns are searched
- Toggle Locked only to show only files with locks > 0

# Export

- Click the ↓ button to export the current filtered view as CSV
- CSV is UTF-8 with BOM (opens correctly in Excel)
- Columns: Path, User, Client, Mode, Locks, ID

# Keyboard shortcuts
```
Key         Action
F5          Refresh file list
Ctrl+F      Focus search field
Delete      Close selected files
Ctrl+A      Select all visible files
Esc         Close modal / clear search
?           Show keyboard shortcuts help
```

# License
MIT
