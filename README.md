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

### How to Use S.O.R.T. Studio (Native Windows Desktop `.exe` — Zero Browser, Zero Terminal)
1. **Download & Launch:** Grab **`SORT-Studio-windows-amd64.exe`** from [**Releases**](https://github.com/Jaskirat025/sort-cli/releases/latest) and double-click it. It opens a **native Win32 Desktop Window** (built with native Windows COM + HiDPI `PerMonitorV2` scaling — **zero web browser tabs, zero black terminal window, zero installation**).
2. **Test Safely in 1 Click (Built-in Demo Sandbox):** Click **"Try Safe Demo Sandbox Folder (1 Click)"** on the Quick Start screen to generate a realistic test folder (`SORT_Demo_Sicura` with PDFs, duplicates, and a `.git` repo) and try organizing + Undo live before touching your own files.
3. **Pick Any Folder with Native Windows Explorer Dialog:** Click **"Choose Folder..."** to open the standard Windows 11 Explorer folder picker dialog, or click **Downloads** / **Desktop** in the left sidebar.
4. **Review Shield, Check Files & Undo Anytime:** Developer projects (`.git`, `package.json`, `go.mod`, `.venv`) lock automatically with a green **`[PROTECTED]`** shield (`0` files touched). Click **Organize Selected Files** — and click **Undo Last Run** in the top bar anytime to restore every file to its original path.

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
