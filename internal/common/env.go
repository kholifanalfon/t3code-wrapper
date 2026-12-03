package common

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// UserHomeDir returns the current user's home directory, respecting HOME/USERPROFILE.
func UserHomeDir() string {
	if h := strings.TrimSpace(os.Getenv("HOME")); h != "" {
		return h
	}
	if h, err := os.UserHomeDir(); err == nil && h != "" {
		return h
	}
	if h := strings.TrimSpace(os.Getenv("USERPROFILE")); h != "" {
		return h
	}
	return "."
}

// ExpandUser expands a leading ~ or ~/ / ~\ to the user's home directory.
func ExpandUser(p string) string {
	p = strings.TrimSpace(p)
	if p == "" {
		return ""
	}
	if p == "~" {
		return UserHomeDir()
	}
	if strings.HasPrefix(p, "~/") || strings.HasPrefix(p, `~\`) {
		return filepath.Join(UserHomeDir(), p[2:])
	}
	return p
}

// ResolvePath expands ~ and resolves to an absolute cleaned path.
func ResolvePath(p string) string {
	expanded := ExpandUser(p)
	if expanded == "" {
		return ""
	}
	abs, err := filepath.Abs(expanded)
	if err != nil {
		return filepath.Clean(expanded)
	}
	if realPath, err := filepath.EvalSymlinks(abs); err == nil {
		return realPath
	}
	return abs
}

// ResolveT3Home returns $T3CODE_HOME if set, else ~/.t3.
func ResolveT3Home() string {
	if v := strings.TrimSpace(os.Getenv("T3CODE_HOME")); v != "" {
		return ExpandUser(v)
	}
	return filepath.Join(UserHomeDir(), ".t3")
}

// T3SettingsPath returns the path to T3 Code's settings.json.
func T3SettingsPath() string {
	return filepath.Join(ResolveT3Home(), "userdata", "settings.json")
}

// ServiceEnvPath returns the path to T3 Code's service.env.
func ServiceEnvPath() string {
	return filepath.Join(ResolveT3Home(), "service.env")
}

// ParseEnvFile parses KEY=VALUE lines (skipping blanks and # comments) and strips outer quotes.
func ParseEnvFile(path string) map[string]string {
	values := make(map[string]string)
	raw, err := os.ReadFile(path)
	if err != nil {
		return values
	}
	for _, rawLine := range strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "#") || !strings.Contains(line, "=") {
			continue
		}
		k, v, _ := strings.Cut(line, "=")
		key := strings.TrimSpace(k)
		val := strings.TrimSpace(v)
		if len(val) >= 2 {
			if (val[0] == '"' && val[len(val)-1] == '"') || (val[0] == '\'' && val[len(val)-1] == '\'') {
				val = val[1 : len(val)-1]
			}
		}
		if key != "" && val != "" {
			values[key] = val
		}
	}
	return values
}

// StripJSONC strips // line comments, /* */ block comments, and trailing commas before } or ] outside strings.
func StripJSONC(text string) string {
	n := len(text)
	var noComments strings.Builder
	noComments.Grow(n)

	inString := false
	escaped := false
	for i := 0; i < n; i++ {
		ch := text[i]
		if inString {
			noComments.WriteByte(ch)
			if escaped {
				escaped = false
			} else if ch == '\\' {
				escaped = true
			} else if ch == '"' {
				inString = false
			}
			continue
		}
		if ch == '"' {
			inString = true
			noComments.WriteByte(ch)
			continue
		}
		if ch == '/' && i+1 < n && text[i+1] == '/' {
			i += 2
			for i < n && text[i] != '\r' && text[i] != '\n' {
				i++
			}
			i--
			continue
		}
		if ch == '/' && i+1 < n && text[i+1] == '*' {
			i += 2
			for i+1 < n && !(text[i] == '*' && text[i+1] == '/') {
				i++
			}
			i++
			continue
		}
		noComments.WriteByte(ch)
	}

	nc := noComments.String()
	m := len(nc)
	var cleaned strings.Builder
	cleaned.Grow(m)

	inString = false
	escaped = false
	for i := 0; i < m; i++ {
		ch := nc[i]
		if inString {
			cleaned.WriteByte(ch)
			if escaped {
				escaped = false
			} else if ch == '\\' {
				escaped = true
			} else if ch == '"' {
				inString = false
			}
			continue
		}
		if ch == '"' {
			inString = true
			cleaned.WriteByte(ch)
			continue
		}
		if ch == ',' {
			j := i + 1
			for j < m && (nc[j] == ' ' || nc[j] == '\t' || nc[j] == '\r' || nc[j] == '\n') {
				j++
			}
			if j < m && (nc[j] == '}' || nc[j] == ']') {
				continue
			}
		}
		cleaned.WriteByte(ch)
	}
	return cleaned.String()
}

// ReadJSONDict reads a JSON (or JSONC when allowJSONC is true) object from path. Returns {} on any error.
func ReadJSONDict(path string, allowJSONC bool) map[string]any {
	raw, err := os.ReadFile(path)
	if err != nil {
		return map[string]any{}
	}
	text := string(raw)
	if allowJSONC {
		text = StripJSONC(text)
	}
	var data any
	if err := json.Unmarshal([]byte(text), &data); err != nil {
		return map[string]any{}
	}
	if dict, ok := data.(map[string]any); ok && dict != nil {
		return dict
	}
	return map[string]any{}
}

// FindT3Instance locates the matching providerInstance entry in T3 settings.json.
// Priority: explicitID -> candidateIDs -> binaryPath containing <agent>-t3-wrapper -> instance env T3_WRAPPER_AGENT == agentName.
func FindT3Instance(t3Settings map[string]any, explicitID string, candidateIDs []string, agentName string) (string, map[string]any) {
	instances, ok := t3Settings["providerInstances"].(map[string]any)
	if !ok || instances == nil {
		return "", map[string]any{}
	}
	if explicitID != "" {
		if inst, ok := instances[explicitID].(map[string]any); ok && inst != nil {
			return explicitID, inst
		}
	}
	for _, cid := range candidateIDs {
		if inst, ok := instances[cid].(map[string]any); ok && inst != nil {
			return cid, inst
		}
	}
	wrapperNeedle := strings.ToLower(agentName) + "-t3-wrapper"
	for id, rawInst := range instances {
		inst, ok := rawInst.(map[string]any)
		if !ok || inst == nil {
			continue
		}
		if bpath, ok := inst["binaryPath"].(string); ok {
			if strings.Contains(strings.ToLower(bpath), wrapperNeedle) {
				return id, inst
			}
		}
		if cfg, ok := inst["config"].(map[string]any); ok && cfg != nil {
			if bpath, ok := cfg["binaryPath"].(string); ok {
				if strings.Contains(strings.ToLower(bpath), wrapperNeedle) {
					return id, inst
				}
			}
		}
	}
	if agentName != "" {
		for id, rawInst := range instances {
			inst, ok := rawInst.(map[string]any)
			if !ok || inst == nil {
				continue
			}
			instEnv := extractInstanceEnv(inst)
			if strings.EqualFold(strings.TrimSpace(instEnv["T3_WRAPPER_AGENT"]), agentName) {
				return id, inst
			}
		}
	}
	return "", map[string]any{}
}

func extractInstanceEnv(inst map[string]any) map[string]string {
	out := make(map[string]string)
	if inst == nil {
		return out
	}
	switch v := inst["environment"].(type) {
	case []any:
		for _, rawItem := range v {
			item, ok := rawItem.(map[string]any)
			if !ok || item == nil {
				continue
			}
			if redacted, _ := item["redacted"].(bool); redacted {
				continue
			}
			k := strings.TrimSpace(AsString(item["name"]))
			val := strings.TrimSpace(AsString(item["value"]))
			if k != "" && val != "" {
				out[k] = val
			}
		}
	case map[string]any:
		for k, rawVal := range v {
			switch tv := rawVal.(type) {
			case map[string]any:
				if redacted, _ := tv["redacted"].(bool); redacted {
					continue
				}
				val := strings.TrimSpace(AsString(tv["value"]))
				if val != "" {
					out[k] = val
				}
			case string:
				if val := strings.TrimSpace(tv); val != "" {
					out[k] = val
				}
			}
		}
	}
	return out
}

// ResolveRuntimeEnv merges: service.env -> nativeConfigs -> T3 instance environment -> live os.Environ().
func ResolveRuntimeEnv(
	t3Settings map[string]any,
	explicitID string,
	candidateIDs []string,
	agentName string,
	nativeLayers ...map[string]string,
) map[string]string {
	merged := make(map[string]string)

	for k, v := range ParseEnvFile(ServiceEnvPath()) {
		merged[k] = v
	}
	for _, layer := range nativeLayers {
		for k, v := range layer {
			if strings.TrimSpace(v) != "" {
				merged[k] = strings.TrimSpace(v)
			}
		}
	}

	_, inst := FindT3Instance(t3Settings, explicitID, candidateIDs, agentName)
	for k, v := range extractInstanceEnv(inst) {
		merged[k] = v
	}

	for _, kv := range os.Environ() {
		k, v, ok := strings.Cut(kv, "=")
		if !ok {
			continue
		}
		trimmed := strings.TrimSpace(v)
		if trimmed != "" {
			merged[k] = trimmed
		}
	}
	return merged
}

// EnvFirst returns the first non-empty trimmed value among keys in env.
func EnvFirst(env map[string]string, keys ...string) string {
	for _, key := range keys {
		if val := strings.TrimSpace(env[key]); val != "" {
			return val
		}
	}
	return ""
}

// EnvBool checks keys in order for truthy/falsy string values, returning def if none matched.
func EnvBool(env map[string]string, keys []string, def bool) bool {
	for _, key := range keys {
		val := strings.ToLower(strings.TrimSpace(env[key]))
		switch val {
		case "1", "true", "yes", "on":
			return true
		case "0", "false", "no", "off":
			return false
		}
	}
	return def
}

// EnvIntFromProcess reads an integer env var directly from os.Getenv with a default fallback.
func EnvIntFromProcess(key string, def int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	parsed, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return parsed
}

// EnvFloatFromProcess reads a float env var directly from os.Getenv with a default fallback.
func EnvFloatFromProcess(key string, def float64) float64 {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	parsed, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return def
	}
	return parsed
}

// NormalizeV1BaseURL strips trailing slash and ensures /v1 is present when URL path is empty or /.
func NormalizeV1BaseURL(baseURL string) string {
	clean := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if clean == "" {
		return ""
	}
	idx := strings.Index(clean, "://")
	if idx == -1 {
		if !strings.Contains(clean, "/") {
			return clean + "/v1"
		}
		return clean
	}
	rest := clean[idx+3:]
	slashIdx := strings.IndexByte(rest, '/')
	if slashIdx == -1 || strings.TrimRight(rest[slashIdx:], "/") == "" {
		return clean + "/v1"
	}
	return clean
}

// ParseSimpleTOML parses simple section + key=value TOML files matching codex-t3-wrapper.
func ParseSimpleTOML(path string) map[string]map[string]string {
	data := map[string]map[string]string{"_root": {}}
	raw, err := os.ReadFile(path)
	if err != nil {
		return data
	}
	section := "_root"
	for _, rawLine := range strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = strings.TrimSpace(line[1 : len(line)-1])
			if _, ok := data[section]; !ok {
				data[section] = make(map[string]string)
			}
			continue
		}
		if !strings.Contains(line, "=") {
			continue
		}
		k, v, _ := strings.Cut(line, "=")
		key := strings.Trim(strings.TrimSpace(k), `"'`)
		val := strings.TrimSpace(v)
		if len(val) >= 2 {
			if (val[0] == '"' && val[len(val)-1] == '"') || (val[0] == '\'' && val[len(val)-1] == '\'') {
				val = val[1 : len(val)-1]
			}
		}
		if _, ok := data[section]; !ok {
			data[section] = make(map[string]string)
		}
		data[section][key] = val
	}
	return data
}

// AsString extracts a string safely from JSON values.
func AsString(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

// AsInt extracts an int from numeric JSON values.
func AsInt(v any, def int) int {
	switch n := v.(type) {
	case int:
		return n
	case int64:
		return int(n)
	case float64:
		return int(n)
	case json.Number:
		if i, err := n.Int64(); err == nil {
			return int(i)
		}
	}
	return def
}

// AsFloat extracts a float64 from numeric JSON values.
func AsFloat(v any, def float64) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case int:
		return float64(n)
	case int64:
		return float64(n)
	case json.Number:
		if f, err := n.Float64(); err == nil {
			return f
		}
	}
	return def
}
