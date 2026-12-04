package main

import (
	"fmt"
	"os"
	"runtime"
	"strings"

	"github.com/t3-wrapper/t3-wrapper/internal/agents"
)

// Version is set at build time via -ldflags "-X main.Version=..."
var Version = "1.0.0"

func printUsage() {
	fmt.Printf(`t3-wrapper %s (%s/%s) — Zero-dependency multi-call wrapper for T3 Code CLI agents

Usage:
  t3-wrapper install [flags]           Install binary + 17 agent links and register PATH
  t3-wrapper paths [agent] [--json]    Print installed wrapper paths & real CLI status
  t3-wrapper copy <agent> [--single]   Copy wrapper path to clipboard (stdout fallback)
  t3-wrapper doctor [--json]           Diagnose PATH, T3 settings, and real agent CLIs
  t3-wrapper ui [--port N] [--no-open] Open local Web UI for 1-click path copy & setup
  t3-wrapper menu                      Open interactive terminal option menu
  t3-wrapper list                      List all 17 supported agents
  t3-wrapper run <agent> [args...]     Run a specific agent wrapper directly
  t3-wrapper --<agent> [args...]       Shorthand to run a specific agent wrapper
  t3-wrapper version                   Show version information

Multi-call & Single-binary modes:
  1. Multi-call link: invoke via <agent>-t3-wrapper (e.g. opencode-t3-wrapper)
  2. Single binary:   set T3_WRAPPER_AGENT=<agent> and invoke t3-wrapper directly
`, Version, runtime.GOOS, runtime.GOARCH)
}

func cmdList() int {
	for _, spec := range agents.AllAgents() {
		aliases := ""
		if len(spec.Aliases) > 0 {
			aliases = " (aliases: " + strings.Join(spec.Aliases, ", ") + ")"
		}
		fmt.Printf("%-10s  %-22s  %s%s\n", spec.Name, spec.WrapperName, spec.Description, aliases)
	}
	return 0
}

func main() {
	os.Exit(runMain(os.Args))
}

func runMain(argv []string) int {
	// 1. Multi-call argv[0] dispatch: <agent>-t3-wrapper
	if len(argv) > 0 {
		if spec, ok := agents.DispatchArg0(argv[0]); ok {
			return spec.Run(argv[1:])
		}
	}

	args := []string{}
	if len(argv) > 1 {
		args = argv[1:]
	}

	// 2. Explicit CLI dispatch: t3-wrapper --<agent> ... or t3-wrapper run <agent> ...
	if len(args) > 0 {
		if strings.HasPrefix(args[0], "--") {
			cand := strings.TrimPrefix(args[0], "--")
			if spec, ok := agents.Lookup(cand); ok {
				return spec.Run(args[1:])
			}
		}
		if args[0] == "run" {
			if len(args) < 2 {
				fmt.Fprintln(os.Stderr, "Usage: t3-wrapper run <agent> [args...]")
				return 2
			}
			spec, ok := agents.Lookup(args[1])
			if !ok {
				fmt.Fprintf(os.Stderr, "Unknown agent %q. Run 't3-wrapper list' to see supported agents.\n", args[1])
				return 2
			}
			return spec.Run(args[2:])
		}
	}

	// 3. Single-binary mode via T3_WRAPPER_AGENT env var (checked before meta-commands so
	// agent subcommands like `version`, `doctor`, or `install` are forwarded cleanly).
	if envAgent := strings.TrimSpace(os.Getenv("T3_WRAPPER_AGENT")); envAgent != "" {
		spec, ok := agents.Lookup(envAgent)
		if !ok {
			fmt.Fprintf(os.Stderr, "Invalid T3_WRAPPER_AGENT=%q. Run 't3-wrapper list' to see supported agents.\n", envAgent)
			return 2
		}
		return spec.Run(args)
	}

	// 4. Meta-commands
	if len(args) == 0 {
		return runInteractiveEntry(nil)
	}

	switch args[0] {
	case "menu", "--menu":
		return runInteractiveEntry(args[1:])
	case "help", "--help", "-h":
		printUsage()
		return 0
	case "version", "--version", "-v":
		fmt.Printf("t3-wrapper %s (%s/%s)\n", Version, runtime.GOOS, runtime.GOARCH)
		return 0
	case "list":
		return cmdList()
	case "install":
		return cmdInstall(args[1:])
	case "doctor":
		return cmdDoctor(args[1:])
	case "paths":
		return cmdPaths(args[1:])
	case "copy":
		return cmdCopy(args[1:])
	case "ui":
		return cmdUI(args[1:])
	default:
		fmt.Fprintf(os.Stderr, "Unknown command %q. Run 't3-wrapper help' or 't3-wrapper run <agent> ...'.\n", args[0])
		return 2
	}
}
