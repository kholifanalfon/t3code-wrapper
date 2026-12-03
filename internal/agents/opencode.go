package agents

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/t3-wrapper/t3-wrapper/internal/common"
)

const (
	opencodeDiscoveryPlugin = "opencode-models-discovery@latest"
	opencodeVariantsPlugin  = "github:kholifanalfon/opencode-newapi-variants"
)

var opencodeUtilityCommands = map[string]bool{
	"--version": true, "-v": true, "--help": true, "-h": true,
	"help": true, "upgrade": true, "update": true, "uninstall": true,
	"completion": true, "completions": true,
}

func resolveOpenCodeConfigDir(env map[string]string) string {
	if explicit := common.EnvFirst(env, "OPENCODE_CONFIG_DIR"); explicit != "" {
		return common.ResolvePath(explicit)
	}
	if xdg := common.EnvFirst(env, "XDG_CONFIG_HOME"); xdg != "" {
		return common.ResolvePath(filepath.Join(common.ExpandUser(xdg), "opencode"))
	}
	return common.ResolvePath(filepath.Join(common.UserHomeDir(), ".config", "opencode"))
}

func opencodePluginBaseName(spec string) string {
	s := strings.TrimSpace(spec)
	if strings.HasPrefix(s, "github:") {
		base, _, _ := strings.Cut(s, "#")
		return base
	}
	if strings.HasPrefix(s, "@") {
		parts := strings.Split(s, "@")
		if len(parts) >= 2 {
			return "@" + parts[1]
		}
		return s
	}
	base, _, _ := strings.Cut(s, "@")
	return base
}

func ensureOpenCodePlugins(existing any, required []string) []any {
	out := make([]any, 0)
	seenBases := make(map[string]bool)
	if items, ok := existing.([]any); ok {
		for _, raw := range items {
			if s, ok := raw.(string); ok && strings.TrimSpace(s) != "" {
				out = append(out, s)
				seenBases[opencodePluginBaseName(s)] = true
			}
		}
	} else if items, ok := existing.([]string); ok {
		for _, s := range items {
			if strings.TrimSpace(s) != "" {
				out = append(out, s)
				seenBases[opencodePluginBaseName(s)] = true
			}
		}
	}
	for _, req := range required {
		base := opencodePluginBaseName(req)
		if !seenBases[base] {
			out = append(out, req)
			seenBases[base] = true
		}
	}
	return out
}

