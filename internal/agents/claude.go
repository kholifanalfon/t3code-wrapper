package agents

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/t3-wrapper/t3-wrapper/internal/common"
)

const (
	claudeSchemaVersion = 4
)

var builtinClaudeModels = []string{
	"claude-fable-5-1",
	"claude-opus-5-5",
	"claude-sonnet-5-5",
	"claude-haiku-5-5",
	"claude-opus-4-6",
	"claude-sonnet-4-6",
	"claude-haiku-4-5",
}

func defaultClaudeEffortOptions() []any {
	return []any{
		map[string]any{"id": "low", "label": "Low"},
		map[string]any{"id": "medium", "label": "Medium", "isDefault": true},
		map[string]any{"id": "high", "label": "High"},
	}
}

func claudeInstanceID(t3Settings map[string]any) string {
	explicit := strings.TrimSpace(os.Getenv("CLAUDE_T3_INSTANCE_ID"))
	if explicit != "" {
		return explicit
	}
	id, _ := common.FindT3Instance(t3Settings, "", []string{"claudeAgent", "claude"}, "claude")
	if id != "" {
		return id
	}
	return "claudeAgent"
}

func resolveClaudeHome(t3Settings map[string]any, instanceID string) string {
	if instances, ok := t3Settings["providerInstances"].(map[string]any); ok {
		if inst, ok := instances[instanceID].(map[string]any); ok {
			if cfg, ok := inst["config"].(map[string]any); ok {
				if homePath := strings.TrimSpace(common.AsString(cfg["homePath"])); homePath != "" {
					return common.ResolvePath(homePath)
				}
			}
		}
	}
	if envDir := strings.TrimSpace(os.Getenv("CLAUDE_CONFIG_DIR")); envDir != "" {
		return common.ResolvePath(envDir)
	}
	return common.ResolvePath(filepath.Join(common.UserHomeDir(), ".claude"))
}

func readClaudeNativeEnv(claudeHome string) map[string]string {
	merged := make(map[string]string)
	for _, filename := range []string{"settings.json", "settings.local.json"} {
		cfg := common.ReadJSONDict(filepath.Join(claudeHome, filename), false)
		if envBlock, ok := cfg["env"].(map[string]any); ok {
			for k, rawV := range envBlock {
				if s, ok := rawV.(string); ok && strings.TrimSpace(s) != "" {
					merged[k] = strings.TrimSpace(s)
				}
			}
		}
	}
	return merged
}

func detectClaudeProviderAndURLs(env map[string]string) (string, string, []string) {
	explicitURL := strings.TrimSpace(env["CLAUDE_T3_MODELS_URL"])
	baseURL := strings.TrimSpace(env["ANTHROPIC_BASE_URL"])
	providerHint := strings.ToLower(strings.TrimSpace(env["CLAUDE_T3_PROVIDER"]))
	if providerHint == "" {
		providerHint = "auto"
	}

	if explicitURL != "" {
		kind := "custom"
		if providerHint == "newapi" || providerHint == "fireworks" {
			kind = providerHint
		}
		return kind, baseURL, []string{explicitURL}
	}

	if baseURL == "" {
		return "anthropic", "", nil
	}

	parsed, err := url.Parse(baseURL)
	host := ""
	if err == nil {
		host = strings.ToLower(parsed.Hostname())
	}
	if host == "" || host == "api.anthropic.com" {
		return "anthropic", baseURL, nil
	}

	if providerHint == "fireworks" || strings.HasSuffix(host, "fireworks.ai") {
		account := strings.TrimSpace(env["CLAUDE_T3_FIREWORKS_ACCOUNT"])
		if account == "" {
			account = "fireworks"
		}
		urls := []string{
			fmt.Sprintf("https://api.fireworks.ai/v1/accounts/%s/models?filter=supports_serverless%%3Dtrue&pageSize=200", url.PathEscape(account)),
			"https://api.fireworks.ai/inference/v1/models",
		}
		return "fireworks", baseURL, urls
	}

	clean := strings.TrimRight(baseURL, "/")
	for _, suffix := range []string{"/v1/messages", "/v1"} {
		if strings.HasSuffix(clean, suffix) {
			clean = strings.TrimSuffix(clean, suffix)
			break
		}
	}
	return "newapi", baseURL, []string{clean + "/v1/models"}
}

