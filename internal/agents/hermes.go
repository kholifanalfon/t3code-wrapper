package agents

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/t3-wrapper/t3-wrapper/internal/common"
)

var hermesUtilityCommands = map[string]bool{
	"--version": true, "-v": true, "--help": true, "-h": true,
	"help": true, "version": true, "doctor": true, "status": true, "update": true,
}

func resolveHermesRuntimeEnv(t3Settings map[string]any) map[string]string {
	hermesHome := strings.TrimSpace(os.Getenv("HERMES_HOME"))
	if hermesHome == "" {
		hermesHome = filepath.Join(common.UserHomeDir(), ".hermes")
	} else {
		hermesHome = common.ExpandUser(hermesHome)
	}
	nativeEnv := common.ParseEnvFile(filepath.Join(hermesHome, ".env"))
	explicitID := strings.TrimSpace(os.Getenv("HERMES_T3_INSTANCE_ID"))
	return common.ResolveRuntimeEnv(t3Settings, explicitID, []string{"acpRegistry_hermes", "hermes-agent", "hermes"}, "hermes", nativeEnv)
}

func buildHermesEnv(env map[string]string) map[string]string {
	extraEnv := make(map[string]string)

	openaiBase := common.EnvFirst(env, "HERMES_BASE_URL", "HERMES_T3_BASE_URL", "OPENAI_BASE_URL", "CODEX_BASE_URL")
	fireworksKey := common.EnvFirst(env, "FIREWORKS_API_KEY")
	openaiKey := common.EnvFirst(env, "HERMES_API_KEY", "HERMES_T3_API_KEY", "OPENAI_API_KEY", "CODEX_API_KEY")
	openrouterKey := common.EnvFirst(env, "OPENROUTER_API_KEY")
	model := common.EnvFirst(env, "HERMES_MODEL", "HERMES_T3_MODEL", "OPENAI_MODEL", "LLM_MODEL")

	if openaiBase != "" || fireworksKey != "" {
		raw := openaiBase
		if raw == "" {
			raw = "https://api.fireworks.ai/inference/v1"
		}
		extraEnv["OPENAI_BASE_URL"] = common.NormalizeV1BaseURL(raw)
		resolvedKey := openaiKey
		if resolvedKey == "" {
			resolvedKey = fireworksKey
		}
		if resolvedKey != "" {
			extraEnv["OPENAI_API_KEY"] = resolvedKey
		}
	} else if openaiKey != "" {
		extraEnv["OPENAI_API_KEY"] = openaiKey
	}

	if openrouterKey != "" {
		extraEnv["OPENROUTER_API_KEY"] = openrouterKey
	}
	if model != "" {
		extraEnv["HERMES_MODEL"] = model
		extraEnv["OPENAI_MODEL"] = model
		extraEnv["LLM_MODEL"] = model
	}
	if env["HERMES_HOME"] != "" && os.Getenv("HERMES_HOME") == "" {
		extraEnv["HERMES_HOME"] = env["HERMES_HOME"]
	}
	return extraEnv
}

func syncHermesEnvFile(envPath string, updates map[string]string) bool {
	merged := common.ParseEnvFile(envPath)
	for k, v := range updates {
		if v != "" {
			merged[k] = v
		}
	}
	keys := make([]string, 0, len(merged))
	for k := range merged {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	lines := make([]string, 0, len(keys))
	for _, k := range keys {
		lines = append(lines, fmt.Sprintf(`%s="%s"`, k, merged[k]))
	}
	rendered := ""
	if len(lines) > 0 {
		rendered = strings.Join(lines, "\n") + "\n"
	}
	if existing, err := os.ReadFile(envPath); err == nil && string(existing) == rendered {
		return false
	}
	_ = common.AtomicWriteText(envPath, rendered, 0o600)
	return true
}

func runHermes(args []string) int {
	if len(args) > 0 && (args[0] == "--sync-config" || args[0] == "--print-config") {
		mode := args[0]
		showSecrets, _, ok := parsePrintConfigFlags(args[1:])
		if !ok {
			return 2
		}
		t3Settings := common.ReadJSONDict(common.T3SettingsPath(), false)
		env := resolveHermesRuntimeEnv(t3Settings)
		extraEnv := buildHermesEnv(env)
		hermesHome := common.EnvFirst(env, "HERMES_HOME")
		if hermesHome == "" {
			hermesHome = filepath.Join(common.UserHomeDir(), ".hermes")
		} else {
			hermesHome = common.ExpandUser(hermesHome)
		}
		envFile := filepath.Join(hermesHome, ".env")

		if mode == "--sync-config" {
			changed := syncHermesEnvFile(envFile, extraEnv)
			status := "Unchanged"
			if changed {
				status = "Synced"
			}
			fmt.Printf("%s Hermes env at %s\n", status, envFile)
			return 0
		}

		preview := extraEnv
		if !showSecrets {
			preview = common.RedactEnvMap(extraEnv)
		}
		return printJSON(map[string]any{
			"env_file":  envFile,
			"extra_env": preview,
		})
	}

	if !isUtilityCommand(args, hermesUtilityCommands) {
		t3Settings := common.ReadJSONDict(common.T3SettingsPath(), false)
		env := resolveHermesRuntimeEnv(t3Settings)
		extraEnv := buildHermesEnv(env)
		applyExtraEnvIfUnset(extraEnv)
	}

	home := common.UserHomeDir()
	realBin, err := common.FindRealBinary(common.DefaultRealBinarySpec("hermes", "hermes", "HERMES_REAL_BIN", filepath.Join(home, ".hermes", "bin")))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return common.ExecProcess(realBin, args)
}
