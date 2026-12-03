package agents

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/t3-wrapper/t3-wrapper/internal/common"
)

var dshUtilityCommands = map[string]bool{
	"--version": true, "-v": true, "--help": true, "-h": true, "help": true, "update": true,
}

func resolveDshRuntimeEnv(t3Settings map[string]any) map[string]string {
	explicitID := strings.TrimSpace(os.Getenv("DSH_T3_INSTANCE_ID"))
	return common.ResolveRuntimeEnv(t3Settings, explicitID, []string{"acpRegistry_dsh", "dsh"}, "dsh")
}

func buildDshEnv(env map[string]string) map[string]string {
	extraEnv := make(map[string]string)
	for _, pt := range []string{"DSH_HOME", "ZAI_API_KEY", "ZAI_CODING_CN_API_KEY"} {
		if env[pt] != "" && os.Getenv(pt) == "" {
			extraEnv[pt] = env[pt]
		}
	}

	baseURL := common.EnvFirst(env, "DEEPSEEK_BASE_URL", "DSH_BASE_URL", "DSH_T3_BASE_URL", "OPENAI_BASE_URL")
	apiKey := common.EnvFirst(env, "DEEPSEEK_API_KEY", "DSH_API_KEY", "DSH_T3_API_KEY", "OPENAI_API_KEY", "FIREWORKS_API_KEY")
	model := common.EnvFirst(env, "DSH_MODEL", "DEEPSEEK_MODEL", "DSH_T3_MODEL", "OPENAI_MODEL")

	if baseURL != "" {
		extraEnv["DEEPSEEK_BASE_URL"] = common.NormalizeV1BaseURL(baseURL)
	} else if common.EnvFirst(env, "FIREWORKS_API_KEY") != "" && apiKey == "" {
		extraEnv["DEEPSEEK_BASE_URL"] = "https://api.fireworks.ai/inference/v1"
	}

	if apiKey != "" {
		extraEnv["DEEPSEEK_API_KEY"] = apiKey
	}
	if model != "" {
		extraEnv["DSH_MODEL"] = model
		extraEnv["DEEPSEEK_MODEL"] = model
	}
	return extraEnv
}

func runDsh(args []string) int {
	if len(args) > 0 && (args[0] == "--print-config" || args[0] == "--sync-config") {
		mode := args[0]
		showSecrets, _, ok := parsePrintConfigFlags(args[1:])
		if !ok {
			return 2
		}
		t3Settings := common.ReadJSONDict(common.T3SettingsPath(), false)
		env := resolveDshRuntimeEnv(t3Settings)
		extraEnv := buildDshEnv(env)
		dshHome := common.EnvFirst(env, "DSH_HOME")
		if dshHome == "" {
			dshHome = filepath.Join(common.UserHomeDir(), ".dsh")
		} else {
			dshHome = common.ExpandUser(dshHome)
		}

		if mode == "--sync-config" {
			var yamlLines []string
			if v := extraEnv["DEEPSEEK_BASE_URL"]; v != "" {
				yamlLines = append(yamlLines, "baseUrl: "+yamlQuote(v))
			}
			if extraEnv["DEEPSEEK_API_KEY"] != "" {
				yamlLines = append(yamlLines, `apiKeyEnv: "DEEPSEEK_API_KEY"`)
			}
			if v := extraEnv["DSH_MODEL"]; v != "" {
				yamlLines = append(yamlLines, "model: "+yamlQuote(v))
			}
			settingsPath := filepath.Join(dshHome, "settings.yaml")
			if len(yamlLines) > 0 {
				_ = common.AtomicWriteText(settingsPath, strings.Join(yamlLines, "\n")+"\n", 0o600)
				fmt.Printf("Synced dsh settings at %s\n", settingsPath)
			} else {
				fmt.Println("No custom dsh settings to write.")
			}
			return 0
		}

		preview := extraEnv
		if !showSecrets {
			preview = common.RedactEnvMap(extraEnv)
		}
		return printJSON(map[string]any{
			"dsh_home":  dshHome,
			"extra_env": preview,
		})
	}

	if !isUtilityCommand(args, dshUtilityCommands) {
		t3Settings := common.ReadJSONDict(common.T3SettingsPath(), false)
		env := resolveDshRuntimeEnv(t3Settings)
		extraEnv := buildDshEnv(env)
		applyExtraEnvIfUnset(extraEnv)
	}

	home := common.UserHomeDir()
	realBin, err := common.FindRealBinary(common.DefaultRealBinarySpec("dsh", "dsh", "DSH_REAL_BIN", filepath.Join(home, ".npm-global", "bin")))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return common.ExecProcess(realBin, args)
}
