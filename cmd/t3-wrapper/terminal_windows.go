//go:build windows

package main

import (
	"os"
	"strings"
	"sync"
	"syscall"
	"unsafe"
)

var (
	kernel32Term           = syscall.NewLazyDLL("kernel32.dll")
	procGetStdHandle       = kernel32Term.NewProc("GetStdHandle")
	procGetConsoleMode     = kernel32Term.NewProc("GetConsoleMode")
	procSetConsoleMode     = kernel32Term.NewProc("SetConsoleMode")
	procReadConsoleInputW  = kernel32Term.NewProc("ReadConsoleInputW")
	procGetConsoleOutputCP = kernel32Term.NewProc("GetConsoleOutputCP")
	procSetConsoleOutputCP = kernel32Term.NewProc("SetConsoleOutputCP")
)

const (
	stdInputHandle  = ^uintptr(10 - 1) // -10 (STD_INPUT_HANDLE)
	stdOutputHandle = ^uintptr(11 - 1) // -11 (STD_OUTPUT_HANDLE)

	enableProcessedInput           = 0x0001
	enableLineInput                = 0x0002
	enableEchoInput                = 0x0004
	enableVirtualTerminalProcess   = 0x0004
	keyEventRecordType             = 0x0001
	vkReturn                       = 0x0D
	vkEscape                       = 0x1B
	vkUp                           = 0x26
	vkDown                         = 0x28
)

type winInputRecord struct {
	EventType uint16
	_         uint16
	Event     [16]byte
}

func getConsoleMode(handle uintptr) (uint32, bool) {
	if handle == 0 || handle == ^uintptr(0) {
		return 0, false
	}
	var mode uint32
	r, _, _ := procGetConsoleMode.Call(handle, uintptr(unsafe.Pointer(&mode)))
	return mode, r != 0
}

func isInteractiveTerminal() bool {
	inH := os.Stdin.Fd()
	outH := os.Stdout.Fd()
	_, inOK := getConsoleMode(inH)
	_, outOK := getConsoleMode(outH)
	return inOK && outOK
}

// Windows console binaries already open a Command Prompt / Windows Terminal window on double-click.
func maybeLaunchInTerminal(_ []string) (bool, error) {
	return false, nil
}

// Keep shared helpers compiled cleanly on Windows for cross-platform unit tests.
func shouldAutoLaunchTerminal(goos string, interactive bool, getenv func(string) string) bool {
	if interactive {
		return false
	}
	if strings.TrimSpace(getenv("T3_WRAPPER_TERM_LAUNCHED")) == "1" {
		return false
	}
	switch goos {
	case "linux":
		return strings.TrimSpace(getenv("DISPLAY")) != "" || strings.TrimSpace(getenv("WAYLAND_DISPLAY")) != ""
	case "darwin":
		if strings.TrimSpace(getenv("SSH_CONNECTION")) != "" ||
			strings.TrimSpace(getenv("SSH_TTY")) != "" ||
			strings.TrimSpace(getenv("CI")) != "" {
			return false
		}
		return true
	default:
		return false
	}
}

func darwinTerminalCommandSpec(selfExe string) []string {
	return []string{"/usr/bin/open", "-a", "Terminal", selfExe}
}

func terminalCommandSpec(termName, termPath, selfExe string, extraArgs []string) []string {
	cmdArgs := append([]string{selfExe, "--menu"}, extraArgs...)
	switch termName {
	case "gnome-terminal":
		return append([]string{termPath, "--title", "t3-wrapper", "--"}, cmdArgs...)
	case "kgx", "mate-terminal":
		return append([]string{termPath, "--"}, cmdArgs...)
	case "xfce4-terminal", "terminator":
		return append([]string{termPath, "-x"}, cmdArgs...)
	case "wezterm":
		return append([]string{termPath, "start", "--"}, cmdArgs...)
	case "kitty", "foot":
		return append([]string{termPath}, cmdArgs...)
	default:
		return append([]string{termPath, "-e"}, cmdArgs...)
	}
}

