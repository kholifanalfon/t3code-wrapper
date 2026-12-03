//go:build !windows

package common

import (
	"os"
	"path/filepath"
	"syscall"
	"time"
)

// TouchFile updates mtime/atime on path to now.
func TouchFile(path string) error {
	now := time.Now()
	return os.Chtimes(path, now, now)
}

// WithFileLock acquires an advisory exclusive flock on lockPath and executes fn.
// Falls back to running fn without lock if the lock file cannot be opened.
func WithFileLock(lockPath string, fn func() error) error {
	if err := os.MkdirAll(filepath.Dir(lockPath), 0o755); err != nil {
		return fn()
	}
	f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return fn()
	}
	defer f.Close()

	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err == nil {
		defer func() {
			_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
		}()
	}
	return fn()
}