func resolveClaudeAPIKey(env map[string]string, providerKind string) string {
	keys := []string{"ANTHROPIC_AUTH_TOKEN", "ANTHROPIC_API_KEY"}
	switch providerKind {
	case "fireworks":
		keys = append(keys, "FIREWORKS_API_KEY")
	case "newapi", "custom":
		keys = append(keys, "OPENAI_API_KEY")
	}
	return common.EnvFirst(env, keys...)
}

func buildClaudeCustomModels(
	mainEntries []common.ModelEntry,
	variantsByBase map[string]map[string]bool,
	includeEffort bool,
	reasoningBySuffix string,
) []any {
	ordered := append([]common.ModelEntry(nil), mainEntries...)
	sort.Slice(ordered, func(i, j int) bool {
		ni := strings.ToLower(ordered[i].Name)
		nj := strings.ToLower(ordered[j].Name)
		if ni != nj {
			return ni < nj
		}
		return strings.ToLower(ordered[i].Slug) < strings.ToLower(ordered[j].Slug)
	})

	strictSuffix := reasoningBySuffix == "strict"
	offSuffix := reasoningBySuffix == "0" || reasoningBySuffix == "false" || reasoningBySuffix == "off" || reasoningBySuffix == "none"

	out := make([]any, 0, len(ordered))
	for _, entry := range ordered {
		slug := entry.Slug
		name := entry.Name
		if name == "" {
			name = slug
		}
		item := map[string]any{
			"slug": slug,
			"name": name,
		}
		if includeEffort {
			variants := variantsByBase[slug]
			var options []any
			var orderedEfforts []string
			if !offSuffix {
				for _, eff := range common.EffortSuffixes {
					if variants[eff] {
						orderedEfforts = append(orderedEfforts, eff)
					}
				}
			}
			if len(orderedEfforts) > 0 {
				defEff := common.ChooseDefaultEffort(orderedEfforts, "medium")
				for _, eff := range orderedEfforts {
					label := common.EffortLabels[eff]
					if label == "" && len(eff) > 0 {
						label = strings.ToUpper(eff[:1]) + eff[1:]
					}
					opt := map[string]any{
						"id":    eff,
						"label": label,
					}
					if eff == defEff {
						opt["isDefault"] = true
					}
					options = append(options, opt)
				}
			} else if !strictSuffix {
				options = defaultClaudeEffortOptions()
			}
			if len(options) > 0 {
				item["capabilities"] = map[string]any{
					"optionDescriptors": []any{
						map[string]any{
							"id":      "effort",
							"label":   "Reasoning",
							"type":    "select",
							"options": options,
						},
					},
				}
			}
		}
		out = append(out, item)
	}
	return out
}

func extractClaudeSlug(item any) string {
	switch tv := item.(type) {
	case string:
		return strings.TrimSpace(tv)
	case map[string]any:
		return strings.TrimSpace(common.AsString(tv["slug"]))
	}
	return ""
}

func mergeClaudeCustomModels(existingList []any, syncedModels []any, previousManaged map[string]bool) []any {
	syncedSlugs := make(map[string]bool, len(syncedModels))
	for _, raw := range syncedModels {
		if slug := extractClaudeSlug(raw); slug != "" {
			syncedSlugs[slug] = true
		}
	}
	merged := make([]any, 0, len(existingList)+len(syncedModels))
	for _, item := range existingList {
		slug := extractClaudeSlug(item)
		if slug == "" {
			continue
		}
		if !previousManaged[slug] && !syncedSlugs[slug] {
			merged = append(merged, item)
		}
	}
	merged = append(merged, syncedModels...)
	return merged
}

