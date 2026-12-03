package agents

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/t3-wrapper/t3-wrapper/internal/common"
)

var piUtilityCommands = map[string]bool{
	"--version": true, "-v": true, "--help": true, "-h": true,
	"help": true, "install": true, "remove": true, "update": true,
	"list": true, "config": true,
}

func resolvePiAgentDir(env map[string]string) string {
	if explicit := common.EnvFirst(env, "PI_CODING_AGENT_DIR"); explicit != "" {
		return common.ResolvePath(explicit)
	}
	return common.ResolvePath(filepath.Join(common.UserHomeDir(), ".pi", "agent"))
}

func fetchPiGatewayModels(baseURL, apiKey, apiType string, env map[string]string, timeout time.Duration) []string {
	if baseURL == "" || !common.EnvBool(env, []string{"PI_T3_DISCOVERY"}, true) {
		return nil
	}
	if custom := common.EnvFirst(env, "PI_T3_MODELS"); custom != "" {
		var out []string
		for _, part := range strings.Split(custom, ",") {
			if m := strings.TrimSpace(part); m != "" {
				out = append(out, m)
			}
		}
		return out
	}

	headers := map[string]string{
		"Accept":     "application/json",
		"User-Agent": "pi-t3-wrapper/1.0",
	}
	if apiType == "anthropic-messages" {
		if apiKey != "" {
			headers["x-api-key"] = apiKey
			headers["Authorization"] = "Bearer " + apiKey
		}
		headers["anthropic-version"] = "2023-06-01"
	} else if apiKey != "" {
		headers["Authorization"] = "Bearer " + apiKey
	}

	modelsURL := common.EnvFirst(env, "PI_T3_MODELS_URL")
	var ids []string

	switch {
	case modelsURL != "":
		payload, err := common.HTTPGetJSON(modelsURL, headers, timeout)
		if err != nil {
			return nil
		}
		var data []any
		switch tv := payload.(type) {
		case map[string]any:
			data, _ = tv["data"].([]any)
		case []any:
			data = tv
		}
		for _, rawItem := range data {
			switch ti := rawItem.(type) {
			case string:
				if m := strings.TrimSpace(ti); m != "" {
					ids = append(ids, m)
				}
			case map[string]any:
				if mid := strings.TrimSpace(common.AsString(ti["id"])); mid != "" {
					ids = append(ids, mid)
				}
			}
		}
	case isFireworksURL(baseURL):
		account := common.EnvFirst(env, "FIREWORKS_ACCOUNT", "PI_T3_FIREWORKS_ACCOUNT")
		if account == "" {
			account = "fireworks"
		}
		pageToken := ""
		for {
			q := url.Values{}
			q.Set("pageSize", "200")
			if pageToken != "" {
				q.Set("pageToken", pageToken)
			}
			u := fmt.Sprintf("https://api.fireworks.ai/v1/accounts/%s/models?%s", url.PathEscape(account), q.Encode())
			payload, err := common.HTTPGetJSON(u, headers, timeout)
			if err != nil {
				return nil
			}
			pMap, _ := payload.(map[string]any)
			items, _ := pMap["models"].([]any)
			for _, rawItem := range items {
				item, ok := rawItem.(map[string]any)
				if !ok || item == nil {
					continue
				}
				if supportsChat, ok := item["supportsChat"].(bool); ok && !supportsChat {
					continue
				}
				name := strings.TrimSpace(common.AsString(item["name"]))
				if name == "" {
					name = strings.TrimSpace(common.AsString(item["id"]))
				}
				if name != "" {
					ids = append(ids, name)
				}
			}
			pageToken = strings.TrimSpace(common.AsString(pMap["nextPageToken"]))
			if pageToken == "" {
				break
			}
		}
		if len(ids) == 0 {
			payload, err := common.HTTPGetJSON("https://api.fireworks.ai/inference/v1/models", headers, timeout)
			if err != nil {
				return nil
			}
			if pMap, ok := payload.(map[string]any); ok {
				if data, ok := pMap["data"].([]any); ok {
					for _, rawItem := range data {
						if item, ok := rawItem.(map[string]any); ok {
							if mid := strings.TrimSpace(common.AsString(item["id"])); mid != "" {
								ids = append(ids, mid)
							}
						}
					}
				}
			}
		}
	default:
		clean := strings.TrimRight(baseURL, "/")
		target := clean + "/v1/models"
		if strings.HasSuffix(clean, "/v1") {
			target = clean + "/models"
		}
		payload, err := common.HTTPGetJSON(target, headers, timeout)
		if err != nil {
			return nil
		}
		var data []any
		switch tv := payload.(type) {
		case map[string]any:
			data, _ = tv["data"].([]any)
		case []any:
			data = tv
		}
		for _, rawItem := range data {
			switch ti := rawItem.(type) {
			case string:
				if m := strings.TrimSpace(ti); m != "" {
					ids = append(ids, m)
				}
			case map[string]any:
				if mid := strings.TrimSpace(common.AsString(ti["id"])); mid != "" {
					ids = append(ids, mid)
				}
			}
		}
	}

	seen := make(map[string]bool)
	unique := make([]string, 0, len(ids))
	for _, mid := range ids {
		if !seen[mid] {
			seen[mid] = true
			unique = append(unique, mid)
		}
	}
	return unique
}

