# Changelog

All notable changes to **S.O.R.T.** are documented in this file.

## [1.0.0] - 2026-12-04

### Added
- **Project-Aware Guard (`internal/guard`):** Automatic detection and protection of developer repositories (`.git`, `go.mod`, `package.json`, `Cargo.toml`, `pyproject.toml`, `requirements.txt`, `pom.xml`, `composer.json`, `.venv`, `node_modules`).
- **Bounded Concurrent Scanner (`internal/scanner`):** Cross-platform directory walker bounded to `runtime.NumCPU()` with symlink and transient-download skipping.
- **Size-First SHA-256 Deduplicator (`internal/dedup`):** Two-stage byte-size filter + 64 KB streaming SHA-256 worker pool and collision-safe `_SORT_Duplicates/` quarantine.
- **Dry-Run Organizer & 1-Click Presets (`internal/organizer`):** Built-in `downloads-clean`, `dev-safe`, and `dedup-only` profiles with idempotent path checks.
- **Transactional Disk Undo (`internal/undo`):** Atomic JSON session journals in `.sort_history/` and LIFO reverse rollback with conflict protection.
- **Local Full-Text Search (`internal/search`):** Instant filename + UTF-8 content search with binary stream detection and `--ext`, `--min-size`, `--max-size` filters.
- **Terminal HUD (`internal/ui`):** Full-screen Bubble Tea + Lip Gloss interface in *Industrial Telemetry Dark* (60-30-10).
- **Optional Telemetry (`internal/metrics`):** Offline-safe `--sync-metrics` flag for Tiger Data / PostgreSQL hypertables via `TIGER_DB_URL`.
