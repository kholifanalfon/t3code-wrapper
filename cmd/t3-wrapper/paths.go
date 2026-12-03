package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/t3-wrapper/t3-wrapper/internal/agents"
	"github.com/t3-wrapper/t3-wrapper/internal/common"
)

func cmdPaths(args []string) int {
	var asJSON bool
	var installedOnly bool
	var single bool
	var dir string
	fs := flag.NewFlagSet("paths", flag.ContinueOnError)
	fs.BoolVar(&asJSON, "json", false, "Output JSON")
	fs.BoolVar(&installedOnly, "installed-only", false, "Show only agents whose real CLI binary is detected")
	fs.BoolVar(&single, "single", false, "Show single-binary t3-wrapper path (for T3_WRAPPER_AGENT mode)")
	fs.StringVar(&dir, "dir", "", "Resolve paths inside a specific install directory")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	report := collectDoctorReport(dir)
	rest := fs.Args()
	if len(rest) > 0 {
		spec, ok := agents.Lookup(rest[0])
		if !ok {
			fmt.Fprintf(os.Stderr, "Unknown agent %q.\n", rest[0])
			return 2
		}
		target := filepath.Join(report.InstallDir, binaryFileName(spec.WrapperName))
		if single {
			target = filepath.Join(report.InstallDir, binaryFileName("t3-wrapper"))
		}
		fmt.Println(target)
		return 0
	}

	var rows []DoctorAgentStatus
	for _, a := range report.Agents {
		if installedOnly && !a.RealInstalled {
			continue
		}
		rows = append(rows, a)
	}

	if asJSON {
		rendered, _ := common.MarshalJSONPretty(map[string]any{
			"install_dir":        report.InstallDir,
			"single_binary_path": filepath.Join(report.InstallDir, binaryFileName("t3-wrapper")),
			"agents":             rows,
		})
		fmt.Print(rendered)
		return 0
	}

	singlePath := filepath.Join(report.InstallDir, binaryFileName("t3-wrapper"))
	fmt.Printf("Install dir       : %s\n", report.InstallDir)
	fmt.Printf("Single-binary path: %s (pair with T3_WRAPPER_AGENT=<agent>)\n\n", singlePath)
	for _, a := range rows {
		cliStatus := "cli: not found"
		if a.RealInstalled {
			cliStatus = "cli: " + a.RealBinaryPath
		}
		linkState := "(not installed)"
		if a.WrapperInstalled {
			linkState = "(ready)"
		}
		fmt.Printf("%-10s  %-48s  %-16s  %s\n", a.Agent, a.WrapperPath, linkState, cliStatus)
	}
	return 0
}

func copyTextToClipboard(text string) (string, error) {
	type clipCmd struct {
		name string
		args []string
	}
	var candidates []clipCmd
	switch runtime.GOOS {
	case "darwin":
		candidates = []clipCmd{{name: "pbcopy"}}
	case "windows":
		candidates = []clipCmd{{name: "clip.exe"}, {name: "clip"}}
	default:
		candidates = []clipCmd{
			{name: "wl-copy"},
			{name: "xclip", args: []string{"-selection", "clipboard"}},
			{name: "xsel", args: []string{"--clipboard", "--input"}},
		}
	}

	for _, c := range candidates {
		path, err := exec.LookPath(c.name)
		if err != nil {
			continue
		}
		cmd := exec.Command(path, c.args...)
		cmd.Stdin = bytes.NewBufferString(text)
		if err := cmd.Run(); err == nil {
			return c.name, nil
		}
	}
	return "", fmt.Errorf("no clipboard utility available")
}

func cmdCopy(args []string) int {
	var single bool
	var dir string
	fs := flag.NewFlagSet("copy", flag.ContinueOnError)
	fs.BoolVar(&single, "single", false, "Copy the single-binary t3-wrapper path instead of <agent>-t3-wrapper")
	fs.StringVar(&dir, "dir", "", "Resolve path inside a specific install directory")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	rest := fs.Args()
	if len(rest) == 0 {
		fmt.Fprintln(os.Stderr, "Usage: t3-wrapper copy <agent> [--single] [--dir <path>]")
		return 2
	}

	spec, ok := agents.Lookup(rest[0])
	if !ok {
		fmt.Fprintf(os.Stderr, "Unknown agent %q. Run 't3-wrapper list' to see supported agents.\n", rest[0])
		return 2
	}

	installDir := strings.TrimSpace(dir)
	if installDir == "" {
		installDir = resolveActiveInstallDir()
	} else {
		installDir = common.ExpandUser(installDir)
	}

	target := filepath.Join(installDir, binaryFileName(spec.WrapperName))
	if single {
		target = filepath.Join(installDir, binaryFileName("t3-wrapper"))
	}

	if tool, err := copyTextToClipboard(target); err == nil {
		fmt.Printf("%s\n", target)
		fmt.Fprintf(os.Stderr, "Copied to clipboard via %s.\n", tool)
		return 0
	}

	// Stdout fallback when no clipboard utility is installed
	fmt.Printf("%s\n", target)
	fmt.Fprintf(os.Stderr, "Note: clipboard utility unavailable; printed path to stdout.\n")
	return 0
}