func enableConsoleVT() func() {
	outH := os.Stdout.Fd()
	origMode, modeOK := getConsoleMode(outH)
	if modeOK {
		_, _, _ = procSetConsoleMode.Call(outH, uintptr(origMode|enableVirtualTerminalProcess))
	}
	prevCP, _, _ := procGetConsoleOutputCP.Call()
	if prevCP != 0 && prevCP != 65001 {
		_, _, _ = procSetConsoleOutputCP.Call(65001)
	}
	return func() {
		if modeOK {
			_, _, _ = procSetConsoleMode.Call(outH, uintptr(origMode))
		}
		if prevCP != 0 && prevCP != 65001 {
			_, _, _ = procSetConsoleOutputCP.Call(prevCP)
		}
	}
}

type menuInput struct {
	mu       sync.Mutex
	inHandle uintptr
	origMode uint32
	rawActive bool
}

func openMenuInput() (*menuInput, bool) {
	inH := os.Stdin.Fd()
	origMode, ok := getConsoleMode(inH)
	if !ok {
		return nil, false
	}
	m := &menuInput{
		inHandle: inH,
		origMode: origMode,
	}
	if !m.Resume() {
		return nil, false
	}
	return m, true
}

func (m *menuInput) Resume() bool {
	if m == nil {
		return false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.rawActive {
		return true
	}
	rawMode := m.origMode &^ (enableLineInput | enableEchoInput)
	rawMode |= enableProcessedInput
	r, _, _ := procSetConsoleMode.Call(m.inHandle, uintptr(rawMode))
	if r == 0 {
		return false
	}
	m.rawActive = true
	return true
}

func (m *menuInput) Suspend() {
	if m == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.rawActive {
		return
	}
	_, _, _ = procSetConsoleMode.Call(m.inHandle, uintptr(m.origMode))
	m.rawActive = false
}

func (m *menuInput) Close() {
	m.Suspend()
}

func (m *menuInput) ReadEvent() (menuEvent, error) {
	var rec winInputRecord
	var readCount uint32
	for {
		r, _, err := procReadConsoleInputW.Call(
			m.inHandle,
			uintptr(unsafe.Pointer(&rec)),
			1,
			uintptr(unsafe.Pointer(&readCount)),
		)
		if r == 0 {
			return menuEvent{Kind: keyQuit}, err
		}
		if readCount == 0 || rec.EventType != keyEventRecordType {
			continue
		}
		// KEY_EVENT_RECORD layout:
		// offset 0..3: bKeyDown (int32)
		// offset 4..5: wRepeatCount (uint16)
		// offset 6..7: wVirtualKeyCode (uint16)
		// offset 8..9: wVirtualScanCode (uint16)
		// offset 10..11: UnicodeChar (uint16)
		keyDown := *(*uint32)(unsafe.Pointer(&rec.Event[0]))
		if keyDown == 0 {
			continue
		}
		vk := *(*uint16)(unsafe.Pointer(&rec.Event[6]))
		ch := *(*uint16)(unsafe.Pointer(&rec.Event[10]))

		switch vk {
		case vkUp:
			return menuEvent{Kind: keyUp}, nil
		case vkDown:
			return menuEvent{Kind: keyDownKey()}, nil
		case vkReturn:
			return menuEvent{Kind: keyEnter}, nil
		case vkEscape:
			return menuEvent{Kind: keyQuit}, nil
		}

		switch {
		case ch == 3 || ch == 'q' || ch == 'Q':
			return menuEvent{Kind: keyQuit}, nil
		case ch == 'k' || ch == 'K':
			return menuEvent{Kind: keyUp}, nil
		case ch == 'j' || ch == 'J':
			return menuEvent{Kind: keyDownKey()}, nil
		case ch >= '1' && ch <= '9':
			return menuEvent{Kind: keyDigit, Digit: int(ch - '0')}, nil
		}
	}
}

func keyDownKey() menuKeyKind {
	return keyDown
}
