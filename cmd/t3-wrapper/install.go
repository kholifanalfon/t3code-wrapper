package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/t3-wrapper/t3-wrapper/internal/agents"
	"github.com/t3-wrapper/t3-wrapper/internal/common"
)

// InstallOptions configures t3-wrapper installation.
type InstallOptions struct {
	Dir            string
	System         bool
	SingleOnly     bool
	AgentsCSV      string
	ApplyT3        bool
	SingleBinaryT3 bool
	CreateMissing  bool
	NoPath         bool
	JSON           bool
}

// InstallResult summarizes the outcome of an installation run.
type InstallResult struct {
	InstallDir      string         `json:"install_dir"`
	BinaryPath      string         `json:"binary_path"`
	SingleOnly      bool           `json:"single_only"`
	CreatedLinks    []string       `json:"created_links"`
	PathUpdated     bool           `json:"path_updated"`
	PathProfiles    []string       `json:"path_profiles,omitempty"`
	AlreadyInPath   bool           `json:"already_in_path"`
	T3Apply         *ApplyT3Result `json:"t3_apply,omitempty"`
	SyncedCatalogs  []string       `json:"synced_catalogs,omitempty"`
	RestartRequired bool           `json:"restart_required"`
}

func resolveSelectedAgents(csv string) ([]agents.AgentSpec, error) {
	all := agents.AllAgents()
	trimmed := strings.TrimSpace(csv)
	if trimmed == "" || strings.EqualFold(trimmed, "all") {
		return all, nil
	}
	var selected []agents.AgentSpec
	seen := make(map[string]bool)
	for _, raw := range strings.Split(trimmed, ",") {
		tok := strings.TrimSpace(raw)
		if tok == "" {
			continue
		}
		spec, ok := agents.Lookup(tok)
		if !ok {
			return nil, fmt.Errorf("unknown agent %q in --agents", tok)
		}
		if !seen[spec.Name] {
			seen[spec.Name] = true
			selected = append(selected, spec)
		}
	}
	if len(selected) == 0 {
		return nil, fmt.Errorf("no valid agents specified in --agents")
	}
	return selected, nil
}

func performInstall(opts InstallOptions) (InstallResult, error) {
	installDir := strings.TrimSpace(opts.Dir)
	if installDir == "" {
		installDir = defaultInstallDir(opts.System)
	} else {
		installDir = common.ExpandUser(installDir)
		if abs, err := filepath.Abs(installDir); err == nil {
			installDir = abs
		}
	}

	selected, err := resolveSelectedAgents(opts.AgentsCSV)
	if err != nil {
		return InstallResult{}, err
	}

	if err := os.MkdirAll(installDir, 0o755); err != nil {
		return InstallResult{}, fmt.Errorf("cannot create install directory %s: %w", installDir, err)
	}

	selfExe, err := os.Executable()
	if err != nil {
		return InstallResult{}, fmt.Errorf("cannot locate current executable: %w", err)
	}
	if resolved, err := filepath.EvalSymlinks(selfExe); err == nil {
		selfExe = resolved
	}

	destBinary := filepath.Join(installDir, binaryFileName("t3-wrapper"))
	if err := installBinaryCopy(selfExe, destBinary); err != nil {
		return InstallResult{}, err
	}

	res := InstallResult{
		InstallDir:    installDir,
		BinaryPath:    destBinary,
		SingleOnly:    opts.SingleOnly,
		CreatedLinks:  []string{},
		AlreadyInPath: isDirInProcessPath(installDir),
	}

	if !opts.SingleOnly {
		for _, spec := range selected {
			names := append([]string{spec.WrapperName}, spec.ExtraWrapperNames...)
			for _, wname := range names {
				linkPath := filepath.Join(installDir, binaryFileName(wname))
				if err := installAgentLink(destBinary, linkPath); err != nil {
					return res, fmt.Errorf("failed creating link %s: %w", linkPath, err)
				}
				res.CreatedLinks = append(res.CreatedLinks, linkPath)
			}
		}
	}

	if !opts.NoPath && !res.AlreadyInPath {
		profiles, updated, pathErr := ensureDirInPath(installDir)
		if pathErr != nil {
			fmt.Fprintf(os.Stderr, "Warning: could not update PATH automatically: %v\n", pathErr)
		}
		res.PathUpdated = updated
		res.PathProfiles = profiles
		res.RestartRequired = updated
	}

	if opts.ApplyT3 {
		singleMode := opts.SingleBinaryT3 || opts.SingleOnly
		createMissing := opts.CreateMissing || (strings.TrimSpace(opts.AgentsCSV) != "" && !strings.EqualFold(strings.TrimSpace(opts.AgentsCSV), "all"))
		applyRes, err := applyWrappersToT3Settings(installDir, selected, singleMode, createMissing)
		if err != nil {
			return res, err
		}
		res.T3Apply = &applyRes
		res.SyncedCatalogs = agents.SyncCatalogsOnInstall(selected)
	}

	return res, nil
}

