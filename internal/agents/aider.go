package agents

import (
	"fmt"
	"os"
	"strings"

	"github.com/t3-wrapper/t3-wrapper/internal/common"
)

var aiderKnownLiteLLMPrefixes = []string{
	"openai/", "anthropic/", "deepseek/", "openrouter/", "fireworks_ai/",
	"gemini/", "vertex_ai/", "bedrock/", "azure/", "ollama/",
	"groq/", "xai/", "mistral/",
}

var aiderUtilityCommands = map[string]bool{
	"--version": true, "-v": true, "--help": true, "-h": true,
	"--list-models": true, "--models": true,
}

// PrefixModel adds prefix unless model already starts with a known LiteLLM provider prefix.
func PrefixModel(model string, prefix string, knownPrefixes []string) string {
	m := strings.TrimSpace(model)
	if m == "" {
		return ""
	}
	for _, kp := range knownPrefixes {
		if strings.HasPrefix(m, kp) {
			return m
		}
	}
	return prefix + m
}

func buildAiderEnv(env map[string]string) map[string]string {
	extraEnv := make(map[string]string)

	openaiBase := common.EnvFirst(env, "AIDER_OPENAI_API_BASE", "OPENAI_API_BASE", "AIDER_BASE_URL", "AIDER_T3_BASE_URL", "OPENAI_BASE_URL", "CODEX_BASE_URL")
	anthropicBase := common.EnvFirst(env, "ANTHROPIC_API_BASE", "ANTHROPIC_BASE_URL")

	fireworksKey := common.EnvFirst(env, "FIREWORKS_API_KEY")
	openaiKey := common.EnvFirst(env, "AIDER_OPENAI_API_KEY", "AIDER_API_KEY", "OPENAI_API_KEY", "CODEX_API_KEY")
	anthropicKey := common.EnvFirst(env, "ANTHROPIC_AUTH_TOKEN", "ANTHROPIC_API_KEY")

	model := common.EnvFirst(env, "AIDER_MODEL", "AIDER_T3_MODEL", "OPENAI_MODEL")
	weakModel := common.EnvFirst(env, "AIDER_WEAK_MODEL")
	editorModel := common.EnvFirst(env, "AIDER_EDITOR_MODEL")

	modelPrefix := ""
	switch {
	case openaiBase != "" || (fireworksKey != "" && anthropicBase == ""):
		raw := openaiBase
		if raw == "" {
			raw = "https://api.fireworks.ai/inference/v1"
		}
		resolvedBase := common.NormalizeV1BaseURL(raw)
		resolvedKey := openaiKey
		if resolvedKey == "" {
			resolvedKey = fireworksKey
		}
		if resolvedKey == "" {
			resolvedKey = anthropicKey
		}
		extraEnv["OPENAI_API_BASE"] = resolvedBase
		extraEnv["AIDER_OPENAI_API_BASE"] = resolvedBase
		if resolvedKey != "" {
			extraEnv["OPENAI_API_KEY"] = resolvedKey
			extraEnv["AIDER_OPENAI_API_KEY"] = resolvedKey
		}
		modelPrefix = "openai/"
	case anthropicBase != "":
		resolvedBase := strings.TrimRight(strings.TrimSpace(anthropicBase), "/")
		resolvedKey := anthropicKey
		if resolvedKey == "" {
			resolvedKey = openaiKey
		}
		if resolvedKey == "" {
			resolvedKey = fireworksKey
		}
		extraEnv["ANTHROPIC_API_BASE"] = resolvedBase
		if resolvedKey != "" {
			extraEnv["ANTHROPIC_API_KEY"] = resolvedKey
		}
		modelPrefix = "anthropic/"
	default:
		if openaiKey != "" {
			extraEnv["OPENAI_API_KEY"] = openaiKey
			extraEnv["AIDER_OPENAI_API_KEY"] = openaiKey
		}
		if anthropicKey != "" {
			extraEnv["ANTHROPIC_API_KEY"] = anthropicKey
		}
	}

	for _, pt := range []string{"DEEPSEEK_API_KEY", "OPENROUTER_API_KEY", "GEMINI_API_KEY", "FIREWORKS_API_KEY"} {
		if env[pt] != "" && os.Getenv(pt) == "" {
			extraEnv[pt] = env[pt]
		}
	}

	if model != "" {
		if modelPrefix != "" {
			extraEnv["AIDER_MODEL"] = PrefixModel(model, modelPrefix, aiderKnownLiteLLMPrefixes)
		} else {
			extraEnv["AIDER_MODEL"] = model
		}
	}
	if weakModel != "" {
		if modelPrefix != "" {
			extraEnv["AIDER_WEAK_MODEL"] = PrefixModel(weakModel, modelPrefix, aiderKnownLiteLLMPrefixes)
		} else {
			extraEnv["AIDER_WEAK_MODEL"] = weakModel
		}
	}
	if editorModel != "" {
		if modelPrefix != "" {
			extraEnv["AIDER_EDITOR_MODEL"] = PrefixModel(editorModel, modelPrefix, aiderKnownLiteLLMPrefixes)
		} else {
			extraEnv["AIDER_EDITOR_MODEL"] = editorModel
		}
	}
	return extraEnv
}

func runAider(args []string) int {
	if len(args) > 0 && (args[0] == "--print-config" || args[0] == "--sync-config") {
		showSecrets, _, ok := parsePrintConfigFlags(args[1:])
		if !ok {
			return 2
		}
		t3Settings := common.ReadJSONDict(common.T3SettingsPath(), false)
		explicitID := strings.TrimSpace(os.Getenv("AIDER_T3_INSTANCE_ID"))
		env := common.ResolveRuntimeEnv(t3Settings, explicitID, []string{"acpRegistry_aider", "aider"}, "aider")
		extraEnv := buildAiderEnv(env)
		preview := extraEnv
		if !showSecrets {
			preview = common.RedactEnvMap(extraEnv)
		}
		return printJSON(map[string]any{"extra_env": preview})
	}

	if !isUtilityCommand(args, aiderUtilityCommands) {
		t3Settings := common.ReadJSONDict(common.T3SettingsPath(), false)
		explicitID := strings.TrimSpace(os.Getenv("AIDER_T3_INSTANCE_ID"))
		env := common.ResolveRuntimeEnv(t3Settings, explicitID, []string{"acpRegistry_aider", "aider"}, "aider")
		extraEnv := buildAiderEnv(env)
		applyExtraEnvIfUnset(extraEnv)
	}

	realBin, err := common.FindRealBinary(common.DefaultRealBinarySpec("aider", "aider", "AIDER_REAL_BIN"))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return common.ExecProcess(realBin, args)
}
