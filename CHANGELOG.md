# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [1.2.1] - 2026-12-28

### Changed
- README (RU/EN) and CLI quick reference refreshed for 1.1.x–1.2.0: system theme default, update-check cache and prerelease rule, journal fallback and CLI retention, CSV `ItemSkipReason`, empty journal export, CLI `-out`/`-lang`/exit code 3, modal Enter and layout-independent shortcuts, CI checks
- Landing page copy checked against actual behavior: CLI exit code 3 meaning clarified, brand icon dimensions declared; local links/assets/anchors, meta tags, RU/EN parity and live Pages resources verified

## [1.2.0] - 2026-12-28

### Added
- Redesigned glass-glow landing page (RU/EN): animated ambient orbs and grid, frosted glass panels and screenshot frames, cyan/indigo/violet gradients with glow accents, floating hero chips, pointer-follow card highlight, staggered scroll reveal, responsive layout, theme-aware light/dark styling, skip link and noscript fallback
- Application adopts the same glass-glow palette: translucent toolbars/table/status bar, glass modals and context menus, gradient primary/danger buttons with glow shadows, animated ambient background, styled scrollbars, smooth transform/opacity transitions and `prefers-reduced-motion` support
- Landing feature copy updated for skipped-file reasons, CLI exit code 3, 12-hour update cache, WebView2/Runtime note and keyboard/mouse gestures

### Changed
- Landing screenshots declare width/height and below-the-fold images use lazy/async decoding
- Landing CSS and application CSS now share the same design tokens (background, glass surfaces, borders, cyan/indigo/violet accents, status colors)

## [1.1.18] - 2026-12-28

### Fixed
- Default light/dark theme follows the Windows `prefers-color-scheme` setting when the user has not saved an explicit choice (GUI and landing page)
- Fatal `wails.Run` errors now exit with code 1 instead of 0
- Windows manifest uses PerMonitorV2 DPI awareness (`dpiAware=true/pm` + `dpiAwareness=PerMonitorV2`)

## [1.1.17] - 2026-12-28

### Fixed
- Update checker caches the result for 12 hours per app version, validates cached payloads and restricts click-through URLs to the GitHub repository; prerelease tags are no longer offered as updates
- `scripts/bump-version.ps1` rewritten with ASCII-only output (Windows PowerShell 5.1 safe), fail-fast on missing files/patterns, duplicate numbering removed, and CHANGELOG skeleton without empty bullets

## [1.1.16] - 2026-12-28

### Changed
- Landing SEO hygiene: corrected EN `hreflang` targets, added canonical URLs, `robots.txt` and `sitemap.xml`; cleaned `.nojekyll`
- Repository metadata now includes description, homepage and topics; added `SECURITY.md` and bug/feature issue templates

## [1.1.15] - 2026-12-28

### Fixed
- Corrupted `localStorage` values (column widths, sort, paging, language, theme) no longer break startup; storage access is wrapped and saved widths are validated/clamped
- Template placeholders in translations use function-based replacement, avoiding `$`-pattern issues in paths
- Selection toggles update only the affected rows and close button instead of rebuilding the whole table
- Journal server dropdown resets after clearing the journal; wrapped Win32 errors (e.g. `BuildPlan: … win32 code N`) are localized
- Server names are normalized and validated: leading `\\` is accepted, `server\share` is rejected; `NetSessionEnum` is skipped when there are no open files
- CLI `-out` works for the default tabular `list` output as well; summary messages are localized; empty `journal export` emits valid `[]` JSON or CSV header instead of empty output
- Export CSV ignores an empty row list consistently with JSON export
- GUI defaults to Russian when no language preference is saved (matching the CLI and landing page)

### Changed
- Accessibility: inputs and icon buttons have `aria-label`, statuses use `aria-live`, sortable headers support keyboard Enter/Space, row checkboxes are labeled, journal entries are keyboard-expandable with `aria-expanded`

## [1.1.14] - 2026-12-28

### Fixed
- Settings storage now uses the same fallback chain as the journal (exe folder → `%LOCALAPPDATA%\SMBLens` → temp), including lookup of an existing fallback file and switching to a writable location on save
- Loading a partial or old settings JSON keeps the default retention (30 days) for missing fields instead of silently disabling cleanup
- Settings are written atomically via a temporary file in the same directory and rename

