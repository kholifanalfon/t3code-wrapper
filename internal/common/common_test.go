package common

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestStripJSONCAndReadJSONDict(t *testing.T) {
	raw := `{
		// line comment
		"a": "http://example.com//keep",
		/* block
		   comment */
		"arr": [1, 2,],
		"nested": {"k": "v",},
	}`
	cleaned := StripJSONC(raw)
	var parsed map[string]any
	if err := json.Unmarshal([]byte(cleaned), &parsed); err != nil {
		t.Fatalf("StripJSONC produced invalid JSON: %v\ncleaned:\n%s", err, cleaned)
	}
	if parsed["a"] != "http://example.com//keep" {
		t.Fatalf("unexpected string preservation: %v", parsed["a"])
	}

	tmpDir := t.TempDir()
	jsoncPath := filepath.Join(tmpDir, "config.jsonc")
	if err := os.WriteFile(jsoncPath, []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	dict := ReadJSONDict(jsoncPath, true)
	if dict["a"] != "http://example.com//keep" {
		t.Fatalf("ReadJSONDict failed: %+v", dict)
	}
}

func TestParseEnvFile(t *testing.T) {
	tmpDir := t.TempDir()
	envPath := filepath.Join(tmpDir, ".env")
	content := "# comment\nFOO=bar\nQUOTED=\"hello world\"\nSINGLE='abc'\nEMPTY=\n"
	if err := os.WriteFile(envPath, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	got := ParseEnvFile(envPath)
	if got["FOO"] != "bar" || got["QUOTED"] != "hello world" || got["SINGLE"] != "abc" {
		t.Fatalf("unexpected ParseEnvFile result: %+v", got)
	}
	if _, ok := got["EMPTY"]; ok {
		t.Fatalf("empty value should be omitted")
	}
}

func TestResolveRuntimeEnvPrecedence(t *testing.T) {
	tmpDir := t.TempDir()
	t3Home := filepath.Join(tmpDir, ".t3")
	if err := os.MkdirAll(filepath.Join(t3Home, "userdata"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(t3Home, "service.env"), []byte("BASE_A=from_service\nBASE_B=from_service\nBASE_C=from_service\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	t.Setenv("T3CODE_HOME", t3Home)
	t.Setenv("BASE_C", "from_process")

	t3Settings := map[string]any{
		"providerInstances": map[string]any{
			"custom_opencode": map[string]any{
				"config": map[string]any{
					"binaryPath": "/usr/local/bin/t3-wrapper",
				},
				"environment": []any{
					map[string]any{"name": "T3_WRAPPER_AGENT", "value": "opencode"},
					map[string]any{"name": "BASE_B", "value": "from_t3_instance"},
					map[string]any{"name": "BASE_C", "value": "from_t3_instance"},
					map[string]any{"name": "SECRET_REDACTED", "value": "should_skip", "redacted": true},
				},
			},
		},
	}

	nativeLayer := map[string]string{"BASE_A": "from_native", "NATIVE_ONLY": "yes"}
	merged := ResolveRuntimeEnv(t3Settings, "", []string{"opencode"}, "opencode", nativeLayer)

	if merged["BASE_A"] != "from_native" {
		t.Fatalf("expected native layer override, got %q", merged["BASE_A"])
	}
	if merged["BASE_B"] != "from_t3_instance" {
		t.Fatalf("expected t3 instance override via T3_WRAPPER_AGENT match, got %q", merged["BASE_B"])
	}
	if merged["BASE_C"] != "from_process" {
		t.Fatalf("expected process env highest priority, got %q", merged["BASE_C"])
	}
	if _, ok := merged["SECRET_REDACTED"]; ok {
		t.Fatalf("redacted T3 instance env var should not be loaded")
	}
}

func TestNormalizeV1BaseURL(t *testing.T) {
	cases := map[string]string{
		"https://ai-gateway.hyperdata.co.id":       "https://ai-gateway.hyperdata.co.id/v1",
		"https://ai-gateway.hyperdata.co.id/":      "https://ai-gateway.hyperdata.co.id/v1",
		"https://ai-gateway.hyperdata.co.id/v1":    "https://ai-gateway.hyperdata.co.id/v1",
		"https://api.fireworks.ai/inference/v1/":   "https://api.fireworks.ai/inference/v1",
		"https://example.com/custom/api":           "https://example.com/custom/api",
		"":                                         "",
	}
	for in, want := range cases {
		if got := NormalizeV1BaseURL(in); got != want {
			t.Errorf("NormalizeV1BaseURL(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestRedactSecretsAndEnvMap(t *testing.T) {
	obj := map[string]any{
		"api_key":    "sk-secret-123",
		"ref_key":    "$OPENAI_API_KEY",
		"env_token":  "{env:MY_TOKEN}",
		"base_url":   "https://example.com/v1",
	}
	redacted := RedactSecrets(obj, "$", "{env:").(map[string]any)
	if redacted["api_key"] != "***" {
		t.Fatalf("expected api_key redacted, got %v", redacted["api_key"])
	}
	if redacted["ref_key"] != "$OPENAI_API_KEY" || redacted["env_token"] != "{env:MY_TOKEN}" {
		t.Fatalf("expected exempt prefixes preserved, got %+v", redacted)
	}
	if redacted["base_url"] != "https://example.com/v1" {
		t.Fatalf("expected non-secret preserved, got %v", redacted["base_url"])
	}
}

func TestFindRealBinaryAntiLoop(t *testing.T) {
	tmpDir := t.TempDir()
	wrapperSelf := filepath.Join(tmpDir, "t3-wrapper")
	wrapperNamed := filepath.Join(tmpDir, "claude-t3-wrapper")
	realDir := filepath.Join(tmpDir, "real")
	if err := os.MkdirAll(realDir, 0o755); err != nil {
		t.Fatal(err)
	}
	realBin := filepath.Join(realDir, "claude")

	for _, p := range []string{wrapperSelf, wrapperNamed, realBin} {
		if err := os.WriteFile(p, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	t.Setenv("HOME", tmpDir)
	t.Setenv("PATH", tmpDir+string(os.PathListSeparator)+realDir)
	t.Setenv("CLAUDE_REAL_BIN", "")

	spec := DefaultRealBinarySpec("claude", "claude", "CLAUDE_REAL_BIN")
	found, err := FindRealBinary(spec)
	if err != nil {
		t.Fatalf("FindRealBinary failed: %v", err)
	}
	if found != realBin {
		t.Fatalf("expected %s, got %s", realBin, found)
	}

	overrideBin := filepath.Join(tmpDir, "custom-claude")
	if err := os.WriteFile(overrideBin, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CLAUDE_REAL_BIN", overrideBin)
	foundOverride, err := FindRealBinary(spec)
	if err != nil || foundOverride != overrideBin {
		t.Fatalf("expected override %s, got %s (err=%v)", overrideBin, foundOverride, err)
	}
}

func TestAtomicWriteTextAndJSON(t *testing.T) {
	tmpDir := t.TempDir()
	target := filepath.Join(tmpDir, "sub", "data.json")
	data := map[string]any{"hello": "world"}
	changed, err := AtomicWriteJSON(target, data, 0o600, false, false)
	if err != nil || !changed {
		t.Fatalf("expected initial write changed=true, err=%v", err)
	}
	changed2, err := AtomicWriteJSON(target, data, 0o600, false, false)
	if err != nil || changed2 {
		t.Fatalf("expected second identical write changed=false, err=%v", err)
	}
}

func TestFetchModelsFromURLAndFilterMainModels(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/v1/models" {
			_, _ = w.Write([]byte(`{"data":[{"id":"DeepSeek-V4"},{"id":"DeepSeek-V4-low"},{"id":"DeepSeek-V4-high"},{"id":"MiniMax-M3"}]}`))
			return
		}
		if r.URL.Path == "/fw/models" {
			if r.URL.Query().Get("pageToken") == "p2" {
				_, _ = w.Write([]byte(`{"models":[{"name":"accounts/fireworks/models/kimi-k2","displayName":"Kimi K2"}]}`))
				return
			}
			_, _ = w.Write([]byte(`{"models":[{"name":"accounts/fireworks/models/glm-5","displayName":"GLM 5"}],"nextPageToken":"p2"}`))
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()

	entries, err := FetchModelsFromURL(srv.URL+"/v1/models", "sk-test", "test-agent", 2*time.Second)
	if err != nil {
		t.Fatalf("FetchModelsFromURL /v1/models failed: %v", err)
	}
	mainEntries, variants := FilterMainModels(entries, true)
	if len(mainEntries) != 2 {
		t.Fatalf("expected 2 main models, got %d: %+v", len(mainEntries), mainEntries)
	}
	if !variants["DeepSeek-V4"]["low"] || !variants["DeepSeek-V4"]["high"] {
		t.Fatalf("expected DeepSeek-V4 variants low/high, got %+v", variants["DeepSeek-V4"])
	}
	if def := ChooseDefaultEffort([]string{"low", "high"}, "medium"); def != "low" {
		t.Fatalf("expected default effort 'low', got %q", def)
	}

	fwEntries, err := FetchModelsFromURL(srv.URL+"/fw/models", "fw-test", "test-agent", 2*time.Second)
	if err != nil {
		t.Fatalf("FetchModelsFromURL /fw/models failed: %v", err)
	}
	if len(fwEntries) != 2 || fwEntries[1].Name != "Kimi K2" {
		t.Fatalf("expected 2 paginated Fireworks entries, got %+v", fwEntries)
	}
}

func TestQuoteWindowsCmdArgAndFormatCmdLine(t *testing.T) {
	if got := QuoteWindowsCmdArg("plain"); got != "plain" {
		t.Fatalf("expected plain unquoted, got %q", got)
	}
	quoted := QuoteWindowsCmdArg(`a & b "c"`)
	if !strings.HasPrefix(quoted, `"`) || !strings.HasSuffix(quoted, `"`) {
		t.Fatalf("expected quoted arg, got %q", quoted)
	}
	line := FormatWindowsCmdLine(`C:\Windows\System32\cmd.exe`, `C:\Users\dev\AppData\Roaming\npm\claude.cmd`, []string{"--help", "hello & world"})
	if !strings.Contains(line, `/d /s /c`) {
		t.Fatalf("expected /d /s /c in command line: %s", line)
	}
}
