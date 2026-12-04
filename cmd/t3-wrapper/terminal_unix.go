//go:build !windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

type terminalCandidate struct {
	name string
}

var linuxTerminalCandidates = []terminalCandidate{
	{name: "gnome-terminal"},
	{name: "kgx"},
	{name: "konsole"},
	{name: "xfce4-terminal"},
	{name: "mate-terminal"},
	{name: "tilix"},
	{name: "kitty"},
	{name: "alacritty"},
	{name: "wezterm"},
	{name: "foot"},
	{name: "lxterminal"},
	{name: "terminator"},
	{name: "x-terminal-emulator"},
	{name: "xterm"},
}

func isCharTTY(f *os.File) bool {
	if f == nil {
		return false
	}
	fi, err := f.Stat()
	if err != nil || (fi.Mode()&os.ModeCharDevice) == 0 {
		return false
	}
	if devNull, err := os.Stat(os.DevNull); err == nil && os.SameFile(fi, devNull) {
		return false
	}
	if runtime.GOOS == "linux" {
		const tcgets = 0x5401
		var buf [128]byte
		_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), tcgets, uintptr(unsafe.Pointer(&buf[0])))
		if errno != 0 {
			return false
		}
	}
	return true
}

func isInteractiveTerminal() bool {
	return isCharTTY(os.Stdin) && isCharTTY(os.Stdout)
}

func hasGUISessionEnv(getenv func(string) string) bool {
	return strings.TrimSpace(getenv("DISPLAY")) != "" || strings.TrimSpace(getenv("WAYLAND_DISPLAY")) != ""
}

func shouldAutoLaunchTerminal(goos string, interactive bool, getenv func(string) string) bool {
	if interactive {
		return false
	}
	if strings.TrimSpace(getenv("T3_WRAPPER_TERM_LAUNCHED")) == "1" {
		return false
	}
	switch goos {
	case "linux":
		return hasGUISessionEnv(getenv)
	case "darwin":
		// macOS .app bundles launched via LaunchServices/Finder have no TTY and no DISPLAY/WAYLAND_DISPLAY.
		// Skip auto-launching Terminal.app over SSH or CI.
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
		// konsole, tilix, alacritty, lxterminal, x-terminal-emulator, xterm
		return append([]string{termPath, "-e"}, cmdArgs...)
	}
}

func maybeLaunchInTerminal(args []string) (bool, error) {
	if !shouldAutoLaunchTerminal(runtime.GOOS, isInteractiveTerminal(), os.Getenv) {
		return false, nil
	}

	selfExe, err := os.Executable()
	if err != nil {
		return false, fmt.Errorf("gagal menemukan path binary: %w", err)
	}
	if abs, err := filepath.Abs(selfExe); err == nil {
		selfExe = abs
	}

	if runtime.GOOS == "darwin" {
		argv := darwinTerminalCommandSpec(selfExe)
		openBin := argv[0]
		if _, statErr := os.Stat(openBin); statErr != nil {
			if lookedUp, lpErr := exec.LookPath("open"); lpErr == nil {
				openBin = lookedUp
			}
		}
		cmd := exec.Command(openBin, argv[1:]...)
		if err := cmd.Run(); err != nil {
			return false, fmt.Errorf("gagal membuka Terminal.app: %w", err)
		}
		return true, nil
	}

	var lastErr error
	for _, cand := range linuxTerminalCandidates {
		termPath, err := exec.LookPath(cand.name)
		if err != nil {
			continue
		}
		argv := terminalCommandSpec(cand.name, termPath, selfExe, args)
		cmd := exec.Command(argv[0], argv[1:]...)
		cmd.Env = append(os.Environ(), "T3_WRAPPER_TERM_LAUNCHED=1")
		if err := cmd.Start(); err != nil {
			lastErr = err
			continue
		}
		_ = cmd.Process.Release()
		return true, nil
	}

	if lastErr != nil {
		return false, lastErr
	}
	return false, fmt.Errorf("tidak ada terminal emulator yang terdeteksi di PATH")
}

func enableConsoleVT() func() {
	return func() {}
}

type menuInput struct {
	mu         sync.Mutex
	savedState string
	rawActive  bool
	byteCh     chan byte
	errCh      chan error
	sigCh      chan os.Signal
	stopOnce   sync.Once
}

func runStty(args ...string) (string, error) {
	cmd := exec.Command("stty", args...)
	cmd.Stdin = os.Stdin
	out, err := cmd.Output()
	return strings.TrimSpace(string(out)), err
}

func openMenuInput() (*menuInput, bool) {
	saved, err := runStty("-g")
	if err != nil || saved == "" {
		return nil, false
	}

	m := &menuInput{
		savedState: saved,
		byteCh:     make(chan byte, 32),
		errCh:      make(chan error, 1),
		sigCh:      make(chan os.Signal, 2),
	}
	if !m.Resume() {
		return nil, false
	}

	signal.Notify(m.sigCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		_, ok := <-m.sigCh
		if ok {
			m.Suspend()
			_, _ = os.Stdout.WriteString(ansiShowCur)
			os.Exit(130)
		}
	}()

	go func() {
		buf := make([]byte, 1)
		for {
			n, readErr := os.Stdin.Read(buf)
			if n > 0 {
				m.byteCh <- buf[0]
			}
			if readErr != nil {
				m.errCh <- readErr
				return
			}
		}
	}()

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
	if _, err := runStty("-echo", "-icanon", "min", "1", "time", "0"); err != nil {
		return false
	}
	signal.Notify(m.sigCh, os.Interrupt, syscall.SIGTERM)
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
	signal.Stop(m.sigCh)
	_, _ = runStty(m.savedState)
	m.rawActive = false
}

func (m *menuInput) Close() {
	if m == nil {
		return
	}
	m.stopOnce.Do(func() {
		signal.Stop(m.sigCh)
		close(m.sigCh)
	})
	m.Suspend()
}

func (m *menuInput) ReadEvent() (menuEvent, error) {
	select {
	case b := <-m.byteCh:
		if b != 0x1b {
			return parseANSISequence([]byte{b}), nil
		}
		seq := []byte{b}
		// Distinguish standalone Esc from CSI/SS3 arrow escape sequence.
		select {
		case b2 := <-m.byteCh:
			seq = append(seq, b2)
			if b2 == '[' || b2 == 'O' {
				select {
				case b3 := <-m.byteCh:
					seq = append(seq, b3)
				case <-time.After(40 * time.Millisecond):
				}
			}
		case <-time.After(45 * time.Millisecond):
		}
		return parseANSISequence(seq), nil
	case err := <-m.errCh:
		return menuEvent{Kind: keyQuit}, err
	}
}
