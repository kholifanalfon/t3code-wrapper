package agents

import (
	"flag"
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/t3-wrapper/t3-wrapper/internal/common"
)

func parseSyncModelsFlags(args []string, defaultTTL int, allowHideBuiltin bool) (force bool, ttl int, hideBuiltin bool, ok bool) {
	fs := flag.NewFlagSet("--sync-models", flag.ContinueOnError)
	fs.BoolVar(&force, "force", false, "force refresh")
	fs.IntVar(&ttl, "ttl", defaultTTL, "cache TTL in seconds")
	if allowHideBuiltin {
		fs.BoolVar(&hideBuiltin, "hide-builtin", false, "hide builtin models")
	}
	if err := fs.Parse(args); err != nil {
		return false, defaultTTL, false, false
	}
	return force, ttl, hideBuiltin, true
}

func parsePrintConfigFlags(args []string) (showSecrets bool, force bool, ok bool) {
	fs := flag.NewFlagSet("wrapper-mode", flag.ContinueOnError)
	fs.BoolVar(&showSecrets, "show-secrets", false, "show unredacted secrets")
	fs.BoolVar(&force, "force", false, "force refresh")
	if err := fs.Parse(args); err != nil {
		return false, false, false
	}
	return showSecrets, force, true
}

func isUtilityCommand(args []string, utilitySet map[string]bool) bool {
	if len(args) == 0 {
		return false
	}
	return utilitySet[args[0]]
}

func applyExtraEnvIfUnset(extraEnv map[string]string) {
	for k, v := range extraEnv {
		if v != "" && os.Getenv(k) == "" {
			_ = os.Setenv(k, v)
		}
	}
}

func isFireworksURL(raw string) bool {
	return strings.Contains(strings.ToLower(raw), "fireworks.ai")
}

func isOfficialAnthropicURL(raw string) bool {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return false
	}
	host := strings.ToLower(parsed.Host)
	return host == "api.anthropic.com" || strings.HasSuffix(host, ".anthropic.com")
}

func isOfficialOpenAIURL(raw string) bool {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return false
	}
	return strings.ToLower(parsed.Host) == "api.openai.com"
}

func yamlQuote(value string) string {
	escaped := strings.ReplaceAll(value, `\`, `\\`)
	escaped = strings.ReplaceAll(escaped, `"`, `\"`)
	return `"` + escaped + `"`
}

func printJSON(v any) int {
	rendered, err := common.MarshalJSONPretty(v)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	fmt.Print(rendered)
	return 0
}
