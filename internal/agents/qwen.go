package agents

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/t3-wrapper/t3-wrapper/internal/common"
)

var qwenUtilityCommands = map[string]bool{
	"--version": true, "-v": true, "--help": true, "-h": true, "help": true,
}

func resolveQwenConfigDir(env map[string]string) string {
	dir := ""
	if env != nil {
		dir = common.EnvFirst(env, "QWEN_CONFIG_DIR")
	} else {
		dir = strings.TrimSpace(os.Getenv("QWEN_CONFIG_DIR"))
	}
	if dir == "" {
		return filepath.Join(common.UserHomeDir(), ".qwen")
	}
	return common.ExpandUser(dir)
}

func resolveQwenRuntimeEnv(t3Settings map[string]any) map[string]string {
	qwenDir := resolveQwenConfigDir(nil)
	nativeEnv := common.ParseEnvFile(filepath.Join(qwenDir, ".env"))
	explicitID := strings.TrimSpace(os.Getenv("QWEN_T3_INSTANCE_ID"))
	return common.ResolveRuntimeEnv(t3Settings, explicitID, []string{"acpRegistry_qwen", "qwen-code", "qwen"}, "qwen", nativeEnv)
}

func buildQwenPlan(env map[string]string) (map[string]string, map[string]any) {
	extraEnv := make(map[string]string)

	openaiBase := common.EnvFirst(env, "QWEN_BASE_URL", "QWEN_T3_BASE_URL", "OPENAI_BASE_URL", "CODEX_BASE_URL")
	fireworksKey := common.EnvFirst(env, "FIREWORKS_API_KEY")
	openaiKey := common.EnvFirst(env, "QWEN_API_KEY", "QWEN_T3_API_KEY", "OPENAI_API_KEY", "CODEX_API_KEY")
	model := common.EnvFirst(env, "QWEN_MODEL", "OPENAI_MODEL", "QWEN_T3_MODEL")

	if openaiBase != "" || fireworksKey != "" {
		raw := openaiBase
		if raw == "" {
			raw = "https://api.fireworks.ai/inference/v1"
		}
		resolvedBase := common.NormalizeV1BaseURL(raw)
		resolvedKey := openaiKey
		if resolvedKey == "" {
			resolvedKey = fireworksKey
		}
		extraEnv["OPENAI_BASE_URL"] = resolvedBase
		if resolvedKey != "" {
			extraEnv["OPENAI_API_KEY"] = resolvedKey
		}
	} else if openaiKey != "" {
		extraEnv["OPENAI_API_KEY"] = openaiKey
	}

	if model != "" {
		extraEnv["OPENAI_MODEL"] = model
		extraEnv["QWEN_MODEL"] = model
	}

	patch := make(map[string]any)
	if extraEnv["OPENAI_BASE_URL"] != "" || extraEnv["OPENAI_API_KEY"] != "" {
		patch["security"] = map[string]any{
			"auth": map[string]any{"selectedType": "openai"},
		}
		if model != "" || extraEnv["OPENAI_BASE_URL"] != "" {
			entryID := model
			if entryID == "" {
				entryID = "default"
			}
			entryName := model
			if entryName == "" {
				entryName = "Custom OpenAI Gateway"
			}
			entry := map[string]any{
				"id":     entryID,
				"name":   entryName,
				"envKey": "OPENAI_API_KEY",
			}
			if extraEnv["OPENAI_BASE_URL"] != "" {
				entry["baseUrl"] = extraEnv["OPENAI_BASE_URL"]
			}
			patch["modelProviders"] = map[string]any{
				"openai": []any{entry},
			}
			if model != "" {
				patch["model"] = map[string]any{"name": model}
			}
		}
	}
	return extraEnv, patch
}

func writeQwenSettings(settingsPath string, patch map[string]any) bool {
	if len(patch) == 0 {
		return false
	}
	existing := common.ReadJSONDict(settingsPath, false)
	merged := common.DeepMergeDicts(existing, patch)
	changed, _ := common.AtomicWriteJSON(settingsPath, merged, 0o600, false, false)
	return changed
}

func runQwen(args []string) int {
	if len(args) > 0 && (args[0] == "--sync-config" || args[0] == "--print-config") {
		mode := args[0]
		showSecrets, _, ok := parsePrintConfigFlags(args[1:])
		if !ok {
			return 2
		}
		t3Settings := common.ReadJSONDict(common.T3SettingsPath(), false)
		env := resolveQwenRuntimeEnv(t3Settings)
		extraEnv, patch := buildQwenPlan(env)
		settingsPath := filepath.Join(resolveQwenConfigDir(env), "settings.json")

		if mode == "--sync-config" {
			changed := writeQwenSettings(settingsPath, patch)
			status := "Unchanged"
			if changed {
				status = "Synced"
			}
			fmt.Printf("%s Qwen settings at %s\n", status, settingsPath)
			return 0
		}

		previewEnv := extraEnv
		if !showSecrets {
			previewEnv = common.RedactEnvMap(extraEnv)
		}
		return printJSON(map[string]any{
			"settings_path":  settingsPath,
			"settings_patch": patch,
			"extra_env":      previewEnv,
		})
	}

	if !isUtilityCommand(args, qwenUtilityCommands) {
		t3Settings := common.ReadJSONDict(common.T3SettingsPath(), false)
		env := resolveQwenRuntimeEnv(t3Settings)
		extraEnv, patch := buildQwenPlan(env)
		applyExtraEnvIfUnset(extraEnv)
		if len(patch) > 0 && common.EnvBool(env, []string{"QWEN_T3_WRITE_CONFIG"}, false) {
			writeQwenSettings(filepath.Join(resolveQwenConfigDir(env), "settings.json"), patch)
		}
	}

	home := common.UserHomeDir()
	realBin, err := common.FindRealBinary(common.DefaultRealBinarySpec("qwen", "qwen", "QWEN_REAL_BIN", filepath.Join(home, ".npm-global", "bin")))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return common.ExecProcess(realBin, args)
}
