//go:build windows

package common

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
)

func buildChildCmd(binary string, args []string) *exec.Cmd {
	ext := strings.ToLower(filepath.Ext(binary))
	if ext == ".cmd" || ext == ".bat" {
		comspec := strings.TrimSpace(os.Getenv("COMSPEC"))
		if comspec == "" {
			comspec = "cmd.exe"
		}
		cmd := exec.Command(comspec)
		cmd.SysProcAttr = &syscall.SysProcAttr{
			CmdLine: FormatWindowsCmdLine(comspec, binary, args),
		}
		return cmd
	}
	return exec.Command(binary, args...)
}

func runWithSignals(cmd *exec.Cmd) int {
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	sigCh := make(chan os.Signal, 2)
	signal.Notify(sigCh, os.Interrupt)
	defer signal.Stop(sigCh)

	if err := cmd.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "failed to start %s: %v\n", cmd.Path, err)
		return 1
	}

	done := make(chan error, 1)
	go func() {
		done <- cmd.Wait()
	}()

	for {
		select {
		case <-sigCh:
			if cmd.Process != nil {
				_ = cmd.Process.Signal(os.Interrupt)
			}
		case err := <-done:
			if err != nil {
				if exitErr, ok := err.(*exec.ExitError); ok {
					return exitErr.ExitCode()
				}
				fmt.Fprintf(os.Stderr, "process error: %v\n", err)
				return 1
			}
			return 0
		}
	}
}

// ExecProcess executes binary as a child process on Windows, handling .cmd/.bat shims via cmd.exe /d /s /c.
func ExecProcess(binary string, args []string) int {
	cmd := buildChildCmd(binary, args)
	cmd.Env = os.Environ()
	return runWithSignals(cmd)
}

// RunSubprocess executes binary as a child process with optional env overrides and returns its exit code.
func RunSubprocess(binary string, args []string, extraEnv map[string]string) int {
	cmd := buildChildCmd(binary, args)
	env := os.Environ()
	for k, v := range extraEnv {
		env = append(env, k+"="+v)
	}
	cmd.Env = env
	return runWithSignals(cmd)
}
