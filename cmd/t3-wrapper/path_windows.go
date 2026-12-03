//go:build windows

package main

import (
	"fmt"
	"path/filepath"
	"syscall"
	"unsafe"

	"github.com/t3-wrapper/t3-wrapper/internal/common"
)

const (
	hkeyCurrentUser  = uintptr(0x80000001)
	keyQueryValue    = 0x0001
	keySetValue      = 0x0002
	regExpandSZ      = 2
	errorFileNotFound = 2
	hwndBroadcast    = uintptr(0xffff)
	wmSettingChange  = 0x001A
	smtoAbortIfHung  = 0x0002
)

var (
	advapi32              = syscall.NewLazyDLL("advapi32.dll")
	procRegOpenKeyExW     = advapi32.NewProc("RegOpenKeyExW")
	procRegQueryValueExW  = advapi32.NewProc("RegQueryValueExW")
	procRegSetValueExW    = advapi32.NewProc("RegSetValueExW")
	procRegCloseKey       = advapi32.NewProc("RegCloseKey")
	user32                = syscall.NewLazyDLL("user32.dll")
	procSendMessageTimeoutW = user32.NewProc("SendMessageTimeoutW")
)

func defaultInstallDir(_ bool) string {
	return filepath.Join(common.UserHomeDir(), ".local", "bin")
}

func ensureDirInPath(dir string) ([]string, bool, error) {
	subKey, err := syscall.UTF16PtrFromString("Environment")
	if err != nil {
		return nil, false, err
	}
	valName, err := syscall.UTF16PtrFromString("Path")
	if err != nil {
		return nil, false, err
	}

	var hKey uintptr
	r1, _, _ := procRegOpenKeyExW.Call(
		hkeyCurrentUser,
		uintptr(unsafe.Pointer(subKey)),
		0,
		uintptr(keyQueryValue|keySetValue),
		uintptr(unsafe.Pointer(&hKey)),
	)
	if r1 != 0 {
		return nil, false, fmt.Errorf("RegOpenKeyExW failed with code %d", r1)
	}
	defer procRegCloseKey.Call(hKey)

	existing, err := queryRegString(hKey, valName)
	if err != nil {
		return nil, false, err
	}

	updated, changed := AppendWindowsPathList(existing, dir)
	if !changed {
		return nil, false, nil
	}

	u16, err := syscall.UTF16FromString(updated)
	if err != nil {
		return nil, false, err
	}
	r2, _, _ := procRegSetValueExW.Call(
		hKey,
		uintptr(unsafe.Pointer(valName)),
		0,
		uintptr(regExpandSZ),
		uintptr(unsafe.Pointer(&u16[0])),
		uintptr(len(u16)*2),
	)
	if r2 != 0 {
		return nil, false, fmt.Errorf("RegSetValueExW failed with code %d", r2)
	}

	envPtr, _ := syscall.UTF16PtrFromString("Environment")
	var result uintptr
	_, _, _ = procSendMessageTimeoutW.Call(
		hwndBroadcast,
		wmSettingChange,
		0,
		uintptr(unsafe.Pointer(envPtr)),
		smtoAbortIfHung,
		2000,
		uintptr(unsafe.Pointer(&result)),
	)

	return []string{`HKCU\Environment\Path`}, true, nil
}

func queryRegString(hKey uintptr, valName *uint16) (string, error) {
	var typ uint32
	var cbData uint32
	r1, _, _ := procRegQueryValueExW.Call(
		hKey,
		uintptr(unsafe.Pointer(valName)),
		0,
		uintptr(unsafe.Pointer(&typ)),
		0,
		uintptr(unsafe.Pointer(&cbData)),
	)
	if r1 == errorFileNotFound {
		return "", nil
	}
	if r1 != 0 {
		return "", fmt.Errorf("RegQueryValueExW size query failed with code %d", r1)
	}
	if cbData == 0 {
		return "", nil
	}
	buf := make([]uint16, (cbData+1)/2)
	r2, _, _ := procRegQueryValueExW.Call(
		hKey,
		uintptr(unsafe.Pointer(valName)),
		0,
		uintptr(unsafe.Pointer(&typ)),
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(unsafe.Pointer(&cbData)),
	)
	if r2 != 0 {
		return "", fmt.Errorf("RegQueryValueExW read failed with code %d", r2)
	}
	return syscall.UTF16ToString(buf), nil
}
