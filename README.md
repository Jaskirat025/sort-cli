# S.O.R.T. — Smart Organizer & Retrieval Toolkit

[![CI](https://github.com/Jaskirat025/sort-cli/actions/workflows/ci.yml/badge.svg)](https://github.com/Jaskirat025/sort-cli/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/Jaskirat025/sort-cli)](https://github.com/Jaskirat025/sort-cli/releases)
[![Go Version](https://img.shields.io/badge/Go-1.24+-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![License: MIT](https://img.shields.io/badge/License-MIT-E59838.svg)](LICENSE)

**S.O.R.T.** is a single-binary file organizer, size-first SHA-256 deduplicator, and instant local content search engine written in Go.

Most cleanup scripts sort blindly by file extension: run one inside `~/Downloads` or `~/Desktop` and it rips `package.json`, `.json` fixtures, images, and scripts straight out of local repositories. **S.O.R.T. shields developer projects automatically, previews every operation in Dry-Run by default, and writes a transactional JSON Undo journal on disk.**

```text
S.O.R.T. // v1.0.0  [DRY-RUN]  ~/Downloads            FILES:3000  GUARD:2  DUP:853.61 KB  50.4ms
────────────────────────────────────────────────────────────────────────────────────────────────
[1 DASHBOARD & PRESETS]   2 DUPLICATES   3 SEARCH   4 HISTORY / UNDO

PRESET PROFILE [p]   [downloads-clean]   dev-safe   dedup-only
PROJECT-AWARE GUARD  [PROTECTED] payment-api (.git, go.mod)  |  [PROTECTED] web-ui (package.json)

PLANNED OPERATIONS (184 moves, 1.42 GB)                  [Up/Down] Scroll  [m] Arm Live  [Enter]
> lecture_04_networks.pdf        -> Documents/lecture_04_networks.pdf                    4.20 MB
  Old/lecture_04_networks.pdf    -> Documents/lecture_04_networks_1.pdf                  4.20 MB
  wireframe_v3.png               -> Images/wireframe_v3.png                              1.85 MB
  dataset_2026_backup.tar.gz     -> Archives/dataset_2026_backup.tar.gz                 92.10 MB
```

---

## Why S.O.R.T.

| Capability | S.O.R.T. (Go) | Python / Shell Scripts | Desktop GUI Organizers | Raw Dedup CLIs |
| :--- | :--- | :--- | :--- | :--- |
| **Install & Runtime** | Single ~8.5 MB binary, 0 deps | Needs Python / `pip` / `venv` | Heavy installer, high idle RAM | CLI only, often Linux-only |
| **Codebase Safety** | Native **Project-Aware Guard** | Rarely present; breaks repos | Manual exclusion setup | None |
| **Duplicate Engine** | **Size-First** + parallel SHA-256 | Sequential full-file hashing | Slow scans on large trees | No organization or search |
| **Rollback Safety** | **Dry-Run** default + JSON **Undo** | Often mutates immediately | Partial or in-memory undo | Permanent deletion risk |
| **Content Retrieval** | Instant filename + UTF-8 snippets | Not included | Slow OS indexer | Not included |

---

## Measured Benchmarks

Measured on Windows 11 (`amd64`, Go `1.27.4`, `CGO_ENABLED=0` stripped binary) against a chaotic sandbox containing **3,000 loose files**, **100 duplicate groups** (300 identical files), and **2 embedded repositories** (`.git` and `package.json`):

| Workload | Result | Latency | Notes |
| :--- | :--- | :--- | :--- |
| **Recursive Scan + Guard + Size-First SHA-256** | 3,000 files + 2 repos shielded | **50.40 ms** | 2,700 unique-sized files skipped with **0 disk reads** |
| **Full-Text Streaming Content Search** | 2,702 text files inspected | **329.46 ms** | Binary files & `node_modules`/`.git` skipped automatically |
| **Standalone Binary Size (`-ldflags="-s -w"`)** | Zero runtime dependencies | **8.1 – 8.8 MB** | `8.13 MB` macOS arm64 · `8.54 MB` Linux x64 · `8.86 MB` Win x64 |

---

## Installation

### 1. Prebuilt Binaries (Recommended)
Download the standalone executable for your platform from [**GitHub Releases**](https://github.com/Jaskirat025/sort-cli/releases):

- **Windows (`x64`):** `sort-windows-amd64.exe` (rename to `sort.exe` and place in your `PATH`)
- **Linux (`x64` / `ARM64`):** `chmod +x sort-linux-amd64 && sudo mv sort-linux-amd64 /usr/local/bin/sort`
- **macOS (`Apple Silicon` / `Intel`):** `chmod +x sort-darwin-arm64 && sudo mv sort-darwin-arm64 /usr/local/bin/sort`

### 2. Build from Source
```bash
git clone https://github.com/Jaskirat025/sort-cli.git
cd sort-cli
go build -trimpath -ldflags="-s -w" -o sort ./cmd/sort
```

---

## Quickstart & Commands

### Launch the Interactive Terminal HUD
```bash
sort ui ~/Downloads
# or simply:
sort
```
- `Tab` / `1–4` — Switch between **Dashboard**, **Duplicates**, **Search**, and **History / Undo**
- `p` — Cycle 1-click presets (`downloads-clean`, `dev-safe`, `dedup-only`)
- `m` — Toggle between safe `DRY-RUN` and `LIVE ARMED` (automatically disarms back to `DRY-RUN` after execution)
- `/` — Focus live full-text search bar
- `u` — Roll back selected `.sort_history/` session immediately

### Inspect & Preview (Safe Dry-Run by Default)
```bash
sort scan ~/Downloads
sort organize ~/Downloads --preset downloads-clean
```

### Execute & Roll Back (`--apply` + `undo`)
```bash
# Execute planned moves and write atomic journal to .sort_history/
sort organize ~/Downloads --preset downloads-clean --apply

# List saved undo journals or roll back the latest session in LIFO order
sort undo ~/Downloads --list
sort undo ~/Downloads
```

### Size-First SHA-256 Deduplication
```bash
# Preview exact duplicates and reclaimable space
sort dedup ~/Downloads

# Quarantine extra copies safely into _SORT_Duplicates/ (keeps 1 canonical original)
sort dedup ~/Downloads --apply
```

### Instant Local Filename & Content Search
```bash
sort search "TIGER_DB_URL" ~/Downloads --ext .go,.md,.sql --max-size 5242880
```

All commands accept `--json` for scripting and automation pipelines.

---

## 1-Click Presets

1. **`downloads-clean`** *(default)* — Sorts loose files into `Documents`, `Images`, `Archives`, `Installers`, `Code`, `Media`, and `Other`. Idempotent: files already inside their target category directory are left untouched.
2. **`dev-safe`** — Conservative profile: leaves dotfiles (`.env`, `.gitignore`), configuration files (`.json`, `.yaml`, `.toml`, `Makefile`, `Dockerfile`), and source code untouched in place while organizing non-code clutter.
3. **`dedup-only`** — Leaves unique files untouched and isolates byte-identical SHA-256 duplicate copies into `_SORT_Duplicates/`.

---

## Architecture

```text
sort-cli/
├── cmd/sort/               # CLI flag parser, JSON output, and HUD launcher
├── internal/
│   ├── guard/              # O(1) Lstat Project-Aware Guard (.git, go.mod, package.json, .venv...)
│   ├── scanner/            # Bounded NumCPU() recursive directory walker
│   ├── dedup/              # Size-first filter + 64 KB streaming SHA-256 worker pool
│   ├── organizer/          # Dry-Run planner, 3 presets, collision-safe naming (file_1.ext)
│   ├── undo/               # Atomic .sort_history/<id>.json journals & LIFO rollback
│   ├── search/             # Concurrent filename + UTF-8 line search with binary sniffing
│   ├── ui/                 # Bubble Tea + Lip Gloss HUD (60-30-10 Industrial Telemetry Dark)
│   └── metrics/            # Optional offline-safe telemetry sync (--sync-metrics)
└── .github/workflows/      # Multi-OS CI (Ubuntu/Windows/macOS) & automated release builds
```

### Optional Tiger Data / PostgreSQL Telemetry (`--sync-metrics`)
S.O.R.T. runs **100% offline by default**. For analytics workflows (such as Tiger Cloud / TimescaleDB hypertables), set `TIGER_DB_URL` and pass `--sync-metrics`:

```bash
export TIGER_DB_URL="postgres://user:password@host:port/tsdb?sslmode=require"
sort scan ~/Downloads --sync-metrics
```
Only anonymous aggregate counters (`scanned_files`, `protected_projects`, `duplicate_count`, `reclaimable_bytes`, `duration_ms`, `os`, `arch`) are written to `sort_telemetry` — **never** filenames or paths. If `TIGER_DB_URL` is unset or unreachable, S.O.R.T. skips telemetry silently without failing.

---

## 60-Second Demo Walkthrough

```bash
# 1. Inspect a chaotic folder containing duplicate PDFs and an active Git repository
sort scan ./demo-chaos

# 2. Preview exact moves in Dry-Run (0 files touched; Git repo marked [PROTECTED])
sort organize ./demo-chaos --preset downloads-clean

# 3. Apply organization and inspect the generated .sort_history/ journal
sort organize ./demo-chaos --preset downloads-clean --apply
sort undo ./demo-chaos --list

# 4. Reverse every single move back to its original path in one command
sort undo ./demo-chaos
```

---

## Contributing & License

Contributions, preset profiles, and bug reports are welcome — see [CONTRIBUTING.md](CONTRIBUTING.md).  
Released under the [MIT License](LICENSE). Built during **MLH Global Hack Week: Open Source Week**.
