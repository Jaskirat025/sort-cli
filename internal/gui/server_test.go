package gui

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestStudioServerBootstrapPlanApplyUndoAndCSRF(t *testing.T) {
	sandbox := t.TempDir()

	// Loose file + personal subfolder + protected Git repo
	origDoc := filepath.Join(sandbox, "appunti.pdf")
	personalSubDoc := filepath.Join(sandbox, "Universita", "esonero.pdf")
	repoFile := filepath.Join(sandbox, "my-app", "index.js")

	mustWriteGUIFile(t, origDoc, "PDF-LOOSE")
	mustWriteGUIFile(t, personalSubDoc, "PDF-PERSONAL-SUBFOLDER")
	if err := os.MkdirAll(filepath.Join(sandbox, "my-app", ".git"), 0o755); err != nil {
		t.Fatalf("mkdir .git: %v", err)
	}
	mustWriteGUIFile(t, repoFile, "console.log(1)")

	srv, err := NewServer(sandbox, "1.1.0")
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	// 1. Bootstrap returns CSRF token
	resp, err := http.Get(ts.URL + "/api/bootstrap")
	if err != nil {
		t.Fatalf("GET /api/bootstrap: %v", err)
	}
	defer resp.Body.Close()

	var boot struct {
		CSRFToken string `json:"csrf_token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&boot); err != nil || boot.CSRFToken == "" {
		t.Fatalf("expected non-empty CSRF token, err=%v", err)
	}

	// 2. Plan with default recursive=false touches ONLY top-level appunti.pdf (leaves Universita/ intact!)
	planResp, err := http.Get(ts.URL + "/api/plan?path=" + sandbox + "&preset=downloads-clean&recursive=false")
	if err != nil {
		t.Fatalf("GET /api/plan: %v", err)
	}
	defer planResp.Body.Close()

	var planData struct {
		Plan struct {
			Moves []struct {
				Source string `json:"source"`
			} `json:"moves"`
		} `json:"plan"`
	}
	if err := json.NewDecoder(planResp.Body).Decode(&planData); err != nil {
		t.Fatalf("decode plan: %v", err)
	}
	if len(planData.Plan.Moves) != 1 || planData.Plan.Moves[0].Source != origDoc {
		t.Fatalf("expected strictly 1 top-level move (%s), got %+v", origDoc, planData.Plan.Moves)
	}

	// 3. POST /api/apply without CSRF token MUST be rejected (403)
	badReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/apply", bytes.NewBufferString(`{}`))
	badRes, err := http.DefaultClient.Do(badReq)
	if err != nil {
		t.Fatalf("bad POST: %v", err)
	}
	badRes.Body.Close()
	if badRes.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 without CSRF token, got %d", badRes.StatusCode)
	}

	// 4. Authenticated POST /api/apply moves appunti.pdf -> Documents/appunti.pdf while Universita/esonero.pdf stays untouched
	applyBody, _ := json.Marshal(map[string]any{
		"path":             sandbox,
		"preset":           "downloads-clean",
		"recursive":        false,
		"selected_sources": []string{origDoc},
	})
	applyReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/apply", bytes.NewReader(applyBody))
	applyReq.Header.Set("X-Sort-Token", boot.CSRFToken)
	applyRes, err := http.DefaultClient.Do(applyReq)
	if err != nil || applyRes.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/apply failed: status=%v err=%v", applyRes.StatusCode, err)
	}
	applyRes.Body.Close()

	if _, err := os.Stat(filepath.Join(sandbox, "Documents", "appunti.pdf")); err != nil {
		t.Fatalf("expected Documents/appunti.pdf after GUI apply: %v", err)
	}
	if _, err := os.Stat(personalSubDoc); err != nil {
		t.Fatalf("personal subfolder file %s was unexpectedly moved!", personalSubDoc)
	}

	// 5. Authenticated POST /api/undo restores appunti.pdf to root
	undoBody, _ := json.Marshal(map[string]any{
		"path":       sandbox,
		"session_id": "latest",
	})
	undoReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/undo", bytes.NewReader(undoBody))
	undoReq.Header.Set("X-Sort-Token", boot.CSRFToken)
	undoRes, err := http.DefaultClient.Do(undoReq)
	if err != nil || undoRes.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/undo failed: %v", err)
	}
	undoRes.Body.Close()

	if _, err := os.Stat(origDoc); err != nil {
		t.Fatalf("expected appunti.pdf restored to %s: %v", origDoc, err)
	}
}

func mustWriteGUIFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
}