func buildOpenCodeConfigPatch(env map[string]string, existingCfg map[string]any, defaultTTL int) (map[string]any, map[string]string) {
	extraEnv := make(map[string]string)
	patch := make(map[string]any)

	providerHint := strings.ToLower(common.EnvFirst(env, "OPENCODE_T3_PROVIDER"))
	if providerHint == "" {
		providerHint = "auto"
	}
	openaiBase := common.EnvFirst(env, "OPENCODE_BASE_URL", "OPENCODE_T3_BASE_URL", "OPENAI_BASE_URL", "CODEX_BASE_URL")
	anthropicBase := common.EnvFirst(env, "ANTHROPIC_BASE_URL")

	fireworksKey := common.EnvFirst(env, "FIREWORKS_API_KEY")
	openaiKey := common.EnvFirst(env, "OPENCODE_API_KEY", "OPENCODE_T3_API_KEY", "OPENAI_API_KEY", "CODEX_API_KEY")
	anthropicKey := common.EnvFirst(env, "ANTHROPIC_AUTH_TOKEN", "ANTHROPIC_API_KEY")
	modelOverride := common.EnvFirst(env, "OPENCODE_MODEL", "OPENCODE_T3_MODEL")

	useFireworks := providerHint == "fireworks" ||
		(openaiBase != "" && isFireworksURL(openaiBase)) ||
		(anthropicBase != "" && isFireworksURL(anthropicBase)) ||
		(fireworksKey != "" && openaiBase == "" && anthropicBase == "" && providerHint == "auto")

	if useFireworks {
		fwKey := fireworksKey
		if fwKey == "" {
			fwKey = openaiKey
		}
		if fwKey == "" {
			fwKey = anthropicKey
		}
		if fwKey != "" && env["FIREWORKS_API_KEY"] == "" {
			extraEnv["FIREWORKS_API_KEY"] = fwKey
		}

		rawFWBase := openaiBase
		if rawFWBase == "" {
			rawFWBase = anthropicBase
		}
		isStandardFW := false
		if rawFWBase != "" {
			if parsed, err := url.Parse(rawFWBase); err == nil {
				p := strings.TrimRight(parsed.Path, "/")
				if strings.EqualFold(parsed.Host, "api.fireworks.ai") && (p == "" || p == "/inference" || p == "/inference/v1") {
					isStandardFW = true
				}
			}
		}
		customPID := common.EnvFirst(env, "OPENCODE_T3_PROVIDER_ID")
		if rawFWBase != "" && !isStandardFW {
			fwBase := common.NormalizeV1BaseURL(rawFWBase)
			pid := customPID
			if pid == "" {
				pid = "fireworks-ai"
			}
			pname := common.EnvFirst(env, "OPENCODE_T3_PROVIDER_NAME")
			if pname == "" {
				pname = "Fireworks AI"
			}
			pkg := common.EnvFirst(env, "OPENCODE_T3_PACKAGE")
			if pkg == "" {
				pkg = "@opencode/ai/providers/fireworks"
			}
			settingsObj := map[string]any{"baseURL": fwBase}
			if fwKey != "" {
				settingsObj["apiKey"] = fwKey
			}
			patch["providers"] = map[string]any{
				pid: map[string]any{
					"name":     pname,
					"package":  pkg,
					"settings": settingsObj,
				},
			}
			if modelOverride != "" {
				if strings.Contains(modelOverride, "/") {
					patch["model"] = modelOverride
				} else {
					patch["model"] = pid + "/" + modelOverride
				}
			}
		} else if modelOverride != "" {
			pid := customPID
			if pid == "" {
				pid = "fireworks-ai"
			}
			if strings.Contains(modelOverride, "/") {
				patch["model"] = modelOverride
			} else {
				patch["model"] = pid + "/" + modelOverride
			}
		}
		return patch, extraEnv
	}

	if anthropicBase != "" && openaiBase == "" && !isOfficialAnthropicURL(anthropicBase) &&
		(providerHint == "auto" || providerHint == "anthropic" || providerHint == "custom") {
		baseURL := strings.TrimRight(strings.TrimSpace(anthropicBase), "/")
		apiKey := anthropicKey
		if apiKey == "" {
			apiKey = openaiKey
		}
		pid := common.EnvFirst(env, "OPENCODE_T3_PROVIDER_ID")
		if pid == "" {
			pid = "anthropic-custom"
		}
		pname := common.EnvFirst(env, "OPENCODE_T3_PROVIDER_NAME")
		if pname == "" {
			pname = "Anthropic Gateway"
		}
		pkg := common.EnvFirst(env, "OPENCODE_T3_PACKAGE")
		if pkg == "" {
			pkg = "@opencode/ai/providers/anthropic-compatible"
		}
		settingsObj := map[string]any{"baseURL": baseURL}
		if apiKey != "" {
			settingsObj["apiKey"] = apiKey
		}
		if common.EnvBool(env, []string{"OPENCODE_T3_DISCOVERY"}, false) {
			settingsObj["modelsDiscovery"] = map[string]any{
				"enabled":        true,
				"smartModelName": false,
				"pruneMissing":   true,
				"cache": map[string]any{
					"enabled":    true,
					"ttlSeconds": defaultTTL,
				},
			}
		}
		patch["providers"] = map[string]any{
			pid: map[string]any{
				"name":     pname,
				"package":  pkg,
				"settings": settingsObj,
			},
		}
		if modelOverride != "" {
			if strings.Contains(modelOverride, "/") {
				patch["model"] = modelOverride
			} else {
				patch["model"] = pid + "/" + modelOverride
			}
		}
		return patch, extraEnv
	}

	if openaiBase != "" && isOfficialOpenAIURL(openaiBase) {
		if openaiKey != "" && env["OPENAI_API_KEY"] == "" {
			extraEnv["OPENAI_API_KEY"] = openaiKey
		}
		if modelOverride != "" {
			if strings.Contains(modelOverride, "/") {
				patch["model"] = modelOverride
			} else {
				patch["model"] = "openai/" + modelOverride
			}
		}
		return patch, extraEnv
	}

	if openaiBase != "" {
		baseURL := common.NormalizeV1BaseURL(openaiBase)
		apiKey := openaiKey
		if apiKey == "" {
			apiKey = anthropicKey
		}
		if apiKey == "" {
			apiKey = fireworksKey
		}
		pid := common.EnvFirst(env, "OPENCODE_T3_PROVIDER_ID")
		if pid == "" {
			pid = "new-api"
		}
		existingName := ""
		if providersMap, ok := existingCfg["providers"].(map[string]any); ok {
			if existingProv, ok := providersMap[pid].(map[string]any); ok {
				existingName = common.AsString(existingProv["name"])
			}
		}
		pname := common.EnvFirst(env, "OPENCODE_T3_PROVIDER_NAME")
		if pname == "" {
			pname = existingName
		}
		if pname == "" {
			pname = "New API"
		}
		pkg := common.EnvFirst(env, "OPENCODE_T3_PACKAGE")
		if pkg == "" {
			pkg = "@opencode/ai/providers/openai-compatible"
		}

		useDiscovery := common.EnvBool(env, []string{"OPENCODE_T3_DISCOVERY"}, true)
		useVariants := common.EnvBool(env, []string{"OPENCODE_T3_VARIANTS"}, true) && pkg == "@opencode/ai/providers/openai-compatible"

		settingsObj := map[string]any{"baseURL": baseURL}
		if apiKey != "" {
			settingsObj["apiKey"] = apiKey
		}
		if useDiscovery {
			settingsObj["modelsDiscovery"] = map[string]any{
				"enabled":        true,
				"smartModelName": false,
				"pruneMissing":   true,
				"cache": map[string]any{
					"enabled":    true,
					"ttlSeconds": defaultTTL,
				},
			}
		}

		providerEntry := map[string]any{
			"name":     pname,
			"package":  pkg,
			"settings": settingsObj,
		}
		if pkg == "@opencode/ai/providers/openai-compatible" || pkg == "@opencode/ai/providers/openai-compatible-responses" {
			reasoningField := common.EnvFirst(env, "OPENCODE_T3_REASONING_FIELD")
			if reasoningField == "" {
				reasoningField = "reasoning_content"
			}
			requireReasoning := common.EnvBool(env, []string{"OPENCODE_T3_REQUIRE_REASONING"}, true)
			providerEntry["compatibility"] = map[string]any{
				"reasoningField":   reasoningField,
				"requireReasoning": requireReasoning,
			}
		}
		patch["providers"] = map[string]any{pid: providerEntry}

		var requiredPlugins []string
		if useDiscovery {
			requiredPlugins = append(requiredPlugins, opencodeDiscoveryPlugin)
		}
		if useVariants {
			requiredPlugins = append(requiredPlugins, opencodeVariantsPlugin)
		}
		if len(requiredPlugins) > 0 {
			patch["plugins"] = ensureOpenCodePlugins(existingCfg["plugins"], requiredPlugins)
		}
		if modelOverride != "" {
			if strings.Contains(modelOverride, "/") {
				patch["model"] = modelOverride
			} else {
				patch["model"] = pid + "/" + modelOverride
			}
		}
		return patch, extraEnv
	}

	if openaiKey != "" && env["OPENAI_API_KEY"] == "" {
		extraEnv["OPENAI_API_KEY"] = openaiKey
	}
	if anthropicKey != "" && env["ANTHROPIC_API_KEY"] == "" {
		extraEnv["ANTHROPIC_API_KEY"] = anthropicKey
	}
	if modelOverride != "" {
		patch["model"] = modelOverride
	}
	return patch, extraEnv
}

