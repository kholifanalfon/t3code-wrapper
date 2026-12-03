package agents

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/t3-wrapper/t3-wrapper/internal/common"
)

var crushUtilityCommands = map[string]bool{
	"--version": true, "-v": true, "--help": true, "-h": true,
	"help": true, "version": true, "provider": true, "update": true,
}

func resolveCrushConfigPath(env map[string]string) string {
	xdg := common.EnvFirst(env, "XDG_CONFIG_HOME")
	base := filepath.Join(common.UserHomeDir(), ".config")
	if xdg != "" {
		base = common.ExpandUser(xdg)
	}
	return common.ResolvePath(filepath.Join(base, "crush", "crush.json"))
}

func buildCrushPlan(env map[string]string) (map[string]string, map[string]any) {
	extraEnv := make(map[string]string)
	for _, pt := range []string{"ANTHROPIC_API_KEY", "GEMINI_API_KEY", "OPENROUTER_API_KEY", "HYPER_API_KEY"} {
		if env[pt] != "" && os.Getenv(pt) == "" {
			extraEnv[pt] = env[pt]
		}
	}

	endpoint := common.EnvFirst(env, "OPENAI_API_ENDPOINT", "CRUSH_BASE_URL", "CRUSH_T3_BASE_URL", "OPENAI_BASE_URL", "CODEX_BASE_URL")
	fireworksKey := common.EnvFirst(env, "FIREWORKS_API_KEY")
	openaiKey := common.EnvFirst(env, "CRUSH_API_KEY", "CRUSH_T3_API_KEY", "OPENAI_API_KEY", "CODEX_API_KEY")
	model := common.EnvFirst(env, "CRUSH_MODEL", "CRUSH_T3_MODEL", "OPENAI_MODEL")

	if endpoint != "" || fireworksKey != "" {
		raw := endpoint
		if raw == "" {
			raw = "https://api.fireworks.ai/inference/v1"
		}
		resolvedEndpoint := common.NormalizeV1BaseURL(raw)
		resolvedKey := openaiKey
		if resolvedKey == "" {
			resolvedKey = fireworksKey
		}
		extraEnv["OPENAI_API_ENDPOINT"] = resolvedEndpoint
		if resolvedKey != "" {
			extraEnv["OPENAI_API_KEY"] = resolvedKey
		}
	} else if openaiKey != "" {
		extraEnv["OPENAI_API_KEY"] = openaiKey
	}

	if model != "" {
		extraEnv["CRUSH_MODEL"] = model
	}

	patch := make(map[string]any)
	if endpoint != "" || fireworksKey != "" {
		resolvedEndpoint := extraEnv["OPENAI_API_ENDPOINT"]
		pid := common.EnvFirst(env, "CRUSH_T3_PROVIDER_ID")
		if pid == "" {
			if strings.Contains(strings.ToLower(resolvedEndpoint), "fireworks.ai") {
				pid = "fireworks"
			} else {
				pid = "custom-openai"
			}
		}
		pname := common.EnvFirst(env, "CRUSH_T3_PROVIDER_NAME")
		if pname == "" {
			if pid == "fireworks" {
				pname = "Fireworks AI"
			} else {
				pname = "Custom OpenAI Gateway"
			}
		}
		providerEntry := map[string]any{
			"name":     pname,
			"type":     "openai-compat",
			"base_url": resolvedEndpoint,
			"api_key":  "$OPENAI_API_KEY",
		}
		if model != "" {
			providerEntry["models"] = []any{map[string]any{"id": model, "name": model}}
		}
		patch["providers"] = map[string]any{pid: providerEntry}
	}
	return extraEnv, patch
}

func writeCrushConfig(configPath string, patch map[string]any) bool {
	if len(patch) == 0 {
		return false
	}
	existing := common.ReadJSONDict(configPath, false)
	merged := common.DeepMergeDicts(existing, patch)
	changed, _ := common.AtomicWriteJSON(configPath, merged, 0o600, false, false)
	return changed
}

func runCrush(args []string) int {
	if len(args) > 0 && (args[0] == "--sync-config" || args[0] == "--print-config") {
		mode := args[0]
		showSecrets, _, ok := parsePrintConfigFlags(args[1:])
		if !ok {
			return 2
		}
		t3Settings := common.ReadJSONDict(common.T3SettingsPath(), false)
		explicitID := strings.TrimSpace(os.Getenv("CRUSH_T3_INSTANCE_ID"))
		env := common.ResolveRuntimeEnv(t3Settings, explicitID, []string{"acpRegistry_crush", "crush"}, "crush")
		extraEnv, patch := buildCrushPlan(env)
		configPath := resolveCrushConfigPath(env)

		if mode == "--sync-config" {
			changed := writeCrushConfig(configPath, patch)
			status := "Unchanged"
			if changed {
				status = "Synced"
			}
			fmt.Printf("%s Crush config at %s\n", status, configPath)
			return 0
		}

		previewEnv := extraEnv
		if !showSecrets {
			previewEnv = common.RedactEnvMap(extraEnv)
		}
		return printJSON(map[string]any{
			"config_path":  configPath,
			"config_patch": patch,
			"extra_env":    previewEnv,
		})
	}

	if !isUtilityCommand(args, crushUtilityCommands) {
		t3Settings := common.ReadJSONDict(common.T3SettingsPath(), false)
		explicitID := strings.TrimSpace(os.Getenv("CRUSH_T3_INSTANCE_ID"))
		env := common.ResolveRuntimeEnv(t3Settings, explicitID, []string{"acpRegistry_crush", "crush"}, "crush")
		extraEnv, patch := buildCrushPlan(env)
		applyExtraEnvIfUnset(extraEnv)
		if len(patch) > 0 && common.EnvBool(env, []string{"CRUSH_T3_WRITE_CONFIG"}, false) {
			writeCrushConfig(resolveCrushConfigPath(env), patch)
		}
	}

	home := common.UserHomeDir()
	realBin, err := common.FindRealBinary(common.DefaultRealBinarySpec("crush", "crush", "CRUSH_REAL_BIN", filepath.Join(home, "go", "bin")))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return common.ExecProcess(realBin, args)
}
