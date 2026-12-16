# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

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