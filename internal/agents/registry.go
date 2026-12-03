package agents

import (
	"path/filepath"
	"strings"

	"github.com/t3-wrapper/t3-wrapper/internal/common"
)

// AgentSpec describes a supported T3 Code agent wrapper and its entry point.
type AgentSpec struct {
	Name                 string
	WrapperName          string
	ExtraWrapperNames    []string
	Aliases              []string
	CandidateInstanceIDs []string
	DefaultInstanceID    string
	RealBinary           common.RealBinarySpec
	Description          string
	Run                  func(args []string) int
}

// AllAgents returns the ordered list of all 17 supported agents.
func AllAgents() []AgentSpec {
	home := common.UserHomeDir()
	return []AgentSpec{
		{
			Name:                 "aider",
			WrapperName:          "aider-t3-wrapper",
			CandidateInstanceIDs: []string{"acpRegistry_aider", "aider"},
			DefaultInstanceID:    "aider",
			RealBinary:           common.DefaultRealBinarySpec("aider", "aider", "AIDER_REAL_BIN"),
			Description:          "Aider AI pair programming in terminal",
			Run:                  runAider,
		},
		{
			Name:                 "claude",
			WrapperName:          "claude-t3-wrapper",
			CandidateInstanceIDs: []string{"claudeAgent", "claude"},
			DefaultInstanceID:    "claudeAgent",
			RealBinary:           common.DefaultRealBinarySpec("claude", "claude", "CLAUDE_REAL_BIN"),
			Description:          "Claude Code CLI with custom gateway model sync",
			Run:                  runClaude,
		},
		{
			Name:                 "cline",
			WrapperName:          "cline-t3-wrapper",
			CandidateInstanceIDs: []string{"acpRegistry_cline", "cline"},
			DefaultInstanceID:    "cline",
			RealBinary:           common.DefaultRealBinarySpec("cline", "cline", "CLINE_REAL_BIN", filepath.Join(home, ".cline", "bin"), filepath.Join(home, ".npm-global", "bin")),
			Description:          "Cline CLI",
			Run:                  runCline,
		},
		{
			Name:                 "codex",
			WrapperName:          "codex-t3-wrapper",
			CandidateInstanceIDs: []string{"codex"},
			DefaultInstanceID:    "codex",
			RealBinary:           common.DefaultRealBinarySpec("codex", "codex", "CODEX_REAL_BIN"),
			Description:          "OpenAI Codex CLI with custom provider & catalog sync",
			Run:                  runCodex,
		},
		{
			Name:                 "crush",
			WrapperName:          "crush-t3-wrapper",
			CandidateInstanceIDs: []string{"acpRegistry_crush", "crush"},
			DefaultInstanceID:    "crush",
			RealBinary:           common.DefaultRealBinarySpec("crush", "crush", "CRUSH_REAL_BIN", filepath.Join(home, "go", "bin")),
			Description:          "Charm Crush CLI",
			Run:                  runCrush,
		},
		{
			Name:                 "deerflow",
			WrapperName:          "deerflow-t3-wrapper",
			Aliases:              []string{"deer-flow"},
			CandidateInstanceIDs: []string{"acpRegistry_deerflow", "deerflow", "deer-flow"},
			DefaultInstanceID:    "deerflow",
			RealBinary: common.RealBinarySpec{
				AgentName:    "deerflow",
				WrapperNames: []string{"deerflow-t3-wrapper"},
				OverrideKeys: []string{"DEERFLOW_REAL_BIN", "DEER_FLOW_REAL_BIN"},
				BinaryNames:  []string{"deerflow", "deer-flow"},
			},
			Description: "DeerFlow CLI with YAML config & uv project fallback",
			Run:         runDeerflow,
		},
		{
			Name:                 "dsh",
			WrapperName:          "dsh-t3-wrapper",
			CandidateInstanceIDs: []string{"acpRegistry_dsh", "dsh"},
			DefaultInstanceID:    "dsh",
			RealBinary:           common.DefaultRealBinarySpec("dsh", "dsh", "DSH_REAL_BIN", filepath.Join(home, ".npm-global", "bin")),
			Description:          "DeepSeek CLI (dsh)",
			Run:                  runDsh,
		},
		{
			Name:                 "gemini",
			WrapperName:          "gemini-t3-wrapper",
			Aliases:              []string{"gemini-cli"},
			CandidateInstanceIDs: []string{"acpRegistry_gemini", "gemini-cli", "gemini"},
			DefaultInstanceID:    "gemini",
			RealBinary:           common.DefaultRealBinarySpec("gemini", "gemini", "GEMINI_REAL_BIN", filepath.Join(home, ".npm-global", "bin")),
			Description:          "Google Gemini CLI",
			Run:                  runGemini,
		},
		{
			Name:                 "goose",
			WrapperName:          "goose-t3-wrapper",
			CandidateInstanceIDs: []string{"acpRegistry_goose", "goose"},
			DefaultInstanceID:    "goose",
			RealBinary:           common.DefaultRealBinarySpec("goose", "goose", "GOOSE_REAL_BIN"),
			Description:          "Block Goose CLI",
			Run:                  runGoose,
		},
		{
			Name:                 "hermes",
			WrapperName:          "hermes-t3-wrapper",
			Aliases:              []string{"hermes-agent"},
			CandidateInstanceIDs: []string{"acpRegistry_hermes", "hermes-agent", "hermes"},
			DefaultInstanceID:    "hermes",
			RealBinary:           common.DefaultRealBinarySpec("hermes", "hermes", "HERMES_REAL_BIN", filepath.Join(home, ".hermes", "bin")),
			Description:          "Nous Hermes Agent CLI",
			Run:                  runHermes,
		},
		{
			Name:                 "kilo",
			WrapperName:          "kilo-t3-wrapper",
			ExtraWrapperNames:    []string{"kilocode-t3-wrapper"},
			Aliases:              []string{"kilocode"},
			CandidateInstanceIDs: []string{"acpRegistry_kilo", "acpRegistry_kilocode", "kilo", "kilocode"},
			DefaultInstanceID:    "kilo",
			RealBinary: common.RealBinarySpec{
				AgentName:     "kilo",
				WrapperNames:  []string{"kilo-t3-wrapper", "kilocode-t3-wrapper"},
				OverrideKeys:  []string{"KILO_REAL_BIN", "KILOCODE_REAL_BIN"},
				BinaryNames:   []string{"kilo", "kilocode"},
				UnixExtraDirs: []string{filepath.Join(home, ".kilo", "bin"), filepath.Join(home, ".npm-global", "bin")},
			},
			Description: "Kilo / KiloCode CLI with JSONC & model discovery",
			Run:         runKilo,
		},
		{
			Name:                 "muse",
			WrapperName:          "muse-t3-wrapper",
			Aliases:              []string{"muse-code"},
			CandidateInstanceIDs: []string{"acpRegistry_muse", "muse-code", "muse"},
			DefaultInstanceID:    "muse",
			RealBinary:           common.DefaultRealBinarySpec("muse", "muse", "MUSE_REAL_BIN", filepath.Join(home, ".muse", "bin")),
			Description:          "Muse Code CLI",
			Run:                  runMuse,
		},
		{
			Name:                 "opencode",
			WrapperName:          "opencode-t3-wrapper",
			CandidateInstanceIDs: []string{"opencode"},
			DefaultInstanceID:    "opencode",
			RealBinary:           common.DefaultRealBinarySpec("opencode", "opencode", "OPENCODE_REAL_BIN", filepath.Join(home, ".opencode", "bin")),
			Description:          "OpenCode CLI with in-memory JSONC config & plugins",
			Run:                  runOpenCode,
		},
		{
			Name:                 "openhands",
			WrapperName:          "openhands-t3-wrapper",
			CandidateInstanceIDs: []string{"acpRegistry_openhands", "openhands"},
			DefaultInstanceID:    "openhands",
			RealBinary:           common.DefaultRealBinarySpec("openhands", "openhands", "OPENHANDS_REAL_BIN"),
			Description:          "OpenHands CLI with LiteLLM prefixing & --override-with-envs",
			Run:                  runOpenHands,
		},
		{
			Name:                 "pi",
			WrapperName:          "pi-t3-wrapper",
			Aliases:              []string{"pi-coding-agent"},
			CandidateInstanceIDs: []string{"acpRegistry_pi", "pi-coding-agent", "pi"},
			DefaultInstanceID:    "pi",
			RealBinary:           common.DefaultRealBinarySpec("pi", "pi", "PI_REAL_BIN", filepath.Join(home, ".npm-global", "bin")),
			Description:          "Pi Coding Agent CLI with models.json sync",
			Run:                  runPi,
		},
		{
			Name:                 "qwen",
			WrapperName:          "qwen-t3-wrapper",
			Aliases:              []string{"qwen-code"},
			CandidateInstanceIDs: []string{"acpRegistry_qwen", "qwen-code", "qwen"},
			DefaultInstanceID:    "qwen",
			RealBinary:           common.DefaultRealBinarySpec("qwen", "qwen", "QWEN_REAL_BIN", filepath.Join(home, ".npm-global", "bin")),
			Description:          "Qwen Code CLI",
			Run:                  runQwen,
		},
		{
			Name:                 "zcode",
			WrapperName:          "zcode-t3-wrapper",
			CandidateInstanceIDs: []string{"acpRegistry_zcode", "zcode"},
			DefaultInstanceID:    "zcode",
			RealBinary:           common.DefaultRealBinarySpec("zcode", "zcode", "ZCODE_REAL_BIN", filepath.Join(home, ".npm-global", "bin")),
			Description:          "Zhipu zcode CLI",
			Run:                  runZcode,
		},
	}
}

