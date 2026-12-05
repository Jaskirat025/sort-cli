# S.O.R.T. — Smart Organizer & Retrieval Toolkit

[![CI](https://github.com/Jaskirat025/sort-cli/actions/workflows/ci.yml/badge.svg)](https://github.com/Jaskirat025/sort-cli/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/Jaskirat025/sort-cli)](https://github.com/Jaskirat025/sort-cli/releases)
[![Go Version](https://img.shields.io/badge/Go-1.24+-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![License: MIT](https://img.shields.io/badge/License-MIT-E59838.svg)](LICENSE)

**S.O.R.T.** is a standalone, single-binary file organizer, size-first SHA-256 duplicate finder, and instant local content search tool — **usable both as a clickable Desktop Studio app (zero terminal needed) and as a high-speed CLI / Terminal HUD**.

![S.O.R.T. Studio 60-FPS Motion Action](assets/demo-motion.svg)

> **Animated GIF Version:** [View / Download `assets/demo.gif`](assets/demo.gif)

---

## Visual Step-by-Step Guide (No Terminal Needed)

![S.O.R.T. 4-Step Visual Workflow](assets/tutorial-visual.svg)

### How to Use S.O.R.T. Outside the Terminal (Desktop Studio Mode)
1. **Download & Double-Click:** Grab `sort-windows-amd64.exe` (or macOS/Linux binary) from [**Releases**](https://github.com/Jaskirat025/sort-cli/releases) and **double-click it**. S.O.R.T. automatically opens **S.O.R.T. Studio** in a clean desktop app window (with built-in **IT / EN** language toggle and interactive visual guide).
2. **Pick a Folder Visually:** Click the quick buttons (**Downloads**, **Desktop**, **Documents**) or click **Browse Folders...** to navigate drives and folders with your mouse.
3. **Review the Safe Preview:**
   - Developer repositories (`.git`, `go.mod`, `package.json`, `Cargo.toml`, `pyproject.toml`, `.venv`) are automatically locked with a green **`[PROTECTED]`** shield — **0 code files are ever moved**.
   - Personal subfolders stay untouched by default unless you explicitly enable subfolder flattening.
   - Check or uncheck individual files in the preview table and inspect the visual category distribution chart.
4. **Apply or Undo in 1 Click:** Click **Apply Selected Moves**. Every run saves a local journal in `.sort_history/` — click **Undo Last Action** in the top bar at any time to restore every single file to its exact starting location.

---

## Why S.O.R.T. Beats Naive Organizers

| Capability | S.O.R.T. (`v1.1.0`) | Python / Shell Scripts | Heavy GUI Organizers | Raw Dedup CLIs |
| :--- | :--- | :--- | :--- | :--- |
| **Ease of Use** | **Desktop Studio GUI** + CLI + TUI in 1 file | Terminal-only, manual setup | Complex manual rule builders | Raw terminal flags only |
| **Install & Runtime** | Single ~8.9 MB binary, **0 dependencies** | Needs Python / `pip` / `venv` | Heavy installer, high idle RAM | Often POSIX-only |
| **Codebase Safety** | Automatic **Project-Aware Guard** | Breaks repos in `Downloads`/`Desktop` | Manual folder exclusions | None |
| **Duplicate Engine** | **Size-First** + parallel SHA-256 | Slow sequential full-file hash | Slow on large directories | No organization or search |
| **Rollback Safety** | **Dry-Run** preview + 1-Click **Undo** | Mutates immediately on launch | Partial or session-only undo | Permanent deletion risk |

---

## Measured Benchmarks

Measured on Windows 11 (`amd64`, `CGO_ENABLED=0` stripped binary) on a chaotic folder containing **3,000 loose files**, **100 duplicate groups** (300 identical files), and **2 embedded repositories** (`.git` and `package.json`):

| Workload | Result | Latency | Notes |
| :--- | :--- | :--- | :--- |
| **Scan + Project-Aware Guard + Size-First SHA-256** | 3,000 files + 2 repos shielded | **50.40 ms** | 2,700 unique-sized files skipped with **0 disk reads** |
| **Full-Text Streaming Content Search** | 2,702 text files inspected | **329.46 ms** | Binary streams & `node_modules`/`.git` skipped automatically |
| **Single Executable Footprint (`-ldflags="-s -w"`)** | Desktop GUI + TUI + CLI in 1 file | **~8.5 – 8.9 MB** | Zero external runtime dependencies |

---

## Three Ways to Run S.O.R.T.

### 1. Visual Desktop Studio Window (Default)
```bash
# Double-click sort.exe on Windows, or run:
sort
# or point directly at a folder:
sort gui ~/Downloads
```

### 2. Interactive Terminal HUD (Bubble Tea TUI)
```bash
sort ui ~/Downloads
```

### 3. Direct Scriptable CLI Commands
```bash
# Inspect folder & protected projects (Dry-Run)
sort scan ~/Downloads

# Preview organization plan (Dry-Run default — touches 0 files)
sort organize ~/Downloads --preset downloads-clean --top-level

# Execute moves & record reversible .sort_history/ journal
sort organize ~/Downloads --preset downloads-clean --top-level --apply

# Roll back the latest session in reverse LIFO order
sort undo ~/Downloads

# Preview or quarantine byte-identical SHA-256 duplicates into _SORT_Duplicates/
sort dedup ~/Downloads
sort dedup ~/Downloads --apply

# Instant filename & UTF-8 line content search
sort search "invoice" ~/Downloads --ext .pdf,.md,.txt
```
Every CLI subcommand supports `--json` for scripts and CI pipelines.

---

## Architecture

```text
sort-cli/
├── cmd/sort/               # Entrypoint: launches Desktop Studio GUI by default + CLI & TUI modes
├── internal/
│   ├── gui/                # Embedded offline Desktop Studio Web App (//go:embed + CSRF loopback API)
│   ├── guard/              # O(1) Lstat Project-Aware Guard (.git, go.mod, package.json, .venv...)
│   ├── scanner/            # Bounded NumCPU() walker + automatic self-executable exclusion
│   ├── dedup/              # Size-first filter + 64 KB streaming SHA-256 worker pool
│   ├── organizer/          # Dry-Run planner, 3 presets, selective file check & collision safety
│   ├── undo/               # Atomic .sort_history/<id>.json journals & LIFO rollback
│   ├── search/             # Concurrent filename + UTF-8 line search with binary sniffing
│   ├── ui/                 # Bubble Tea + Lip Gloss HUD (60-30-10 Industrial Telemetry Dark)
│   └── metrics/            # Optional offline-safe telemetry sync (--sync-metrics)
└── assets/                 # Motion demo GIF, MP4 action video, and SVG visual workflow guide
```

### Optional Tiger Data / PostgreSQL Telemetry (`--sync-metrics`)
S.O.R.T. operates **100% offline by default**. To export anonymous aggregate run counters to a Tiger Cloud / TimescaleDB hypertable, set `TIGER_DB_URL` and pass `--sync-metrics`:

```bash
export TIGER_DB_URL="postgres://user:password@host:port/tsdb?sslmode=require"
sort scan ~/Downloads --sync-metrics
```

---

## Build from Source & Contributing

```bash
git clone https://github.com/Jaskirat025/sort-cli.git
cd sort-cli
go test -count=1 ./...
go build -trimpath -ldflags="-s -w" -o sort ./cmd/sort
```

See [CONTRIBUTING.md](CONTRIBUTING.md) and [CHANGELOG.md](CHANGELOG.md). Released under the [MIT License](LICENSE).
