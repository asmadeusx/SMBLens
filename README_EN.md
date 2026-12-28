# SMBLens

[Project page](https://asmadeusx.github.io/SMBLens/en.html)

**SMB open files viewer and closer for Windows administrators.**

A lightweight desktop tool to view and close open files on SMB file servers — a modern replacement for the classic "Open Files" MMC snap-in (`fsmgmt.msc`).

![SMBLens screenshot](https://raw.githubusercontent.com/asmadeusx/SMBLens/main/docs/img/hero_dark.png)

## Features

### File operations
- **Live open-file list** — path, user, client (IP/hostname), open mode, lock count; auto-refresh 5/10/30s
- **Search and filters** — multi-token search across selected columns, "locked only" filter
- **Safe close with revalidation** — fresh snapshot before closing: gone and stale entries are skipped
- **Bulk close** — confirmation with stats (files/users/locks) and reason for audit; Ctrl+click a row toggles its checkbox, Shift+click selects the range from the last clicked row

### Operation journal
- **SQLite storage next to the exe** — the journal travels with the app (fallback: `%LOCALAPPDATA%\SMBLens`)
- **In-app viewer (Ctrl+J)** — stats, server filter, multi-token search, expandable per-file details
- **Retention management** — 7/30/90 days or "do not clean"; "Clear entire journal" button
- **Journal and file-list export** — CSV (UTF-8 BOM, Excel; journal CSV includes `ItemSkipReason`) and JSON

### Interface & distribution
- **RU/EN and themes** — full localization with pluralization; glass-glow dark/light theme; Windows system theme by default, explicit choice persists
- **Customizable table** — draggable column widths persisted; click-header sorting (asc/desc/reset, also keyboard accessible) persisted; recent servers with last-server prefill
- **Client column** — built from `NetSessionEnum` and matched by username; if a user has multiple sessions, all clients are shown
- **Keyboard shortcuts** — F5, Ctrl+F, Ctrl+J, Delete, Ctrl+A, Esc, ?; layout-independent (Ctrl uses physical keys); help on "?"
- **Update check** — queries GitHub on startup (result cached for 12 hours, prerelease tags are not offered); "Update available" badge opens the release page
- **Portable** — archive with GUI and CLI, no installation required; journal and settings are created next to the exe (fallback: `%LOCALAPPDATA%\SMBLens`)

## Headless CLI (SMBLens-cli.exe)

Console companion for scripts and nightly backups (ships in the same archive as the GUI):

```powershell
SMBLens-cli.exe list -server FPR-HOST [-user SUBSTR] [-locked] [-json|-csv] [-out FILE] [-lang ru|en]
SMBLens-cli.exe close -server FPR-HOST -yes [-user SUBSTR] [-path SUBSTR] [-locked] [-reason "TEXT"] [-json] [-lang ru|en]
SMBLens-cli.exe journal export -format csv|json [-server NAME] [-out FILE] [-lang ru|en]
```

- Exit codes: `0` success, `1` usage/runtime error, `2` some closes failed, `3` files processed but the journal record could not be written.
- `-lang ru|en` (default `ru`) controls error/summary language; JSON statuses stay machine-stable.
- `-out FILE` works for all `list` formats and `journal export`; an empty `journal export` still emits valid empty JSON `[]` or CSV header (warning goes to stderr).
- `close` refuses to run without `-yes` (script safety); journal record is identical to the GUI; `close -json` includes a `reason` for skipped items (`gone`/`stale`/`canceled`).
- Keep `SMBLens-cli.exe` next to `SMBLens.exe` so both share one journal.

## Operation journal

Every close operation is recorded:

- **Storage** — SQLite database `smblens_journal.db` in the same folder as `SMBLens.exe`
  (fallback: `%LOCALAPPDATA%\SMBLens`): the journal travels with the program. While running,
  `-wal`/`-shm` sidecar files may appear next to it; they disappear on clean exit.
- **Record** — timestamp (UTC), server, operator, reason, counters
  (attempted / closed / failed / skipped) and per-file details: ID, path, user, locks, status, error
  and skip reason (`skip_reason`: `gone` / `stale` / `canceled`). Skipped files are shown in the result
  dialog and recorded in the journal; `Attempted = Closed + Failed + Skipped`.
- **Clear** — "Clear entire journal" is recorded as an audit event in `journal_events`.
- **Viewer** — the "Journal" toolbar button: statistics, server filter,
  click an entry to expand per-file details.
- **Export** — CSV (UTF-8 BOM, Excel-friendly; includes `ItemSkipReason`) and JSON.
- **Auto-purge** — on GUI startup and during CLI `close`/`journal export`, entries older than the retention period (7/30/90 days or "do not clean"; default 30) are deleted.
- **Migration** — on first run, legacy `%LOCALAPPDATA%\SMBLens\journal.jsonl` entries are imported
  automatically; the source file is kept as `journal.jsonl.migrated`.
- A journal write error never aborts file closing and is shown in the result dialog.

## Requirements

- **Windows 10/11** (amd64); GUI requires **WebView2 Runtime** (usually present on Windows 10/11; on Windows Server/LTSC install Microsoft Edge WebView2 Evergreen Runtime)
- **Administrator privileges** — GUI requests elevation via UAC; `NetFileEnum`/`NetFileClose` on remote servers require admin rights
- **Network access** to the target SMB server: 445/TCP (SMB; legacy setups may also use 139/TCP). `NetFileEnum`/`NetFileClose`/`NetSessionEnum` use RPC over SMB named pipe; 135/TCP is normally not required
- **Administrative rights on the target server** — the account running SMBLens must be a local admin on the file server

## Installation

### From GitHub Release

1. Go to Releases
2. Download the `SMBLens-<version>.zip` (or `.7z`) archive — it contains `SMBLens.exe` (GUI), `SMBLens-cli.exe` (CLI), `readme_cli.md`, READMEs and `LICENSE`
3. Extract into one folder; run `SMBLens.exe` as Administrator

### From source

#### Prerequisites
- Go 1.26.12+
- Node.js 20+
- Wails CLI v2.17.3

```powershell
git clone https://github.com/asmadeusx/SMBLens.git
cd SMBLens

# Install Wails CLI
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.3

# Build
wails build

# Run
.\build\bin\SMBLens.exe
```

### Checks

CI (`.github/workflows/ci.yml`) runs `gofmt -l`, `go vet`, `go test`, `staticcheck`, `govulncheck` and builds GUI/CLI; the release workflow additionally runs `go vet` and `go test` before building the release.

# Usage

1. Launch SMBLens.exe as Administrator
2. Enter the target server's DNS name or IP (e.g., FPR-HOST)
3. Click Refresh or press F5
4. Browse the list of open files
5. To close files:
    - Select one or more files (checkboxes or Ctrl+A)
    - Click Close selected or press Delete
    - Confirm in the modal (optionally add a reason; Enter in the reason field also confirms)
    - Review the result (closed/failed/skipped; skipped entries are shown with a reason)

# Search

- Type keywords separated by spaces (e.g., Маркетинг xlsx)
- By default searches in Path and User columns
- Click Scope to change which columns are searched
- Toggle Locked only to show only files with locks > 0

# Export

- Click the ↓ button to export the current filtered view as CSV (UTF-8 with BOM, opens correctly in Excel)
- Click the { } button to export the same view as JSON
- Columns: Path, User, Client, Mode, Locks, ID; row order respects the current sorting
- Export and Ctrl+A cover ALL filtered rows, not just the visible window (pagination only affects display)

# Keyboard shortcuts
```
Key         Action
F5          Refresh file list
Ctrl+F      Focus search field
Delete      Close selected files
Ctrl+A      Select all filtered files
Ctrl+Click  Toggle row checkbox
Shift+Click Select range from the last clicked row
Esc         Close modal / clear search
?           Show keyboard shortcuts help
Ctrl+J      Open the operation journal
```

# License
[MIT](LICENSE)
