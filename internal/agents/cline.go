package agents

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/t3-wrapper/t3-wrapper/internal/common"
)

var clineUtilityCommands = map[string]bool{
	"--version": true, "-v": true, "--help": true, "-h": true,
	"help": true, "version": true, "auth": true, "config": true,
	"doctor": true, "update": true,
}

func buildClineEnv(env map[string]string) (map[string]string, map[string]string) {
	extraEnv := make(map[string]string)
	for _, pk := range []string{
		"CLINE_DIR", "CLINE_DATA_DIR", "CLINE_MCP_SETTINGS_PATH", "CLINE_SANDBOX",
		"DEEPSEEK_API_KEY", "OPENROUTER_API_KEY", "GEMINI_API_KEY", "AI_GATEWAY_API_KEY", "V0_API_KEY",
	} {
		if env[pk] != "" && os.Getenv(pk) == "" {
			extraEnv[pk] = env[pk]
		}
	}

	providerHint := strings.ToLower(common.EnvFirst(env, "CLINE_PROVIDER", "CLINE_T3_PROVIDER"))
	openaiBase := common.EnvFirst(env, "CLINE_BASE_URL", "CLINE_T3_BASE_URL", "OPENAI_BASE_URL", "CODEX_BASE_URL")
	anthropicBase := common.EnvFirst(env, "ANTHROPIC_BASE_URL")

	clineKey := common.EnvFirst(env, "CLINE_API_KEY")
	fireworksKey := common.EnvFirst(env, "FIREWORKS_API_KEY")
	openaiKey := common.EnvFirst(env, "OPENAI_API_KEY", "CODEX_API_KEY")
	anthropicKey := common.EnvFirst(env, "ANTHROPIC_AUTH_TOKEN", "ANTHROPIC_API_KEY")
	deepseekKey := common.EnvFirst(env, "DEEPSEEK_API_KEY")
	openrouterKey := common.EnvFirst(env, "OPENROUTER_API_KEY")
	model := common.EnvFirst(env, "CLINE_MODEL", "CLINE_T3_MODEL", "OPENAI_MODEL")

	var authSummary map[string]string
	switch {
	case openaiBase != "" || (fireworksKey != "" && anthropicBase == ""):
		raw := openaiBase
		if raw == "" {
			raw = "https://api.fireworks.ai/inference/v1"
		}
		resolvedBase := common.NormalizeV1BaseURL(raw)
		resolvedKey := clineKey
		if resolvedKey == "" {
			resolvedKey = fireworksKey
		}
		if resolvedKey == "" {
			resolvedKey = openaiKey
		}
		if resolvedKey == "" {
			resolvedKey = anthropicKey
		}
		resolvedProvider := providerHint
		if resolvedProvider == "" {
			resolvedProvider = "openai"
		}
		extraEnv["OPENAI_BASE_URL"] = resolvedBase
		extraEnv["CLINE_PROVIDER"] = resolvedProvider
		if resolvedKey != "" {
			extraEnv["OPENAI_API_KEY"] = resolvedKey
			extraEnv["CLINE_API_KEY"] = resolvedKey
		}
		authSummary = map[string]string{"provider": resolvedProvider, "base_url": resolvedBase, "api_key": resolvedKey}
	case anthropicBase != "":
		resolvedBase := strings.TrimRight(strings.TrimSpace(anthropicBase), "/")
		resolvedKey := clineKey
		if resolvedKey == "" {
			resolvedKey = anthropicKey
		}
		if resolvedKey == "" {
			resolvedKey = fireworksKey
		}
		if resolvedKey == "" {
			resolvedKey = openaiKey
		}
		resolvedProvider := providerHint
		if resolvedProvider == "" {
			resolvedProvider = "anthropic"
		}
		extraEnv["ANTHROPIC_BASE_URL"] = resolvedBase
		extraEnv["CLINE_PROVIDER"] = resolvedProvider
		if resolvedKey != "" {
			extraEnv["ANTHROPIC_API_KEY"] = resolvedKey
			extraEnv["CLINE_API_KEY"] = resolvedKey
		}
		authSummary = map[string]string{"provider": resolvedProvider, "base_url": resolvedBase, "api_key": resolvedKey}
	default:
		resolvedProvider := providerHint
		if resolvedProvider == "" {
			switch {
			case openrouterKey != "":
				resolvedProvider = "openrouter"
			case deepseekKey != "":
				resolvedProvider = "deepseek"
			case anthropicKey != "":
				resolvedProvider = "anthropic"
			case openaiKey != "":
				resolvedProvider = "openai"
			}
		}
		resolvedKey := clineKey
		if resolvedKey == "" {
			resolvedKey = openaiKey
		}
		if resolvedKey == "" {
			resolvedKey = anthropicKey
		}
		if resolvedKey == "" {
			resolvedKey = deepseekKey
		}
		if resolvedKey == "" {
			resolvedKey = openrouterKey
		}
		if resolvedProvider != "" {
			extraEnv["CLINE_PROVIDER"] = resolvedProvider
		}
		if resolvedKey != "" {
			extraEnv["CLINE_API_KEY"] = resolvedKey
		}
		authSummary = map[string]string{"provider": resolvedProvider, "base_url": "", "api_key": resolvedKey}
	}

	if model != "" {
		extraEnv["CLINE_MODEL"] = model
		authSummary["model"] = model
	}
	return extraEnv, authSummary
}