func updateClaudeT3Settings(
	t3Settings map[string]any,
	instanceID string,
	syncedModels []any,
	previousManaged map[string]bool,
	hideBuiltin bool,
) map[string]any {
	updated, _ := common.DeepCopy(t3Settings).(map[string]any)
	if updated == nil {
		updated = make(map[string]any)
	}
	providers, ok := updated["providerInstances"].(map[string]any)
	if !ok || providers == nil {
		providers = make(map[string]any)
		updated["providerInstances"] = providers
	}
	inst, ok := providers[instanceID].(map[string]any)
	if !ok || inst == nil {
		inst = map[string]any{"driver": "claudeAgent", "config": map[string]any{}}
		providers[instanceID] = inst
	}
	if _, hasDriver := inst["driver"]; !hasDriver {
		inst["driver"] = "claudeAgent"
	}
	cfg, ok := inst["config"].(map[string]any)
	if !ok || cfg == nil {
		cfg = make(map[string]any)
		inst["config"] = cfg
	}
	existingCustom, _ := cfg["customModels"].([]any)
	cfg["customModels"] = mergeClaudeCustomModels(existingCustom, syncedModels, previousManaged)

	if hideBuiltin {
		prefs, ok := updated["providerModelPreferences"].(map[string]any)
		if !ok || prefs == nil {
			prefs = make(map[string]any)
			updated["providerModelPreferences"] = prefs
		}
		instPrefs, ok := prefs[instanceID].(map[string]any)
		if !ok || instPrefs == nil {
			instPrefs = map[string]any{"hiddenModels": []any{}, "modelOrder": []any{}}
			prefs[instanceID] = instPrefs
		}
		rawHidden, _ := instPrefs["hiddenModels"].([]any)
		hiddenSet := make(map[string]bool, len(rawHidden))
		hidden := make([]any, 0, len(rawHidden)+len(builtinClaudeModels))
		for _, h := range rawHidden {
			hidden = append(hidden, h)
			if s, ok := h.(string); ok {
				hiddenSet[s] = true
			}
		}
		for _, slug := range builtinClaudeModels {
			if !hiddenSet[slug] {
				hidden = append(hidden, slug)
				hiddenSet[slug] = true
			}
		}
		instPrefs["hiddenModels"] = hidden
	}
	return updated
}

func claudeSettingsHasManagedModels(t3Settings map[string]any, instanceID string, cached map[string]any) bool {
	managedRaw, ok := cached["managed_slugs"].([]any)
	if !ok || len(managedRaw) == 0 {
		return true
	}
	instances, _ := t3Settings["providerInstances"].(map[string]any)
	inst, _ := instances[instanceID].(map[string]any)
	cfg, _ := inst["config"].(map[string]any)
	customModels, _ := cfg["customModels"].([]any)
	if len(customModels) == 0 {
		return false
	}
	present := make(map[string]bool, len(customModels))
	for _, rawM := range customModels {
		if s := extractClaudeSlug(rawM); s != "" {
			present[s] = true
		}
	}
	for _, rawSlug := range managedRaw {
		if s := common.AsString(rawSlug); s != "" && !present[s] {
			return false
		}
	}
	return true
}

func claudeCacheIsFresh(
	cachePath string,
	t3Settings map[string]any,
	force bool,
	ttl int,
	baseURL string,
	instanceID string,
	reasoningBySuffix string,
	stripVariants bool,
	includeEffort bool,
) bool {
	if force || ttl <= 0 {
		return false
	}
	info, err := os.Stat(cachePath)
	if err != nil {
		return false
	}
	if time.Since(info.ModTime()).Seconds() >= float64(ttl) {
		return false
	}
	cached := common.ReadJSONDict(cachePath, false)
	if common.AsInt(cached["schema_version"], 0) != claudeSchemaVersion {
		return false
	}
	if common.AsString(cached["base_url"]) != baseURL {
		return false
	}
	if common.AsString(cached["instance_id"]) != instanceID {
		return false
	}
	cReasoning := common.AsString(cached["reasoning_by_suffix"])
	if cReasoning == "" {
		cReasoning = "auto"
	}
	if cReasoning != reasoningBySuffix {
		return false
	}
	cFilter, hasFilter := cached["filter_main"].(bool)
	if !hasFilter {
		cFilter = true
	}
	if cFilter != stripVariants {
		return false
	}
	cEffort, hasEffort := cached["include_effort"].(bool)
	if !hasEffort {
		cEffort = true
	}
	if cEffort != includeEffort {
		return false
	}
	return claudeSettingsHasManagedModels(t3Settings, instanceID, cached)
}

