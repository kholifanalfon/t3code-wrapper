package common

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// RealBinarySpec configures how FindRealBinary locates an agent's underlying CLI binary.
type RealBinarySpec struct {
	AgentName      string
	WrapperNames   []string
	OverrideKeys   []string
	BinaryNames    []string
	UnixExtraDirs  []string
	WinExtraPaths  func(home, appData, localAppData string) []string
}

func isRegularFile(path string) bool {
	if path == "" {
		return false
	}
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info.Mode().IsRegular()
}

func isExecutableFile(path string) bool {
	if path == "" {
		return false
	}
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return false
	}
	if runtime.GOOS == "windows" {
		return true
	}
	return info.Mode().Perm()&0o111 != 0
}

func isSameFile(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	ia, errA := os.Stat(a)
	ib, errB := os.Stat(b)
	if errA == nil && errB == nil && os.SameFile(ia, ib) {
		return true
	}
	ra, _ := filepath.EvalSymlinks(a)
	rb, _ := filepath.EvalSymlinks(b)
	if ra != "" && rb != "" {
		return ra == rb
	}
	return false
}

func candidateStem(path string) string {
	base := filepath.Base(path)
	ext := filepath.Ext(base)
	return strings.ToLower(strings.TrimSuffix(base, ext))
}

// FindRealBinary locates the real CLI executable for an agent while guarding against wrapper recursion loops.
func FindRealBinary(spec RealBinarySpec) (string, error) {
	for _, key := range spec.OverrideKeys {
		if override := strings.TrimSpace(os.Getenv(key)); override != "" {
			expanded := ExpandUser(override)
			if isRegularFile(expanded) {
				return expanded, nil
			}
		}
	}

	selfExe, _ := os.Executable()
	selfArg0 := ""
	if len(os.Args) > 0 && os.Args[0] != "" {
		if abs, err := filepath.Abs(os.Args[0]); err == nil {
			selfArg0 = abs
		}
	}

	home := UserHomeDir()
	var candidates []string

	if runtime.GOOS == "windows" {
		appData := strings.TrimSpace(os.Getenv("APPDATA"))
		localAppData := strings.TrimSpace(os.Getenv("LOCALAPPDATA"))
		if spec.WinExtraPaths != nil {
			candidates = append(candidates, spec.WinExtraPaths(home, appData, localAppData)...)
		}
		for _, binName := range spec.BinaryNames {
			candidates = append(candidates, filepath.Join(home, ".local", "bin", binName+".exe"))
			if localAppData != "" {
				candidates = append(candidates, filepath.Join(localAppData, "Programs", binName, binName+".exe"))
			}
			if appData != "" {
				candidates = append(candidates, filepath.Join(appData, "npm", binName+".cmd"))
			}
		}
		for _, binName := range spec.BinaryNames {
			for _, ext := range []string{".exe", ".cmd", ""} {
				if found, err := exec.LookPath(binName + ext); err == nil {
					candidates = append(candidates, found)
				}
			}
		}
	} else {
		for _, dir := range spec.UnixExtraDirs {
			if dir == "" {
				continue
			}
			for _, binName := range spec.BinaryNames {
				candidates = append(candidates, filepath.Join(dir, binName))
			}
		}
		stdDirs := []string{
			filepath.Join(home, ".local", "bin"),
			"/opt/homebrew/bin",
			"/usr/local/bin",
			"/usr/bin",
		}
		for _, dir := range stdDirs {
			for _, binName := range spec.BinaryNames {
				candidates = append(candidates, filepath.Join(dir, binName))
			}
		}
		for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
			if dir == "" {
				continue
			}
			for _, binName := range spec.BinaryNames {
				candidates = append(candidates, filepath.Join(dir, binName))
			}
		}
	}

	for _, cand := range candidates {
		if !isExecutableFile(cand) {
			continue
		}
		if isSameFile(cand, selfExe) || isSameFile(cand, selfArg0) {
			continue
		}
		stem := candidateStem(cand)
		if stem == "t3-wrapper" || strings.HasPrefix(stem, "t3-wrapper-") {
			continue
		}
		skip := false
		for _, wname := range spec.WrapperNames {
			if wname != "" && strings.HasPrefix(stem, strings.ToLower(wname)) {
				skip = true
				break
			}
		}
		if skip {
			continue
		}
		return cand, nil
	}

	overrideHint := ""
	if len(spec.OverrideKeys) > 0 {
		overrideHint = spec.OverrideKeys[0]
	}
	return "", fmt.Errorf("could not locate real %s binary (set %s to its full path)", spec.AgentName, overrideHint)
}

// DefaultRealBinarySpec builds a standard RealBinarySpec for single-binary agents.
func DefaultRealBinarySpec(agentName string, binaryName string, overrideKey string, unixExtraDirs ...string) RealBinarySpec {
	return RealBinarySpec{
		AgentName:     agentName,
		WrapperNames:  []string{agentName + "-t3-wrapper"},
		OverrideKeys:  []string{overrideKey},
		BinaryNames:   []string{binaryName},
		UnixExtraDirs: unixExtraDirs,
	}
}

// QuoteWindowsCmdArg quotes a single argument for cmd.exe /d /s /c invocation.
func QuoteWindowsCmdArg(arg string) string {
	if arg == "" {
		return `""`
	}
	needsQuotes := false
	for i := 0; i < len(arg); i++ {
		switch arg[i] {
		case ' ', '\t', '"', '&', '|', '<', '>', '(', ')', '^', '%', '!', ';', ',':
			needsQuotes = true
		}
		if needsQuotes {
			break
		}
	}
	if !needsQuotes {
		return arg
	}
	var b strings.Builder
	b.WriteByte('"')
	backslashes := 0
	for i := 0; i < len(arg); i++ {
		c := arg[i]
		if c == '\\' {
			backslashes++
			continue
		}
		if c == '"' {
			b.WriteString(strings.Repeat(`\`, backslashes*2+1))
			b.WriteByte('"')
			backslashes = 0
			continue
		}
		if backslashes > 0 {
			b.WriteString(strings.Repeat(`\`, backslashes))
			backslashes = 0
		}
		b.WriteByte(c)
	}
	if backslashes > 0 {
		b.WriteString(strings.Repeat(`\`, backslashes*2))
	}
	b.WriteByte('"')
	return b.String()
}

// FormatWindowsCmdLine builds a cmd.exe /d /s /c command line string for running a .cmd/.bat file.
func FormatWindowsCmdLine(cmdExePath string, batchPath string, args []string) string {
	parts := make([]string, 0, len(args)+1)
	parts = append(parts, QuoteWindowsCmdArg(batchPath))
	for _, a := range args {
		parts = append(parts, QuoteWindowsCmdArg(a))
	}
	inner := strings.Join(parts, " ")
	return QuoteWindowsCmdArg(cmdExePath) + ` /d /s /c "` + inner + `"`
}
