---
goal: Rewrite all 17 T3 Code CLI wrappers from Python scripts into a single zero-dependency Go multi-call binary (t3-wrapper) with global PATH installer, clipboard/Web-UI path helper, and cross-platform distribution
version: 1.1
date_created: 2026-12-04
last_updated: 2026-12-04
owner: T3 Wrapper Maintainers
status: 'Completed'
tags: [architecture, migration, go, cli, cross-platform, installer]
---

# Introduction

![Status: Planned](https://img.shields.io/badge/status-Completed-green)

This plan defines the full migration of the 17 T3 Code CLI wrappers (`bin/*-t3-wrapper` and `bin/*-t3-wrapper.cmd`) from Python 3.10+ scripts into a single, self-contained, zero-runtime-dependency **Go multi-call binary** (`t3-wrapper` / `t3-wrapper.exe`). The binary enables plug-and-play deployment across large engineering teams on Linux, macOS, and Windows without requiring Python installation, supports both **single-binary (`T3_WRAPPER_AGENT=<agent>`)** and **per-agent name dispatch (`<agent>-t3-wrapper`)**, automates global `PATH` installation without `sudo`/Admin, and includes CLI/embedded-Web-UI helpers to copy wrapper paths or auto-apply them to T3 Code.

## 1. Requirements & Constraints

- **REQ-001**: Produce a single Go codebase (`go.mod` targeting Go 1.22+ with standard library only) compiling to a single static multi-call binary `t3-wrapper` (`t3-wrapper.exe` on Windows) that resolves the target agent in priority order: (1) `filepath.Base(os.Args[0])` when invoked as `<agent>-t3-wrapper` / `kilocode-t3-wrapper`, (2) explicit CLI invocation (`t3-wrapper --<agent> ...` or `t3-wrapper run <agent> ...`), and (3) `T3_WRAPPER_AGENT` environment variable (allowing T3 Code `Binary path` to point to a single `t3-wrapper` binary across all providers).
- **REQ-002**: Preserve 100% functional parity for all 17 existing agent wrappers: `aider`, `claude`, `cline`, `codex`, `crush`, `deerflow`, `dsh`, `gemini`, `goose`, `hermes`, `kilo`, `muse`, `opencode`, `openhands`, `pi`, `qwen`, and `zcode`.
- **REQ-003**: Preserve runtime environment resolution priority across all agents: explicit process `os.Environ` > `~/.t3/userdata/settings.json` provider `env` (supporting candidate `instanceId` lists per agent, `binaryPath` match, and `T3_WRAPPER_AGENT` matching) > `~/.t3/service.env` > native CLI config files (`config.toml`, `opencode.json`/`opencode.jsonc`, `kilo.json`/`kilo.jsonc`, `models.json`, `settings.yaml`, etc.).
- **REQ-004**: Implement `t3-wrapper install` with global `PATH` registration without requiring `sudo`/Admin:
  - **Linux**: install to `~/.local/bin` (or `/usr/local/bin` if `--system` or already user-writable) and ensure `~/.profile` / `~/.bashrc` / `~/.zshrc` exports `~/.local/bin` if missing.
  - **macOS**: prefer user-writable `/opt/homebrew/bin` (Apple Silicon) or `/usr/local/bin` (Intel) when writable without `sudo` for immediate global execution; otherwise install to `~/.local/bin` and append `PATH` export to `~/.zshrc`.
  - **Windows**: install to `%USERPROFILE%\.local\bin` and register it in `HKCU\Environment\Path` (`REG_EXPAND_SZ` via `advapi32.dll` + `WM_SETTINGCHANGE` broadcast, avoiding `setx` 1024-char truncation) without Admin privileges.
  - Support `--single-only` (install only `t3-wrapper` for `T3_WRAPPER_AGENT` mode), default multi-call link mode (POSIX `os.Symlink`, Windows `os.Link` hardlink with copy fallback), `--dir <path>`, `--agents <csv|all>`, and `--apply-t3` (auto-populate `providerInstances.<id>.binaryPath` in `~/.t3/userdata/settings.json` with `.bak` backup).
- **REQ-005**: Implement path-copy & diagnostic commands (`t3-wrapper doctor`, `t3-wrapper paths`, `t3-wrapper copy <agent>`, and `t3-wrapper ui`):
  - `paths`: prints full paths of installed wrapper(s) and detection status of each real agent CLI.
  - `copy <agent>`: copies the resolved wrapper path to the OS clipboard (`pbcopy`, `clip.exe`, `wl-copy`/`xclip`/`xsel`, with stdout fallback).
  - `ui`: starts an embedded local HTTP server (`net/http` + `//go:embed assets/index.html`, ~10 KB zero-framework HTML) on `127.0.0.1:<ephemeral>` and opens the default browser with 1-click `navigator.clipboard.writeText()` Copy Path buttons, Install trigger, Apply-to-T3-Settings button, and clean Shutdown button.
- **REQ-006**: Preserve all wrapper control flags and passthrough semantics: `--print-config [--show-secrets]`, `--sync-config`, `--sync-models [--force] [--ttl <seconds>] [--hide-builtin]`, while passing unrecognized flags (`--help`, `--version`, `--model`, `--config`, etc.) verbatim to the underlying real CLI binary.
- **REQ-007**: Cross-compile all release artifacts from Linux using `CGO_ENABLED=0` for `linux/amd64`, `linux/arm64`, `darwin/amd64`, `darwin/arm64`, and `windows/amd64` (plus optional `windows/arm64`) via `scripts/build-release.sh`, producing 1 binary per OS/arch plus SHA256 checksums (and optional `--bundle-all` `.tar.gz`/`.zip` packaging if separate per-agent binaries are requested).
- **SEC-001**: Redact sensitive environment variables and config fields (keys containing `key`, `token`, `secret`, `password`, `auth`) as `***` by default in `--print-config` output unless `--show-secrets` is explicitly passed.
- **SEC-002**: Write synchronized files (`settings.json`, `settings.local.json`, `newapi_models.json`, `models.json`, `crush.json`, `t3_config.yaml`, `.env`) and `.bak` backups atomically via temp file in target directory + `os.Rename` with restrictive permissions (`0600` for secret-bearing files, `0644` for non-secret catalogs).
- **SEC-003**: Bind `t3-wrapper ui` strictly to `127.0.0.1` loopback with an ephemeral port and per-session CSRF/origin check on mutating `POST` endpoints (`/api/install`, `/api/apply-t3`, `/api/shutdown`).
- **CON-001**: Zero third-party Go modules (`go.mod` must have no `require` dependencies) and zero `CGO` (`CGO_ENABLED=0`) to keep builds offline-capable, auditable, and cross-compilable from Linux.
- **CON-002**: Retain existing Python scripts in `bin/` untouched until Go parity tests pass and the user approves cutover or deprecation.
- **CON-003**: On Windows, real CLI binaries installed via `npm` are `.cmd` batch wrappers (e.g., `claude.cmd`, `cline.cmd`); Go `exec.Command` cannot execute `.cmd`/`.bat` directly via `CreateProcessW` without `cmd.exe /c`, so Windows execution must explicitly detect `.cmd`/`.bat` targets and invoke `cmd.exe /d /s /c` with proper argument forwarding and exit code propagation.
- **GUD-001**: Use POSIX `syscall.Exec` (`execve`) on Linux/macOS to replace the wrapper process cleanly (preserving TTY, signals, and PID expectations), and child process execution (`os/exec`) with inherited `Stdin`/`Stdout`/`Stderr` and signal forwarding on Windows.
- **PAT-001**: Anti-loop binary discovery (`FindRealBinary`) must check `<AGENT>_REAL_BIN` override first, then OS-specific install paths and `PATH`, rejecting any candidate matching `os.SameFile` against `os.Executable()` or whose stem begins with `<agent>-t3-wrapper` or `t3-wrapper`.

## 2. Implementation Steps

### Implementation Phase 1: Core Workspace & Shared Runtime (`internal/common`)

- GOAL-001: Establish the Go module, multi-call/env/flag CLI dispatcher, shared environment/config resolution, file locking, atomic I/O, HTTP model discovery, and cross-platform process execution.

| Task     | Description                                                                                                                                                                                                 | Completed | Date |
| -------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------- | ---- |
| TASK-001 | Initialize `go.mod` (`module github.com/t3-wrapper/t3-wrapper`, `go 1.22`, zero external deps) and create directory layout `cmd/t3-wrapper/`, `cmd/t3-wrapper/assets/`, `internal/common/`, `internal/agents/`, `scripts/`, `dist/`. | ✅        | 2026-12-04 |
| TASK-002 | Implement `internal/common/env.go`: `ResolveT3Home()` (`$T3CODE_HOME` or `~/.t3`), `ParseEnvFile(path)`, `ReadJSONDict(path, allowJSONC)`, `StripJSONC(raw)`, `EnvFirst`, `EnvBool`, and `FindT3Instance(settings, candidateIDs, agentName)` (matching `CANDIDATE_INSTANCE_IDS`, `binaryPath`, or `T3_WRAPPER_AGENT` inside instance `environment`). | ✅        | 2026-12-04 |
| TASK-003 | Implement `internal/common/files.go`: `AtomicWriteText(path, content, mode)`, `AtomicWriteJSON(path, data, mode)`, `DeepMergeDicts(base, override)`, `RedactSecrets(obj)`, and platform-split file locking (`lock_unix.go` using `syscall.Flock` and `lock_windows.go` using Win32 `LockFileEx` via `syscall.NewLazyDLL("kernel32.dll")`). | ✅        | 2026-12-04 |
| TASK-004 | Implement `internal/common/discovery.go`: `HTTPGetJSON(url, headers, timeout)` supporting `net/http` pagination (Fireworks `next_page_token` + standard `/v1/models` `data`), `SplitModelEffortSuffix`, `FilterMainModels`, `ChooseDefaultEffort`, and TTL cache freshness checks. | ✅        | 2026-12-04 |
| TASK-005 | Implement `internal/common/exec.go`: `FindRealBinary(spec)` with anti-loop checks (`os.SameFile`, `os.Executable()`, stem prefix guards, `<AGENT>_REAL_BIN`), plus `exec_unix.go` (`syscall.Exec`) and `exec_windows.go` (`exec.Command` handling `.exe` vs `.cmd`/`.bat` via `cmd.exe /d /s /c` and exit code propagation). | ✅        | 2026-12-04 |
| TASK-006 | Implement `internal/agents/registry.go` & `cmd/t3-wrapper/main.go`: agent resolution (`os.Args[0]` `<agent>-t3-wrapper`, `--<agent>` flag, `run <agent>`, `T3_WRAPPER_AGENT` env), plus meta-commands `list`, `version`, `install`, `doctor`, `paths`, `copy`, and `ui`. | ✅        | 2026-12-04 |

### Implementation Phase 2: Complex Gateway & Catalog-Sync Agents (5 Agents)

- GOAL-002: Port the 5 complex agents that perform HTTP `/v1/models` discovery, reasoning-suffix grouping, in-memory JSONC merging, or T3 `settings.json` mutation.

| Task     | Description                                                                                                                                                                                                 | Completed | Date |
| -------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------- | ---- |
| TASK-007 | Implement `internal/agents/claude.go` matching `bin/claude-t3-wrapper` (624 lines): Anthropic vs OpenAI-compat URL detection, `/v1/models` sync with lock & `.t3-models-sync.json`, `customModels` merge into `~/.t3/userdata/settings.json`, `CLAUDE_T3_WRAPPER_ACTIVE=1` recursion guard, `--sync-models [--force --ttl --hide-builtin]`. | ✅        | 2026-12-04 |
| TASK-008 | Implement `internal/agents/codex.go` matching `bin/codex-t3-wrapper` (757 lines): `ParseSimpleTOML` for `$CODEX_HOME/config.toml`, `auth.json` fallback, `newapi_models.json` + `.newapi_models_meta.json` generation, `-c` / `--config` override inspection and injection (`model_catalog_json`, `model_providers.*`), `--sync-models [--force --ttl]`. | ✅        | 2026-12-04 |
| TASK-009 | Implement `internal/agents/opencode.go` matching `bin/opencode-t3-wrapper` (603 lines): `$OPENCODE_CONFIG_DIR` resolution, JSONC-safe read of `opencode.json`/`opencode.jsonc`, `OPENCODE_CONFIG_CONTENT` in-memory patch generation, Fireworks/Anthropic/OpenAI URL normalization, plugin injection (`DISCOVERY_PLUGIN`, `VARIANTS_PLUGIN`), `--print-config`, `--sync-config`. | ✅        | 2026-12-04 |
| TASK-010 | Implement `internal/agents/kilo.go` matching `bin/kilo-t3-wrapper` (619 lines): candidate binaries `kilo`/`kilocode`, `$KILO_CONFIG_DIR` JSONC read, `.t3_models_cache.json` discovery, `KILO_CONFIG_CONTENT` patch construction, effort suffix splitting, `--print-config [--show-secrets]`, `--sync-config`, `--force`. | ✅        | 2026-12-04 |
| TASK-011 | Implement `internal/agents/pi.go` matching `bin/pi-t3-wrapper` (578 lines): `$PI_CODING_AGENT_DIR/models.json` generation with `$VAR` references, `.t3_models_cache.json` TTL discovery, `collapse_model_ids`, `--model`/`--provider` passthrough awareness, `--sync-models`, `--sync-config`, `--print-config`. | ✅        | 2026-12-04 |

### Implementation Phase 3: Lightweight Env-Bridge & Quirk-Translation Agents (12 Agents)

- GOAL-003: Port the remaining 12 agents using shared helpers in `internal/common` while faithfully preserving every CLI-specific variable mapping, flag injection, and optional config sync.

| Task     | Description                                                                                                                                                                                                 | Completed | Date |
| -------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------- | ---- |
| TASK-012 | Implement `internal/agents/muse.go`, `cline.go`, `goose.go`, `aider.go`: Muse `META_API_KEY` + `~/.config/muse/settings.json` (`endpoint_transport`); Cline `CLINE_PROVIDER`/`CLINE_API_KEY`/`CLINE_MODEL` + `--sync-config` invoking `cline auth`; Goose `SplitOpenAIHostAndPath` (`OPENAI_HOST` + `OPENAI_BASE_PATH`); Aider `OPENAI_API_BASE` + `openai/` model prefixing (`KNOWN_LITELLM_PREFIXES`). | ✅        | 2026-12-04 |
| TASK-013 | Implement `internal/agents/crush.go`, `hermes.go`, `openhands.go`, `deerflow.go`: Crush `OPENAI_API_ENDPOINT` + `crush.json` sync; Hermes `OPENAI_BASE_URL`/`OPENAI_API_KEY`/`HERMES_MODEL` + `.env` sync; OpenHands `LLM_BASE_URL`/`LLM_API_KEY`/`LLM_MODEL` (`openai/` prefix) + auto-injection of `--override-with-envs`; DeerFlow `t3_config.yaml` generation (`YAMLQuote`) + `uv run --directory $DEER_FLOW_PROJECT_ROOT` fallback. | ✅        | 2026-12-04 |
| TASK-014 | Implement `internal/agents/qwen.go`, `gemini.go`, `dsh.go`, `zcode.go`: Qwen `OPENAI_BASE_URL`/`QWEN_MODEL` + `~/.qwen/settings.json` sync; Gemini `/v1` & `/v1beta` suffix stripping for `GOOGLE_GEMINI_BASE_URL` + conflicting `GOOGLE_API_KEY` removal outside Vertex mode; `dsh` `settings.yaml`/env mapping; `zcode` env mapping. | ✅        | 2026-12-04 |

### Implementation Phase 4: Global Installer, Path-Copy CLI/Web-UI, Parity Testing & Release

- GOAL-004: Build the global-PATH-aware installer, `--apply-t3` settings writer, `copy`/`paths`/`ui` helpers, automated Python-vs-Go parity suite, cross-platform build pipeline, and updated documentation.

| Task     | Description                                                                                                                                                                                                 | Completed | Date |
| -------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------- | ---- |
| TASK-015 | Implement `cmd/t3-wrapper/install.go`, `path_unix.go`, `path_windows.go`, and `t3_apply.go`: deploy binary + optional 17 links (`--single-only` skips links) to OS-optimal global `bin` dir (Linux `~/.local/bin` or writable `/usr/local/bin`, macOS writable `/opt/homebrew/bin` -> `/usr/local/bin` -> `~/.local/bin` + `~/.zshrc`, Windows `%USERPROFILE%\.local\bin` + `HKCU\Environment\Path` `REG_EXPAND_SZ` via `advapi32.dll` + `WM_SETTINGCHANGE`), plus `--apply-t3` updating `~/.t3/userdata/settings.json` with `.bak` backup. | ✅        | 2026-12-04 |
| TASK-016 | Implement `cmd/t3-wrapper/doctor.go`, `paths.go`, `ui.go`, and `assets/index.html`: `doctor` checks `PATH`, T3 `settings.json`, `service.env`, and real CLI availability; `paths` prints ready-to-paste paths; `copy <agent>` copies to OS clipboard (`pbcopy`/`clip.exe`/`wl-copy`/`xclip`); `ui` serves embedded HTML on `127.0.0.1` with 1-click Copy Path, Install, and Apply-to-T3 actions. | ✅        | 2026-12-04 |
| TASK-017 | Write Go unit & parity tests (`internal/common/*_test.go`, `internal/agents/*_test.go`) plus `scripts/verify-parity.py` executing both Python `bin/<agent>-t3-wrapper --print-config --show-secrets` and compiled Go `<agent>-t3-wrapper --print-config --show-secrets` against identical synthetic `HOME`/`T3CODE_HOME` fixtures and asserting identical JSON/env outputs. | ✅        | 2026-12-04 |
| TASK-018 | Create `scripts/build-release.sh` (cross-compiling `CGO_ENABLED=0` for `linux/amd64`, `linux/arm64`, `darwin/amd64`, `darwin/arm64`, `windows/amd64`, generating `checksums.txt`, with optional `--bundle-all` mode) and `.github/workflows/release.yml` for automated tagged releases. | ✅        | 2026-12-04 |
| TASK-019 | Update `README.md`, `ENVIRONMENT_VARIABLES.md`, and `.gitignore` documenting both zero-Python installation modes (`t3-wrapper install` global command vs single-binary `T3_WRAPPER_AGENT=<agent>`), `t3-wrapper ui` path copy helper, and `dist/` ignore rules. | ✅        | 2026-12-04 |

## 3. Alternatives

- **ALT-001**: Keep Python stdlib scripts in `bin/` with `.cmd` polyglots. Not chosen as the long-term team distribution because non-Python workstations (especially Windows and minimal macOS/container setups) fail without Python 3.10+ preinstalled.
- **ALT-002**: Rewrite in Rust (`rustc`). Not chosen because cross-compiling `darwin/amd64` and `darwin/arm64` from a Linux host requires `osxcross`/`cargo-zigbuild` plus an extracted macOS SDK, whereas Go builds all targets natively from Linux with `CGO_ENABLED=0`.
- **ALT-003**: Build a native desktop GUI (Electron, Fyne, WebView) for copying wrapper paths. Not chosen because native Go GUIs require `CGO_ENABLED=1` and bloat binary sizes by tens of megabytes; an embedded `127.0.0.1` `net/http` HTML page (`t3-wrapper ui`) provides 1-click browser clipboard copy while keeping `CGO_ENABLED=0`.
- **ALT-004**: Require users to pass `t3-wrapper --opencode` directly inside T3 Code's `Binary path` field. Not viable because T3 Code executes `binaryPath` as a literal file path without shell argument splitting; instead, single-binary users pass `T3_WRAPPER_AGENT=opencode` in T3 Code's `Environment -> Variables`, while terminal users can still pass `--opencode` or `run opencode`.

## 4. Dependencies

- **DEP-001**: Go toolchain `1.22+` installed on the build host (e.g., `~/.local/go` or `/usr/local/go`) for compiling and running `go test`.
- **DEP-002**: Existing Python 3.10+ interpreter and `bin/*-t3-wrapper` scripts during Phase 4 parity verification (`scripts/verify-parity.py`), after which Python is no longer required at runtime.
- **DEP-003**: Real agent CLI binaries (`claude`, `codex`, `opencode`, etc.) installed on end-user machines, since `t3-wrapper` bridges T3 Code to each native CLI rather than replacing the agent itself.

## 5. Files

- **FILE-001**: `go.mod` — Go module manifest with zero external dependencies.
- **FILE-002**: `cmd/t3-wrapper/*.go` and `cmd/t3-wrapper/assets/index.html` — Multi-call/env/flag dispatcher, global-`PATH` installer, `--apply-t3` settings updater, `doctor`/`paths`/`copy`, and embedded local Web UI.
- **FILE-003**: `internal/common/*.go` — Shared env resolution, JSONC/TOML/YAML helpers, atomic writes, file locking, HTTP model discovery, redaction, and cross-platform binary lookup/exec.
- **FILE-004**: `internal/agents/*.go` — Registry and 17 agent-specific adapters (`claude.go`, `codex.go`, `opencode.go`, `kilo.go`, `pi.go`, `muse.go`, `cline.go`, `goose.go`, `aider.go`, `crush.go`, `hermes.go`, `openhands.go`, `deerflow.go`, `qwen.go`, `gemini.go`, `dsh.go`, `zcode.go`).
- **FILE-005**: `scripts/build-release.sh`, `scripts/verify-parity.py`, `.github/workflows/release.yml` — Cross-compilation, checksum generation, and Python-vs-Go parity harness.
- **FILE-006**: `README.md`, `ENVIRONMENT_VARIABLES.md`, `.gitignore` — Team installation docs (`t3-wrapper install`, `T3_WRAPPER_AGENT`, `t3-wrapper ui`) and build artifact ignores (`dist/`).

## 6. Testing

- **TEST-001**: Unit tests (`go test ./...`) covering `StripJSONC`, `ParseSimpleTOML`, `ParseEnvFile`, `ResolveRuntimeEnv` precedence, `SplitOpenAIHostAndPath`, `NormalizeGeminiBaseURL`, `PrefixModel`, `RedactSecrets`, `FindRealBinary` anti-loop exclusion, multi-mode agent resolution (`os.Args[0]`, `--<agent>`, `T3_WRAPPER_AGENT`), and `AtomicWriteText`.
- **TEST-002**: Mock HTTP `httptest.Server` tests verifying `/v1/models` and Fireworks paginated model discovery, cache TTL hit/miss, `--force`, `--hide-builtin`, concurrent file lock behavior (`claude`, `codex`, `opencode`, `kilo`, `pi`), and `t3-wrapper ui` loopback HTTP endpoints.
- **TEST-003**: Automated Python-vs-Go differential parity tests (`scripts/verify-parity.py`) executing `--print-config` (redacted and `--show-secrets`) across all 17 agents with synthetic `T3CODE_HOME` fixtures and verifying exact structural equality.
- **TEST-004**: Installer & cross-platform verification: test `t3-wrapper install` (symlink + `--single-only` + `--apply-t3`) on isolated temp `HOME`/`T3CODE_HOME`, compile all 5 OS/arch targets in `scripts/build-release.sh`, and verify Windows `.cmd`/`.exe` execution & Registry `PATH` encoding logic via unit tests.

## 7. Risks & Assumptions

- **RISK-001**: Windows `.cmd` npm shims (`claude.cmd`, `cline.cmd`, `gemini.cmd`) fail if executed directly with `exec.Command` without `cmd.exe /c`, or mishandle special characters (`&`, `|`, quotes) in prompts. Mitigation: centralize Windows `.cmd`/`.bat` quoting and `cmd.exe /d /s /c` invocation in `internal/common/exec_windows.go` with dedicated argument-escaping tests.
- **RISK-002**: Windows Registry `PATH` updates (`HKCU\Environment\Path`) require preserving `REG_EXPAND_SZ` and broadcasting `WM_SETTINGCHANGE` so newly opened terminals pick up the directory, while existing open terminals must still be restarted. Mitigation: use `advapi32.dll` `RegQueryValueExW`/`RegSetValueExW` directly (no `setx`) and print a clear terminal-restart notice after modifying `PATH`.
- **RISK-003**: macOS Gatekeeper may quarantine binaries downloaded via a web browser if unsigned by an Apple Developer ID. Mitigation: document distributing via `curl`/GitHub CLI/`brew` or running `xattr -d com.apple.quarantine` in `README.md`, while relying on Go's built-in ad-hoc signing for `darwin/arm64`.
- **RISK-004**: Subtle behavioral drift between `bin/*-t3-wrapper` and Go adapters (e.g., `codex` `-c` TOML override detection or `deerflow` `uv run` fallback). Mitigation: gate Phase 4 completion on `TEST-003` differential parity passing for all 17 agents.
- **ASSUMPTION-001**: Go 1.22+ can be installed locally on this Linux host (into `~/.local/go` without root if needed) to execute compilation and `go test`.
- **ASSUMPTION-002**: Every member of the team already installs (or has a script to install) the specific underlying CLI binaries they use (`opencode`, `claude`, `codex`, etc.), and only needs the wrapper layer to be zero-dependency.

## 8. Related Specifications / Further Reading

- [README.md](file:///home/kholifan/Projects/Tools/T3%20Wrapper/README.md)
- [ENVIRONMENT_VARIABLES.md](file:///home/kholifan/Projects/Tools/T3%20Wrapper/ENVIRONMENT_VARIABLES.md)
- [bin/claude-t3-wrapper](file:///home/kholifan/Projects/Tools/T3%20Wrapper/bin/claude-t3-wrapper)
- [bin/codex-t3-wrapper](file:///home/kholifan/Projects/Tools/T3%20Wrapper/bin/codex-t3-wrapper)
- [bin/opencode-t3-wrapper](file:///home/kholifan/Projects/Tools/T3%20Wrapper/bin/opencode-t3-wrapper)