func collapsePiModelIDs(rawIDs []string, env map[string]string) []string {
	if !common.EnvBool(env, []string{"PI_T3_FILTER_MAIN_MODELS"}, true) {
		return rawIDs
	}
	rawSet := make(map[string]bool, len(rawIDs))
	for _, mid := range rawIDs {
		rawSet[mid] = true
	}
	kept := make([]string, 0, len(rawIDs))
	seen := make(map[string]bool)
	for _, mid := range rawIDs {
		base, _, hasSuffix := common.SplitModelEffortSuffix(mid)
		if hasSuffix && rawSet[base] {
			if !seen[base] {
				seen[base] = true
				kept = append(kept, base)
			}
			continue
		}
		if !seen[mid] {
			seen[mid] = true
			kept = append(kept, mid)
		}
	}
	return kept
}

func buildPiPlan(env map[string]string, agentDir string, forceSync bool, ttl int, timeout time.Duration) (map[string]any, map[string]string, []string) {
	extraEnv := make(map[string]string)
	var cliArgs []string

	providerHint := strings.ToLower(common.EnvFirst(env, "PI_T3_PROVIDER"))
	if providerHint == "" {
		providerHint = "auto"
	}
	openaiBase := common.EnvFirst(env, "PI_BASE_URL", "PI_T3_BASE_URL", "OPENAI_BASE_URL", "CODEX_BASE_URL")
	anthropicBase := common.EnvFirst(env, "ANTHROPIC_BASE_URL")

	fireworksKey := common.EnvFirst(env, "FIREWORKS_API_KEY")
	openaiKey := common.EnvFirst(env, "PI_API_KEY", "PI_T3_API_KEY", "OPENAI_API_KEY", "CODEX_API_KEY")
	anthropicKey := common.EnvFirst(env, "ANTHROPIC_AUTH_TOKEN", "ANTHROPIC_API_KEY")
	modelOverride := common.EnvFirst(env, "PI_MODEL", "PI_T3_MODEL", "OPENAI_MODEL")

	for _, pk := range []string{"OPENAI_API_KEY", "ANTHROPIC_API_KEY", "DEEPSEEK_API_KEY", "GEMINI_API_KEY", "OPENROUTER_API_KEY", "GROQ_API_KEY", "XAI_API_KEY", "MISTRAL_API_KEY", "HF_TOKEN", "PI_OFFLINE"} {
		if env[pk] != "" && os.Getenv(pk) == "" {
			extraEnv[pk] = env[pk]
		}
	}

	useFireworks := providerHint == "fireworks" ||
		(openaiBase != "" && isFireworksURL(openaiBase)) ||
		(anthropicBase != "" && isFireworksURL(anthropicBase)) ||
		(fireworksKey != "" && openaiBase == "" && anthropicBase == "" && providerHint == "auto")

	var pid, baseURL, resolvedKey string
	apiType := "openai-completions"
	keyEnvName := "PI_T3_RESOLVED_API_KEY"

	switch {
	case useFireworks:
		pid = common.EnvFirst(env, "PI_T3_PROVIDER_ID")
		if pid == "" {
			pid = "fireworks"
		}
		raw := openaiBase
		if raw == "" {
			raw = anthropicBase
		}
		if raw == "" {
			raw = "https://api.fireworks.ai/inference/v1"
		}
		baseURL = common.NormalizeV1BaseURL(raw)
		resolvedKey = fireworksKey
		if resolvedKey == "" {
			resolvedKey = openaiKey
		}
		if resolvedKey == "" {
			resolvedKey = anthropicKey
		}
		keyEnvName = "FIREWORKS_API_KEY"
		if anthropicBase != "" && openaiBase == "" && providerHint == "anthropic" {
			apiType = "anthropic-messages"
		} else if customType := common.EnvFirst(env, "PI_T3_API_TYPE"); customType != "" {
			apiType = customType
		}
	case anthropicBase != "" && openaiBase == "" && !isOfficialAnthropicURL(anthropicBase):
		pid = common.EnvFirst(env, "PI_T3_PROVIDER_ID")
		if pid == "" {
			pid = "anthropic-custom"
		}
		baseURL = strings.TrimRight(strings.TrimSpace(anthropicBase), "/")
		resolvedKey = anthropicKey
		if resolvedKey == "" {
			resolvedKey = openaiKey
		}
		keyEnvName = "ANTHROPIC_API_KEY"
		if customType := common.EnvFirst(env, "PI_T3_API_TYPE"); customType != "" {
			apiType = customType
		} else {
			apiType = "anthropic-messages"
		}
	case openaiBase != "" && !isOfficialOpenAIURL(openaiBase):
		pid = common.EnvFirst(env, "PI_T3_PROVIDER_ID")
		if pid == "" {
			pid = "new-api"
		}
		baseURL = common.NormalizeV1BaseURL(openaiBase)
		resolvedKey = openaiKey
		if resolvedKey == "" {
			resolvedKey = anthropicKey
		}
		if resolvedKey == "" {
			resolvedKey = fireworksKey
		}
		keyEnvName = "PI_T3_RESOLVED_API_KEY"
		if customType := common.EnvFirst(env, "PI_T3_API_TYPE"); customType != "" {
			apiType = customType
		}
	default:
		if openaiKey != "" && os.Getenv("OPENAI_API_KEY") == "" {
			extraEnv["OPENAI_API_KEY"] = openaiKey
		}
		if anthropicKey != "" && os.Getenv("ANTHROPIC_API_KEY") == "" {
			extraEnv["ANTHROPIC_API_KEY"] = anthropicKey
		}
		if modelOverride != "" {
			if p, m, ok := strings.Cut(modelOverride, "/"); ok {
				cliArgs = []string{"--provider", p, "--model", m}
			} else {
				cliArgs = []string{"--model", modelOverride}
			}
		}
		return map[string]any{}, extraEnv, cliArgs
	}

	if resolvedKey != "" {
		extraEnv[keyEnvName] = resolvedKey
	}

	cachePath := filepath.Join(agentDir, ".t3_models_cache.json")
	cache := common.ReadJSONDict(cachePath, false)
	now := float64(time.Now().UnixNano()) / 1e9
	if ttl < 0 {
		ttl = 0
	}
	cachedModelsRaw, _ := cache["models"].([]any)
	cacheFresh := !forceSync &&
		common.AsString(cache["provider_id"]) == pid &&
		common.AsString(cache["base_url"]) == baseURL &&
		common.AsString(cache["api_type"]) == apiType &&
		cachedModelsRaw != nil &&
		(now-common.AsFloat(cache["synced_at"], 0)) < float64(ttl)

	var modelIDs []string
	if cacheFresh {
		for _, m := range cachedModelsRaw {
			if s := strings.TrimSpace(common.AsString(m)); s != "" {
				modelIDs = append(modelIDs, s)
			}
		}
	} else {
		fetched := fetchPiGatewayModels(baseURL, resolvedKey, apiType, env, timeout)
		modelIDs = collapsePiModelIDs(fetched, env)
		if len(modelIDs) == 0 && cachedModelsRaw != nil && common.AsString(cache["base_url"]) == baseURL {
			for _, m := range cachedModelsRaw {
				if s := strings.TrimSpace(common.AsString(m)); s != "" {
					modelIDs = append(modelIDs, s)
				}
			}
		}
	}

	targetModel := modelOverride
	if strings.Contains(targetModel, "/") {
		p, m, _ := strings.Cut(targetModel, "/")
		if p == pid {
			targetModel = m
		}
	}
	if targetModel != "" {
		found := false
		for _, m := range modelIDs {
			if m == targetModel {
				found = true
				break
			}
		}
		if !found {
			modelIDs = append([]string{targetModel}, modelIDs...)
		}
	}

	if !cacheFresh && len(modelIDs) > 0 {
		cacheData := map[string]any{
			"provider_id": pid,
			"base_url":    baseURL,
			"api_type":    apiType,
			"synced_at":   now,
			"models":      modelIDs,
		}
		_, _ = common.AtomicWriteJSON(cachePath, cacheData, 0o600, false, false)
	}

	inlineKey := common.EnvBool(env, []string{"PI_T3_INLINE_KEY"}, false)
	modelsList := make([]any, 0, len(modelIDs))
	for _, mid := range modelIDs {
		modelsList = append(modelsList, map[string]any{"id": mid, "name": mid})
	}
	providerObj := map[string]any{
		"baseUrl": baseURL,
		"api":     apiType,
		"models":  modelsList,
	}
	if resolvedKey != "" {
		if inlineKey {
			providerObj["apiKey"] = resolvedKey
		} else {
			providerObj["apiKey"] = "$" + keyEnvName
		}
	}

	if targetModel != "" {
		cliArgs = []string{"--provider", pid, "--model", targetModel}
	}
	patch := map[string]any{
		"providers": map[string]any{pid: providerObj},
	}
	return patch, extraEnv, cliArgs
}

