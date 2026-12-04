# Panduan Konfigurasi Environment Variables (`T3 Wrapper`)

Dokumen ini berisi tutorial lengkap *environment variables* yang perlu disiapkan pada **T3 Code (`Settings → Providers → Environment → Variables`)** (atau `~/.t3/service.env`) untuk seluruh **17 wrapper CLI** di repositori ini.

> Kembali ke ringkasan utama: [README.md](README.md)

---

## Daftar Isi

- [Daftar Nama Binary (`bin/`) per Agent](#daftar-nama-binary-bin-per-agent)
- [Cara Kerja & Prioritas Konfigurasi](#cara-kerja--prioritas-konfigurasi)
- [Shortcut Variabel Umum Lintas Wrapper](#shortcut-variabel-umum-lintas-wrapper)
- [Panduan per Agent](#panduan-per-agent)
  1. [OpenCode (`opencode-t3-wrapper`)](#1-opencode-opencode-t3-wrapper)
  2. [Muse Code (`muse-t3-wrapper`)](#2-muse-code-muse-t3-wrapper)
  3. [Pi (`pi-t3-wrapper`)](#3-pi-pi-t3-wrapper)
  4. [Cline CLI (`cline-t3-wrapper`)](#4-cline-cli-cline-t3-wrapper)
  5. [Kilo CLI / Kilo Code (`kilo-t3-wrapper`)](#5-kilo-cli--kilo-code-kilo-t3-wrapper)
  6. [Claude Code (`claude-t3-wrapper`)](#6-claude-code-claude-t3-wrapper)
  7. [Codex (`codex-t3-wrapper`)](#7-codex-codex-t3-wrapper)
  8. [Goose (`goose-t3-wrapper`)](#8-goose-goose-t3-wrapper)
  9. [Aider (`aider-t3-wrapper`)](#9-aider-aider-t3-wrapper)
  10. [Crush (`crush-t3-wrapper`)](#10-crush-crush-t3-wrapper)
  11. [Hermes Agent (`hermes-t3-wrapper`)](#11-hermes-agent-hermes-t3-wrapper)
  12. [OpenHands (`openhands-t3-wrapper`)](#12-openhands-openhands-t3-wrapper)
  13. [DeerFlow (`deerflow-t3-wrapper`)](#13-deerflow-deerflow-t3-wrapper)
  14. [Qwen Code (`qwen-t3-wrapper`)](#14-qwen-code-qwen-t3-wrapper)
  15. [Gemini CLI (`gemini-t3-wrapper`)](#15-gemini-cli-gemini-t3-wrapper)
  16. [DeepSeek Shell (`dsh-t3-wrapper`)](#16-deepseek-shell-dsh-t3-wrapper)
  17. [ZCode (`zcode-t3-wrapper`)](#17-zcode-zcode-t3-wrapper)
- [Inspeksi & Sinkronisasi Manual via CLI](#inspeksi--sinkronisasi-manual-via-cli)

---

## Daftar Nama Binary (`bin/`) per Agent

| # | Agent | File Wrapper (`bin/`) | Binary CLI Asli | Contoh `Binary path` di T3 Code |
| :-: | :--- | :--- | :--- | :--- |
| 1 | **OpenCode** | [`bin/opencode-t3-wrapper`](bin/opencode-t3-wrapper) / [`.cmd`](bin/opencode-t3-wrapper.cmd) | `opencode` | `~/.local/bin/opencode-t3-wrapper` |
| 2 | **Muse Code** | [`bin/muse-t3-wrapper`](bin/muse-t3-wrapper) / [`.cmd`](bin/muse-t3-wrapper.cmd) | `muse` | `~/.local/bin/muse-t3-wrapper` |
| 3 | **Pi** | [`bin/pi-t3-wrapper`](bin/pi-t3-wrapper) / [`.cmd`](bin/pi-t3-wrapper.cmd) | `pi` | `~/.local/bin/pi-t3-wrapper` |
| 4 | **Cline CLI** | [`bin/cline-t3-wrapper`](bin/cline-t3-wrapper) / [`.cmd`](bin/cline-t3-wrapper.cmd) | `cline` | `~/.local/bin/cline-t3-wrapper` |
| 5 | **Kilo CLI / Kilo Code** | [`bin/kilo-t3-wrapper`](bin/kilo-t3-wrapper) / [`.cmd`](bin/kilo-t3-wrapper.cmd) | `kilo` / `kilocode` | `~/.local/bin/kilo-t3-wrapper` |
| 6 | **Claude Code** | [`bin/claude-t3-wrapper`](bin/claude-t3-wrapper) / [`.cmd`](bin/claude-t3-wrapper.cmd) | `claude` | `~/.local/bin/claude-t3-wrapper` |
| 7 | **Codex** | [`bin/codex-t3-wrapper`](bin/codex-t3-wrapper) / [`.cmd`](bin/codex-t3-wrapper.cmd) | `codex` | `~/.local/bin/codex-t3-wrapper` |
| 8 | **Goose** | [`bin/goose-t3-wrapper`](bin/goose-t3-wrapper) / [`.cmd`](bin/goose-t3-wrapper.cmd) | `goose` | `~/.local/bin/goose-t3-wrapper` |
| 9 | **Aider** | [`bin/aider-t3-wrapper`](bin/aider-t3-wrapper) / [`.cmd`](bin/aider-t3-wrapper.cmd) | `aider` | `~/.local/bin/aider-t3-wrapper` |
| 10 | **Crush** | [`bin/crush-t3-wrapper`](bin/crush-t3-wrapper) / [`.cmd`](bin/crush-t3-wrapper.cmd) | `crush` | `~/.local/bin/crush-t3-wrapper` |
| 11 | **Hermes Agent** | [`bin/hermes-t3-wrapper`](bin/hermes-t3-wrapper) / [`.cmd`](bin/hermes-t3-wrapper.cmd) | `hermes` | `~/.local/bin/hermes-t3-wrapper` |
| 12 | **OpenHands** | [`bin/openhands-t3-wrapper`](bin/openhands-t3-wrapper) / [`.cmd`](bin/openhands-t3-wrapper.cmd) | `openhands` | `~/.local/bin/openhands-t3-wrapper` |
| 13 | **DeerFlow** | [`bin/deerflow-t3-wrapper`](bin/deerflow-t3-wrapper) / [`.cmd`](bin/deerflow-t3-wrapper.cmd) | `deerflow` / `deer-flow` / `uv` | `~/.local/bin/deerflow-t3-wrapper` |
| 14 | **Qwen Code** | [`bin/qwen-t3-wrapper`](bin/qwen-t3-wrapper) / [`.cmd`](bin/qwen-t3-wrapper.cmd) | `qwen` | `~/.local/bin/qwen-t3-wrapper` |
| 15 | **Gemini CLI** | [`bin/gemini-t3-wrapper`](bin/gemini-t3-wrapper) / [`.cmd`](bin/gemini-t3-wrapper.cmd) | `gemini` | `~/.local/bin/gemini-t3-wrapper` |
| 16 | **DeepSeek Shell (`dsh`)** | [`bin/dsh-t3-wrapper`](bin/dsh-t3-wrapper) / [`.cmd`](bin/dsh-t3-wrapper.cmd) | `dsh` | `~/.local/bin/dsh-t3-wrapper` |
| 17 | **ZCode** | [`bin/zcode-t3-wrapper`](bin/zcode-t3-wrapper) / [`.cmd`](bin/zcode-t3-wrapper.cmd) | `zcode` | `~/.local/bin/zcode-t3-wrapper` |

> Untuk **Windows**, gunakan file `.cmd` yang sesuai (contoh: `C:\Users\<user>\.local\bin\opencode-t3-wrapper.cmd`).

---

## Cara Kerja & Prioritas Konfigurasi

Setiap wrapper membaca konfigurasi secara berurutan dari prioritas tertinggi ke terendah:

1. **Environment proses (`os.environ`)** — termasuk variabel & secret terdekripsi yang disuntikkan langsung oleh T3 Code saat meluncurkan provider.
2. **T3 Code Settings (`~/.t3/userdata/settings.json`)** — entri `environment` yang tidak di-redact pada `providerInstances.<id>` (wrapper otomatis memeriksa ID seperti `codex`, `claudeAgent`, `opencode`, `acpRegistry_<agent>`, `<agent>`, atau mencari `binaryPath` yang menunjuk ke file wrapper terkait).
3. **`~/.t3/service.env`** — environment global milik T3 Code.
4. **Konfigurasi native masing-masing CLI** — misalnya `~/.codex/config.toml`, `~/.claude/settings.json`, `~/.config/opencode/opencode.json`, `~/.hermes/.env`, `~/.qwen/.env`, atau `~/.gemini/.env`.

### Variabel Global Bersama

| Variable | Default | Keterangan |
| :--- | :--- | :--- |
| `T3_WRAPPER_AGENT` | auto (dari nama binary) | Dipakai untuk **mode single-binary**: arahkan `Binary path` ke `t3-wrapper`, lalu isi `T3_WRAPPER_AGENT=<agent>` (misal `opencode`, `codex`, `claude`) |
| `T3CODE_HOME` | `~/.t3` | Lokasi folder data & `settings.json` milik T3 Code |
| `<AGENT>_REAL_BIN` | auto | Path eksplisit ke binary asli jika berada di luar lokasi standar / `PATH` (contoh: `CODEX_REAL_BIN`, `CLINE_REAL_BIN`, `PI_REAL_BIN`) |
| `<AGENT>_T3_INSTANCE_ID` | auto | Paksa pembacaan `providerInstances.<id>` tertentu di `settings.json` |

---

## Shortcut Variabel Umum Lintas Wrapper

Sebagian besar CLI memiliki nama environment variable yang berbeda-beda (misalnya Goose memakai `OPENAI_HOST` + `OPENAI_BASE_PATH`, Aider memakai `OPENAI_API_BASE`, Crush memakai `OPENAI_API_ENDPOINT`, OpenHands memakai `LLM_BASE_URL` + `--override-with-envs`, Muse memakai `META_API_KEY` + `settings.json`).

Wrapper bertugas **menerjemahkan otomatis** variabel standar di T3 Code ke format yang dimengerti masing-masing CLI:

- **`OPENAI_BASE_URL`** & **`OPENAI_API_KEY`** → otomatis diterjemahkan untuk New API / gateway OpenAI-compatible di hampir semua agent (kecuali **Claude Code** yang memakai `ANTHROPIC_BASE_URL` dan **Gemini CLI** yang memakai `GOOGLE_GEMINI_BASE_URL`).
- **`FIREWORKS_API_KEY`** → otomatis mengarahkan endpoint Fireworks.ai yang sesuai (`https://api.fireworks.ai/inference/v1` atau `/inference` untuk Anthropic-compatible) apabila URL tidak diisi manual.
- **`ANTHROPIC_BASE_URL`** & **`ANTHROPIC_AUTH_TOKEN` / `ANTHROPIC_API_KEY`** → digunakan untuk Claude Code dan gateway Anthropic-compatible pada OpenCode, Pi, Cline, Kilo, Goose, Aider, OpenHands, dan ZCode.

---

## Panduan per Agent

### 1. OpenCode (`opencode-t3-wrapper`)

> **Binary:** [`bin/opencode-t3-wrapper`](bin/opencode-t3-wrapper) / [`.cmd`](bin/opencode-t3-wrapper.cmd) · **T3 `Binary path`:** `~/.local/bin/opencode-t3-wrapper` · **CLI Asli:** `opencode`

OpenCode bekerja sebagai *in-memory config bridge* via `OPENCODE_CONFIG_CONTENT` sehingga file `~/.config/opencode/opencode.json` tetap utuh.

**Contoh Setup New API:**

| Variable | Contoh Value | Keterangan |
| :--- | :--- | :--- |
| `OPENAI_BASE_URL` | `https://ai-gateway.hyperdata.co.id/v1` | Atau `OPENCODE_BASE_URL` |
| `OPENAI_API_KEY` | `sk-...` | Atau `OPENCODE_API_KEY` |
| `OPENCODE_MODEL` | `new-api/Hyperdata-DeepSeek-V4.1-Flash` | *(Opsional)* Default model |

**Contoh Setup Fireworks.ai:**

| Variable | Contoh Value | Keterangan |
| :--- | :--- | :--- |
| `FIREWORKS_API_KEY` | `fw_...` | Mengaktifkan provider bawaan `fireworks-ai` otomatis |
| `OPENCODE_MODEL` | `fireworks-ai/accounts/fireworks/models/minimax-m3p1-flash` | *(Opsional)* Default model |

**Variabel Lanjutan:** `OPENCODE_T3_PROVIDER` (`auto` / `fireworks` / `anthropic` / `custom`), `OPENCODE_T3_PROVIDER_ID`, `OPENCODE_T3_PROVIDER_NAME`, `OPENCODE_T3_PACKAGE`, `OPENCODE_T3_DISCOVERY` (`1`), `OPENCODE_T3_VARIANTS` (`1`), `OPENCODE_T3_TTL` (`86400`), `OPENCODE_T3_REASONING_FIELD` (`reasoning_content`), `OPENCODE_T3_REQUIRE_REASONING` (`1`), `OPENCODE_T3_WRITE_CONFIG` (`0`), `OPENCODE_CONFIG_DIR`, `OPENCODE_REAL_BIN`.

---

### 2. Muse Code (`muse-t3-wrapper`)

> **Binary:** [`bin/muse-t3-wrapper`](bin/muse-t3-wrapper) / [`.cmd`](bin/muse-t3-wrapper.cmd) · **T3 `Binary path`:** `~/.local/bin/muse-t3-wrapper` · **CLI Asli:** `muse`

Muse CLI **tidak** membaca `OPENAI_BASE_URL` maupun `OPENAI_API_KEY` secara native. `muse-t3-wrapper` menerjemahkan variabel Anda ke `META_API_KEY` dan menyinkronkan `endpoint_transport` ke `~/.config/muse/settings.json`.

> **Catatan Protokol Gateway:** Gateway harus mendukung `POST /v1/responses` dan `GET /muse-code/models` di root host.

| Variable | Contoh Value | Keterangan |
| :--- | :--- | :--- |
| `MUSE_BASE_URL` / `OPENAI_BASE_URL` | `https://api.fireworks.ai/inference/v1` | Ditulis otomatis ke `endpoint_transport.base_url` di `settings.json` |
| `META_API_KEY` / `MUSE_API_KEY` / `OPENAI_API_KEY` / `FIREWORKS_API_KEY` | `fw_...` atau `sk-...` | Diekspor ke `META_API_KEY` |
| `MUSE_MODEL` | `accounts/fireworks/models/glm-5p3-flash` | *(Opsional)* Default model |

**Variabel Lanjutan:** `MUSE_PROVIDER` (`meta`), `MUSE_AUTH_PATH`, `MUSE_CONFIG_DIR` / `XDG_CONFIG_HOME`, `MUSE_TRANSPORT_TRACE` (`1`), `MUSE_SHELL_DROP_META_API_KEY`, `MUSE_T3_WRITE_CONFIG` (`1`), `MUSE_REAL_BIN`.

---

### 3. Pi (`pi-t3-wrapper`)

> **Binary:** [`bin/pi-t3-wrapper`](bin/pi-t3-wrapper) / [`.cmd`](bin/pi-t3-wrapper.cmd) · **T3 `Binary path`:** `~/.local/bin/pi-t3-wrapper` · **CLI Asli:** `pi`

Pi (`pi-coding-agent`) **tidak** membaca `OPENAI_BASE_URL` secara native. `pi-t3-wrapper` menyinkronkan `$PI_CODING_AGENT_DIR/models.json` (default `~/.pi/agent/models.json`) dengan referensi `$ENV_VAR` sehingga secret tidak ditulis mentah ke disk, serta melakukan auto-discovery `/models` dengan TTL cache `300` detik.

| Variable | Contoh Value | Keterangan |
| :--- | :--- | :--- |
| `PI_BASE_URL` / `OPENAI_BASE_URL` | `https://api.fireworks.ai/inference/v1` | Base URL gateway OpenAI-compatible (atau `ANTHROPIC_BASE_URL`) |
| `PI_API_KEY` / `OPENAI_API_KEY` / `FIREWORKS_API_KEY` | `fw_...` atau `sk-...` | Diekspor ke env dan direferensikan sebagai `$FIREWORKS_API_KEY` / `$PI_T3_RESOLVED_API_KEY` |
| `PI_MODEL` | `accounts/fireworks/models/nemotron-lightning-3p5-30b-a3b` | *(Opsional)* Otomatis menyuntikkan `--provider` & `--model` jika belum ada di argumen CLI |

**Variabel Lanjutan:** `PI_CODING_AGENT_DIR` (`~/.pi/agent`), `PI_OFFLINE` (`1`), `PI_T3_PROVIDER` (`auto` / `fireworks` / `anthropic`), `PI_T3_PROVIDER_ID`, `PI_T3_API_TYPE` (`openai-completions` / `openai-responses` / `anthropic-messages`), `PI_T3_MODELS` (daftar koma manual), `PI_T3_DISCOVERY` (`1`), `PI_T3_FILTER_MAIN_MODELS` (`1`), `PI_T3_TTL` (`300`), `PI_T3_INLINE_KEY` (`0`), `PI_T3_WRITE_CONFIG` (`1`), `PI_REAL_BIN`.

---

### 4. Cline CLI (`cline-t3-wrapper`)

> **Binary:** [`bin/cline-t3-wrapper`](bin/cline-t3-wrapper) / [`.cmd`](bin/cline-t3-wrapper.cmd) · **T3 `Binary path`:** `~/.local/bin/cline-t3-wrapper` · **CLI Asli:** `cline`

Pada mode ACP (`cline --acp`), T3 Code memakai instance ID default `acpRegistry_cline`. Wrapper meneruskan `CLINE_PROVIDER`, `CLINE_API_KEY`, `CLINE_MODEL`, serta endpoint gateway.

| Variable | Contoh Value | Keterangan |
| :--- | :--- | :--- |
| `CLINE_BASE_URL` / `OPENAI_BASE_URL` | `https://ai-gateway.hyperdata.co.id/v1` | Atau `ANTHROPIC_BASE_URL` untuk mode Anthropic |
| `CLINE_API_KEY` / `OPENAI_API_KEY` / `FIREWORKS_API_KEY` | `sk-...` | Otomatis mengisi `CLINE_API_KEY` + key provider terkait |
| `CLINE_PROVIDER` | `openai` | `openai`, `anthropic`, `deepseek`, `openrouter` *(otomatis terdeteksi jika dikosongkan)* |
| `CLINE_MODEL` | `Hyperdata-DeepSeek-V4.1-Flash` | Sangat disarankan diisi untuk mode `--acp` |

**Variabel Lanjutan:** `CLINE_DIR`, `CLINE_DATA_DIR`, `CLINE_MCP_SETTINGS_PATH`, `CLINE_SANDBOX` (`1`), `DEEPSEEK_API_KEY`, `OPENROUTER_API_KEY`, `GEMINI_API_KEY`, `AI_GATEWAY_API_KEY`, `V0_API_KEY`, `CLINE_REAL_BIN`.
*(Tip: jalankan `./bin/cline-t3-wrapper --sync-config` sekali jika perlu menyimpan auth ke store CLI Cline via `cline auth`.)*

---

### 5. Kilo CLI / Kilo Code (`kilo-t3-wrapper`)

> **Binary:** [`bin/kilo-t3-wrapper`](bin/kilo-t3-wrapper) / [`.cmd`](bin/kilo-t3-wrapper.cmd) · **T3 `Binary path`:** `~/.local/bin/kilo-t3-wrapper` · **CLI Asli:** `kilo` / `kilocode`

Kilo CLI bekerja dengan konsep *in-memory config bridge* melalui `KILO_CONFIG_CONTENT`, plus auto-discovery daftar model ke cache lokal agar model gateway langsung muncul di `provider.<id>.models`.

| Variable | Contoh Value | Keterangan |
| :--- | :--- | :--- |
| `KILO_BASE_URL` / `OPENAI_BASE_URL` | `https://ai-gateway.hyperdata.co.id/v1` | Atau `ANTHROPIC_BASE_URL` |
| `KILO_API_KEY` / `OPENAI_API_KEY` / `FIREWORKS_API_KEY` | `sk-...` | Disisipkan via `{env:KILO_T3_RESOLVED_API_KEY}` |
| `KILOCODE_MODEL` / `KILO_MODEL` | `new-api/Hyperdata-DeepSeek-V4.1-Flash` | *(Opsional)* Model default |

**Variabel Lanjutan:** `KILO_CONFIG_DIR`, `KILO_CONFIG`, `KILO_PROVIDER`, `KILO_ORG_ID`, `KILO_T3_PROVIDER` (`auto` / `fireworks` / `anthropic`), `KILO_T3_PROVIDER_ID`, `KILO_T3_PROVIDER_NAME`, `KILO_T3_PACKAGE`, `KILO_T3_DISCOVERY` (`1`), `KILO_T3_FILTER_MAIN_MODELS` (`1`), `KILO_T3_TTL` (`300`), `KILO_T3_WRITE_CONFIG` (`0`), `KILO_REAL_BIN`.

---

### 6. Claude Code (`claude-t3-wrapper`)

> **Binary:** [`bin/claude-t3-wrapper`](bin/claude-t3-wrapper) / [`.cmd`](bin/claude-t3-wrapper.cmd) · **T3 `Binary path`:** `~/.local/bin/claude-t3-wrapper` · **CLI Asli:** `claude`

Menghubungkan Claude Code ke gateway Anthropic-compatible (`ANTHROPIC_BASE_URL`), otomatis memperbarui `providerInstances.claudeAgent.config.customModels` di `~/.t3/userdata/settings.json` lengkap dengan deteksi suffix `effort` (dan fallback `Low / Medium / High` untuk model tanpa suffix), serta otomatis menonaktifkan `cache_control` (`DISABLE_PROMPT_CACHING=1`) untuk model non-Claude (seperti MiniMax, DeepSeek, GLM) di gateway custom/Fireworks agar tidak terkena error validasi HTTP 400.

| Variable | Contoh Value | Keterangan |
| :--- | :--- | :--- |
| `ANTHROPIC_BASE_URL` | `https://api.fireworks.ai/inference` | Atau `https://ai-gateway.hyperdata.co.id` |
| `ANTHROPIC_AUTH_TOKEN` | `fw_...` atau `sk-...` | Bisa juga `ANTHROPIC_API_KEY` atau `FIREWORKS_API_KEY` |

**Variabel Lanjutan:** `CLAUDE_T3_DISABLE_PROMPT_CACHING` (`auto` / `1` / `0`), `CLAUDE_T3_PROVIDER` (`auto` / `newapi` / `fireworks`), `CLAUDE_T3_MODELS_URL`, `CLAUDE_T3_FILTER_MAIN_MODELS` (`1`), `CLAUDE_T3_WITH_EFFORT` (`1`), `CLAUDE_T3_REASONING_BY_SUFFIX` (`auto` / `strict` / `off`), `CLAUDE_T3_HIDE_BUILTIN` (`0`), `CLAUDE_T3_FIREWORKS_ACCOUNT` (`fireworks`), `CLAUDE_T3_TTL` (`300`), `CLAUDE_T3_TIMEOUT` (`3.0`), `CLAUDE_CONFIG_DIR`, `CLAUDE_REAL_BIN`.

---

### 7. Codex (`codex-t3-wrapper`)

> **Binary:** [`bin/codex-t3-wrapper`](bin/codex-t3-wrapper) / [`.cmd`](bin/codex-t3-wrapper.cmd) · **T3 `Binary path`:** `~/.local/bin/codex-t3-wrapper` · **CLI Asli:** `codex`

Menyinkronkan model dari gateway `/v1/models` atau Fireworks `/v1/accounts/<account>/models` ke `~/.codex/newapi_models.json` dengan grouping suffix reasoning, lalu menyuntikkan flag `-c` saat menjalankan `codex`.

| Variable | Contoh Value | Keterangan |
| :--- | :--- | :--- |
| `OPENAI_BASE_URL` | `https://ai-gateway.hyperdata.co.id/v1` | Atau `https://api.fireworks.ai/inference/v1` |
| `OPENAI_API_KEY` / `FIREWORKS_API_KEY` | `sk-...` / `fw_...` | API key standar (Fireworks pakai `fw_...`, bukan `fpk_...`) |
| `CODEX_MODEL` | `accounts/fireworks/models/hy4-flash` | *(Opsional)* Default model |
| `CODEX_REASONING_EFFORT` | `low` | *(Opsional)* Default reasoning effort |

**Variabel Lanjutan:** `CODEX_PROVIDER`, `CODEX_PROVIDER_NAME`, `CODEX_WIRE_API` (`responses`), `CODEX_ENV_KEY`, `CODEX_MODELS_URL`, `CODEX_FILTER_MAIN_MODELS` (`1`), `CODEX_REASONING_BY_SUFFIX` (`auto` / `strict` / `off`), `FIREWORKS_ACCOUNT` (`fireworks`), `CODEX_T3_TTL` (`300`), `CODEX_HOME`, `CODEX_REAL_BIN`.

---

### 8. Goose (`goose-t3-wrapper`)

> **Binary:** [`bin/goose-t3-wrapper`](bin/goose-t3-wrapper) / [`.cmd`](bin/goose-t3-wrapper.cmd) · **T3 `Binary path`:** `~/.local/bin/goose-t3-wrapper` · **CLI Asli:** `goose`

Goose **tidak** membaca `OPENAI_BASE_URL` secara utuh, melainkan memisahkannya menjadi `OPENAI_HOST` (origin saja tanpa `/v1`) dan `OPENAI_BASE_PATH` (path lengkap menuju `chat/completions`). **`goose-t3-wrapper` memecah `OPENAI_BASE_URL` secara otomatis untuk Anda.**

| Variable | Contoh Value | Keterangan |
| :--- | :--- | :--- |
| `OPENAI_BASE_URL` / `GOOSE_BASE_URL` | `https://api.fireworks.ai/inference/v1` | Otomatis dipecah menjadi `OPENAI_HOST=https://api.fireworks.ai` dan `OPENAI_BASE_PATH=inference/v1/chat/completions` |
| `OPENAI_API_KEY` / `FIREWORKS_API_KEY` | `fw_...` atau `sk-...` | API key provider |
| `GOOSE_PROVIDER` | `openai` | Default otomatis `openai` (atau `anthropic` jika pakai `ANTHROPIC_BASE_URL`) |
| `GOOSE_MODEL` | `accounts/fireworks/models/minimax-m3p1-flash` | Model yang dipakai Goose |

**Variabel Lanjutan:** `OPENAI_HOST`, `OPENAI_BASE_PATH`, `ANTHROPIC_HOST`, `GOOSE_TEMPERATURE`, `GOOSE_MAX_TOKENS`, `GOOSE_CONTEXT_LIMIT`, `GOOSE_PROVIDER__TYPE`, `GOOSE_PROVIDER__HOST`, `GOOSE_PROVIDER__API_KEY`, `GOOSE_REAL_BIN`.

---

### 9. Aider (`aider-t3-wrapper`)

> **Binary:** [`bin/aider-t3-wrapper`](bin/aider-t3-wrapper) / [`.cmd`](bin/aider-t3-wrapper.cmd) · **T3 `Binary path`:** `~/.local/bin/aider-t3-wrapper` · **CLI Asli:** `aider`

Aider memakai `OPENAI_API_BASE` (**bukan** `OPENAI_BASE_URL`) dan mewajibkan prefix `openai/` pada `AIDER_MODEL` untuk endpoint OpenAI-compatible. Wrapper otomatis mengonversi `OPENAI_BASE_URL` → `OPENAI_API_BASE` + `AIDER_OPENAI_API_BASE` dan menambahkan prefix `openai/` jika belum ada.

| Variable | Contoh Value | Keterangan |
| :--- | :--- | :--- |
| `OPENAI_BASE_URL` / `OPENAI_API_BASE` | `https://api.fireworks.ai/inference/v1` | Otomatis diekspor ke `OPENAI_API_BASE` & `AIDER_OPENAI_API_BASE` |
| `OPENAI_API_KEY` / `FIREWORKS_API_KEY` | `fw_...` atau `sk-...` | Otomatis diekspor ke `OPENAI_API_KEY` & `AIDER_OPENAI_API_KEY` |
| `AIDER_MODEL` | `accounts/fireworks/models/deepseek-v4p1-flash-1017` | Otomatis diprefix `openai/...` jika memakai gateway OpenAI-compatible |

**Variabel Lanjutan:** `AIDER_WEAK_MODEL`, `AIDER_EDITOR_MODEL`, `ANTHROPIC_API_BASE` / `ANTHROPIC_BASE_URL`, `DEEPSEEK_API_KEY`, `OPENROUTER_API_KEY`, `GEMINI_API_KEY`, `AIDER_REAL_BIN`.

---

### 10. Crush (`crush-t3-wrapper`)

> **Binary:** [`bin/crush-t3-wrapper`](bin/crush-t3-wrapper) / [`.cmd`](bin/crush-t3-wrapper.cmd) · **T3 `Binary path`:** `~/.local/bin/crush-t3-wrapper` · **CLI Asli:** `crush`

Crush membaca `OPENAI_API_ENDPOINT` (**bukan** `OPENAI_BASE_URL`). Wrapper memetakan `OPENAI_BASE_URL` / `CRUSH_BASE_URL` ke `OPENAI_API_ENDPOINT` secara otomatis, dan dapat menulis entri provider `openai-compat` ke `~/.config/crush/crush.json` bila diperlukan.

| Variable | Contoh Value | Keterangan |
| :--- | :--- | :--- |
| `OPENAI_API_ENDPOINT` / `OPENAI_BASE_URL` | `https://api.fireworks.ai/inference/v1` | Otomatis dipetakan ke `OPENAI_API_ENDPOINT` |
| `OPENAI_API_KEY` / `FIREWORKS_API_KEY` | `fw_...` atau `sk-...` | API key provider |
| `CRUSH_MODEL` | `accounts/fireworks/models/minimax-m3p1-flash` | *(Opsional)* Model default |

**Variabel Lanjutan:** `ANTHROPIC_API_KEY`, `GEMINI_API_KEY`, `OPENROUTER_API_KEY`, `HYPER_API_KEY`, `CRUSH_T3_WRITE_CONFIG` (`0`), `CRUSH_T3_PROVIDER_ID`, `CRUSH_T3_PROVIDER_NAME`, `CRUSH_REAL_BIN`.

---

### 11. Hermes Agent (`hermes-t3-wrapper`)

> **Binary:** [`bin/hermes-t3-wrapper`](bin/hermes-t3-wrapper) / [`.cmd`](bin/hermes-t3-wrapper.cmd) · **T3 `Binary path`:** `~/.local/bin/hermes-t3-wrapper` · **CLI Asli:** `hermes`

Hermes membaca `OPENAI_BASE_URL` dan `OPENAI_API_KEY` (dengan origin-binding ketat sehingga `OPENAI_BASE_URL` harus sesuai host endpoint yang dipanggil).

| Variable | Contoh Value | Keterangan |
| :--- | :--- | :--- |
| `OPENAI_BASE_URL` / `HERMES_BASE_URL` | `https://ai-gateway.hyperdata.co.id/v1` | Base URL OpenAI-compatible |
| `OPENAI_API_KEY` / `HERMES_API_KEY` / `FIREWORKS_API_KEY` | `sk-...` / `fw_...` | API key gateway |
| `HERMES_MODEL` | `Hyperdata-DeepSeek-V4.1-Flash` | *(Opsional)* Diekspor juga ke `OPENAI_MODEL` & `LLM_MODEL` |

**Variabel Lanjutan:** `OPENROUTER_API_KEY`, `HERMES_HOME` (`~/.hermes`), `HERMES_REAL_BIN`.

---

### 12. OpenHands (`openhands-t3-wrapper`)

> **Binary:** [`bin/openhands-t3-wrapper`](bin/openhands-t3-wrapper) / [`.cmd`](bin/openhands-t3-wrapper.cmd) · **T3 `Binary path`:** `~/.local/bin/openhands-t3-wrapper` · **CLI Asli:** `openhands`

OpenHands CLI membutuhkan `LLM_BASE_URL`, `LLM_API_KEY`, `LLM_MODEL` (dengan prefix `openai/` untuk endpoint OpenAI-compatible) **dan** wajib menyertakan flag CLI `--override-with-envs` agar environment variables tidak diabaikan. **`openhands-t3-wrapper` menyuntikkan flag `--override-with-envs` secara otomatis.**

| Variable | Contoh Value | Keterangan |
| :--- | :--- | :--- |
| `LLM_BASE_URL` / `OPENAI_BASE_URL` | `https://api.fireworks.ai/inference/v1` | Otomatis dinormalisasi ke `LLM_BASE_URL` |
| `LLM_API_KEY` / `OPENAI_API_KEY` / `FIREWORKS_API_KEY` | `fw_...` atau `sk-...` | Otomatis dipetakan ke `LLM_API_KEY` |
| `LLM_MODEL` / `OPENHANDS_MODEL` | `accounts/fireworks/models/mimo-v2p6-pro-rl` | Otomatis diberi prefix `openai/` untuk endpoint OpenAI-compatible |

**Variabel Lanjutan:** `OPENHANDS_T3_OVERRIDE_ENVS` (`1` — set `0` untuk mematikan injeksi `--override-with-envs`), `OPENHANDS_REAL_BIN`.

---

### 13. DeerFlow (`deerflow-t3-wrapper`)

> **Binary:** [`bin/deerflow-t3-wrapper`](bin/deerflow-t3-wrapper) / [`.cmd`](bin/deerflow-t3-wrapper.cmd) · **T3 `Binary path`:** `~/.local/bin/deerflow-t3-wrapper` · **CLI Asli:** `deerflow` / `deer-flow` / `uv`

DeerFlow (`bytedance/deer-flow`) menggunakan `config.yaml` (`langchain_openai:ChatOpenAI` dengan `base_url` + `$VAR`) dan file `.env`. Jika `OPENAI_BASE_URL` / `FIREWORKS_API_KEY` diisi tanpa `DEER_FLOW_CONFIG_PATH` kustom, wrapper membuatkan `~/.deer-flow/t3_config.yaml` otomatis dan mengarahkan `DEER_FLOW_CONFIG_PATH` ke file tersebut.

| Variable | Contoh Value | Keterangan |
| :--- | :--- | :--- |
| `DEER_FLOW_BASE_URL` / `OPENAI_BASE_URL` | `https://api.fireworks.ai/inference/v1` | Base URL model di `config.yaml` |
| `OPENAI_API_KEY` / `FIREWORKS_API_KEY` | `fw_...` atau `sk-...` | Dipetakan ke `DEER_FLOW_T3_API_KEY` di `config.yaml` |
| `DEER_FLOW_MODEL` / `DEERFLOW_MODEL` | `accounts/fireworks/models/deepseek-v3p2` | Nama model pada `t3_config.yaml` |
| `DEER_FLOW_PROJECT_ROOT` | `/path/to/deer-flow` | *(Opsional)* Dipakai wrapper menjalankan `uv run` bila binary `deerflow` belum terinstal global |

**Variabel Lanjutan:** `DEER_FLOW_ENV_FILE`, `DEER_FLOW_CONFIG_PATH`, `DEER_FLOW_HOME` (`~/.deer-flow`), `DEER_FLOW_SKILLS_PATH`, `DEER_FLOW_EXTENSIONS_CONFIG_PATH`, `DEEPSEEK_API_KEY`, `MINIMAX_API_KEY`, `ANTHROPIC_API_KEY`, `GEMINI_API_KEY`, `TAVILY_API_KEY`, `DEER_FLOW_T3_WRITE_CONFIG` (`1`), `DEERFLOW_REAL_BIN`.

---

### 14. Qwen Code (`qwen-t3-wrapper`)

> **Binary:** [`bin/qwen-t3-wrapper`](bin/qwen-t3-wrapper) / [`.cmd`](bin/qwen-t3-wrapper.cmd) · **T3 `Binary path`:** `~/.local/bin/qwen-t3-wrapper` · **CLI Asli:** `qwen`

Qwen Code membaca `OPENAI_BASE_URL`, `OPENAI_API_KEY`, dan `OPENAI_MODEL` / `QWEN_MODEL` (dengan prioritas: env shell > `.qwen/.env` > `~/.qwen/settings.json`).

| Variable | Contoh Value | Keterangan |
| :--- | :--- | :--- |
| `OPENAI_BASE_URL` / `QWEN_BASE_URL` | `https://ai-gateway.hyperdata.co.id/v1` | Base URL OpenAI-compatible |
| `OPENAI_API_KEY` / `QWEN_API_KEY` / `FIREWORKS_API_KEY` | `sk-...` / `fw_...` | API key provider |
| `QWEN_MODEL` / `OPENAI_MODEL` | `Hyperdata-DeepSeek-V4.1-Flash` | *(Opsional)* Default model |

**Variabel Lanjutan:** `QWEN_CONFIG_DIR` (`~/.qwen`), `QWEN_T3_WRITE_CONFIG` (`0` — set `1` atau jalankan `--sync-config` untuk menulis `security.auth.selectedType: "openai"` ke `~/.qwen/settings.json`), `QWEN_REAL_BIN`.

---

### 15. Gemini CLI (`gemini-t3-wrapper`)

> **Binary:** [`bin/gemini-t3-wrapper`](bin/gemini-t3-wrapper) / [`.cmd`](bin/gemini-t3-wrapper.cmd) · **T3 `Binary path`:** `~/.local/bin/gemini-t3-wrapper` · **CLI Asli:** `gemini`

Gemini CLI menggunakan protokol Gemini API melalui `GEMINI_API_KEY` dan `GOOGLE_GEMINI_BASE_URL` (**origin/root HTTPS saja tanpa `/v1` atau `/v1beta`**). Wrapper otomatis menghapus suffix `/v1` / `/v1beta` jika tidak sengaja tertulis, serta menghapus `GOOGLE_API_KEY` yang bentrok (kecuali mode Vertex AI aktif).

| Variable | Contoh Value | Keterangan |
| :--- | :--- | :--- |
| `GEMINI_API_KEY` | `AIza...` atau `sk-...` | API key Gemini atau proxy Gemini-compatible |
| `GOOGLE_GEMINI_BASE_URL` / `GEMINI_BASE_URL` | `https://ai-gateway.hyperdata.co.id` | Root URL tanpa `/v1` atau `/v1beta` |
| `GEMINI_MODEL` | `gemini-2.5-pro` | *(Opsional)* Default model |

**Variabel Lanjutan:** `GEMINI_CLI_HOME` (`~/.gemini`), `GOOGLE_GENAI_USE_VERTEXAI`, `GEMINI_T3_KEEP_GOOGLE_API_KEY` (`0`), `GEMINI_T3_USE_OPENAI_BASE` (`0` — set `1` jika ingin `OPENAI_BASE_URL` ikut dipakai sebagai fallback `GOOGLE_GEMINI_BASE_URL`), `GEMINI_T3_WRITE_CONFIG` (`0` — set `1` atau jalankan `--sync-config` untuk menulis `security.auth.selectedType: "gemini-api-key"` ke `~/.gemini/settings.json`), `GEMINI_REAL_BIN`.

---

### 16. DeepSeek Shell (`dsh-t3-wrapper`)

> **Binary:** [`bin/dsh-t3-wrapper`](bin/dsh-t3-wrapper) / [`.cmd`](bin/dsh-t3-wrapper.cmd) · **T3 `Binary path`:** `~/.local/bin/dsh-t3-wrapper` · **CLI Asli:** `dsh`

Untuk CLI `@deepseek-ai/dsh`.

| Variable | Contoh Value | Keterangan |
| :--- | :--- | :--- |
| `DEEPSEEK_API_KEY` / `DSH_API_KEY` / `OPENAI_API_KEY` | `sk-...` | API key utama |
| `DEEPSEEK_BASE_URL` / `DSH_BASE_URL` / `OPENAI_BASE_URL` | `https://api.deepseek.com/v1` | Endpoint API |
| `DSH_MODEL` / `DEEPSEEK_MODEL` | `deepseek-chat` | *(Opsional)* Model default |

**Variabel Lanjutan:** `DSH_HOME` (`~/.dsh`), `ZAI_API_KEY`, `ZAI_CODING_CN_API_KEY`, `DSH_REAL_BIN`.

---

### 17. ZCode (`zcode-t3-wrapper`)

> **Binary:** [`bin/zcode-t3-wrapper`](bin/zcode-t3-wrapper) / [`.cmd`](bin/zcode-t3-wrapper.cmd) · **T3 `Binary path`:** `~/.local/bin/zcode-t3-wrapper` · **CLI Asli:** `zcode`

Untuk CLI ZCode (`zcode`).

| Variable | Contoh Value | Keterangan |
| :--- | :--- | :--- |
| `ZAI_API_KEY` / `ZCODE_API_KEY` / `BIGMODEL_API_KEY` | `...` | API key Z.ai / BigModel |
| `ANTHROPIC_BASE_URL` / `ANTHROPIC_API_KEY` | *(opsional)* | Jika memakai endpoint Anthropic-compatible |
| `DEEPSEEK_BASE_URL` / `DEEPSEEK_API_KEY` | *(opsional)* | Jika memakai varian CLI yang mendukung DeepSeek |
| `ZCODE_MODEL` | *(opsional)* | Override model |

**Variabel Lanjutan:** `ZCODE_REAL_BIN`, `ZCODE_T3_INSTANCE_ID`.

---

## Inspeksi & Sinkronisasi Manual via CLI

Setiap wrapper mendukung flag `--print-config` (dengan secret disensor otomatis, tambah `--show-secrets` untuk melihat nilai asli) dan `--sync-config`:

```bash
# Pratinjau konfigurasi & environment hasil resolusi wrapper mana pun (dari root repo)
./bin/<agent>-t3-wrapper --print-config

# Sinkronisasi file config permanen (jika agent memakai config file)
./bin/<agent>-t3-wrapper --sync-config

# Khusus Codex & Claude Code: paksa sync ulang katalog model (abaikan TTL cache)
./bin/codex-t3-wrapper --sync-models --force
./bin/claude-t3-wrapper --sync-models --force
```
