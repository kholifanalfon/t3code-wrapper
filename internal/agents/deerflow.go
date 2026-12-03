package agents

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/t3-wrapper/t3-wrapper/internal/common"
)

var deerflowUtilityCommands = map[string]bool{
	"--version": true, "-v": true, "--help": true, "-h": true, "help": true,
}

func resolveDeerflowRuntimeEnv(t3Settings map[string]any) map[string]string {
	var native map[string]string
	if envFile := strings.TrimSpace(os.Getenv("DEER_FLOW_ENV_FILE")); envFile != "" {
		native = common.ParseEnvFile(common.ExpandUser(envFile))
	}
	explicitID := strings.TrimSpace(os.Getenv("DEERFLOW_T3_INSTANCE_ID"))
	return common.ResolveRuntimeEnv(t3Settings, explicitID, []string{"acpRegistry_deerflow", "deerflow", "deer-flow"}, "deerflow", native)
}

func buildDeerflowPlan(env map[string]string) (map[string]string, string, string) {
	extraEnv := make(map[string]string)
	for _, pt := range []string{
		"DEER_FLOW_ENV_FILE", "DEER_FLOW_CONFIG_PATH", "DEER_FLOW_PROJECT_ROOT",
		"DEER_FLOW_HOME", "DEER_FLOW_SKILLS_PATH", "DEER_FLOW_EXTENSIONS_CONFIG_PATH",
		"OPENAI_API_KEY", "DEEPSEEK_API_KEY", "MINIMAX_API_KEY",
		"ANTHROPIC_API_KEY", "GEMINI_API_KEY", "FIREWORKS_API_KEY", "TAVILY_API_KEY",
	} {
		if env[pt] != "" && os.Getenv(pt) == "" {
			extraEnv[pt] = env[pt]
		}
	}

	deerHome := common.EnvFirst(env, "DEER_FLOW_HOME")
	if deerHome == "" {
		deerHome = filepath.Join(common.UserHomeDir(), ".deer-flow")
	}
	deerHome = common.ResolvePath(deerHome)

	explicitCfg := common.EnvFirst(env, "DEER_FLOW_CONFIG_PATH")
	managedCfgPath := filepath.Join(deerHome, "t3_config.yaml")
	if explicitCfg != "" {
		managedCfgPath = common.ResolvePath(explicitCfg)
	}

	openaiBase := common.EnvFirst(env, "DEER_FLOW_BASE_URL", "DEERFLOW_BASE_URL", "OPENAI_BASE_URL", "CODEX_BASE_URL")
	fireworksKey := common.EnvFirst(env, "FIREWORKS_API_KEY")
	openaiKey := common.EnvFirst(env, "DEERFLOW_API_KEY", "OPENAI_API_KEY", "CODEX_API_KEY")
	model := common.EnvFirst(env, "DEER_FLOW_MODEL", "DEERFLOW_MODEL", "OPENAI_MODEL")

	yamlContent := ""
	if openaiBase != "" || fireworksKey != "" {
		raw := openaiBase
		if raw == "" {
			raw = "https://api.fireworks.ai/inference/v1"
		}
		resolvedBase := common.NormalizeV1BaseURL(raw)
		resolvedKey := openaiKey
		if resolvedKey == "" {
			resolvedKey = fireworksKey
		}
		resolvedModel := model
		if resolvedModel == "" {
			if strings.Contains(strings.ToLower(resolvedBase), "fireworks.ai") {
				resolvedModel = "accounts/fireworks/models/deepseek-v3p2"
			} else {
				resolvedModel = "gpt-4o"
			}
		}
		extraEnv["OPENAI_BASE_URL"] = resolvedBase
		if resolvedKey != "" {
			extraEnv["OPENAI_API_KEY"] = resolvedKey
			extraEnv["DEER_FLOW_T3_API_KEY"] = resolvedKey
		}

		yamlLines := []string{
			"models:",
			"  - name: t3-default",
			"    display_name: " + yamlQuote(resolvedModel),
			"    use: langchain_openai:ChatOpenAI",
			"    model: " + yamlQuote(resolvedModel),
			"    base_url: " + yamlQuote(resolvedBase),
			"    api_key: $DEER_FLOW_T3_API_KEY",
			"    supports_thinking: true",
		}
		yamlContent = strings.Join(yamlLines, "\n") + "\n"
		if explicitCfg == "" {
			extraEnv["DEER_FLOW_CONFIG_PATH"] = managedCfgPath
		}
	}
	return extraEnv, yamlContent, managedCfgPath
}

