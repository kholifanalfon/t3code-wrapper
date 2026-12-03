package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/t3-wrapper/t3-wrapper/internal/common"
)

func binaryFileName(base string) string {
	if runtime.GOOS == "windows" {
		if strings.HasSuffix(strings.ToLower(base), ".exe") {
			return base
		}
		return base + ".exe"
	}
	return base
}

func isDirInProcessPath(dir string) bool {
	target := normalizeDirForCompare(dir)
	if target == "" {
		return false
	}
	for _, entry := range filepath.SplitList(os.Getenv("PATH")) {
		if entry == "" {
			continue
		}
		if normalizeDirForCompare(entry) == target {
			return true
		}
	}
	return false
}

func normalizeDirForCompare(dir string) string {
	expanded := common.ExpandUser(strings.TrimSpace(dir))
	if expanded == "" {
		return ""
	}
	cleaned := filepath.Clean(expanded)
	if abs, err := filepath.Abs(cleaned); err == nil {
		cleaned = abs
	}
	if realPath, err := filepath.EvalSymlinks(cleaned); err == nil {
		cleaned = realPath
	}
	if runtime.GOOS == "windows" {
		return strings.ToLower(cleaned)
	}
	return cleaned
}

func isDirWritable(dir string) bool {
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		return false
	}
	f, err := os.CreateTemp(dir, ".t3-wrapper-write-test-*")
	if err != nil {
		return false
	}
	name := f.Name()
	_ = f.Close()
	_ = os.Remove(name)
	return true
}

// AppendWindowsPathList appends dir to a semicolon-separated PATH string if not already present (case-insensitive).
func AppendWindowsPathList(existing string, dir string) (string, bool) {
	trimmedDir := strings.TrimRight(strings.TrimSpace(dir), `\/`)
	if trimmedDir == "" {
		return existing, false
	}
	parts := strings.Split(existing, ";")
	var cleaned []string
	for _, p := range parts {
		pTrim := strings.TrimSpace(p)
		if pTrim == "" {
			continue
		}
		cleaned = append(cleaned, pTrim)
		pNorm := strings.TrimRight(pTrim, `\/`)
		if strings.EqualFold(pNorm, trimmedDir) {
			return existing, false
		}
	}
	cleaned = append(cleaned, trimmedDir)
	return strings.Join(cleaned, ";"), true
}
