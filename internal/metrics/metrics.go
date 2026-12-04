package metrics

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"runtime"
	"strings"
	"time"

	_ "github.com/lib/pq"
)

const (
	EnvTigerDBURL = "TIGER_DB_URL"
	syncTimeout   = 3 * time.Second
)

// Event represents anonymous execution telemetry sent only when --sync-metrics is explicitly set.
// No file paths, filenames, or personal directory names are ever included.
type Event struct {
	RecordedAt        time.Time `json:"recorded_at"`
	Command           string    `json:"command"`
	Preset            string    `json:"preset,omitempty"`
	ScannedFiles      int       `json:"scanned_files"`
	ProtectedProjects int       `json:"protected_projects"`
	DuplicateCount    int       `json:"duplicate_count"`
	ReclaimableBytes  int64     `json:"reclaimable_bytes"`
	DurationMS        float64   `json:"duration_ms"`
	OS                string    `json:"os"`
	Arch              string    `json:"arch"`
}

// Outcome reports whether optional telemetry was synced or silently bypassed.
type Outcome struct {
	Synced  bool   `json:"synced"`
	Skipped bool   `json:"skipped"`
	Detail  string `json:"detail,omitempty"`
}

// Sync dispatches anonymous run metrics to TIGER_DB_URL when enabled is true.
// Offline safety: missing configuration or network failures never return fatal errors
// or block local CLI operations.
func Sync(ctx context.Context, enabled bool, ev Event) Outcome {
	return SyncToTarget(ctx, enabled, os.Getenv(EnvTigerDBURL), ev)
}

// SyncToTarget performs telemetry delivery against an explicit DSN or HTTPS endpoint.
func SyncToTarget(ctx context.Context, enabled bool, targetURL string, ev Event) Outcome {
	if !enabled {
		return Outcome{Skipped: true, Detail: "metrics flag disabled"}
	}

	dsn := strings.TrimSpace(targetURL)
	if dsn == "" {
		return Outcome{Skipped: true, Detail: "TIGER_DB_URL not set; running 100% offline"}
	}

	if ev.RecordedAt.IsZero() {
		ev.RecordedAt = time.Now().UTC()
	}
	if ev.OS == "" {
		ev.OS = runtime.GOOS
	}
	if ev.Arch == "" {
		ev.Arch = runtime.GOARCH
	}

	if ctx == nil {
		ctx = context.Background()
	}
	tCtx, cancel := context.WithTimeout(ctx, syncTimeout)
	defer cancel()

	lower := strings.ToLower(dsn)
	switch {
	case strings.HasPrefix(lower, "postgres://") || strings.HasPrefix(lower, "postgresql://"):
		if err := syncPostgresHypertable(tCtx, dsn, ev); err != nil {
			return Outcome{Synced: false, Detail: fmt.Sprintf("offline/unreachable DB ignored: %v", err)}
		}
		return Outcome{Synced: true, Detail: "synced to Tiger Data / PostgreSQL"}

	case strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://"):
		if err := syncHTTPJSON(tCtx, dsn, ev); err != nil {
			return Outcome{Synced: false, Detail: fmt.Sprintf("offline/unreachable endpoint ignored: %v", err)}
		}
		return Outcome{Synced: true, Detail: "synced to HTTP telemetry endpoint"}

	default:
		return Outcome{Skipped: true, Detail: "unsupported TIGER_DB_URL scheme"}
	}
}

func syncPostgresHypertable(ctx context.Context, dsn string, ev Event) error {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return err
	}
	defer db.Close()

	if err := db.PingContext(ctx); err != nil {
		return err
	}

	const ddl = `
CREATE TABLE IF NOT EXISTS sort_telemetry (
	recorded_at        TIMESTAMPTZ      NOT NULL,
	command            TEXT             NOT NULL,
	preset             TEXT             NOT NULL DEFAULT '',
	scanned_files      INTEGER          NOT NULL,
	protected_projects INTEGER          NOT NULL,
	duplicate_count    INTEGER          NOT NULL,
	reclaimable_bytes  BIGINT           NOT NULL,
	duration_ms        DOUBLE PRECISION NOT NULL,
	os                 TEXT             NOT NULL,
	arch               TEXT             NOT NULL
);`
	if _, err := db.ExecContext(ctx, ddl); err != nil {
		return err
	}

	// Convert to a TimescaleDB / Tiger Cloud hypertable when extension is available;
	// ignore error gracefully on plain PostgreSQL instances.
	_, _ = db.ExecContext(ctx, `SELECT create_hypertable('sort_telemetry', 'recorded_at', if_not_exists => TRUE);`)

	const insertSQL = `
INSERT INTO sort_telemetry (
	recorded_at, command, preset, scanned_files, protected_projects,
	duplicate_count, reclaimable_bytes, duration_ms, os, arch
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10);`

	_, err = db.ExecContext(ctx, insertSQL,
		ev.RecordedAt,
		ev.Command,
		ev.Preset,
		ev.ScannedFiles,
		ev.ProtectedProjects,
		ev.DuplicateCount,
		ev.ReclaimableBytes,
		ev.DurationMS,
		ev.OS,
		ev.Arch,
	)
	return err
}

func syncHTTPJSON(ctx context.Context, endpoint string, ev Event) error {
	body, err := json.Marshal(ev)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("unexpected HTTP status %d", resp.StatusCode)
	}
	return nil
}
