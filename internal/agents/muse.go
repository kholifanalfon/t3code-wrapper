package agents

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/t3-wrapper/t3-wrapper/internal/common"
)

var museUtilityCommands = map[string]bool{
	"--version": true, "-v": true, "--help": true, "-h": true,
	"help": true, "auth": true, "login": true, "logout": true,
	"doctor": true, "update": true, "upgrade": true,
}

func resolveMuseConfigDir(env map[string]string) string {
	if explicit := common.EnvFirst(env, "MUSE_CONFIG_DIR"); explicit != "" {
		return common.ResolvePath(explicit)
	}
	if xdg := common.EnvFirst(env, "XDG_CONFIG_HOME"); xdg != "" {
		return common.ResolvePath(filepath.Join(common.ExpandUser(xdg), "muse"))
	}
	return common.ResolvePath(filepath.Join(common.UserHomeDir(), ".config", "muse"))
}

func buildMusePlan(env map[string]string, existingCfg map[string]any) (map[string]any, map[string]string) {
	rawBase := common.EnvFirst(env, "MUSE_BASE_URL", "MUSE_T3_BASE_URL", "OPENAI_BASE_URL", "CODEX_BASE_URL")
	baseURL := ""
	if rawBase != "" {
		baseURL = common.NormalizeV1BaseURL(rawBase)
	}
	apiKey := common.EnvFirst(env, "META_API_KEY", "MUSE_API_KEY", "MUSE_T3_API_KEY", "OPENAI_API_KEY", "FIREWORKS_API_KEY", "CODEX_API_KEY")
	model := common.EnvFirst(env, "MUSE_MODEL", "MUSE_T3_MODEL", "OPENAI_MODEL")
	provider := common.EnvFirst(env, "MUSE_PROVIDER", "MUSE_T3_PROVIDER")

	extraEnv := make(map[string]string)
	if apiKey != "" && os.Getenv("META_API_KEY") == "" {
		extraEnv["META_API_KEY"] = apiKey
	}
	for _, pk := range []string{"MUSE_AUTH_PATH", "MUSE_TRANSPORT_TRACE", "MUSE_SHELL_DROP_META_API_KEY", "XDG_CONFIG_HOME"} {
		if val := strings.TrimSpace(env[pk]); val != "" && os.Getenv(pk) == "" {
			extraEnv[pk] = val
		}
	}

	patch := make(map[string]any)
	if baseURL != "" || model != "" || provider != "" {
		sv := existingCfg["schema_version"]
		if sv == nil {
			sv = 1
		}
		patch["schema_version"] = sv
		if provider != "" {
			patch["provider"] = provider
		} else if _, exists := existingCfg["provider"]; !exists {
			patch["provider"] = "meta"
		}
		if model != "" {
			patch["model"] = model
		}
		if baseURL != "" {
			authType := common.EnvFirst(env, "MUSE_T3_AUTH_TYPE")
			if authType == "" {
				authType = "bearer"
			}
			patch["endpoint_transport"] = map[string]any{
				"base_url": baseURL,
				"auth":     authType,
			}
		}
	}
	return patch, extraEnv
}

func writeMuseSettings(settingsPath string, patch map[string]any) bool {
	if len(patch) == 0 {
		return false
	}
	existing := common.ReadJSONDict(settingsPath, false)
	merged := common.DeepMergeDicts(existing, patch)
	changed, _ := common.AtomicWriteJSON(settingsPath, merged, 0o600, false, false)
	return changed
}

func runMuse(args []string) int {
	if len(args) > 0 && (args[0] == "--sync-config" || args[0] == "--print-config") {
		mode := args[0]
		showSecrets, _, ok := parsePrintConfigFlags(args[1:])
		if !ok {
			return 2
		}
		t3Settings := common.ReadJSONDict(common.T3SettingsPath(), false)
		explicitID := strings.TrimSpace(os.Getenv("MUSE_T3_INSTANCE_ID"))
		env := common.ResolveRuntimeEnv(t3Settings, explicitID, []string{"acpRegistry_muse", "muse-code", "muse"}, "muse")
		settingsPath := filepath.Join(resolveMuseConfigDir(env), "settings.json")
		existingCfg := common.ReadJSONDict(settingsPath, false)
		patch, extraEnv := buildMusePlan(env, existingCfg)

		if mode == "--sync-config" {
			changed := writeMuseSettings(settingsPath, patch)
			status := "Unchanged"
			if changed {
				status = "Updated"
			}
			fmt.Printf("%s Muse settings at %s\n", status, settingsPath)
			return 0
		}

		previewPatch := any(patch)
		previewEnv := extraEnv
		if !showSecrets {
			previewPatch = common.RedactSecrets(patch)
			previewEnv = common.RedactEnvMap(extraEnv)
		}
		return printJSON(map[string]any{
			"settings_path":  settingsPath,
			"settings_patch": previewPatch,
			"extra_env":      previewEnv,
		})
	}

	if !isUtilityCommand(args, museUtilityCommands) {
		t3Settings := common.ReadJSONDict(common.T3SettingsPath(), false)
		explicitID := strings.TrimSpace(os.Getenv("MUSE_T3_INSTANCE_ID"))
		env := common.ResolveRuntimeEnv(t3Settings, explicitID, []string{"acpRegistry_muse", "muse-code", "muse"}, "muse")
		settingsPath := filepath.Join(resolveMuseConfigDir(env), "settings.json")
		existingCfg := common.ReadJSONDict(settingsPath, false)
		patch, extraEnv := buildMusePlan(env, existingCfg)
		applyExtraEnvIfUnset(extraEnv)
		if len(patch) > 0 && common.EnvBool(env, []string{"MUSE_T3_WRITE_CONFIG"}, true) {
			writeMuseSettings(settingsPath, patch)
		}
	}

	home := common.UserHomeDir()
	realBin, err := common.FindRealBinary(common.DefaultRealBinarySpec("muse", "muse", "MUSE_REAL_BIN", filepath.Join(home, ".muse", "bin")))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return common.ExecProcess(realBin, args)
}
