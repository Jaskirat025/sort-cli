# Changelog

All notable changes to **S.O.R.T.** are documented in this file.

## [1.2.0] - 2026-12-05

### Added
- **Native Win32 Desktop Executable (`SORT-Studio-windows-amd64.exe`):** True standalone Windows desktop window (`-H=windowsgui`, zero external browser, zero terminal window, zero network ports), complete with native Windows 11 Explorer Folder Picker (`IFileOpenDialog`), HiDPI `PerMonitorV2` manifest, custom application icon, Light/Dark themes, and 1-Click Safe Demo Sandbox.

## [1.1.0] - 2026-12-05

### Added
- **S.O.R.T. Desktop Studio (`internal/gui`):** Embedded offline visual desktop interface (`//go:embed`) launched automatically when opening `sort.exe` outside a terminal (`sort` / `sort gui`), featuring a 4-step visual onboarding guide, visual folder browser, stacked category chart, per-file checkboxes, bilingual `IT / EN` switcher, OS file-manager reveal, and 1-click Undo.
- **Visual Walkthrough & Motion Assets (`assets/`):** Added 60-FPS vector motion action animation (`demo-motion.svg`), 90-frame animated `demo.gif`, and 4-step `tutorial-visual.svg`.
- **Safe Personal Subfolder Scope (`--top-level`):** Preserves personal non-code subfolders by default in Desktop Studio (`TopLevelOnly` option) and supports selective file execution (`ExecuteSelected`).

### Fixed
- **Self-Executable Exclusion:** `scanner.Scan` automatically detects and skips the running `sort` / `sort.exe` binary via `os.SameFile` so organizing `~/Downloads` never attempts to move S.O.R.T. itself.

## [1.0.0] - 2026-12-04

### Added
- **Project-Aware Guard (`internal/guard`):** Automatic detection and protection of developer repositories (`.git`, `go.mod`, `package.json`, `Cargo.toml`, `pyproject.toml`, `requirements.txt`, `pom.xml`, `composer.json`, `.venv`, `node_modules`).
- **Bounded Concurrent Scanner (`internal/scanner`):** Cross-platform directory walker bounded to `runtime.NumCPU()` with symlink and transient-download skipping.
- **Size-First SHA-256 Deduplicator (`internal/dedup`):** Two-stage byte-size filter + 64 KB streaming SHA-256 worker pool and collision-safe `_SORT_Duplicates/` quarantine.
- **Dry-Run Organizer & 1-Click Presets (`internal/organizer`):** Built-in `downloads-clean`, `dev-safe`, and `dedup-only` profiles with idempotent path checks.
- **Transactional Disk Undo (`internal/undo`):** Atomic JSON session journals in `.sort_history/` and LIFO reverse rollback with conflict protection.
- **Local Full-Text Search (`internal/search`):** Instant filename + UTF-8 content search with binary stream detection and `--ext`, `--min-size`, `--max-size` filters.
- **Terminal HUD (`internal/ui`):** Full-screen Bubble Tea + Lip Gloss interface in *Industrial Telemetry Dark* (60-30-10).
