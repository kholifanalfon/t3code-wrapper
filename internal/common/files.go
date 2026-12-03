package common

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// MarshalJSONPretty formats JSON with 2-space indent and trailing newline without HTML escaping.
func MarshalJSONPretty(v any) (string, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// MarshalJSONCompact formats JSON on one line without HTML escaping.
func MarshalJSONCompact(v any) (string, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return "", err
	}
	return strings.TrimSuffix(buf.String(), "\n"), nil
}

// AtomicWriteText writes content to path atomically via a temp file in the target directory.
func AtomicWriteText(path string, content string, mode os.FileMode) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	if _, err := tmp.WriteString(content); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	_ = os.Chmod(tmpPath, mode)
	if err := os.Rename(tmpPath, path); err != nil {
		return err
	}
	cleanup = false
	return nil
}

// AtomicWriteJSON writes JSON pretty-printed if changed (touching mtime if unchanged when touchIfSame is true).
func AtomicWriteJSON(path string, data any, mode os.FileMode, preserveExistingMode bool, touchIfSame bool) (bool, error) {
	if preserveExistingMode {
		if info, err := os.Stat(path); err == nil {
			mode = info.Mode().Perm()
		}
	}
	rendered, err := MarshalJSONPretty(data)
	if err != nil {
		return false, err
	}
	if existing, err := os.ReadFile(path); err == nil && string(existing) == rendered {
		if touchIfSame {
			_ = TouchFile(path)
		}
		return false, nil
	}
	if err := AtomicWriteText(path, rendered, mode); err != nil {
		return false, err
	}
	return true, nil
}

// DeepCopy recursively copies JSON-like maps and slices.
func DeepCopy(v any) any {
	switch tv := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(tv))
		for k, val := range tv {
			out[k] = DeepCopy(val)
		}
		return out
	case []any:
		out := make([]any, len(tv))
		for i, val := range tv {
			out[i] = DeepCopy(val)
		}
		return out
	default:
		return v
	}
}

// DeepMergeDicts merges override into a deep copy of base.
func DeepMergeDicts(base map[string]any, override map[string]any) map[string]any {
	result, _ := DeepCopy(base).(map[string]any)
	if result == nil {
		result = make(map[string]any)
	}
	for k, v := range override {
		vMap, vIsMap := v.(map[string]any)
		baseMap, baseIsMap := result[k].(map[string]any)
		if vIsMap && baseIsMap {
			result[k] = DeepMergeDicts(baseMap, vMap)
		} else {
			result[k] = DeepCopy(v)
		}
	}
	return result
}

// IsSensitiveKey returns true when key likely holds a secret.
func IsSensitiveKey(key string) bool {
	lower := strings.ToLower(key)
	for _, tok := range []string{"key", "token", "secret", "password"} {
		if strings.Contains(lower, tok) {
			return true
		}
	}
	return false
}

// RedactSecrets masks sensitive string values unless they start with an exempt prefix (like "$", "{env:").
func RedactSecrets(obj any, exemptPrefixes ...string) any {
	switch tv := obj.(type) {
	case map[string]any:
		out := make(map[string]any, len(tv))
		for k, v := range tv {
			if IsSensitiveKey(k) {
				if s, ok := v.(string); ok {
					exempt := false
					for _, pref := range exemptPrefixes {
						if pref != "" && strings.HasPrefix(s, pref) {
							exempt = true
							break
						}
					}
					if !exempt {
						out[k] = "***"
						continue
					}
				} else if v != nil {
					out[k] = "***"
					continue
				}
			}
			out[k] = RedactSecrets(v, exemptPrefixes...)
		}
		return out
	case map[string]string:
		out := make(map[string]string, len(tv))
		for k, v := range tv {
			if IsSensitiveKey(k) {
				exempt := false
				for _, pref := range exemptPrefixes {
					if pref != "" && strings.HasPrefix(v, pref) {
						exempt = true
						break
					}
				}
				if !exempt {
					out[k] = "***"
					continue
				}
			}
			out[k] = v
		}
		return out
	case []any:
		out := make([]any, len(tv))
		for i, item := range tv {
			out[i] = RedactSecrets(item, exemptPrefixes...)
		}
		return out
	default:
		return obj
	}
}

// RedactEnvMap masks sensitive values in a string map.
func RedactEnvMap(m map[string]string) map[string]string {
	out := make(map[string]string, len(m))
	for k, v := range m {
		if IsSensitiveKey(k) {
			out[k] = "***"
		} else {
			out[k] = v
		}
	}
	return out
}