func syncClaudeModels(force bool, ttl int, hideBuiltinFlag bool) bool {
	settingsPath := common.T3SettingsPath()
	t3Settings := common.ReadJSONDict(settingsPath, false)
	instanceID := claudeInstanceID(t3Settings)
	claudeHome := resolveClaudeHome(t3Settings, instanceID)
	cachePath := filepath.Join(claudeHome, ".t3-models-sync.json")
	lockPath := filepath.Join(claudeHome, ".t3-models-sync.lock")

	env := common.ResolveRuntimeEnv(t3Settings, instanceID, []string{"claudeAgent", "claude"}, "claude", readClaudeNativeEnv(claudeHome))
	providerKind, baseURL, modelURLs := detectClaudeProviderAndURLs(env)
	if providerKind == "anthropic" || len(modelURLs) == 0 {
		return true
	}

	stripVariants := strings.TrimSpace(env["CLAUDE_T3_FILTER_MAIN_MODELS"]) != "0"
	includeEffort := strings.TrimSpace(env["CLAUDE_T3_WITH_EFFORT"]) != "0"
	reasoningBySuffix := strings.ToLower(strings.TrimSpace(env["CLAUDE_T3_REASONING_BY_SUFFIX"]))
	if reasoningBySuffix == "" {
		reasoningBySuffix = "auto"
	}
	hideBuiltin := hideBuiltinFlag || strings.TrimSpace(env["CLAUDE_T3_HIDE_BUILTIN"]) == "1"

	if claudeCacheIsFresh(cachePath, t3Settings, force, ttl, baseURL, instanceID, reasoningBySuffix, stripVariants, includeEffort) {
		return true
	}

	apiKey := resolveClaudeAPIKey(env, providerKind)
	if apiKey == "" {
		if force {
			fmt.Fprintln(os.Stderr, "Missing API token (ANTHROPIC_AUTH_TOKEN / ANTHROPIC_API_KEY).")
		}
		_, err := os.Stat(cachePath)
		return err == nil
	}

	timeout := time.Duration(common.EnvFloatFromProcess("CLAUDE_T3_TIMEOUT", 3.0) * float64(time.Second))
	if timeout <= 0 {
		timeout = 3 * time.Second
	}

	result := false
	_ = common.WithFileLock(lockPath, func() error {
		freshForLock := common.ReadJSONDict(settingsPath, false)
		if claudeCacheIsFresh(cachePath, freshForLock, force, ttl, baseURL, instanceID, reasoningBySuffix, stripVariants, includeEffort) {
			result = true
			return nil
		}

		var rawEntries []common.ModelEntry
		var usedURL string
		var lastErr error
		for _, targetURL := range modelURLs {
			entries, err := common.FetchModelsFromURL(targetURL, apiKey, "claude-t3-wrapper/1.0", timeout)
			if err == nil && len(entries) > 0 {
				rawEntries = entries
				usedURL = targetURL
				break
			}
			if err != nil {
				lastErr = err
			}
		}

		if len(rawEntries) == 0 {
			if force && lastErr != nil {
				fmt.Fprintf(os.Stderr, "Failed to fetch models from %s: %v\n", modelURLs[0], lastErr)
			}
			_, err := os.Stat(cachePath)
			result = err == nil
			return nil
		}

		mainEntries, variantsByBase := common.FilterMainModels(rawEntries, stripVariants)
		if len(mainEntries) == 0 {
			_, err := os.Stat(cachePath)
			result = err == nil
			return nil
		}

		syncedModels := buildClaudeCustomModels(mainEntries, variantsByBase, includeEffort, reasoningBySuffix)
		cachedPrev := common.ReadJSONDict(cachePath, false)
		previousManaged := make(map[string]bool)
		if prevList, ok := cachedPrev["managed_slugs"].([]any); ok {
			for _, item := range prevList {
				if s := common.AsString(item); s != "" {
					previousManaged[s] = true
				}
			}
		}

		freshSettings := common.ReadJSONDict(settingsPath, false)
		updatedSettings := updateClaudeT3Settings(freshSettings, instanceID, syncedModels, previousManaged, hideBuiltin)
		freshJSON, _ := common.MarshalJSONCompact(freshSettings)
		updatedJSON, _ := common.MarshalJSONCompact(updatedSettings)
		if freshJSON != updatedJSON {
			_, _ = common.AtomicWriteJSON(settingsPath, updatedSettings, 0o664, true, false)
		}

		managedSlugs := make([]string, 0, len(syncedModels))
		for _, m := range syncedModels {
			if s := extractClaudeSlug(m); s != "" {
				managedSlugs = append(managedSlugs, s)
			}
		}
		cachePayload := map[string]any{
			"schema_version":      claudeSchemaVersion,
			"synced_at":           time.Now().Unix(),
			"instance_id":         instanceID,
			"provider_kind":       providerKind,
			"base_url":            baseURL,
			"models_url":          usedURL,
			"filter_main":         stripVariants,
			"include_effort":      includeEffort,
			"reasoning_by_suffix": reasoningBySuffix,
			"managed_slugs":       managedSlugs,
		}
		_, _ = common.AtomicWriteJSON(cachePath, cachePayload, 0o600, false, false)
		result = true
		return nil
	})
	return result
}

