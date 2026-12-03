//go:build windows

package common

import (
	"os"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"
)

var (
	kernel32DLL   = syscall.NewLazyDLL("kernel32.dll")
	procLockEx    = kernel32DLL.NewProc("LockFileEx")
	procUnlockEx  = kernel32DLL.NewProc("UnlockFileEx")
)

const lockfileExclusiveLock = 0x00000002

// TouchFile updates mtime/atime on path to now.
func TouchFile(path string) error {
	now := time.Now()
	return os.Chtimes(path, now, now)
}

// WithFileLock acquires an exclusive Win32 LockFileEx lock on lockPath and executes fn.
func WithFileLock(lockPath string, fn func() error) error {
	if err := os.MkdirAll(filepath.Dir(lockPath), 0o755); err != nil {
		return fn()
	}
	f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return fn()
	}
	defer f.Close()

	var overlapped syscall.Overlapped
	r1, _, _ := procLockEx.Call(
		f.Fd(),
		lockfileExclusiveLock,
		0,
		1,
		0,
		uintptr(unsafe.Pointer(&overlapped)),
	)
	if r1 != 0 {
		defer func() {
			var unlockOverlapped syscall.Overlapped
			_, _, _ = procUnlockEx.Call(
				f.Fd(),
				0,
				1,
				0,
				uintptr(unsafe.Pointer(&unlockOverlapped)),
			)
		}()
	}
	return fn()
}
