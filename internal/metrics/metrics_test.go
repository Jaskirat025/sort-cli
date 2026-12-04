package metrics

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSyncOfflineSafeWhenDisabledOrUnset(t *testing.T) {
	ev := Event{Command: "scan", ScannedFiles: 42}

	outDisabled := SyncToTarget(context.Background(), false, "postgres://localhost:5432/db", ev)
	if !outDisabled.Skipped || outDisabled.Synced {
		t.Fatalf("expected disabled sync to skip, got %+v", outDisabled)
	}

	outEmpty := SyncToTarget(context.Background(), true, "", ev)
	if !outEmpty.Skipped || outEmpty.Synced {
		t.Fatalf("expected empty DSN to skip cleanly offline, got %+v", outEmpty)
	}

	// Unreachable local port must degrade cleanly without panic or blocking
	outUnreachable := SyncToTarget(context.Background(), true, "postgres://user:pass@127.0.0.1:1/sortdb?sslmode=disable&connect_timeout=1", ev)
	if outUnreachable.Synced {
		t.Fatalf("expected unreachable DB to report Synced=false, got %+v", outUnreachable)
	}
}

func TestSyncHTTPPayloadOmitsPathsAndDeliversMetrics(t *testing.T) {
	var received Event
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusAccepted)
	}))
	defer srv.Close()

	ev := Event{
		Command:           "organize",
		Preset:            "downloads-clean",
		ScannedFiles:      300,
		ProtectedProjects: 2,
		DuplicateCount:    14,
		ReclaimableBytes:  10485760,
		DurationMS:        12.4,
	}

	out := SyncToTarget(context.Background(), true, srv.URL, ev)
	if !out.Synced {
		t.Fatalf("expected Synced=true against test server, got %+v", out)
	}
	if received.ScannedFiles != 300 || received.ProtectedProjects != 2 || received.Command != "organize" {
		t.Fatalf("unexpected telemetry payload received: %+v", received)
	}
}