func readClaudeModelFromSettings(claudeHome string) string {
	var model string
	for _, filename := range []string{"settings.json", "settings.local.json"} {
		cfg := common.ReadJSONDict(filepath.Join(claudeHome, filename), false)
		if m := strings.TrimSpace(common.AsString(cfg["model"])); m != "" {
			model = m
		}
	}
	return model
}

func resolveClaudeEffectiveModel(args []string, env map[string]string, claudeHome string) string {
	var model string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			break
		}
		if strings.HasPrefix(arg, "--model=") {
			model = strings.TrimSpace(arg[len("--model="):])
		} else if arg == "--model" && i+1 < len(args) {
			model = strings.TrimSpace(args[i+1])
			i++
		}
	}
	if model == "" {
		model = common.EnvFirst(env, "ANTHROPIC_MODEL")
	}
	if model == "" {
		model = readClaudeModelFromSettings(claudeHome)
	}
	if model == "" {
		model = common.EnvFirst(env, "ANTHROPIC_DEFAULT_SONNET_MODEL", "ANTHROPIC_DEFAULT_OPUS_MODEL", "ANTHROPIC_DEFAULT_HAIKU_MODEL")
	}

	lower := strings.ToLower(strings.TrimSpace(model))
	base := lower
	if idx := strings.IndexByte(base, '['); idx != -1 {
		base = base[:idx]
	}
	switch base {
	case "opus", "opusplan":
		if m := strings.TrimSpace(env["ANTHROPIC_DEFAULT_OPUS_MODEL"]); m != "" {
			return m
		}
	case "sonnet":
		if m := strings.TrimSpace(env["ANTHROPIC_DEFAULT_SONNET_MODEL"]); m != "" {
			return m
		}
	case "haiku":
		if m := strings.TrimSpace(env["ANTHROPIC_DEFAULT_HAIKU_MODEL"]); m != "" {
			return m
		}
	}
	return strings.TrimSpace(model)
}

func looksLikeClaudeModel(model string) bool {
	lower := strings.ToLower(strings.TrimSpace(model))
	if lower == "" {
		return false
	}
	if strings.Contains(lower, "claude") {
		return true
	}
	base := lower
	if idx := strings.IndexByte(base, '['); idx != -1 {
		base = base[:idx]
	}
	switch base {
	case "opus", "opusplan", "sonnet", "haiku", "default":
		return true
	}
	return false
}

func shouldDisableClaudePromptCaching(providerKind string, effectiveModel string, env map[string]string) bool {
	switch strings.ToLower(strings.TrimSpace(env["CLAUDE_T3_DISABLE_PROMPT_CACHING"])) {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	}
	if val := strings.TrimSpace(env["DISABLE_PROMPT_CACHING"]); val != "" {
		return common.EnvBool(env, []string{"DISABLE_PROMPT_CACHING"}, false)
	}
	if providerKind == "anthropic" {
		return false
	}
	if providerKind == "fireworks" {
		return true
	}
	if strings.TrimSpace(effectiveModel) == "" {
		return false
	}
	return !looksLikeClaudeModel(effectiveModel)
}

