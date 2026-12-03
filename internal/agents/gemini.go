package agents

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/t3-wrapper/t3-wrapper/internal/common"
)

var geminiUtilityCommands = map[string]bool{
	"--version": true, "-v": true, "--help": true, "-h": true, "help": true,
}

func resolveGeminiHome(env map[string]string) string {
	dir := ""
	if env != nil {
		dir = common.EnvFirst(env, "GEMINI_CLI_HOME")
	} else {
		dir = strings.TrimSpace(os.Getenv("GEMINI_CLI_HOME"))
	}
	if dir == "" {
		return filepath.Join(common.UserHomeDir(), ".gemini")
	}
	return common.ExpandUser(dir)
}

func resolveGeminiRuntimeEnv(t3Settings map[string]any) map[string]string {
	geminiHome := resolveGeminiHome(nil)
	nativeEnv := common.ParseEnvFile(filepath.Join(geminiHome, ".env"))
	explicitID := strings.TrimSpace(os.Getenv("GEMINI_T3_INSTANCE_ID"))
	return common.ResolveRuntimeEnv(t3Settings, explicitID, []string{"acpRegistry_gemini", "gemini-cli", "gemini"}, "gemini", nativeEnv)
}

// NormalizeGeminiBaseURL strips trailing slashes and /v1, /v1alpha, /v1beta suffixes.
func NormalizeGeminiBaseURL(baseURL string) string {
	clean := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if clean == "" {
		return ""
	}
	lower := strings.ToLower(clean)
	for _, suffix := range []string{"/v1beta", "/v1alpha", "/v1"} {
		if strings.HasSuffix(lower, suffix) {
			clean = strings.TrimRight(clean[:len(clean)-len(suffix)], "/")
			break
		}
	}
	return clean
}

func buildGeminiPlan(env map[string]string) (map[string]string, []string, map[string]any) {
	extraEnv := make(map[string]string)
	unsetVars := make([]string, 0)

	baseKeys := []string{"GOOGLE_GEMINI_BASE_URL", "GEMINI_BASE_URL", "GEMINI_T3_BASE_URL"}
	if common.EnvBool(env, []string{"GEMINI_T3_USE_OPENAI_BASE"}, false) {
		baseKeys = append(baseKeys, "OPENAI_BASE_URL")
	}
	rawBase := common.EnvFirst(env, baseKeys...)
	apiKey := common.EnvFirst(env, "GEMINI_API_KEY", "GEMINI_T3_API_KEY")
	model := common.EnvFirst(env, "GEMINI_MODEL", "GEMINI_T3_MODEL")

	if rawBase != "" {
		extraEnv["GOOGLE_GEMINI_BASE_URL"] = NormalizeGeminiBaseURL(rawBase)
	}
	if apiKey != "" {
		extraEnv["GEMINI_API_KEY"] = apiKey
		if !common.EnvBool(env, []string{"GOOGLE_GENAI_USE_VERTEXAI", "GEMINI_T3_KEEP_GOOGLE_API_KEY"}, false) {
			unsetVars = append(unsetVars, "GOOGLE_API_KEY")
		}
	}
	if model != "" {
		extraEnv["GEMINI_MODEL"] = model
	}

	patch := make(map[string]any)
	if apiKey != "" || rawBase != "" {
		patch["security"] = map[string]any{
			"auth": map[string]any{"selectedType": "gemini-api-key"},
		}
	}
	return extraEnv, unsetVars, patch
}

func writeGeminiSettings(settingsPath string, patch map[string]any) bool {
	if len(patch) == 0 {
		return false
	}
	existing := common.ReadJSONDict(settingsPath, false)
	merged := common.DeepMergeDicts(existing, patch)
	changed, _ := common.AtomicWriteJSON(settingsPath, merged, 0o600, false, false)
	return changed
}

func runGemini(args []string) int {
	if len(args) > 0 && (args[0] == "--sync-config" || args[0] == "--print-config") {
		mode := args[0]
		showSecrets, _, ok := parsePrintConfigFlags(args[1:])
		if !ok {
			return 2
		}
		t3Settings := common.ReadJSONDict(common.T3SettingsPath(), false)
		env := resolveGeminiRuntimeEnv(t3Settings)
		extraEnv, unsetVars, patch := buildGeminiPlan(env)
		settingsPath := filepath.Join(resolveGeminiHome(env), "settings.json")

		if mode == "--sync-config" {
			changed := writeGeminiSettings(settingsPath, patch)
			status := "Unchanged"
			if changed {
				status = "Synced"
			}
			fmt.Printf("%s Gemini settings at %s\n", status, settingsPath)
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
			"unset_env":      unsetVars,
		})
	}

	if !isUtilityCommand(args, geminiUtilityCommands) {
		t3Settings := common.ReadJSONDict(common.T3SettingsPath(), false)
		env := resolveGeminiRuntimeEnv(t3Settings)
		extraEnv, unsetVars, patch := buildGeminiPlan(env)
		for _, k := range unsetVars {
			_ = os.Unsetenv(k)
		}
		applyExtraEnvIfUnset(extraEnv)
		if len(patch) > 0 && common.EnvBool(env, []string{"GEMINI_T3_WRITE_CONFIG"}, false) {
			writeGeminiSettings(filepath.Join(resolveGeminiHome(env), "settings.json"), patch)
		}
	}

	home := common.UserHomeDir()
	realBin, err := common.FindRealBinary(common.DefaultRealBinarySpec("gemini", "gemini", "GEMINI_REAL_BIN", filepath.Join(home, ".npm-global", "bin")))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return common.ExecProcess(realBin, args)
}