func writePiModels(modelsPath string, patch map[string]any) bool {
	if len(patch) == 0 {
		return false
	}
	lockFile := filepath.Join(filepath.Dir(modelsPath), ".models.json.lock")
	changed := false
	_ = common.WithFileLock(lockFile, func() error {
		existing := common.ReadJSONDict(modelsPath, false)
		merged, _ := common.DeepCopy(existing).(map[string]any)
		if merged == nil {
			merged = make(map[string]any)
		}
		providers, ok := merged["providers"].(map[string]any)
		if !ok || providers == nil {
			providers = make(map[string]any)
		}
		if patchProvs, ok := patch["providers"].(map[string]any); ok {
			for pid, pobj := range patchProvs {
				providers[pid] = pobj
			}
		}
		merged["providers"] = providers
		var err error
		changed, err = common.AtomicWriteJSON(modelsPath, merged, 0o600, false, false)
		return err
	})
	return changed
}

func hasPiModelOrProviderArg(args []string) bool {
	for _, a := range args {
		if a == "--model" || a == "-m" || a == "--provider" || strings.HasPrefix(a, "--model=") {
			return true
		}
	}
	return false
}

func runPi(args []string) int {
	ttl := common.EnvIntFromProcess("PI_T3_TTL", 300)
	timeout := time.Duration(common.EnvFloatFromProcess("PI_T3_TIMEOUT", 3.0) * float64(time.Second))
	if timeout <= 0 {
		timeout = 3 * time.Second
	}

	if len(args) > 0 && (args[0] == "--sync-config" || args[0] == "--sync-models" || args[0] == "--print-config") {
		mode := args[0]
		showSecrets, force, ok := parsePrintConfigFlags(args[1:])
		if !ok {
			return 2
		}
		t3Settings := common.ReadJSONDict(common.T3SettingsPath(), false)
		explicitID := strings.TrimSpace(os.Getenv("PI_T3_INSTANCE_ID"))
		env := common.ResolveRuntimeEnv(t3Settings, explicitID, []string{"acpRegistry_pi", "pi-coding-agent", "pi"}, "pi")
		agentDir := resolvePiAgentDir(env)
		modelsPath := filepath.Join(agentDir, "models.json")
		patch, extraEnv, cliArgs := buildPiPlan(env, agentDir, force || mode != "--print-config", ttl, timeout)

		if mode == "--sync-config" || mode == "--sync-models" {
			changed := writePiModels(modelsPath, patch)
			status := "Up-to-date"
			if changed {
				status = "Synced"
			}
			fmt.Printf("%s Pi models at %s\n", status, modelsPath)
			return 0
		}

		previewPatch := any(patch)
		previewEnv := extraEnv
		if !showSecrets {
			previewPatch = common.RedactSecrets(patch, "$")
			previewEnv = common.RedactEnvMap(extraEnv)
		}
		if cliArgs == nil {
			cliArgs = []string{}
		}
		return printJSON(map[string]any{
			"models_path":   modelsPath,
			"models_patch":  previewPatch,
			"extra_env":     previewEnv,
			"injected_args": cliArgs,
		})
	}

	finalArgs := append([]string(nil), args...)
	if !isUtilityCommand(args, piUtilityCommands) {
		t3Settings := common.ReadJSONDict(common.T3SettingsPath(), false)
		explicitID := strings.TrimSpace(os.Getenv("PI_T3_INSTANCE_ID"))
		env := common.ResolveRuntimeEnv(t3Settings, explicitID, []string{"acpRegistry_pi", "pi-coding-agent", "pi"}, "pi")
		agentDir := resolvePiAgentDir(env)
		modelsPath := filepath.Join(agentDir, "models.json")
		patch, extraEnv, cliArgs := buildPiPlan(env, agentDir, false, ttl, timeout)

		applyExtraEnvIfUnset(extraEnv)
		if len(patch) > 0 && common.EnvBool(env, []string{"PI_T3_WRITE_CONFIG"}, true) {
			writePiModels(modelsPath, patch)
		}
		if len(cliArgs) > 0 && !hasPiModelOrProviderArg(args) {
			finalArgs = append(append([]string(nil), cliArgs...), finalArgs...)
		}
	}

	home := common.UserHomeDir()
	realBin, err := common.FindRealBinary(common.DefaultRealBinarySpec("pi", "pi", "PI_REAL_BIN", filepath.Join(home, ".npm-global", "bin")))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return common.ExecProcess(realBin, finalArgs)
}
