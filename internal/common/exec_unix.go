//go:build !windows

package common

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
)

// ExecProcess replaces the current process via execve on Unix-like systems.
func ExecProcess(binary string, args []string) int {
	argv := make([]string, 0, len(args)+1)
	argv = append(argv, binary)
	argv = append(argv, args...)
	if err := syscall.Exec(binary, argv, os.Environ()); err != nil {
		fmt.Fprintf(os.Stderr, "failed to exec %s: %v\n", binary, err)
		return 1
	}
	return 0
}

// RunSubprocess executes binary as a child process with optional env overrides and returns its exit code.
func RunSubprocess(binary string, args []string, extraEnv map[string]string) int {
	cmd := exec.Command(binary, args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	env := os.Environ()
	for k, v := range extraEnv {
		env = append(env, k+"="+v)
	}
	cmd.Env = env
	if err := cmd.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return exitErr.ExitCode()
		}
		fmt.Fprintf(os.Stderr, "failed to run %s: %v\n", binary, err)
		return 1
	}
	return 0
}