### Changed
- README notes the shared fallback location for journal and settings

## [1.1.13] - 2026-12-28

### Changed
- README (RU/EN): documented WebView2 Runtime (including Windows Server/LTSC), corrected SMB/RPC port requirements (445/TCP; legacy 139/TCP; 135/TCP normally not needed), updated Go 1.26.12+/Wails 2.17.3, archive contents with LICENSE/READMEs, removed stale "single exe" claim, fixed broken source-build Markdown fences, added landing links
- Documented client-column semantics (sessions matched by username; all clients shown if a user has multiple sessions)
- Documented CLI exit code `3`, `-lang ru|en`, skipped reasons in `close -json`, and journal `skip_reason` / clear audit event
- Cleaned up CLI quick reference (RU/EN): fixed mixed-language header/typos, added `-lang` and skip reasons

## [1.1.12] - 2026-12-28

### Fixed
- Windows version resource uses a real `0409` language table (`build/windows/info.json`) with FileVersion/ProductVersion/InternalName/OriginalFilename, so Explorer and PowerShell show the executable metadata

### Security
- Updated transitive `github.com/labstack/echo/v4` to 4.16.3 for GHSA-246p-cpwv-v3jq / CVE-2026-118653 (Dependabot PR #9)

## [1.1.11] - 2026-12-28

### Added
- Windows executable metadata: company, product, version, copyright and description are now populated via `wails.json` info
- Release archives now include `LICENSE`, `README.md` and `README_EN.md` alongside both executables and the CLI quick reference

### Changed
- All GitHub Actions are pinned to full commit SHAs for the used major versions
- Repository security features enabled: vulnerability alerts, Dependabot security updates, secret scanning with push protection and SHA pinning requirement

## [1.1.10] - 2026-12-28

### Added
- Unit tests for close planning/execution/journal invariants, updater version parsing/HTTP handling, journal roundtrip/pragmas/audit/migration/CSV/JSON, CLI filter matching, corrupted settings fallback, and Win32 error localization
- CI gates: gofmt check, staticcheck, govulncheck; release workflow now runs `go vet` and `go test` before building

### Changed
- `smb` planner uses an injectable backend (netapi by default) so revalidation and cancellation are unit-testable without WinAPI
- Updater request logic extracted to `latestFromURL` for httptest coverage
- CI/release use Wails CLI `v2.17.3`, matching `go.mod`; CI gets read-only token permissions
- Build toolchain requires Go 1.26.12 (latest 1.26 patch) to pick up standard-library security fixes
- Journal CSV export includes `ItemSkipReason`

## [1.1.9] - 2026-12-28

### Fixed
- Journal SQLite opens with `busy_timeout=5000` and explicit `synchronous=FULL`, so GUI and CLI can safely share the journal; added a timestamp index
- CLI `close` and `journal export` now apply the configured journal retention before writing/reading
- CLI `close` returns exit code `3` when files were processed but the journal record could not be written
- GUI close results now list skipped files with reasons (`gone` / `stale` / `canceled`); journal items carry `skip_reason` and canceled operations keep `Attempted = Closed + Failed + Skipped`
- CLI close report is built from the same journal entry as the audit record, keeping GUI and CLI output consistent
- Clearing the journal records a persistent audit event in `journal_events`

## [1.1.8] - 2026-12-28

### Fixed
- Keyboard shortcuts now use physical key codes (`Ctrl+F`, `Ctrl+A`, `Ctrl+J` work on non-Latin layouts such as Russian)
- Modal dialogs are managed by a stack: `Esc` closes the top modal and resolves pending confirmations, focus returns to the trigger, `Tab` is trapped inside the dialog, and background hotkeys are blocked while a modal is open
- Confirm dialogs support `Enter` in the reason field and expose proper dialog semantics (`role="dialog"`, `aria-modal`)

## [1.1.7] - 2026-12-28

### Fixed
- File list refreshes are serialized: stale responses from overlapping requests are ignored, and background auto-refresh skips while another request is in flight
- Auto-refresh errors are shown in the status bar instead of repeated alert dialogs
- Auto-refresh always targets the loaded server, respects the current selection (pruning rows that disappeared), and no longer freezes when rows are selected

## [1.1.6] - 2026-12-28

### Security
- Escaped server names and timestamps before rendering them in the operation journal modal (prevents stored XSS through journal data)

## [1.1.5] - 2026-12-28

### Fixed
- File selection is now keyed by the full file identity (ID + path + user) instead of numeric ID only, preventing selection from leaking onto other files after refresh or when switching servers
- Selection is cleared when the loaded server changes, pruned when rows disappear, and stale in-flight list responses are ignored
- Close button and close flow are locked while a close operation is in progress

## [1.1.4] - 2026-12-16

### Added
- Ctrl+click on a row toggles its checkbox; Shift+click selects the whole range from the last clicked/checked row (respects current filter, sort and window)
- Plain row click sets the selection anchor; anchor resets after a close operation
- Help modal and README (RU/EN) document the mouse selection gestures

## [1.1.3] - 2026-12-16

### Added
- Landing hero: release-version pill (RU/EN) next to the portability badge, linking to the latest release; live dot + hover glow, theme-aware
- bump-version.ps1 updates the landing release pill alongside version.go / wails.json / package.json / manifest

## [1.1.2] - 2026-12-16

### Added
- readme_cli.md shipped in release archives next to the exes (CLI quick reference, RU/EN)
- Styled danger-confirm modal replaces native confirm() for "Clear entire journal"
- File-list windowing: 50/100/500/All selector + "Show more (+N)" / "Show all", persisted
- Journal windowing: 5/15/30/100 selector + "Show more" / "Show all"; journal fetched in full, windowed client-side
- CLI -lang ru|en (default ru) localized error messages; JSON output stays raw/machine-stable

### Changed
- Docs (README RU/EN, landing RU/EN, readme_cli): export and Ctrl+A cover the whole filtered set, not the visible window; Ctrl+A relabeled "select all filtered"

## [1.1.1] - 2026-12-16

### Added
- Column sorting: click header cycles asc / desc / natural; locale-aware strings, numeric locks; persisted; respected by search, auto-refresh and exports; aria-sort + tooltips
- Landing: Headless CLI and Update checker cards (RU/EN)

### Changed
- README RU/EN refreshed: Go 1.26, archive with GUI+CLI, configurable retention, JSON export, sorting
- Landing: GUI+CLI badge, archive install step, removed duplicate EN "Live list" card
- release.yml action majors aligned with ci (v7); empty bullets stripped from release body
- ci.yml builds the headless CLI alongside the GUI
- bump-version.ps1 skeleton emits only a Changed section (no empty bullets)

### Fixed
- Removed duplicate/dead CSS rules and unused button classes; store package comment updated; updater User-Agent carries real version

## [1.1.0] - 2026-12-16

### Fixed
- Sticky table header no longer overridden by the column-resize rule
- Journal filter selects use a defined background variable (were transparent)
- Journal footer spacer separates "Clear entire journal" from export buttons
- Journal search state resets on reopen (no stale hidden filter)
- Server dropdown keeps all servers when the list is filtered
- CLI `close -json` emits pure JSON when nothing matches (no stray line)
- RU UI no longer shows hardcoded English (server alert, Loading, theme title, initial status)
- EN column header typo fixed ("Open file path")
- GetJournalStats surfaces journal init error
- Retention select shows custom configured values

### Changed
- Single CSV quoting helper (removed duplicate csvJoin in app.go)
- CHANGELOG: relabel misnumbered 1.1.0 section to 1.0.10

## [1.0.10] - 2026-12-16

### Changed
- "Update available" badge recolored to amber/yellow for better visibility
- journal: legacy JSONL import checks scanner errors and aborts safely on read error
- cli: status marking uses a tagged switch (staticcheck QF1003)

## [1.0.9] - 2026-12-16

### Added
- Headless CLI (SMBLens-cli.exe) in the same release archive: list / close by filter /
  journal export, machine-readable JSON/CSV output, exit codes 0/1/2, mandatory -yes for close
- CLI close writes the same audit journal as the GUI (shared code path)

### Changed
- Journal CSV/JSON rendering and operator lookup moved to internal/journal (single source for GUI and CLI)
- cmd/probe evolved into cmd/cli

## [1.0.8] - 2026-12-16

### Added
- Update checker: queries GitHub releases/latest on startup, shows a badge next to
  the version number in the status bar (fail-silent on any network error).
  States: "Last version" (neutral, non-clickable) or "Update available" (accent,
  opens releases page in default browser via Wails BrowserOpenURL).
  Semver comparison: 1.0.10 > 1.0.9.

## [1.0.7] - 2026-12-16

### Changed
- Landing page (RU/EN) brought in line with v1.0.6 features: recent servers, journal
  multi-word search and configurable retention, Ctrl+J shortcut, journal mention in
  "Sound familiar?" / "With SMBLens" blocks

## [1.0.6] - 2026-12-16

### Added
- List export to JSON (parity with journal exports)
- Recent servers: datalist autocomplete + last-server prefill (localStorage)
- Configurable journal retention (7/30/90 days or "do not clean") in smblens_settings.json next to the exe
- "Clear entire journal" action with confirmation
- Ctrl+J hotkey opens the operation journal (documented in help)
- Unit tests for store, journal purge/clear and client join logic

### Changed
- journal.Purge is parameterized by retention days; 0 disables purging
- Native form controls follow the app theme via color-scheme
- README feature lists restructured into thematic groups (RU/EN)

## [1.0.5] - 2026-12-16

### Added
- Localized Win32 error messages (RU/EN) for common codes (2, 5, 53, 67, 87, 1219, 2312); unknown codes keep raw text
- Multi-word search inside the operation journal (server, reason, operator, file path, user) with match highlighting

### Changed
- Journal list filters client-side from a cached snapshot (no RPC per keystroke)

## [1.0.4] - 2026-12-16

### Added
- Real client identification: Client column shows client IP/hostname via NetSessionEnum
  (multiple sessions per user are joined); cmd/probe prints CLIENT column

### Changed
- "Client type" column renamed to "Client" (RU/EN); unavailable client shown as —
- Session enumeration is best-effort: file list keeps working if sessions are unavailable

## [1.0.3] - 2026-12-16

### Added
- Journal auto-purge: entries older than 30 days are removed on startup
- Operation journal documented in README (RU/EN) and on the landing page

### Changed
- Landing: reason field documented as written to the operation journal (no longer "future")

## [1.0.2] - 2026-12-16

### Added
- Operation journal in SQLite (`smblens_journal.db`) stored next to SMBLens.exe (WAL, durable writes)
- Journal window: stats, server filter, expandable per-file details
- Journal export to CSV and JSON
- Skipped (gone/stale) files recorded in the journal with per-file status
- One-time import of legacy %LOCALAPPDATA%\SMBLens\journal.jsonl

### Fixed
- Journal window crash (index out of range) when reading entries with items
- Missing journal toolbar button and RU/EN journal localization keys
- Journal write errors now shown in the close-result dialog instead of failing silently

## [1.0.1] - 2026-12-16

### Added
- Release artifacts: ZIP and 7Z archives alongside the executable
- SHA256 checksums file for integrity verification

### Changed
- Download button on landing page now points to the releases page (user chooses archive format)
- Release workflow includes archive creation and hash generation

## [1.0.0] - 2026-12-16

### Added
- Initial release
- Real-time open files list from SMB servers via NetFileEnum
- Safe close with revalidation (stale/gone files skipped)
- Multi-token search with column scope selector and match highlighting
- Bulk close with confirmation modal (files/users/locks counters, reason field)
- Auto-refresh with configurable interval (5/10/30s)
- Resizable columns with localStorage persistence
- Light/dark theme toggle with system preference support
- RU/EN localization with correct Russian pluralization
- CSV export of filtered view (UTF-8 with BOM for Excel)
- Keyboard shortcuts (F5, Ctrl+F, Delete, Ctrl+A, Esc, ?)
- Help modal with shortcuts reference
- App icon (window, exe, favicon)
- Landing page (RU/EN, dark/light, vanilla HTML/CSS/JS)
- GitHub Actions CI and release workflows