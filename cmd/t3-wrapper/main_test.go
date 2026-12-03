package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/t3-wrapper/t3-wrapper/internal/common"
)

func TestAppendWindowsPathList(t *testing.T) {
	existing := `C:\Windows\System32;C:\Users\dev\.local\bin\`
	if got, changed := AppendWindowsPathList(existing, `c:\users\dev\.local\bin`); changed || got != existing {
		t.Fatalf("expected case-insensitive duplicate skip, got (%q, %v)", got, changed)
	}
	got, changed := AppendWindowsPathList(`C:\Windows\System32`, `C:\Users\dev\.local\bin`)
	if !changed || got != `C:\Windows\System32;C:\Users\dev\.local\bin` {
		t.Fatalf("unexpected append result: (%q, %v)", got, changed)
	}
}

func TestInstallAndApplyT3Isolated(t *testing.T) {
	tmpDir := t.TempDir()
	homeDir := filepath.Join(tmpDir, "home")
	t3Home := filepath.Join(homeDir, ".t3")
	installDir := filepath.Join(tmpDir, "bin")

	if err := os.MkdirAll(filepath.Join(t3Home, "userdata"), 0o755); err != nil {
		t.Fatal(err)
	}
	t3SettingsPath := filepath.Join(t3Home, "userdata", "settings.json")
	initialSettings := map[string]any{
		"providerInstances": map[string]any{
			"opencode": map[string]any{
				"driver": "opencode",
				"config": map[string]any{
					"binaryPath": "opencode",
				},
			},
			"codex": map[string]any{
				"driver": "codex",
				"config": map[string]any{
					"binaryPath": "codex",
				},
			},
		},
	}
	if _, err := common.AtomicWriteJSON(t3SettingsPath, initialSettings, 0o600, false, false); err != nil {
		t.Fatal(err)
	}

	t.Setenv("HOME", homeDir)
	t.Setenv("T3CODE_HOME", t3Home)

	// 1. Multi-call install + apply-t3
	res, err := performInstall(InstallOptions{
		Dir:       installDir,
		AgentsCSV: "all",
		ApplyT3:   true,
		NoPath:    true,
	})
	if err != nil {
		t.Fatalf("performInstall multi-call failed: %v", err)
	}
	if len(res.CreatedLinks) != 18 { // 17 agents + extra kilocode-t3-wrapper
		t.Fatalf("expected 18 wrapper links, got %d", len(res.CreatedLinks))
	}
	if res.T3Apply == nil || len(res.T3Apply.UpdatedIDs) != 2 {
		t.Fatalf("expected 2 T3 instances updated, got %+v", res.T3Apply)
	}
	if _, err := os.Stat(t3SettingsPath + ".bak"); err != nil {
		t.Fatalf("expected backup file settings.json.bak: %v", err)
	}

	updated := common.ReadJSONDict(t3SettingsPath, false)
	pis := updated["providerInstances"].(map[string]any)
	ocCfg := pis["opencode"].(map[string]any)["config"].(map[string]any)
	if ocCfg["binaryPath"] != filepath.Join(installDir, binaryFileName("opencode-t3-wrapper")) {
		t.Fatalf("unexpected opencode binaryPath: %v", ocCfg["binaryPath"])
	}

	// 2. Single-only install + single-binary T3 apply
	singleDir := filepath.Join(tmpDir, "single-bin")
	resSingle, err := performInstall(InstallOptions{
		Dir:        singleDir,
		SingleOnly: true,
		AgentsCSV:  "opencode",
		ApplyT3:    true,
		NoPath:     true,
	})
	if err != nil {
		t.Fatalf("performInstall single-only failed: %v", err)
	}
	if len(resSingle.CreatedLinks) != 0 {
		t.Fatalf("expected 0 links in --single-only mode, got %d", len(resSingle.CreatedLinks))
	}
	updated2 := common.ReadJSONDict(t3SettingsPath, false)
	pis2 := updated2["providerInstances"].(map[string]any)
	ocInst := pis2["opencode"].(map[string]any)
	if ocInst["config"].(map[string]any)["binaryPath"] != filepath.Join(singleDir, binaryFileName("t3-wrapper")) {
		t.Fatalf("expected single binary path in settings.json")
	}
	envList, _ := ocInst["environment"].([]any)
	foundAgentEnv := false
	for _, raw := range envList {
		m, _ := raw.(map[string]any)
		if m["name"] == "T3_WRAPPER_AGENT" && m["value"] == "opencode" {
			foundAgentEnv = true
		}
	}
	if !foundAgentEnv {
		t.Fatalf("expected T3_WRAPPER_AGENT=opencode injected in environment: %+v", envList)
	}
}

func TestUIServerEndpointsAndCSRF(t *testing.T) {
	csrf := "test-csrf-token-123"
	handler := newUIHandler(csrf, func() {})

	// GET /
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), csrf) {
		t.Fatalf("GET / failed: code=%d", rec.Code)
	}

	// GET /api/state
	reqState := httptest.NewRequest(http.MethodGet, "/api/state", nil)
	recState := httptest.NewRecorder()
	handler.ServeHTTP(recState, reqState)
	if recState.Code != http.StatusOK {
		t.Fatalf("GET /api/state failed: code=%d", recState.Code)
	}
	var statePayload map[string]any
	if err := json.Unmarshal(recState.Body.Bytes(), &statePayload); err != nil {
		t.Fatalf("invalid /api/state JSON: %v", err)
	}
	if len(statePayload["agents"].([]any)) != 17 {
		t.Fatalf("expected 17 agents in /api/state")
	}

	// POST /api/apply-t3 without CSRF -> 403
	reqBad := httptest.NewRequest(http.MethodPost, "/api/apply-t3", bytes.NewBufferString(`{}`))
	recBad := httptest.NewRecorder()
	handler.ServeHTTP(recBad, reqBad)
	if recBad.Code != http.StatusForbidden {
		t.Fatalf("expected 403 on missing CSRF, got %d", recBad.Code)
	}

	// POST /api/apply-t3 with non-loopback Origin -> 403
	reqOrigin := httptest.NewRequest(http.MethodPost, "/api/apply-t3", bytes.NewBufferString(`{}`))
	reqOrigin.Header.Set("X-T3-CSRF", csrf)
	reqOrigin.Header.Set("Origin", "https://evil.example.com")
	recOrigin := httptest.NewRecorder()
	handler.ServeHTTP(recOrigin, reqOrigin)
	if recOrigin.Code != http.StatusForbidden {
		t.Fatalf("expected 403 on non-loopback Origin, got %d", recOrigin.Code)
	}
}
