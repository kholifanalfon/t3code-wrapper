package agents

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/t3-wrapper/t3-wrapper/internal/common"
)

func TestRegistryAll17AgentsAndDispatchArg0(t *testing.T) {
	all := AllAgents()
	if len(all) != 17 {
		t.Fatalf("expected 17 agents, got %d", len(all))
	}

	cases := []struct {
		arg0 string
		want string
	}{
		{"/usr/local/bin/claude-t3-wrapper", "claude"},
		{`C:\Users\me\.local\bin\codex-t3-wrapper.exe`, "codex"},
		{"/home/u/.local/bin/kilocode-t3-wrapper", "kilo"},
		{"opencode-t3-wrapper.cmd", "opencode"},
		{"zcode-t3-wrapper", "zcode"},
	}
	for _, tc := range cases {
		spec, ok := DispatchArg0(tc.arg0)
		if !ok || spec.Name != tc.want {
			t.Fatalf("DispatchArg0(%q) = (%q, %v), want %q", tc.arg0, spec.Name, ok, tc.want)
		}
	}
	if _, ok := DispatchArg0("/usr/local/bin/t3-wrapper"); ok {
		t.Fatalf("DispatchArg0 should not match bare t3-wrapper")
	}
}

func TestAgentTransformHelpers(t *testing.T) {
	host, path := SplitOpenAIHostAndPath("https://api.fireworks.ai/inference/v1")
	if host != "https://api.fireworks.ai" || path != "inference/v1/chat/completions" {
		t.Fatalf("SplitOpenAIHostAndPath mismatch: host=%q path=%q", host, path)
	}

	if got := NormalizeGeminiBaseURL("https://gw.example.com/v1beta/"); got != "https://gw.example.com" {
		t.Fatalf("NormalizeGeminiBaseURL = %q", got)
	}

	if got := PrefixModel("gpt-4o", "openai/", aiderKnownLiteLLMPrefixes); got != "openai/gpt-4o" {
		t.Fatalf("PrefixModel = %q", got)
	}
	if got := PrefixModel("anthropic/claude-3-5-sonnet", "openai/", aiderKnownLiteLLMPrefixes); got != "anthropic/claude-3-5-sonnet" {
		t.Fatalf("PrefixModel kept existing prefix = %q", got)
	}
}

