package agents

import (
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/t3-wrapper/t3-wrapper/internal/common"
)

var gooseUtilityCommands = map[string]bool{
	"--version": true, "-V": true, "-v": true, "--help": true, "-h": true,
	"help": true, "info": true, "configure": true, "update": true,
}

// SplitOpenAIHostAndPath splits an OpenAI base URL into origin host and base_path for Goose.
func SplitOpenAIHostAndPath(baseURL string) (string, string) {
	clean := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if clean == "" {
		return "", ""
	}
	parsed, err := url.Parse(clean)
	host := clean
	path := ""
	if err == nil && parsed.Scheme != "" && parsed.Host != "" {
		host = parsed.Scheme + "://" + parsed.Host
		path = strings.Trim(parsed.Path, "/")
	}
	if path == "" {
		return host, "v1/chat/completions"
	}
	if strings.HasSuffix(path, "chat/completions") {
		return host, path
	}
	if strings.HasSuffix(path, "v1") {
		return host, path + "/chat/completions"
	}
	return host, path + "/v1/chat/completions"
}

func buildGooseEnv(env map[string]string) map[string]string {
	extraEnv := make(map[string]string)
	for _, pt := range []string{
		"GOOSE_TEMPERATURE", "GOOSE_MAX_TOKENS", "GOOSE_CONTEXT_LIMIT",
		"GOOSE_PROVIDER__TYPE", "GOOSE_PROVIDER__HOST", "GOOSE_PROVIDER__API_KEY",
		"OPENAI_HOST", "OPENAI_BASE_PATH", "ANTHROPIC_HOST",
	} {
		if env[pt] != "" && os.Getenv(pt) == "" {
			extraEnv[pt] = env[pt]
		}
	}

	provider := common.EnvFirst(env, "GOOSE_PROVIDER", "GOOSE_T3_PROVIDER")
	model := common.EnvFirst(env, "GOOSE_MODEL", "GOOSE_T3_MODEL", "OPENAI_MODEL")
	openaiBase := common.EnvFirst(env, "GOOSE_BASE_URL", "GOOSE_T3_BASE_URL", "OPENAI_BASE_URL", "CODEX_BASE_URL")
	anthropicBase := common.EnvFirst(env, "ANTHROPIC_BASE_URL")

	fireworksKey := common.EnvFirst(env, "FIREWORKS_API_KEY")
	openaiKey := common.EnvFirst(env, "GOOSE_API_KEY", "GOOSE_T3_API_KEY", "OPENAI_API_KEY", "CODEX_API_KEY")
	anthropicKey := common.EnvFirst(env, "ANTHROPIC_AUTH_TOKEN", "ANTHROPIC_API_KEY")

	switch {
	case openaiBase != "" || (fireworksKey != "" && anthropicBase == ""):
		resolvedBase := openaiBase
		if resolvedBase == "" {
			resolvedBase = "https://api.fireworks.ai/inference/v1"
		}
		host, basePath := SplitOpenAIHostAndPath(resolvedBase)
		key := openaiKey
		if key == "" {
			key = fireworksKey
		}
		if key == "" {
			key = anthropicKey
		}
		if provider == "" {
			provider = "openai"
		}
		if host != "" && env["OPENAI_HOST"] == "" {
			extraEnv["OPENAI_HOST"] = host
		}
		if basePath != "" && env["OPENAI_BASE_PATH"] == "" {
			extraEnv["OPENAI_BASE_PATH"] = basePath
		}
		if key != "" {
			extraEnv["OPENAI_API_KEY"] = key
		}
	case anthropicBase != "":
		trimmed := strings.TrimRight(strings.TrimSpace(anthropicBase), "/")
		host := trimmed
		if parsed, err := url.Parse(trimmed); err == nil && parsed.Scheme != "" && parsed.Host != "" {
			host = parsed.Scheme + "://" + parsed.Host
		}
		key := anthropicKey
		if key == "" {
			key = openaiKey
		}
		if key == "" {
			key = fireworksKey
		}
		if provider == "" {
			provider = "anthropic"
		}
		if host != "" && env["ANTHROPIC_HOST"] == "" {
			extraEnv["ANTHROPIC_HOST"] = host
		}
		if key != "" {
			extraEnv["ANTHROPIC_API_KEY"] = key
		}
	default:
		if openaiKey != "" && os.Getenv("OPENAI_API_KEY") == "" {
			extraEnv["OPENAI_API_KEY"] = openaiKey
		}
		if anthropicKey != "" && os.Getenv("ANTHROPIC_API_KEY") == "" {
			extraEnv["ANTHROPIC_API_KEY"] = anthropicKey
		}
	}

	if provider != "" {
		extraEnv["GOOSE_PROVIDER"] = provider
	}
	if model != "" {
		extraEnv["GOOSE_MODEL"] = model
	}
	return extraEnv
}

func runGoose(args []string) int {
	if len(args) > 0 && (args[0] == "--print-config" || args[0] == "--sync-config") {
		showSecrets, _, ok := parsePrintConfigFlags(args[1:])
		if !ok {
			return 2
		}
		t3Settings := common.ReadJSONDict(common.T3SettingsPath(), false)
		explicitID := strings.TrimSpace(os.Getenv("GOOSE_T3_INSTANCE_ID"))
		env := common.ResolveRuntimeEnv(t3Settings, explicitID, []string{"acpRegistry_goose", "goose"}, "goose")
		extraEnv := buildGooseEnv(env)
		preview := extraEnv
		if !showSecrets {
			preview = common.RedactEnvMap(extraEnv)
		}
		return printJSON(map[string]any{"extra_env": preview})
	}

	if !isUtilityCommand(args, gooseUtilityCommands) {
		t3Settings := common.ReadJSONDict(common.T3SettingsPath(), false)
		explicitID := strings.TrimSpace(os.Getenv("GOOSE_T3_INSTANCE_ID"))
		env := common.ResolveRuntimeEnv(t3Settings, explicitID, []string{"acpRegistry_goose", "goose"}, "goose")
		extraEnv := buildGooseEnv(env)
		applyExtraEnvIfUnset(extraEnv)
	}

	realBin, err := common.FindRealBinary(common.DefaultRealBinarySpec("goose", "goose", "GOOSE_REAL_BIN"))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return common.ExecProcess(realBin, args)
}
