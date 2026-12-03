package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/t3-wrapper/t3-wrapper/internal/agents"
	"github.com/t3-wrapper/t3-wrapper/internal/common"
)

// ApplyT3Result summarizes changes applied to ~/.t3/userdata/settings.json.
type ApplyT3Result struct {
	SettingsPath string   `json:"settings_path"`
	BackupPath   string   `json:"backup_path,omitempty"`
	Changed      bool     `json:"changed"`
	UpdatedIDs   []string `json:"updated_instances"`
}

func applyWrappersToT3Settings(
	installDir string,
	selectedAgents []agents.AgentSpec,
	singleBinaryMode bool,
	createMissing bool,
) (ApplyT3Result, error) {
	settingsPath := common.T3SettingsPath()
	res := ApplyT3Result{
		SettingsPath: settingsPath,
		UpdatedIDs:   []string{},
	}

	rawBytes, readErr := os.ReadFile(settingsPath)
	t3Settings := common.ReadJSONDict(settingsPath, false)
	if len(t3Settings) == 0 && readErr != nil && !os.IsNotExist(readErr) {
		return res, fmt.Errorf("failed reading %s: %w", settingsPath, readErr)
	}

	instances, ok := t3Settings["providerInstances"].(map[string]any)
	if !ok || instances == nil {
		instances = make(map[string]any)
		t3Settings["providerInstances"] = instances
	}

	singleBinPath := filepath.Join(installDir, binaryFileName("t3-wrapper"))

	for _, spec := range selectedAgents {
		instID, inst := common.FindT3Instance(t3Settings, "", spec.CandidateInstanceIDs, spec.Name)
		if instID == "" {
			if !createMissing {
				continue
			}
			instID = spec.DefaultInstanceID
			if instID == "" {
				instID = spec.Name
			}
			inst = map[string]any{
				"enabled": true,
			}
			instances[instID] = inst
		}

		targetBin := filepath.Join(installDir, binaryFileName(spec.WrapperName))
		if singleBinaryMode {
			targetBin = singleBinPath
		}

		cfg, ok := inst["config"].(map[string]any)
		if !ok || cfg == nil {
			cfg = make(map[string]any)
			inst["config"] = cfg
		}

		instChanged := false
		if common.AsString(cfg["binaryPath"]) != targetBin {
			cfg["binaryPath"] = targetBin
			instChanged = true
		}
		if _, hasLegacy := inst["binaryPath"]; hasLegacy && common.AsString(inst["binaryPath"]) != targetBin {
			inst["binaryPath"] = targetBin
			instChanged = true
		}

		if singleBinaryMode {
			if setInstanceEnvVar(inst, "T3_WRAPPER_AGENT", spec.Name) {
				instChanged = true
			}
		}

		if instChanged {
			res.UpdatedIDs = append(res.UpdatedIDs, instID)
		}
	}

	if len(res.UpdatedIDs) == 0 {
		return res, nil
	}

	if len(rawBytes) > 0 {
		bakPath := settingsPath + ".bak"
		if err := common.AtomicWriteText(bakPath, string(rawBytes), 0o600); err != nil {
			return res, fmt.Errorf("failed creating backup %s: %w", bakPath, err)
		}
		res.BackupPath = bakPath
	}

	changed, err := common.AtomicWriteJSON(settingsPath, t3Settings, 0o600, true, false)
	if err != nil {
		return res, fmt.Errorf("failed writing %s: %w", settingsPath, err)
	}
	res.Changed = changed
	return res, nil
}

func setInstanceEnvVar(inst map[string]any, name string, value string) bool {
	switch env := inst["environment"].(type) {
	case []any:
		for i, raw := range env {
			item, ok := raw.(map[string]any)
			if !ok || item == nil {
				continue
			}
			if strings.EqualFold(common.AsString(item["name"]), name) {
				if common.AsString(item["value"]) == value {
					return false
				}
				item["value"] = value
				item["redacted"] = false
				env[i] = item
				return true
			}
		}
		inst["environment"] = append(env, map[string]any{
			"name":     name,
			"value":    value,
			"redacted": false,
		})
		return true
	case map[string]any:
		switch existing := env[name].(type) {
		case map[string]any:
			if common.AsString(existing["value"]) == value {
				return false
			}
			existing["value"] = value
			existing["redacted"] = false
			return true
		case string:
			if existing == value {
				return false
			}
			env[name] = value
			return true
		default:
			env[name] = value
			return true
		}
	default:
		inst["environment"] = []any{
			map[string]any{
				"name":     name,
				"value":    value,
				"redacted": false,
			},
		}
		return true
	}
}