func findDeerflowCommand(env map[string]string) ([]string, error) {
	spec := common.RealBinarySpec{
		AgentName:    "deerflow",
		WrapperNames: []string{"deerflow-t3-wrapper"},
		OverrideKeys: []string{"DEERFLOW_REAL_BIN", "DEER_FLOW_REAL_BIN"},
		BinaryNames:  []string{"deerflow", "deer-flow"},
	}
	if binPath, err := common.FindRealBinary(spec); err == nil {
		return []string{binPath}, nil
	}

	projectRoot := common.EnvFirst(env, "DEER_FLOW_PROJECT_ROOT")
	if projectRoot != "" {
		resolvedRoot := common.ResolvePath(projectRoot)
		if info, err := os.Stat(resolvedRoot); err == nil && info.IsDir() {
			if uvBin, err := exec.LookPath("uv"); err == nil {
				return []string{uvBin, "run", "--directory", resolvedRoot, "deerflow"}, nil
			}
		}
	}
	return nil, fmt.Errorf("could not locate real deerflow binary (or DEER_FLOW_PROJECT_ROOT + uv). Set DEERFLOW_REAL_BIN")
}

func runDeerflow(args []string) int {
	if len(args) > 0 && (args[0] == "--sync-config" || args[0] == "--print-config") {
		mode := args[0]
		showSecrets, _, ok := parsePrintConfigFlags(args[1:])
		if !ok {
			return 2
		}
		t3Settings := common.ReadJSONDict(common.T3SettingsPath(), false)
		env := resolveDeerflowRuntimeEnv(t3Settings)
		extraEnv, yamlContent, cfgPath := buildDeerflowPlan(env)

		if mode == "--sync-config" {
			if yamlContent != "" {
				_ = common.AtomicWriteText(cfgPath, yamlContent, 0o600)
				fmt.Printf("Synced DeerFlow config at %s\n", cfgPath)
			} else {
				fmt.Println("No custom DeerFlow gateway config to write.")
			}
			return 0
		}

		preview := extraEnv
		if !showSecrets {
			preview = common.RedactEnvMap(extraEnv)
		}
		return printJSON(map[string]any{
			"config_path":    cfgPath,
			"generated_yaml": yamlContent,
			"extra_env":      preview,
		})
	}

	t3Settings := common.ReadJSONDict(common.T3SettingsPath(), false)
	env := resolveDeerflowRuntimeEnv(t3Settings)
	if !isUtilityCommand(args, deerflowUtilityCommands) {
		extraEnv, yamlContent, cfgPath := buildDeerflowPlan(env)
		applyExtraEnvIfUnset(extraEnv)
		if yamlContent != "" && common.EnvFirst(env, "DEER_FLOW_CONFIG_PATH") == "" && common.EnvBool(env, []string{"DEER_FLOW_T3_WRITE_CONFIG"}, true) {
			if existing, err := os.ReadFile(cfgPath); err != nil || string(existing) != yamlContent {
				_ = common.AtomicWriteText(cfgPath, yamlContent, 0o600)
			}
		}
	}

	cmd, err := findDeerflowCommand(env)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	finalArgs := append(append([]string(nil), cmd[1:]...), args...)
	return common.ExecProcess(cmd[0], finalArgs)
}
