# T3 Wrapper

Kumpulan wrapper CLI lintas-platform (**Linux**, **macOS**, dan **Windows**) berbasis Python standard library (tanpa dependency eksternal) untuk menghubungkan seluruh agentic coding CLI di **T3 Code** dengan gateway/provider API kustom seperti **New API** dan **Fireworks.ai**.

> **Tutorial Konfigurasi Environment Variables:** Buka panduan lengkap langkah demi langkah untuk setiap agent di [**ENVIRONMENT_VARIABLES.md**](ENVIRONMENT_VARIABLES.md).

---

## Fitur Utama

- **Konfigurasi terpusat dari T3 Code (`Environment → Variables`)**: Isi variabel environment di pengaturan provider T3 Code tanpa perlu mengedit file config CLI satu per satu; wrapper otomatis menerjemahkan ke format env/config yang dibutuhkan masing-masing agent.
- **100% Self-Contained per File**: Setiap skrip `*-t3-wrapper` berdiri sendiri tanpa import antar file, sehingga Anda cukup menyalin wrapper agent yang dipakai saja ke `~/.local/bin/`.
- **Auto-Sync Model & Config Bridge**:
  - **Codex & Claude**: Mengambil daftar model otomatis (`/v1/models` atau Fireworks paginated), mengelompokkan suffix reasoning (`-none`, `-low`, `-medium`, `-high`, `-xhigh`, `-max`), dan menyuntikkan katalog/opsi ke T3 Code.
  - **OpenCode & Kilo**: Bekerja sebagai *in-memory config bridge* (`OPENCODE_CONFIG_CONTENT` / `KILO_CONFIG_CONTENT`) tanpa merusak komentar/konfigurasi JSONC di disk.
  - **Muse, Pi, Cline, Goose, Aider, Crush, OpenHands, DeerFlow, Gemini, Qwen, Hermes, dsh, ZCode**: Otomatis menerjemahkan quirk variabel & flag khusus (seperti `OPENAI_HOST`+`OPENAI_BASE_PATH` di Goose, `OPENAI_API_BASE`+prefix `openai/` di Aider, `OPENAI_API_ENDPOINT` di Crush, `--override-with-envs` di OpenHands, `models.json` di Pi, `settings.json` di Muse, dll.).
- **Dukungan Lintas OS + Anti-Loop**: Tersedia skrip executable POSIX (`*-t3-wrapper`, LF) dan polyglot batch Windows (`*-t3-wrapper.cmd`, CRLF) dengan deteksi binary asli per OS dan pengaman anti-loop.

---

## Daftar Agent yang Sudah Didukung

Klik nama agent pada kolom **Tutorial Env** untuk langsung menuju panduan environment variables di [ENVIRONMENT_VARIABLES.md](ENVIRONMENT_VARIABLES.md).