func writeOpenCodeConfig(configPath string, patch map[string]any) bool {
	if len(patch) == 0 {
		return true
	}
	existing := common.ReadJSONDict(configPath, true)
	if _, ok := existing["$schema"]; !ok {
		existing["$schema"] = "https://opencode.ai/config.json"
	}
	merged := common.DeepMergeDicts(existing, patch)
	if reqRaw, ok := patch["plugins"]; ok {
		var req []string
		if reqSlice, ok := reqRaw.([]any); ok {
			for _, item := range reqSlice {
				if s, ok := item.(string); ok {
					req = append(req, s)
				}
			}
		}
		merged["plugins"] = ensureOpenCodePlugins(existing["plugins"], req)
	}
	_, _ = common.AtomicWriteJSON(configPath, merged, 0o600, false, false)
	return true
}

func runOpenCode(args []string) int {
	defaultTTL := common.EnvIntFromProcess("OPENCODE_T3_TTL", 86400)

	if len(args) > 0 && (args[0] == "--sync-config" || args[0] == "--print-config") {
		mode := args[0]
		showSecrets, _, ok := parsePrintConfigFlags(args[1:])
		if !ok {
			return 2
		}
		t3Settings := common.ReadJSONDict(common.T3SettingsPath(), false)
		explicitID := strings.TrimSpace(os.Getenv("OPENCODE_T3_INSTANCE_ID"))
		env := common.ResolveRuntimeEnv(t3Settings, explicitID, []string{"opencode"}, "opencode")
		configDir := resolveOpenCodeConfigDir(env)
		configPath := filepath.Join(configDir, "opencode.json")
		existingCfg := common.ReadJSONDict(configPath, true)
		patch, extraEnv := buildOpenCodeConfigPatch(env, existingCfg, defaultTTL)

		if mode == "--sync-config" {
			writeOpenCodeConfig(configPath, patch)
			fmt.Printf("Synced OpenCode config at %s\n", configPath)
			return 0
		}

		previewPatch := any(patch)
		previewEnv := extraEnv
		if !showSecrets {
			previewPatch = common.RedactSecrets(patch)
			previewEnv = common.RedactEnvMap(extraEnv)
		}
		return printJSON(map[string]any{
			"config_path":             configPath,
			"opencode_config_content": previewPatch,
			"extra_env":               previewEnv,
		})
	}

	if !isUtilityCommand(args, opencodeUtilityCommands) {
		t3Settings := common.ReadJSONDict(common.T3SettingsPath(), false)
		explicitID := strings.TrimSpace(os.Getenv("OPENCODE_T3_INSTANCE_ID"))
		env := common.ResolveRuntimeEnv(t3Settings, explicitID, []string{"opencode"}, "opencode")
		configDir := resolveOpenCodeConfigDir(env)
		configPath := filepath.Join(configDir, "opencode.json")
		existingCfg := common.ReadJSONDict(configPath, true)
		patch, extraEnv := buildOpenCodeConfigPatch(env, existingCfg, defaultTTL)

		applyExtraEnvIfUnset(extraEnv)

		if len(patch) > 0 {
			if common.EnvBool(env, []string{"OPENCODE_T3_WRITE_CONFIG"}, false) {
				writeOpenCodeConfig(configPath, patch)
			} else {
				existingInline := make(map[string]any)
				if rawInline := strings.TrimSpace(os.Getenv("OPENCODE_CONFIG_CONTENT")); rawInline != "" {
					var parsed map[string]any
					if err := json.Unmarshal([]byte(rawInline), &parsed); err == nil && parsed != nil {
						existingInline = parsed
					}
				}
				mergedInline := common.DeepMergeDicts(patch, existingInline)
				_, patchHasPlugins := patch["plugins"]
				_, inlineHasPlugins := existingInline["plugins"]
				if patchHasPlugins || inlineHasPlugins {
					basePlugins := existingInline["plugins"]
					if basePlugins == nil {
						basePlugins = patch["plugins"]
					}
					var req []string
					if pList, ok := patch["plugins"].([]any); ok {
						for _, it := range pList {
							if s, ok := it.(string); ok {
								req = append(req, s)
							}
						}
					}
					mergedInline["plugins"] = ensureOpenCodePlugins(basePlugins, req)
				}
				if compact, err := common.MarshalJSONCompact(mergedInline); err == nil {
					_ = os.Setenv("OPENCODE_CONFIG_CONTENT", compact)
				}
			}
		}
	}

	home := common.UserHomeDir()
	realBin, err := common.FindRealBinary(common.DefaultRealBinarySpec("opencode", "opencode", "OPENCODE_REAL_BIN", filepath.Join(home, ".opencode", "bin")))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return common.ExecProcess(realBin, args)
}