// SyncCatalogsOnInstall performs a best-effort catalog refresh for agents that maintain
// local or T3 model catalogs (claude, codex) immediately after install or apply-t3.
func SyncCatalogsOnInstall(selected []AgentSpec) []string {
	var synced []string
	for _, spec := range selected {
		switch spec.Name {
		case "claude":
			t3Settings := common.ReadJSONDict(common.T3SettingsPath(), false)
			instanceID := claudeInstanceID(t3Settings)
			claudeHome := resolveClaudeHome(t3Settings, instanceID)
			env := common.ResolveRuntimeEnv(t3Settings, instanceID, []string{"claudeAgent", "claude"}, "claude", readClaudeNativeEnv(claudeHome))
			providerKind, _, modelURLs := detectClaudeProviderAndURLs(env)
			if providerKind != "anthropic" && len(modelURLs) > 0 && resolveClaudeAPIKey(env, providerKind) != "" {
				if syncClaudeModels(false, 0, false) {
					synced = append(synced, "claude")
				}
			}
		case "codex":
			t3Settings := common.ReadJSONDict(common.T3SettingsPath(), false)
			instanceID := codexInstanceID(t3Settings)
			codexHome := resolveCodexHome(t3Settings, instanceID)
			cfg := common.ParseSimpleTOML(filepath.Join(codexHome, "config.toml"))
			env := common.ResolveRuntimeEnv(t3Settings, instanceID, []string{"codex"}, "codex")
			eff := resolveCodexEffectiveSettings(cfg, env)
			apiKey := resolveCodexAPIKey(env, eff.EnvKey, filepath.Join(codexHome, "auth.json"), !eff.IsFireworks)
			if len(eff.ModelsURLs) > 0 && apiKey != "" {
				if ok, _, _, _, _ := syncCodexModels(false, 0); ok {
					synced = append(synced, "codex")
				}
			}
		}
	}
	return synced
}

func runClaude(args []string) int {
	defaultTTL := common.EnvIntFromProcess("CLAUDE_T3_TTL", 300)

	if len(args) > 0 && args[0] == "--sync-models" {
		force, ttl, hideBuiltin, ok := parseSyncModelsFlags(args[1:], defaultTTL, true)
		if !ok {
			return 2
		}
		if syncClaudeModels(force, ttl, hideBuiltin) {
			return 0
		}
		return 1
	}

	t3Settings := common.ReadJSONDict(common.T3SettingsPath(), false)
	instanceID := claudeInstanceID(t3Settings)
	claudeHome := resolveClaudeHome(t3Settings, instanceID)
	env := common.ResolveRuntimeEnv(t3Settings, instanceID, []string{"claudeAgent", "claude"}, "claude", readClaudeNativeEnv(claudeHome))
	providerKind, baseURL, modelURLs := detectClaudeProviderAndURLs(env)

	if len(args) > 0 && args[0] == "--print-config" {
		showSecrets, _, ok := parsePrintConfigFlags(args[1:])
		if !ok {
			return 2
		}
		apiKey := resolveClaudeAPIKey(env, providerKind)
		effectiveModel := resolveClaudeEffectiveModel(nil, env, claudeHome)
		disableCaching := shouldDisableClaudePromptCaching(providerKind, effectiveModel, env)
		preview := map[string]any{
			"claude_home":            claudeHome,
			"instance_id":            instanceID,
			"provider_kind":          providerKind,
			"base_url":               baseURL,
			"models_urls":            modelURLs,
			"effective_model":        effectiveModel,
			"disable_prompt_caching": disableCaching,
			"has_api_key":            apiKey != "",
		}
		if showSecrets && apiKey != "" {
			preview["api_key"] = apiKey
		} else if apiKey != "" {
			preview["api_key"] = "***"
		}
		out, _ := common.MarshalJSONPretty(preview)
		fmt.Print(out)
		return 0
	}

	effectiveModel := resolveClaudeEffectiveModel(args, env, claudeHome)
	if shouldDisableClaudePromptCaching(providerKind, effectiveModel, env) {
		_ = os.Setenv("DISABLE_PROMPT_CACHING", "1")
	}

	if os.Getenv("CLAUDE_T3_WRAPPER_ACTIVE") != "1" {
		_ = os.Setenv("CLAUDE_T3_WRAPPER_ACTIVE", "1")
		syncClaudeModels(false, defaultTTL, false)
	}

	realBin, err := common.FindRealBinary(common.DefaultRealBinarySpec("claude", "claude", "CLAUDE_REAL_BIN"))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return common.ExecProcess(realBin, args)
}