func TestParseSimpleTOML(t *testing.T) {
	tmpDir := t.TempDir()
	tomlPath := filepath.Join(tmpDir, "config.toml")
	content := `
model_provider = "newapi"
model = "DeepSeek-V4"

[model_providers.newapi]
name = "New API"
base_url = "https://ai-gateway.hyperdata.co.id/v1"
env_key = "OPENAI_API_KEY"
`
	if err := os.WriteFile(tomlPath, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := common.ParseSimpleTOML(tomlPath)
	if cfg["_root"]["model_provider"] != "newapi" {
		t.Fatalf("unexpected root model_provider: %+v", cfg["_root"])
	}
	if cfg["model_providers.newapi"]["base_url"] != "https://ai-gateway.hyperdata.co.id/v1" {
		t.Fatalf("unexpected section base_url: %+v", cfg["model_providers.newapi"])
	}
}

func TestClaudeSyncModelsMockServer(t *testing.T) {
	tmpDir := t.TempDir()
	t3Home := filepath.Join(tmpDir, ".t3")
	claudeHome := filepath.Join(tmpDir, ".claude")
	_ = os.MkdirAll(filepath.Join(t3Home, "userdata"), 0o755)
	_ = os.MkdirAll(claudeHome, 0o755)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[
			{"id":"Hyperdata-DeepSeek-V4"},
			{"id":"Hyperdata-DeepSeek-V4-low"},
			{"id":"Hyperdata-DeepSeek-V4-high"},
			{"id":"Hyperdata-MiniMax-M3"}
		]}`))
	}))
	defer srv.Close()

	t.Setenv("HOME", tmpDir)
	t.Setenv("T3CODE_HOME", t3Home)
	t.Setenv("CLAUDE_CONFIG_DIR", claudeHome)
	t.Setenv("ANTHROPIC_BASE_URL", srv.URL)
	t.Setenv("ANTHROPIC_AUTH_TOKEN", "sk-test-token")

	ok := syncClaudeModels(true, 300, true)
	if !ok {
		t.Fatalf("syncClaudeModels failed")
	}

	settings := common.ReadJSONDict(common.T3SettingsPath(), false)
	pis, _ := settings["providerInstances"].(map[string]any)
	inst, _ := pis["claudeAgent"].(map[string]any)
	cfg, _ := inst["config"].(map[string]any)
	customModels, _ := cfg["customModels"].([]any)
	if len(customModels) != 2 {
		t.Fatalf("expected 2 customModels, got %d: %+v", len(customModels), customModels)
	}
	for _, raw := range customModels {
		m := raw.(map[string]any)
		if m["slug"] == "Hyperdata-MiniMax-M3" {
			caps, _ := m["capabilities"].(map[string]any)
			descs, _ := caps["optionDescriptors"].([]any)
			if len(descs) != 1 {
				t.Fatalf("expected effort descriptor on model without reasoning suffixes, got %+v", m)
			}
			opts, _ := descs[0].(map[string]any)["options"].([]any)
			var ids []string
			for _, o := range opts {
				ids = append(ids, common.AsString(o.(map[string]any)["id"]))
			}
			if len(ids) != 3 || ids[0] != "low" || ids[1] != "medium" || ids[2] != "high" {
				t.Fatalf("expected default reasoning [low medium high] on Hyperdata-MiniMax-M3, got %v", ids)
			}
		}
	}
}

func TestCodexSyncModelsMockServer(t *testing.T) {
	tmpDir := t.TempDir()
	t3Home := filepath.Join(tmpDir, ".t3")
	codexHome := filepath.Join(tmpDir, ".codex")
	_ = os.MkdirAll(filepath.Join(t3Home, "userdata"), 0o755)
	_ = os.MkdirAll(codexHome, 0o755)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[
			{"id":"Model-A"},
			{"id":"Model-A-low"},
			{"id":"Model-A-high"},
			{"id":"Model-NoSuffix"}
		]}`))
	}))
	defer srv.Close()

	t.Setenv("HOME", tmpDir)
	t.Setenv("T3CODE_HOME", t3Home)
	t.Setenv("CODEX_HOME", codexHome)
	t.Setenv("OPENAI_BASE_URL", srv.URL+"/v1")
	t.Setenv("OPENAI_API_KEY", "sk-codex-test")

	ok, _, _, _, catalogPath := syncCodexModels(true, 300)
	if !ok {
		t.Fatalf("syncCodexModels failed")
	}
	raw, err := os.ReadFile(catalogPath)
	if err != nil {
		t.Fatalf("failed reading catalog %s: %v", catalogPath, err)
	}
	var cat map[string]any
	if err := json.Unmarshal(raw, &cat); err != nil {
		t.Fatalf("invalid catalog json: %v", err)
	}
	models, _ := cat["models"].([]any)
	if len(models) != 2 {
		t.Fatalf("expected 2 collapsed models in catalog, got %d", len(models))
	}
	for _, rawM := range models {
		m := rawM.(map[string]any)
		if m["slug"] == "Model-NoSuffix" {
			lvs, _ := m["supported_reasoning_levels"].([]any)
			var efforts []string
			for _, lv := range lvs {
				efforts = append(efforts, common.AsString(lv.(map[string]any)["effort"]))
			}
			if len(efforts) != 3 || efforts[0] != "low" || efforts[1] != "medium" || efforts[2] != "high" {
				t.Fatalf("expected default reasoning [low medium high] on Model-NoSuffix, got %v", efforts)
			}
		}
	}
}

