package agents

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/t3-wrapper/t3-wrapper/internal/common"
)

var zcodeUtilityCommands = map[string]bool{
	"--version": true, "-v": true, "--help": true, "-h": true, "help": true, "update": true,
}

func resolveZcodeRuntimeEnv(t3Settings map[string]any) map[string]string {
	explicitID := strings.TrimSpace(os.Getenv("ZCODE_T3_INSTANCE_ID"))
	return common.ResolveRuntimeEnv(t3Settings, explicitID, []string{"acpRegistry_zcode", "zcode"}, "zcode")
}

func buildZcodeEnv(env map[string]string) map[string]string {
	extraEnv := make(map[string]string)

	zaiKey := common.EnvFirst(env, "ZAI_API_KEY", "ZCODE_API_KEY", "BIGMODEL_API_KEY", "ZCODE_T3_API_KEY")
	if zaiKey != "" {
		if os.Getenv("ZAI_API_KEY") == "" {
			extraEnv["ZAI_API_KEY"] = zaiKey
		}
		if env["BIGMODEL_API_KEY"] != "" && os.Getenv("BIGMODEL_API_KEY") == "" {
			extraEnv["BIGMODEL_API_KEY"] = env["BIGMODEL_API_KEY"]
		}
		if env["ZCODE_API_KEY"] != "" && os.Getenv("ZCODE_API_KEY") == "" {
			extraEnv["ZCODE_API_KEY"] = env["ZCODE_API_KEY"]
		}
	}

	anthBase := common.EnvFirst(env, "ANTHROPIC_BASE_URL")
	anthKey := common.EnvFirst(env, "ANTHROPIC_AUTH_TOKEN", "ANTHROPIC_API_KEY")
	if anthBase != "" {
		extraEnv["ANTHROPIC_BASE_URL"] = strings.TrimRight(strings.TrimSpace(anthBase), "/")
	}
	if anthKey != "" {
		extraEnv["ANTHROPIC_API_KEY"] = anthKey
	}

	dsBase := common.EnvFirst(env, "DEEPSEEK_BASE_URL", "ZCODE_BASE_URL", "ZCODE_T3_BASE_URL", "OPENAI_BASE_URL")
	dsKey := common.EnvFirst(env, "DEEPSEEK_API_KEY", "OPENAI_API_KEY")
	if dsBase != "" {
		extraEnv["DEEPSEEK_BASE_URL"] = common.NormalizeV1BaseURL(dsBase)
	}
	if dsKey != "" {
		extraEnv["DEEPSEEK_API_KEY"] = dsKey
	}

	model := common.EnvFirst(env, "ZCODE_MODEL", "ZCODE_T3_MODEL")
	if model != "" {
		extraEnv["ZCODE_MODEL"] = model
	}

	return extraEnv
}

func runZcode(args []string) int {
	if len(args) > 0 && (args[0] == "--print-config" || args[0] == "--sync-config") {
		showSecrets, _, ok := parsePrintConfigFlags(args[1:])
		if !ok {
			return 2
		}
		t3Settings := common.ReadJSONDict(common.T3SettingsPath(), false)
		env := resolveZcodeRuntimeEnv(t3Settings)
		extraEnv := buildZcodeEnv(env)
		preview := extraEnv
		if !showSecrets {
			preview = common.RedactEnvMap(extraEnv)
		}
		return printJSON(map[string]any{
			"extra_env": preview,
		})
	}

	if !isUtilityCommand(args, zcodeUtilityCommands) {
		t3Settings := common.ReadJSONDict(common.T3SettingsPath(), false)
		env := resolveZcodeRuntimeEnv(t3Settings)
		extraEnv := buildZcodeEnv(env)
		applyExtraEnvIfUnset(extraEnv)
	}

	home := common.UserHomeDir()
	realBin, err := common.FindRealBinary(common.DefaultRealBinarySpec("zcode", "zcode", "ZCODE_REAL_BIN", filepath.Join(home, ".npm-global", "bin")))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return common.ExecProcess(realBin, args)
}
