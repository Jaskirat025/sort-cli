# Contributing to S.O.R.T.

Thank you for contributing to **S.O.R.T. (Smart Organizer & Retrieval Toolkit)**. Because S.O.R.T. operates on real user directories, safety invariants come before feature velocity.

## Core Safety Rules

1. **Dry-Run First:** Any command or preset that moves or renames files must default to Dry-Run mode unless `--apply` (or explicit `LIVE ARMED` mode in the HUD) is active.
2. **Project-Aware Guard:** Subdirectories containing repository or environment markers (`.git`, `go.mod`, `package.json`, `Cargo.toml`, `pyproject.toml`, `.venv`, `node_modules`, etc.) must never be split or modified.
3. **Zero Overwrites:** Collisions at a target path must resolve via deterministic suffixing (`name_1.ext`, `name_restored_1.ext`). Never overwrite an existing file.
4. **Cross-Platform Paths:** Always use `path/filepath`. Never hardcode `/` or `\`.
5. **Graceful Error Handling:** Locked files or permission errors must be recorded in `Skipped` / `FailedMoves` without panicking or aborting the entire scan.

## Local Development

Requirements: **Go 1.24+** (no external runtime dependencies).

```bash
cd sort-cli
go vet ./...
go test -count=1 -v ./...
go build -o sort ./cmd/sort
```

## Good First Contributions

- Additional preset profiles in `internal/organizer` (e.g., 3D/CAD assets `.stl`, `.step`, `.blend`, or photography RAW workflows).
- Additional project markers in `internal/guard`.
- CSV / Markdown export flags for `sort scan` and `sort dedup`.

## Commit Convention

Use concise [Conventional Commits](https://www.conventionalcommits.org/):
- `feat(guard): detectcomposer and maven project roots`
- `fix(undo): preserve newer conflicting files during rollback`
- `test(dedup): cover zero-byte file exclusion`
