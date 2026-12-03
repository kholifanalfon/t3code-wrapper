package agents

import (
	"fmt"
	"os"
	"strings"

	"github.com/t3-wrapper/t3-wrapper/internal/common"
)

var openhandsKnownLiteLLMPrefixes = []string{
	"openai/", "anthropic/", "litellm_proxy/", "deepseek/", "openrouter/",
	"fireworks_ai/", "gemini/", "vertex_ai/", "bedrock/", "azure/",
	"ollama/", "groq/", "xai/",
}

var openhandsUtilityCommands = map[string]bool{
	"--version": true, "-v": true, "--help": true, "-h": true, "help": true,
}

func buildOpenHandsEnv(env map[string]string) (map[string]string, bool) {
	extraEnv := make(map[string]string)

	openaiBase := common.EnvFirst(env, "LLM_BASE_URL", "OPENHANDS_BASE_URL", "OPENHANDS_T3_BASE_URL", "OPENAI_BASE_URL", "CODEX_BASE_URL")
	anthropicBase := common.EnvFirst(env, "ANTHROPIC_BASE_URL")

	fireworksKey := common.EnvFirst(env, "FIREWORKS_API_KEY")
	llmKey := common.EnvFirst(env, "LLM_API_KEY", "OPENHANDS_API_KEY", "OPENHANDS_T3_API_KEY", "OPENAI_API_KEY", "CODEX_API_KEY")
	anthropicKey := common.EnvFirst(env, "ANTHROPIC_AUTH_TOKEN", "ANTHROPIC_API_KEY")
	model := common.EnvFirst(env, "LLM_MODEL", "OPENHANDS_MODEL", "OPENHANDS_T3_MODEL", "OPENAI_MODEL")

	useOpenAICompat := false
	switch {
	case openaiBase != "" || (fireworksKey != "" && anthropicBase == ""):
		raw := openaiBase
		if raw == "" {
			raw = "https://api.fireworks.ai/inference/v1"
		}
		extraEnv["LLM_BASE_URL"] = common.NormalizeV1BaseURL(raw)
		resolvedKey := llmKey
		if resolvedKey == "" {
			resolvedKey = fireworksKey
		}
		if resolvedKey == "" {
			resolvedKey = anthropicKey
		}
		if resolvedKey != "" {
			extraEnv["LLM_API_KEY"] = resolvedKey
		}
		useOpenAICompat = true
	case anthropicBase != "":
		extraEnv["LLM_BASE_URL"] = strings.TrimRight(strings.TrimSpace(anthropicBase), "/")
		resolvedKey := llmKey
		if resolvedKey == "" {
			resolvedKey = anthropicKey
		}
		if resolvedKey == "" {
			resolvedKey = fireworksKey
		}
		if resolvedKey != "" {
			extraEnv["LLM_API_KEY"] = resolvedKey
		}
	default:
		resolvedKey := llmKey
		if resolvedKey == "" {
			resolvedKey = anthropicKey
		}
		if resolvedKey != "" {
			extraEnv["LLM_API_KEY"] = resolvedKey
		}
	}

	if model != "" {
		hasPrefix := false
		for _, kp := range openhandsKnownLiteLLMPrefixes {
			if strings.HasPrefix(model, kp) {
				hasPrefix = true
				break
			}
		}
		switch {
		case useOpenAICompat && !hasPrefix:
			extraEnv["LLM_MODEL"] = "openai/" + model
		case anthropicBase != "" && !useOpenAICompat && !hasPrefix:
			extraEnv["LLM_MODEL"] = "anthropic/" + model
		default:
			extraEnv["LLM_MODEL"] = model
		}
	}

	shouldOverrideEnvs := extraEnv["LLM_BASE_URL"] != "" || extraEnv["LLM_API_KEY"] != "" || extraEnv["LLM_MODEL"] != ""
	if shouldOverrideEnvs && !common.EnvBool(env, []string{"OPENHANDS_T3_OVERRIDE_ENVS"}, true) {
		shouldOverrideEnvs = false
	}
	return extraEnv, shouldOverrideEnvs
}

func runOpenHands(args []string) int {
	if len(args) > 0 && (args[0] == "--print-config" || args[0] == "--sync-config") {
		showSecrets, _, ok := parsePrintConfigFlags(args[1:])
		if !ok {
			return 2
		}
		t3Settings := common.ReadJSONDict(common.T3SettingsPath(), false)
		explicitID := strings.TrimSpace(os.Getenv("OPENHANDS_T3_INSTANCE_ID"))
		env := common.ResolveRuntimeEnv(t3Settings, explicitID, []string{"acpRegistry_openhands", "openhands"}, "openhands")
		extraEnv, shouldOverride := buildOpenHandsEnv(env)
		preview := extraEnv
		if !showSecrets {
			preview = common.RedactEnvMap(extraEnv)
		}
		injectFlags := []string{}
		if shouldOverride {
			injectFlags = []string{"--override-with-envs"}
		}
		return printJSON(map[string]any{
			"extra_env":    preview,
			"inject_flags": injectFlags,
		})
	}

	finalArgs := append([]string(nil), args...)
	if !isUtilityCommand(args, openhandsUtilityCommands) {
		t3Settings := common.ReadJSONDict(common.T3SettingsPath(), false)
		explicitID := strings.TrimSpace(os.Getenv("OPENHANDS_T3_INSTANCE_ID"))
		env := common.ResolveRuntimeEnv(t3Settings, explicitID, []string{"acpRegistry_openhands", "openhands"}, "openhands")
		extraEnv, shouldOverride := buildOpenHandsEnv(env)
		applyExtraEnvIfUnset(extraEnv)
		if shouldOverride && !containsArg(finalArgs, "--override-with-envs") {
			finalArgs = append([]string{"--override-with-envs"}, finalArgs...)
		}
	}

	realBin, err := common.FindRealBinary(common.DefaultRealBinarySpec("openhands", "openhands", "OPENHANDS_REAL_BIN"))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return common.ExecProcess(realBin, finalArgs)
}