func clineSpec() common.RealBinarySpec {
	home := common.UserHomeDir()
	return common.DefaultRealBinarySpec("cline", "cline", "CLINE_REAL_BIN", filepath.Join(home, ".cline", "bin"), filepath.Join(home, ".npm-global", "bin"))
}

func runCline(args []string) int {
	if len(args) > 0 && (args[0] == "--sync-config" || args[0] == "--print-config") {
		mode := args[0]
		showSecrets, _, ok := parsePrintConfigFlags(args[1:])
		if !ok {
			return 2
		}
		t3Settings := common.ReadJSONDict(common.T3SettingsPath(), false)
		explicitID := strings.TrimSpace(os.Getenv("CLINE_T3_INSTANCE_ID"))
		env := common.ResolveRuntimeEnv(t3Settings, explicitID, []string{"acpRegistry_cline", "cline"}, "cline")
		extraEnv, authSummary := buildClineEnv(env)

		if mode == "--sync-config" {
			realBin, err := common.FindRealBinary(clineSpec())
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				return 1
			}
			cmdArgs := []string{"auth"}
			if authSummary["provider"] != "" {
				cmdArgs = append(cmdArgs, "-p", authSummary["provider"])
			}
			if authSummary["api_key"] != "" {
				cmdArgs = append(cmdArgs, "-k", authSummary["api_key"])
			}
			if authSummary["model"] != "" {
				cmdArgs = append(cmdArgs, "-m", authSummary["model"])
			}
			if authSummary["base_url"] != "" {
				cmdArgs = append(cmdArgs, "-b", authSummary["base_url"])
			}
			return common.RunSubprocess(realBin, cmdArgs, extraEnv)
		}

		previewEnv := extraEnv
		previewAuth := authSummary
		if !showSecrets {
			previewEnv = common.RedactEnvMap(extraEnv)
			previewAuth = make(map[string]string, len(authSummary))
			for k, v := range authSummary {
				if k == "api_key" && v != "" {
					previewAuth[k] = "***"
				} else {
					previewAuth[k] = v
				}
			}
		}
		return printJSON(map[string]any{
			"auth_summary": previewAuth,
			"extra_env":    previewEnv,
		})
	}

	if !isUtilityCommand(args, clineUtilityCommands) {
		t3Settings := common.ReadJSONDict(common.T3SettingsPath(), false)
		explicitID := strings.TrimSpace(os.Getenv("CLINE_T3_INSTANCE_ID"))
		env := common.ResolveRuntimeEnv(t3Settings, explicitID, []string{"acpRegistry_cline", "cline"}, "cline")
		extraEnv, _ := buildClineEnv(env)
		applyExtraEnvIfUnset(extraEnv)
	}

	realBin, err := common.FindRealBinary(clineSpec())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return common.ExecProcess(realBin, args)
}