func TestOpenCodeKiloPiDiscovery(t *testing.T) {
	tmpDir := t.TempDir()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"id":"Model-X"},{"id":"Model-X-high"}]}`))
	}))
	defer srv.Close()

	env := map[string]string{
		"OPENAI_BASE_URL": srv.URL + "/v1",
		"OPENAI_API_KEY":  "sk-gw",
	}

	ocPatch, _ := buildOpenCodeConfigPatch(env, map[string]any{}, 300)
	if len(ocPatch) == 0 || ocPatch["providers"] == nil {
		t.Fatalf("expected opencode providers patch, got %+v", ocPatch)
	}

	kiloDir := filepath.Join(tmpDir, "kilo")
	kiloPatch, kiloExtra := buildKiloPatch(env, kiloDir, true, 300, 2*time.Second)
	if len(kiloPatch) == 0 || kiloPatch["provider"] == nil || kiloExtra["KILO_T3_RESOLVED_API_KEY"] != "sk-gw" {
		t.Fatalf("expected kilo provider patch and resolved key, got patch=%+v extra=%+v", kiloPatch, kiloExtra)
	}

	piDir := filepath.Join(tmpDir, "pi")
	piPatch, _, _ := buildPiPlan(env, piDir, true, 300, 2*time.Second)
	if len(piPatch) == 0 {
		t.Fatalf("expected pi patch")
	}
}

func TestClaudePromptCachingAndModelResolution(t *testing.T) {
	tmpDir := t.TempDir()
	claudeHome := filepath.Join(tmpDir, ".claude")
	_ = os.MkdirAll(claudeHome, 0o755)
	_ = os.WriteFile(filepath.Join(claudeHome, "settings.json"), []byte(`{"model":"Hyperdata-GLM-5.3-Flash"}`), 0o600)

	// 1. CLI flags override env and settings
	env := map[string]string{
		"ANTHROPIC_MODEL":                "claude-sonnet-4-6",
		"ANTHROPIC_DEFAULT_SONNET_MODEL": "Hyperdata-MiniMax-M3.1-Flash",
		"ANTHROPIC_DEFAULT_OPUS_MODEL":   "Hyperdata-DeepSeek-V4.1-Flash",
	}
	if got := resolveClaudeEffectiveModel([]string{"--model", "Hyperdata-MiniMax-M3.1-Flash"}, env, claudeHome); got != "Hyperdata-MiniMax-M3.1-Flash" {
		t.Fatalf("expected CLI --model, got %q", got)
	}
	if got := resolveClaudeEffectiveModel([]string{"--model=sonnet"}, env, claudeHome); got != "Hyperdata-MiniMax-M3.1-Flash" {
		t.Fatalf("expected sonnet alias resolved, got %q", got)
	}
	if got := resolveClaudeEffectiveModel([]string{"--model", "opus[1m]"}, env, claudeHome); got != "Hyperdata-DeepSeek-V4.1-Flash" {
		t.Fatalf("expected opus[1m] alias resolved, got %q", got)
	}
	if got := resolveClaudeEffectiveModel(nil, env, claudeHome); got != "claude-sonnet-4-6" {
		t.Fatalf("expected ANTHROPIC_MODEL fallback, got %q", got)
	}
	if got := resolveClaudeEffectiveModel(nil, map[string]string{}, claudeHome); got != "Hyperdata-GLM-5.3-Flash" {
		t.Fatalf("expected settings.json fallback, got %q", got)
	}

	// 2. looksLikeClaudeModel
	if !looksLikeClaudeModel("claude-sonnet-4-6") || !looksLikeClaudeModel("anthropic/claude-opus-4-6") || !looksLikeClaudeModel("sonnet[1m]") {
		t.Fatalf("expected Claude models to be recognized")
	}
	if looksLikeClaudeModel("Hyperdata-MiniMax-M3.1-Flash") || looksLikeClaudeModel("Hyperdata-DeepSeek-V4.1-Flash") {
		t.Fatalf("did not expect gateway models to match Claude")
	}

	// 3. shouldDisableClaudePromptCaching
	cases := []struct {
		name     string
		provider string
		model    string
		env      map[string]string
		want     bool
	}{
		{"anthropic official", "anthropic", "claude-sonnet-4-6", map[string]string{}, false},
		{"newapi minimax", "newapi", "Hyperdata-MiniMax-M3.1-Flash", map[string]string{}, true},
		{"newapi claude", "newapi", "claude-sonnet-4-6", map[string]string{}, false},
		{"fireworks any", "fireworks", "accounts/fireworks/models/minimax", map[string]string{}, true},
		{"explicit disable off", "newapi", "Hyperdata-MiniMax-M3.1-Flash", map[string]string{"CLAUDE_T3_DISABLE_PROMPT_CACHING": "0"}, false},
		{"explicit native off", "newapi", "Hyperdata-MiniMax-M3.1-Flash", map[string]string{"DISABLE_PROMPT_CACHING": "0"}, false},
		{"explicit force on", "anthropic", "claude-sonnet-4-6", map[string]string{"CLAUDE_T3_DISABLE_PROMPT_CACHING": "1"}, true},
	}
	for _, tc := range cases {
		got := shouldDisableClaudePromptCaching(tc.provider, tc.model, tc.env)
		if got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestSyncCatalogsOnInstallClaudeAndCodex(t *testing.T) {
	tmpDir := t.TempDir()
	t3Home := filepath.Join(tmpDir, ".t3")
	claudeHome := filepath.Join(tmpDir, ".claude")
	codexHome := filepath.Join(tmpDir, ".codex")
	_ = os.MkdirAll(filepath.Join(t3Home, "userdata"), 0o755)
	_ = os.MkdirAll(claudeHome, 0o755)
	_ = os.MkdirAll(codexHome, 0o755)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"id":"Hyperdata-MiniMax-M3.1-Flash"}]}`))
	}))
	defer srv.Close()

	t.Setenv("HOME", tmpDir)
	t.Setenv("T3CODE_HOME", t3Home)
	t.Setenv("CLAUDE_CONFIG_DIR", claudeHome)
	t.Setenv("CODEX_HOME", codexHome)
	t.Setenv("ANTHROPIC_BASE_URL", srv.URL)
	t.Setenv("ANTHROPIC_AUTH_TOKEN", "sk-test-anth")
	t.Setenv("OPENAI_BASE_URL", srv.URL+"/v1")
	t.Setenv("OPENAI_API_KEY", "sk-test-oai")

	claudeSpec, _ := Lookup("claude")
	codexSpec, _ := Lookup("codex")
	synced := SyncCatalogsOnInstall([]AgentSpec{claudeSpec, codexSpec})
	if len(synced) != 2 {
		t.Fatalf("expected [claude codex] synced, got %v", synced)
	}

	settings := common.ReadJSONDict(common.T3SettingsPath(), false)
	pis, _ := settings["providerInstances"].(map[string]any)
	inst, _ := pis["claudeAgent"].(map[string]any)
	cfg, _ := inst["config"].(map[string]any)
	models, _ := cfg["customModels"].([]any)
	if len(models) != 1 {
		t.Fatalf("expected 1 customModel synced for claudeAgent, got %+v", models)
	}
}
