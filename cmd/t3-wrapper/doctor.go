package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/t3-wrapper/t3-wrapper/internal/agents"
	"github.com/t3-wrapper/t3-wrapper/internal/common"
)

// DoctorAgentStatus reports diagnostics for one agent.
type DoctorAgentStatus struct {
	Agent            string `json:"agent"`
	WrapperName      string `json:"wrapper_name"`
	WrapperPath      string `json:"wrapper_path"`
	WrapperInstalled bool   `json:"wrapper_installed"`
	RealBinaryPath   string `json:"real_binary_path,omitempty"`
	RealInstalled    bool   `json:"real_installed"`
	T3InstanceID     string `json:"t3_instance_id,omitempty"`
	T3BinaryPath     string `json:"t3_binary_path,omitempty"`
}

// DoctorReport aggregates environment and wrapper diagnostics.
type DoctorReport struct {
	Version          string              `json:"version"`
	Platform         string              `json:"platform"`
	ExecutablePath   string              `json:"executable_path"`
	InstallDir       string              `json:"install_dir"`
	InstallDirInPath bool                `json:"install_dir_in_path"`
	T3Home           string              `json:"t3_home"`
	T3SettingsPath   string              `json:"t3_settings_path"`
	T3SettingsExists bool                `json:"t3_settings_exists"`
	ServiceEnvPath   string              `json:"service_env_path"`
	ServiceEnvExists bool                `json:"service_env_exists"`
	Agents           []DoctorAgentStatus `json:"agents"`
}

func resolveActiveInstallDir() string {
	if selfExe, err := os.Executable(); err == nil {
		dir := filepath.Dir(selfExe)
		candidate := filepath.Join(dir, binaryFileName("t3-wrapper"))
		if _, err := os.Stat(candidate); err == nil {
			return dir
		}
	}
	return defaultInstallDir(false)
}

func collectDoctorReport(installDirOverride string) DoctorReport {
	selfExe, _ := os.Executable()
	installDir := installDirOverride
	if installDir == "" {
		installDir = resolveActiveInstallDir()
	}

	t3Home := common.ResolveT3Home()
	t3SettingsPath := common.T3SettingsPath()
	serviceEnvPath := common.ServiceEnvPath()

	_, settingsErr := os.Stat(t3SettingsPath)
	_, serviceErr := os.Stat(serviceEnvPath)
	t3Settings := common.ReadJSONDict(t3SettingsPath, false)

	all := agents.AllAgents()
	statuses := make([]DoctorAgentStatus, 0, len(all))
	for _, spec := range all {
		wrapperPath := filepath.Join(installDir, binaryFileName(spec.WrapperName))
		_, wErr := os.Stat(wrapperPath)
		realPath, rErr := common.FindRealBinary(spec.RealBinary)
		instID, inst := common.FindT3Instance(t3Settings, "", spec.CandidateInstanceIDs, spec.Name)
		t3Bin := ""
		if instID != "" {
			if cfg, ok := inst["config"].(map[string]any); ok && cfg != nil {
				t3Bin = common.AsString(cfg["binaryPath"])
			}
			if t3Bin == "" {
				t3Bin = common.AsString(inst["binaryPath"])
			}
		}
		statuses = append(statuses, DoctorAgentStatus{
			Agent:            spec.Name,
			WrapperName:      spec.WrapperName,
			WrapperPath:      wrapperPath,
			WrapperInstalled: wErr == nil,
			RealBinaryPath:   realPath,
			RealInstalled:    rErr == nil,
			T3InstanceID:     instID,
			T3BinaryPath:     t3Bin,
		})
	}

	return DoctorReport{
		Version:          Version,
		Platform:         runtime.GOOS + "/" + runtime.GOARCH,
		ExecutablePath:   selfExe,
		InstallDir:       installDir,
		InstallDirInPath: isDirInProcessPath(installDir),
		T3Home:           t3Home,
		T3SettingsPath:   t3SettingsPath,
		T3SettingsExists: settingsErr == nil,
		ServiceEnvPath:   serviceEnvPath,
		ServiceEnvExists: serviceErr == nil,
		Agents:           statuses,
	}
}

func cmdDoctor(args []string) int {
	var asJSON bool
	var dir string
	fs := flag.NewFlagSet("doctor", flag.ContinueOnError)
	fs.BoolVar(&asJSON, "json", false, "Output JSON report")
	fs.StringVar(&dir, "dir", "", "Check a specific install directory")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	report := collectDoctorReport(dir)
	if asJSON {
		rendered, _ := common.MarshalJSONPretty(report)
		fmt.Print(rendered)
		return 0
	}

	fmt.Printf("t3-wrapper %s (%s)\n", report.Version, report.Platform)
	fmt.Printf("  Executable : %s\n", report.ExecutablePath)
	fmt.Printf("  Install dir: %s (in PATH: %v)\n", report.InstallDir, report.InstallDirInPath)
	fmt.Printf("  T3 Home    : %s\n", report.T3Home)
	fmt.Printf("  settings   : %s (exists: %v)\n", report.T3SettingsPath, report.T3SettingsExists)
	fmt.Printf("  service.env: %s (exists: %v)\n", report.ServiceEnvPath, report.ServiceEnvExists)
	fmt.Println("\nAgents:")
	for _, a := range report.Agents {
		wMark := "missing"
		if a.WrapperInstalled {
			wMark = "linked "
		}
		rMark := "not found"
		if a.RealInstalled {
			rMark = a.RealBinaryPath
		}
		t3Info := ""
		if a.T3InstanceID != "" {
			t3Info = fmt.Sprintf(" | t3:%s -> %s", a.T3InstanceID, strings.TrimSpace(a.T3BinaryPath))
		}
		fmt.Printf("  %-10s  [wrapper: %s]  cli: %s%s\n", a.Agent, wMark, rMark, t3Info)
	}
	return 0
}
