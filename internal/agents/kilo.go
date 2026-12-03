package agents

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/t3-wrapper/t3-wrapper/internal/common"
)

var kiloUtilityCommands = map[string]bool{
	"--version": true, "-v": true, "--help": true, "-h": true,
	"help": true, "upgrade": true, "update": true, "uninstall": true,
	"completion": true, "completions": true,
}

func resolveKiloConfigDir(env map[string]string) string {
	if explicit := common.EnvFirst(env, "KILO_CONFIG_DIR"); explicit != "" {
		return common.ResolvePath(explicit)
	}
	if xdg := common.EnvFirst(env, "XDG_CONFIG_HOME"); xdg != "" {
		return common.ResolvePath(filepath.Join(common.ExpandUser(xdg), "kilo"))
	}
	return common.ResolvePath(filepath.Join(common.UserHomeDir(), ".config", "kilo"))
}

func fetchKiloModels(baseURL, apiKey string, isAnthropic bool, env map[string]string, timeout time.Duration) []string {
	if baseURL == "" || !common.EnvBool(env, []string{"KILO_T3_DISCOVERY"}, true) {
		return nil
	}
	if custom := common.EnvFirst(env, "KILO_T3_MODELS"); custom != "" {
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
		"User-Agent": "kilo-t3-wrapper/1.0",
	}
	if isAnthropic {
		if apiKey != "" {
			headers["x-api-key"] = apiKey
			headers["Authorization"] = "Bearer " + apiKey
		}
		headers["anthropic-version"] = "2023-06-01"
	} else if apiKey != "" {
		headers["Authorization"] = "Bearer " + apiKey
	}

	var ids []string
	if isFireworksURL(baseURL) {
		account := common.EnvFirst(env, "FIREWORKS_ACCOUNT", "KILO_T3_FIREWORKS_ACCOUNT")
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
	} else {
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

	idSet := make(map[string]bool, len(ids))
	for _, mid := range ids {
		idSet[mid] = true
	}
	filterMain := common.EnvBool(env, []string{"KILO_T3_FILTER_MAIN_MODELS"}, true)
	seen := make(map[string]bool)
	unique := make([]string, 0, len(ids))
	for _, mid := range ids {
		if filterMain {
			base, _, hasSuffix := common.SplitModelEffortSuffix(mid)
			if hasSuffix && idSet[base] {
				mid = base
			}
		}
		if !seen[mid] {
			seen[mid] = true
			unique = append(unique, mid)
		}
	}
	return unique
}

func buildKiloPatch(env map[string]string, configDir string, forceSync bool, ttl int, timeout time.Duration) (map[string]any, map[string]string) {
	extraEnv := make(map[string]string)
	patch := make(map[string]any)

	for _, pk := range []string{"KILO_PROVIDER", "KILO_API_KEY", "KILOCODE_MODEL", "KILO_ORG_ID", "KILO_CONFIG", "KILO_CONFIG_DIR", "KILO_AUTH_CONTENT"} {
		if env[pk] != "" && os.Getenv(pk) == "" {
			extraEnv[pk] = env[pk]
		}
	}

	providerHint := strings.ToLower(common.EnvFirst(env, "KILO_T3_PROVIDER"))
	if providerHint == "" {
		providerHint = "auto"
	}
	openaiBase := common.EnvFirst(env, "KILO_BASE_URL", "KILO_T3_BASE_URL", "OPENAI_BASE_URL", "CODEX_BASE_URL")
	anthropicBase := common.EnvFirst(env, "ANTHROPIC_BASE_URL")
	fireworksKey := common.EnvFirst(env, "FIREWORKS_API_KEY")
	openaiKey := common.EnvFirst(env, "KILO_API_KEY", "KILO_T3_API_KEY", "OPENAI_API_KEY", "CODEX_API_KEY")
	anthropicKey := common.EnvFirst(env, "ANTHROPIC_AUTH_TOKEN", "ANTHROPIC_API_KEY")
	modelOverride := common.EnvFirst(env, "KILOCODE_MODEL", "KILO_MODEL", "KILO_T3_MODEL")

	useFireworks := providerHint == "fireworks" ||
		(openaiBase != "" && isFireworksURL(openaiBase)) ||
		(anthropicBase != "" && isFireworksURL(anthropicBase)) ||
		(fireworksKey != "" && openaiBase == "" && anthropicBase == "" && providerHint == "auto")

	var pid, pname, npmPkg, baseURL, apiKey string
	var isAnth bool

	switch {
	case useFireworks:
		fwKey := fireworksKey
		if fwKey == "" {
			fwKey = openaiKey
		}
		if fwKey == "" {
			fwKey = anthropicKey
		}
		if fwKey != "" && os.Getenv("FIREWORKS_API_KEY") == "" {
			extraEnv["FIREWORKS_API_KEY"] = fwKey
		}
		rawBase := openaiBase
		if rawBase == "" {
			rawBase = anthropicBase
		}
		if rawBase == "" {
			rawBase = "https://api.fireworks.ai/inference/v1"
		}
		baseURL = common.NormalizeV1BaseURL(rawBase)
		pid = common.EnvFirst(env, "KILO_T3_PROVIDER_ID")
		if pid == "" {
			pid = "fireworks"
		}
		pname = common.EnvFirst(env, "KILO_T3_PROVIDER_NAME")
		if pname == "" {
			pname = "Fireworks AI"
		}
		npmPkg = common.EnvFirst(env, "KILO_T3_PACKAGE")
		if npmPkg == "" {
			npmPkg = "@ai-sdk/openai-compatible"
		}
		isAnth = false
		apiKey = fwKey
	case anthropicBase != "" && openaiBase == "" && !isOfficialAnthropicURL(anthropicBase):
		pid = common.EnvFirst(env, "KILO_T3_PROVIDER_ID")
		if pid == "" {
			pid = "anthropic-custom"
		}
		pname = common.EnvFirst(env, "KILO_T3_PROVIDER_NAME")
		if pname == "" {
			pname = "Anthropic Gateway"
		}
		npmPkg = common.EnvFirst(env, "KILO_T3_PACKAGE")
		if npmPkg == "" {
			npmPkg = "@ai-sdk/anthropic"
		}
		baseURL = strings.TrimRight(strings.TrimSpace(anthropicBase), "/")
		apiKey = anthropicKey
		if apiKey == "" {
			apiKey = openaiKey
		}
		isAnth = true
	case openaiBase != "" && !isOfficialOpenAIURL(openaiBase):
		pid = common.EnvFirst(env, "KILO_T3_PROVIDER_ID")
		if pid == "" {
			pid = "new-api"
		}
		pname = common.EnvFirst(env, "KILO_T3_PROVIDER_NAME")
		if pname == "" {
			pname = "New API"
		}
		npmPkg = common.EnvFirst(env, "KILO_T3_PACKAGE")
		if npmPkg == "" {
			npmPkg = "@ai-sdk/openai-compatible"
		}
		baseURL = common.NormalizeV1BaseURL(openaiBase)
		apiKey = openaiKey
		if apiKey == "" {
			apiKey = anthropicKey
		}
		if apiKey == "" {
			apiKey = fireworksKey
		}
		isAnth = false
	default:
		if openaiKey != "" && os.Getenv("OPENAI_API_KEY") == "" {
			extraEnv["OPENAI_API_KEY"] = openaiKey
		}
		if anthropicKey != "" && os.Getenv("ANTHROPIC_API_KEY") == "" {
			extraEnv["ANTHROPIC_API_KEY"] = anthropicKey
		}
		if modelOverride != "" {
			patch["model"] = modelOverride
		}
		return patch, extraEnv
	}

	if apiKey != "" {
		extraEnv["KILO_T3_RESOLVED_API_KEY"] = apiKey
	}

	cachePath := filepath.Join(configDir, ".t3_models_cache.json")
	cache := common.ReadJSONDict(cachePath, false)
	now := float64(time.Now().UnixNano()) / 1e9
	if ttl < 0 {
		ttl = 0
	}
	cachedModelsRaw, _ := cache["models"].([]any)
	cacheFresh := !forceSync &&
		common.AsString(cache["provider_id"]) == pid &&
		common.AsString(cache["base_url"]) == baseURL &&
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
		modelIDs = fetchKiloModels(baseURL, apiKey, isAnth, env, timeout)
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
			"synced_at":   now,
			"models":      modelIDs,
		}
		_, _ = common.AtomicWriteJSON(cachePath, cacheData, 0o600, false, false)
	}

	optionsObj := map[string]any{"baseURL": baseURL}
	if apiKey != "" {
		optionsObj["apiKey"] = "{env:KILO_T3_RESOLVED_API_KEY}"
	}

	providerEntry := map[string]any{
		"npm":     npmPkg,
		"name":    pname,
		"options": optionsObj,
	}
	if len(modelIDs) > 0 {
		modelsMap := make(map[string]any, len(modelIDs))
		for _, mid := range modelIDs {
			modelsMap[mid] = map[string]any{"name": mid}
		}
		providerEntry["models"] = modelsMap
	}

	patch["provider"] = map[string]any{pid: providerEntry}
	if modelOverride != "" {
		if strings.Contains(modelOverride, "/") {
			patch["model"] = modelOverride
		} else {
			patch["model"] = pid + "/" + modelOverride
		}
	}
	return patch, extraEnv
}