// Lookup finds an agent by canonical name, alias, or wrapper name (e.g. "kilo", "kilocode", "kilo-t3-wrapper").
func Lookup(nameOrWrapper string) (AgentSpec, bool) {
	norm := strings.ToLower(strings.TrimSpace(nameOrWrapper))
	norm = strings.TrimSuffix(norm, ".exe")
	norm = strings.TrimSuffix(norm, ".cmd")
	if norm == "" {
		return AgentSpec{}, false
	}
	for _, spec := range AllAgents() {
		if norm == spec.Name || norm == spec.WrapperName {
			return spec, true
		}
		for _, extra := range spec.ExtraWrapperNames {
			if norm == extra {
				return spec, true
			}
		}
		for _, alias := range spec.Aliases {
			if norm == alias {
				return spec, true
			}
		}
	}
	return AgentSpec{}, false
}

// DispatchArg0 checks whether argv[0] basename corresponds directly to an agent wrapper.
func DispatchArg0(arg0 string) (AgentSpec, bool) {
	trimmed := strings.TrimSpace(arg0)
	if idx := strings.LastIndexAny(trimmed, `/\`); idx != -1 {
		trimmed = trimmed[idx+1:]
	}
	base := strings.ToLower(trimmed)
	base = strings.TrimSuffix(base, ".exe")
	base = strings.TrimSuffix(base, ".cmd")
	if base == "" || base == "t3-wrapper" {
		return AgentSpec{}, false
	}
	for _, spec := range AllAgents() {
		if base == spec.WrapperName {
			return spec, true
		}
		for _, extra := range spec.ExtraWrapperNames {
			if base == extra {
				return spec, true
			}
		}
	}
	return AgentSpec{}, false
}