| # | Agent | Wrapper POSIX (Linux/macOS) | Wrapper Windows (`.cmd`) | Binary CLI Asli | Tutorial Env |
| :-: | :--- | :--- | :--- | :--- | :--- |
| 1 | **OpenCode** | `opencode-t3-wrapper` | `opencode-t3-wrapper.cmd` | `opencode` | [Setup OpenCode](ENVIRONMENT_VARIABLES.md#1-opencode-opencode-t3-wrapper) |
| 2 | **Muse Code** | `muse-t3-wrapper` | `muse-t3-wrapper.cmd` | `muse` | [Setup Muse Code](ENVIRONMENT_VARIABLES.md#2-muse-code-muse-t3-wrapper) |
| 3 | **Pi (`pi-coding-agent`)** | `pi-t3-wrapper` | `pi-t3-wrapper.cmd` | `pi` | [Setup Pi](ENVIRONMENT_VARIABLES.md#3-pi-pi-t3-wrapper) |
| 4 | **Cline CLI** | `cline-t3-wrapper` | `cline-t3-wrapper.cmd` | `cline` | [Setup Cline CLI](ENVIRONMENT_VARIABLES.md#4-cline-cli-cline-t3-wrapper) |
| 5 | **Kilo CLI / Kilo Code** | `kilo-t3-wrapper` | `kilo-t3-wrapper.cmd` | `kilo` / `kilocode` | [Setup Kilo CLI](ENVIRONMENT_VARIABLES.md#5-kilo-cli--kilo-code-kilo-t3-wrapper) |
| 6 | **Claude Code** | `claude-t3-wrapper` | `claude-t3-wrapper.cmd` | `claude` | [Setup Claude Code](ENVIRONMENT_VARIABLES.md#6-claude-code-claude-t3-wrapper) |
| 7 | **Codex** | `codex-t3-wrapper` | `codex-t3-wrapper.cmd` | `codex` | [Setup Codex](ENVIRONMENT_VARIABLES.md#7-codex-codex-t3-wrapper) |
| 8 | **Goose** | `goose-t3-wrapper` | `goose-t3-wrapper.cmd` | `goose` | [Setup Goose](ENVIRONMENT_VARIABLES.md#8-goose-goose-t3-wrapper) |
| 9 | **Aider** | `aider-t3-wrapper` | `aider-t3-wrapper.cmd` | `aider` | [Setup Aider](ENVIRONMENT_VARIABLES.md#9-aider-aider-t3-wrapper) |
| 10 | **Crush** | `crush-t3-wrapper` | `crush-t3-wrapper.cmd` | `crush` | [Setup Crush](ENVIRONMENT_VARIABLES.md#10-crush-crush-t3-wrapper) |
| 11 | **Hermes Agent** | `hermes-t3-wrapper` | `hermes-t3-wrapper.cmd` | `hermes` | [Setup Hermes Agent](ENVIRONMENT_VARIABLES.md#11-hermes-agent-hermes-t3-wrapper) |
| 12 | **OpenHands** | `openhands-t3-wrapper` | `openhands-t3-wrapper.cmd` | `openhands` | [Setup OpenHands](ENVIRONMENT_VARIABLES.md#12-openhands-openhands-t3-wrapper) |
| 13 | **DeerFlow** | `deerflow-t3-wrapper` | `deerflow-t3-wrapper.cmd` | `deerflow` / `uv` | [Setup DeerFlow](ENVIRONMENT_VARIABLES.md#13-deerflow-deerflow-t3-wrapper) |
| 14a | **Qwen Code** | `qwen-t3-wrapper` | `qwen-t3-wrapper.cmd` | `qwen` | [Setup Qwen Code](ENVIRONMENT_VARIABLES.md#14-qwen-code-qwen-t3-wrapper) |
| 14b | **Gemini CLI** | `gemini-t3-wrapper` | `gemini-t3-wrapper.cmd` | `gemini` | [Setup Gemini CLI](ENVIRONMENT_VARIABLES.md#15-gemini-cli-gemini-t3-wrapper) |
| 15a | **DeepSeek Shell (`dsh`)** | `dsh-t3-wrapper` | `dsh-t3-wrapper.cmd` | `dsh` | [Setup dsh](ENVIRONMENT_VARIABLES.md#16-deepseek-shell-dsh-t3-wrapper) |
| 15b | **ZCode** | `zcode-t3-wrapper` | `zcode-t3-wrapper.cmd` | `zcode` | [Setup ZCode](ENVIRONMENT_VARIABLES.md#17-zcode-zcode-t3-wrapper) |

---

## Prasyarat & Cara Setup Singkat

- **Python 3.10+** terpasang (`python3` di Linux/macOS, atau `python` / `py -3` di Windows).
- CLI agent yang ingin digunakan sudah terpasang di sistem.
- **T3 Code** sudah terpasang.

### 1. Pasang Binary Wrapper

**Linux / macOS:**

```bash
chmod +x *-t3-wrapper
mkdir -p ~/.local/bin
cp <agent>-t3-wrapper ~/.local/bin/<agent>-t3-wrapper
```

Lalu di **T3 Code → Settings → Providers**, isi **Binary path** dengan `/home/<user>/.local/bin/<agent>-t3-wrapper`.

**Windows:**

Salin `<agent>-t3-wrapper.cmd` ke `C:\Users\<user>\.local\bin\`, lalu isi **Binary path** di T3 Code dengan `C:\Users\<user>\.local\bin\<agent>-t3-wrapper.cmd`.

> **Penting:** Jangan menimpa binary asli CLI dengan file wrapper. Jika binary asli terpasang di lokasi non-standar di luar `PATH`, set variabel `<AGENT>_REAL_BIN` (misal `OPENCODE_REAL_BIN`, `CODEX_REAL_BIN`, `CLINE_REAL_BIN`).

### 2. Isi Environment Variables

Ikuti panduan variabel lengkap per agent di [**ENVIRONMENT_VARIABLES.md**](ENVIRONMENT_VARIABLES.md). Untuk inspeksi sebelum menjalankan agent:

```bash
./<agent>-t3-wrapper --print-config
```

---

## Ringkasan Benchmark & Strategi Multi-Agent (`Comparation Agent and Model`)

Ringkasan dari evaluasi **15 agentic coding harness** (13 parameter) dan **14 model Fireworks AI** (9 parameter) pada spreadsheet [Comparation Agent and Model](https://docs.google.com/spreadsheets/d/1ZDeWw15Hy-nEuvLUANgf9c8bxjUTnAj07IoWhUgpO0M/edit?usp=sharing):

### Poin Penting Utama

1. **OpenCode adalah Daily Driver & Multi-Model Hub #1 (`9.46 / 10`)**:
   - Overhead system prompt ringan (~8k–10k token) dengan cache hit 75%–97%, passthrough `/v1/chat/completions` murni, dukungan LSP, sub-agent, multimodal gambar/video, dan perpindahan model instan di tengah sesi.
2. **Perhatikan Kompatibilitas Protokol Gateway**:
   - **Claude Code (`8.75 / 10`)**: Auto-compaction & sesi 1M terbaik, tetapi system prompt besar (~31k–60k+ token) dan membutuhkan endpoint Anthropic `/messages`.
   - **Codex (`8.92 / 10`)**: Mengandalkan endpoint `/v1/responses` (hindari **MiniMax M3.1 Flash** karena menolak `/v1/responses`).
   - **Pi (`9.12 / 10`)**: Overhead paling ramping (`<1.894` token) — paling hemat untuk sub-agent paralel, linting, dan scripting otomatis.
3. **Top 5 Agentic Harness**:
   - `#1` **OpenCode** (`9.46`) — Daily driver & multi-model hub
   - `#2` **Muse Code (Meta AI)** (`9.18`) — OS Sandbox + Rewind checkpoint + custom gateway
   - `#3` **Pi (`pi-coding-agent`)** (`9.12`) — Overhead terkecil & sub-agent ultra-hemat
   - `#4` **Cline (IDE + Headless CLI)** (`9.00`) — Plan/Act + Unix pipe headless CI/CD
   - `#5` **Kilo CLI / Kilo Code** (`9.00`) — Pemisahan peran Architect / Code / Debug / Orchestrator

### Aturan Pasangan Eksklusif (`1 Agent = 1 Model` di Fireworks AI)

| Slot | Agent Harness | Model Pasangan | Model ID & Base URL Fireworks | Reasoning Effort | Est. Cost / Task |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **#1 Daily Driver** | **OpenCode** | **MiniMax M3.1 Flash** | `accounts/fireworks/models/minimax-m3p1-flash` (`https://api.fireworks.ai/inference/v1`) | `medium` | `$0.010 – $0.018` |
| **#2 Arsitektur & Sesi 1M** | **Claude Code** | **DeepSeek V4.1 Flash 1017** | `accounts/fireworks/models/deepseek-v4p1-flash-1017` (`https://api.fireworks.ai/inference`) | `high` / `max` | `$0.022 – $0.045` |
| **#3 Meta & UI Automation** | **Muse Code** | **GLM-5.3-Flash (Flex)** | `accounts/fireworks/models/glm-5p3-flash` (`https://api.fireworks.ai/inference/v1`) | `medium` | `$0.008 – $0.015` |
| **#4 Quick Edit & IDE Patch** | **Codex** | **Tencent Hy4-Flash** | `accounts/fireworks/models/hy4-flash` (`https://api.fireworks.ai/inference/v1`) | `none` / `low` | `$0.004 – $0.009` |
| **#5 Ultra-Hemat Sub-Agent** | **Pi** | **NVIDIA Nemotron 3.5 Lightning 30B** | `accounts/fireworks/models/nemotron-lightning-3p5-30b-a3b` (`https://api.fireworks.ai/inference/v1`) | `none` / `low` | `$0.002 – $0.004` |
| **#6 Docker Sandbox** | **OpenHands** | **MiMo-V2.6-Pro-RL** | `accounts/fireworks/models/mimo-v2p6-pro-rl` (`https://api.fireworks.ai/inference/v1`) | `high` | `$0.045 – $0.085` |

> **Escalation Tier Berat:** Saat model tier Flash menemui jalan buntu pada debugging kompleks, lakukan switch di OpenCode ke **DeepSeek V4.1 Flash Ultra-Fast** (`max`), **MiMo-V2.6-Pro-RL** (`max`, flat `$1.20/1M`), atau **Qwen 3.8 Max** (`accounts/fireworks/models/qwen3p8-max`, IQ tertinggi `9.52/10`).