func writeKiloConfig(configPath string, patch map[string]any) bool {
	if len(patch) == 0 {
		return false
	}
	existing := common.ReadJSONDict(configPath, true)
	merged := common.DeepMergeDicts(existing, patch)
	changed, _ := common.AtomicWriteJSON(configPath, merged, 0o600, false, false)
	return changed
}

func runKilo(args []string) int {
	ttl := common.EnvIntFromProcess("KILO_T3_TTL", 300)
	timeout := time.Duration(common.EnvFloatFromProcess("KILO_T3_TIMEOUT", 3.0) * float64(time.Second))
	if timeout <= 0 {
		timeout = 3 * time.Second
	}

	if len(args) > 0 && (args[0] == "--sync-config" || args[0] == "--print-config") {
		mode := args[0]
		showSecrets, force, ok := parsePrintConfigFlags(args[1:])
		if !ok {
			return 2
		}
		t3Settings := common.ReadJSONDict(common.T3SettingsPath(), false)
		explicitID := strings.TrimSpace(os.Getenv("KILO_T3_INSTANCE_ID"))
		env := common.ResolveRuntimeEnv(t3Settings, explicitID, []string{"acpRegistry_kilo", "acpRegistry_kilocode", "kilo", "kilocode"}, "kilo")
		configDir := resolveKiloConfigDir(env)
		configPath := filepath.Join(configDir, "kilo.json")
		patch, extraEnv := buildKiloPatch(env, configDir, force || mode == "--sync-config", ttl, timeout)

		if mode == "--sync-config" {
			changed := writeKiloConfig(configPath, patch)
			status := "Up-to-date"
			if changed {
				status = "Synced"
			}
			fmt.Printf("%s Kilo config at %s\n", status, configPath)
			return 0
		}

		previewPatch := any(patch)
		previewEnv := extraEnv
		if !showSecrets {
			previewPatch = common.RedactSecrets(patch, "{env:")
			previewEnv = common.RedactEnvMap(extraEnv)
		}
		return printJSON(map[string]any{
			"config_path":         configPath,
			"kilo_config_content": previewPatch,
			"extra_env":           previewEnv,
		})
	}

	if !isUtilityCommand(args, kiloUtilityCommands) {
		t3Settings := common.ReadJSONDict(common.T3SettingsPath(), false)
		explicitID := strings.TrimSpace(os.Getenv("KILO_T3_INSTANCE_ID"))
		env := common.ResolveRuntimeEnv(t3Settings, explicitID, []string{"acpRegistry_kilo", "acpRegistry_kilocode", "kilo", "kilocode"}, "kilo")
		configDir := resolveKiloConfigDir(env)
		configPath := filepath.Join(configDir, "kilo.json")
		patch, extraEnv := buildKiloPatch(env, configDir, false, ttl, timeout)

		applyExtraEnvIfUnset(extraEnv)

		if len(patch) > 0 {
			if common.EnvBool(env, []string{"KILO_T3_WRITE_CONFIG"}, false) {
				writeKiloConfig(configPath, patch)
			} else {
				existingInline := make(map[string]any)
				if rawInline := strings.TrimSpace(os.Getenv("KILO_CONFIG_CONTENT")); rawInline != "" {
					var parsed map[string]any
					if err := json.Unmarshal([]byte(rawInline), &parsed); err == nil && parsed != nil {
						existingInline = parsed
					}
				}
				mergedInline := common.DeepMergeDicts(patch, existingInline)
				if compact, err := common.MarshalJSONCompact(mergedInline); err == nil {
					_ = os.Setenv("KILO_CONFIG_CONTENT", compact)
				}
			}
		}
	}

	home := common.UserHomeDir()
	spec := common.RealBinarySpec{
		AgentName:     "kilo",
		WrapperNames:  []string{"kilo-t3-wrapper", "kilocode-t3-wrapper"},
		OverrideKeys:  []string{"KILO_REAL_BIN", "KILOCODE_REAL_BIN"},
		BinaryNames:   []string{"kilo", "kilocode"},
		UnixExtraDirs: []string{filepath.Join(home, ".kilo", "bin"), filepath.Join(home, ".npm-global", "bin")},
	}
	realBin, err := common.FindRealBinary(spec)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return common.ExecProcess(realBin, args)
}
