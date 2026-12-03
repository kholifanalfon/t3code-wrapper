//go:build !windows

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/t3-wrapper/t3-wrapper/internal/common"
)

func defaultInstallDir(system bool) string {
	home := common.UserHomeDir()
	localBin := filepath.Join(home, ".local", "bin")
	if system {
		return "/usr/local/bin"
	}
	if runtime.GOOS == "darwin" {
		if runtime.GOARCH == "arm64" && isDirWritable("/opt/homebrew/bin") {
			return "/opt/homebrew/bin"
		}
		if isDirWritable("/usr/local/bin") {
			return "/usr/local/bin"
		}
		return localBin
	}
	// Linux: prefer ~/.local/bin unless /usr/local/bin is already user-writable without root.
	if os.Geteuid() != 0 && isDirWritable("/usr/local/bin") && isDirInProcessPath("/usr/local/bin") {
		return "/usr/local/bin"
	}
	return localBin
}

func ensureDirInPath(dir string) ([]string, bool, error) {
	if isDirInProcessPath(dir) {
		return nil, false, nil
	}

	home := common.UserHomeDir()
	exportExpr := fmt.Sprintf(`export PATH=%q`, dir+":$PATH")
	localBin := filepath.Join(home, ".local", "bin")
	if filepath.Clean(dir) == filepath.Clean(localBin) {
		exportExpr = `export PATH="$HOME/.local/bin:$PATH"`
	}
	block := "\n# Added by t3-wrapper\n" + exportExpr + "\n"

	var targets []string
	if runtime.GOOS == "darwin" {
		candidates := []string{
			filepath.Join(home, ".zshrc"),
			filepath.Join(home, ".zprofile"),
			filepath.Join(home, ".bash_profile"),
		}
		for _, c := range candidates {
			if _, err := os.Stat(c); err == nil {
				targets = append(targets, c)
			}
		}
		if len(targets) == 0 {
			targets = append(targets, filepath.Join(home, ".zshrc"))
		}
	} else {
		shell := strings.ToLower(os.Getenv("SHELL"))
		candidates := []string{
			filepath.Join(home, ".profile"),
			filepath.Join(home, ".bashrc"),
			filepath.Join(home, ".zshrc"),
		}
		for _, c := range candidates {
			if _, err := os.Stat(c); err == nil {
				targets = append(targets, c)
			}
		}
		if strings.Contains(shell, "zsh") {
			zshrc := filepath.Join(home, ".zshrc")
			if !containsString(targets, zshrc) {
				targets = append(targets, zshrc)
			}
		} else if len(targets) == 0 {
			targets = append(targets, filepath.Join(home, ".profile"), filepath.Join(home, ".bashrc"))
		}
	}

	var updated []string
	for _, profilePath := range targets {
		existingBytes, err := os.ReadFile(profilePath)
		if err != nil && !os.IsNotExist(err) {
			continue
		}
		existing := string(existingBytes)
		if strings.Contains(existing, dir) || (filepath.Clean(dir) == filepath.Clean(localBin) && strings.Contains(existing, "$HOME/.local/bin")) {
			continue
		}
		prefix := ""
		if len(existing) > 0 && !strings.HasSuffix(existing, "\n") {
			prefix = "\n"
		}
		if err := common.AtomicWriteText(profilePath, existing+prefix+block, 0o644); err != nil {
			return updated, len(updated) > 0, err
		}
		updated = append(updated, profilePath)
	}
	return updated, len(updated) > 0, nil
}

func containsString(list []string, target string) bool {
	for _, item := range list {
		if item == target {
			return true
		}
	}
	return false
}