func installBinaryCopy(src string, dst string) error {
	srcInfo, err := os.Stat(src)
	if err != nil {
		return fmt.Errorf("stat source binary %s: %w", src, err)
	}
	if dstInfo, err := os.Stat(dst); err == nil && os.SameFile(srcInfo, dstInfo) {
		if runtime.GOOS != "windows" {
			_ = os.Chmod(dst, 0o755)
		}
		return nil
	}

	dir := filepath.Dir(dst)
	tmp, err := os.CreateTemp(dir, ".t3-wrapper-install-*.tmp")
	if err != nil {
		return fmt.Errorf("cannot write to %s (try --dir ~/.local/bin or check permissions): %w", dir, err)
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	in, err := os.Open(src)
	if err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := io.Copy(tmp, in); err != nil {
		_ = in.Close()
		_ = tmp.Close()
		return err
	}
	_ = in.Close()
	if err := tmp.Close(); err != nil {
		return err
	}
	if runtime.GOOS != "windows" {
		_ = os.Chmod(tmpPath, 0o755)
	}
	if err := os.Rename(tmpPath, dst); err != nil {
		return fmt.Errorf("failed replacing %s: %w", dst, err)
	}
	cleanup = false
	return nil
}

func installAgentLink(targetBinary string, linkPath string) error {
	if _, err := os.Lstat(linkPath); err == nil {
		_ = os.Remove(linkPath)
	}
	if runtime.GOOS == "windows" {
		if err := os.Link(targetBinary, linkPath); err == nil {
			return nil
		}
		return installBinaryCopy(targetBinary, linkPath)
	}
	return os.Symlink(filepath.Base(targetBinary), linkPath)
}

func cmdInstall(args []string) int {
	var opts InstallOptions
	fs := flag.NewFlagSet("install", flag.ContinueOnError)
	fs.StringVar(&opts.Dir, "dir", "", "Target bin directory (defaults to OS-optimal global PATH dir)")
	fs.BoolVar(&opts.System, "system", false, "Install to /usr/local/bin on Unix")
	fs.BoolVar(&opts.SingleOnly, "single-only", false, "Install only t3-wrapper without 17 <agent>-t3-wrapper links")
	fs.StringVar(&opts.AgentsCSV, "agents", "all", "Comma-separated agents to link or 'all'")
	fs.BoolVar(&opts.ApplyT3, "apply-t3", false, "Update providerInstances in ~/.t3/userdata/settings.json")
	fs.BoolVar(&opts.SingleBinaryT3, "single-binary-t3", false, "Configure T3 settings to use t3-wrapper + T3_WRAPPER_AGENT")
	fs.BoolVar(&opts.CreateMissing, "create-missing", false, "Create missing providerInstances in T3 settings when using --apply-t3")
	fs.BoolVar(&opts.NoPath, "no-path", false, "Do not register install directory in shell profile / Windows Registry PATH")
	fs.BoolVar(&opts.JSON, "json", false, "Output JSON result")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	res, err := performInstall(opts)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Install failed:", err)
		return 1
	}

	if opts.JSON {
		rendered, _ := common.MarshalJSONPretty(res)
		fmt.Print(rendered)
		return 0
	}

	fmt.Printf("Installed t3-wrapper -> %s\n", res.BinaryPath)
	if res.SingleOnly {
		fmt.Println("Mode: single-binary (--single-only). Set T3_WRAPPER_AGENT=<agent> in T3 Code Environment Variables.")
	} else {
		fmt.Printf("Created %d multi-call wrapper links in %s\n", len(res.CreatedLinks), res.InstallDir)
	}

	if res.AlreadyInPath {
		fmt.Printf("PATH: %s is already in PATH.\n", res.InstallDir)
	} else if res.PathUpdated {
		fmt.Printf("PATH: added %s to %s\n", res.InstallDir, strings.Join(res.PathProfiles, ", "))
		if runtime.GOOS == "windows" {
			fmt.Println("Note: open a new terminal (or restart T3 Code) so the updated user PATH takes effect.")
		} else {
			fmt.Printf("Note: run `export PATH=\"%s:$PATH\"` or open a new terminal for the updated PATH.\n", res.InstallDir)
		}
	} else if !opts.NoPath {
		fmt.Printf("PATH: %s is not in current PATH; add it manually if needed.\n", res.InstallDir)
	}

	if res.T3Apply != nil {
		if len(res.T3Apply.UpdatedIDs) > 0 {
			fmt.Printf("T3 settings: updated %s (backup: %s)\n", strings.Join(res.T3Apply.UpdatedIDs, ", "), res.T3Apply.BackupPath)
		} else {
			fmt.Println("T3 settings: already up to date.")
		}
	}
	if len(res.SyncedCatalogs) > 0 {
		fmt.Printf("Model catalogs synced: %s\n", strings.Join(res.SyncedCatalogs, ", "))
	}
	return 0
}
