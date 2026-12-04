# T3 Wrapper

Multi-call CLI wrapper lintas-platform (**Linux**, **macOS**, dan **Windows**) dalam **1 binary Go statis tanpa dependency runtime (tanpa perlu Python)** untuk menghubungkan seluruh **17 agentic coding CLI** di **T3 Code** dengan gateway/provider API kustom seperti **New API** dan **Fireworks.ai**. *(Skrip Python legacy tetap dipertahankan di [`bin/`](bin/) sebagai referensi.)*

> **Tutorial Konfigurasi Environment Variables:** Buka panduan lengkap langkah demi langkah untuk setiap agent di [**ENVIRONMENT_VARIABLES.md**](ENVIRONMENT_VARIABLES.md).

---

## Fitur Utama

- **Zero-Dependency Single Binary (`t3-wrapper`)**: Dikompilasi statis (`CGO_ENABLED=0`), tinggal pasang di Linux, macOS, atau Windows tanpa menginstal Python atau library tambahan.
- **2 Mode Pemakaian Fleksibel**:
  - **Mode Multi-Call (`<agent>-t3-wrapper`)**: `t3-wrapper install` membuat 17 link global (`opencode-t3-wrapper`, `codex-t3-wrapper`, `claude-t3-wrapper`, dst.) di `PATH` tanpa perlu `sudo`/Admin.
  - **Mode Single Binary (`T3_WRAPPER_AGENT=<agent>`)**: Cukup arahkan `Binary path` semua provider di T3 Code ke 1 binary `t3-wrapper` saja, lalu isi `T3_WRAPPER_AGENT=<agent>` di `Environment → Variables`.
- **Helper Salin Path & Auto-Apply**: `t3-wrapper ui` (Web UI lokal `127.0.0.1` dengan tombol 1-click Copy Path), `t3-wrapper copy <agent>`, `t3-wrapper paths`, `t3-wrapper doctor`, serta `t3-wrapper install --apply-t3` (auto-isi `settings.json` + backup `.bak`).
- **Konfigurasi Terpusat dari T3 Code (`Environment → Variables`)**: Wrapper otomatis menerjemahkan ke format env/config yang dibutuhkan masing-masing agent.
- **Auto-Sync Model & Config Bridge**:
  - **Codex & Claude**: Mengambil daftar model otomatis (`/v1/models` atau Fireworks paginated), mengelompokkan suffix reasoning (`-none`, `-low`, `-medium`, `-high`, `-xhigh`, `-max`), dan menyuntikkan katalog/opsi ke T3 Code.
  - **OpenCode & Kilo**: Bekerja sebagai *in-memory config bridge* (`OPENCODE_CONFIG_CONTENT` / `KILO_CONFIG_CONTENT`) tanpa merusak komentar/konfigurasi JSONC di disk.
  - **Muse, Pi, Cline, Goose, Aider, Crush, OpenHands, DeerFlow, Gemini, Qwen, Hermes, dsh, ZCode**: Otomatis menerjemahkan quirk variabel & flag khusus (seperti `OPENAI_HOST`+`OPENAI_BASE_PATH` di Goose, `OPENAI_API_BASE`+prefix `openai/` di Aider, `OPENAI_API_ENDPOINT` di Crush, `--override-with-envs` di OpenHands, `models.json` di Pi, `settings.json` di Muse, dll.).
- **Dukungan Lintas OS + Anti-Loop**: Mendukung POSIX `execve` (Linux/macOS) dan Windows `.exe`/`.cmd` (`cmd.exe /d /s /c`) dengan pengaman anti-loop.

---

## Daftar Agent yang Sudah Didukung

Klik nama agent pada kolom **Tutorial Env** untuk langsung menuju panduan environment variables di [ENVIRONMENT_VARIABLES.md](ENVIRONMENT_VARIABLES.md). Semua skrip referensi juga berada di folder [`bin/`](bin/).

| # | Agent | Nama Wrapper (`t3-wrapper install`) | Skrip Legacy (`bin/`) | Binary CLI Asli | Contoh `Binary path` di T3 Code (Linux/macOS) | Tutorial Env |
| :-: | :--- | :--- | :--- | :--- | :--- | :--- |
| 1 | **OpenCode** | `opencode-t3-wrapper` | [`bin/opencode-t3-wrapper`](bin/opencode-t3-wrapper) | `opencode` | `~/.local/bin/opencode-t3-wrapper` | [Setup OpenCode](ENVIRONMENT_VARIABLES.md#1-opencode-opencode-t3-wrapper) |
| 2 | **Muse Code** | `muse-t3-wrapper` | [`bin/muse-t3-wrapper`](bin/muse-t3-wrapper) | `muse` | `~/.local/bin/muse-t3-wrapper` | [Setup Muse Code](ENVIRONMENT_VARIABLES.md#2-muse-code-muse-t3-wrapper) |
| 3 | **Pi (`pi-coding-agent`)** | `pi-t3-wrapper` | [`bin/pi-t3-wrapper`](bin/pi-t3-wrapper) | `pi` | `~/.local/bin/pi-t3-wrapper` | [Setup Pi](ENVIRONMENT_VARIABLES.md#3-pi-pi-t3-wrapper) |
| 4 | **Cline CLI** | `cline-t3-wrapper` | [`bin/cline-t3-wrapper`](bin/cline-t3-wrapper) | `cline` | `~/.local/bin/cline-t3-wrapper` | [Setup Cline CLI](ENVIRONMENT_VARIABLES.md#4-cline-cli-cline-t3-wrapper) |
| 5 | **Kilo CLI / Kilo Code** | `kilo-t3-wrapper` / `kilocode-t3-wrapper` | [`bin/kilo-t3-wrapper`](bin/kilo-t3-wrapper) | `kilo` / `kilocode` | `~/.local/bin/kilo-t3-wrapper` | [Setup Kilo CLI](ENVIRONMENT_VARIABLES.md#5-kilo-cli--kilo-code-kilo-t3-wrapper) |
| 6 | **Claude Code** | `claude-t3-wrapper` | [`bin/claude-t3-wrapper`](bin/claude-t3-wrapper) | `claude` | `~/.local/bin/claude-t3-wrapper` | [Setup Claude Code](ENVIRONMENT_VARIABLES.md#6-claude-code-claude-t3-wrapper) |
| 7 | **Codex** | `codex-t3-wrapper` | [`bin/codex-t3-wrapper`](bin/codex-t3-wrapper) | `codex` | `~/.local/bin/codex-t3-wrapper` | [Setup Codex](ENVIRONMENT_VARIABLES.md#7-codex-codex-t3-wrapper) |
| 8 | **Goose** | `goose-t3-wrapper` | [`bin/goose-t3-wrapper`](bin/goose-t3-wrapper) | `goose` | `~/.local/bin/goose-t3-wrapper` | [Setup Goose](ENVIRONMENT_VARIABLES.md#8-goose-goose-t3-wrapper) |
| 9 | **Aider** | `aider-t3-wrapper` | [`bin/aider-t3-wrapper`](bin/aider-t3-wrapper) | `aider` | `~/.local/bin/aider-t3-wrapper` | [Setup Aider](ENVIRONMENT_VARIABLES.md#9-aider-aider-t3-wrapper) |
| 10 | **Crush** | `crush-t3-wrapper` | [`bin/crush-t3-wrapper`](bin/crush-t3-wrapper) | `crush` | `~/.local/bin/crush-t3-wrapper` | [Setup Crush](ENVIRONMENT_VARIABLES.md#10-crush-crush-t3-wrapper) |
| 11 | **Hermes Agent** | `hermes-t3-wrapper` | [`bin/hermes-t3-wrapper`](bin/hermes-t3-wrapper) | `hermes` | `~/.local/bin/hermes-t3-wrapper` | [Setup Hermes Agent](ENVIRONMENT_VARIABLES.md#11-hermes-agent-hermes-t3-wrapper) |
| 12 | **OpenHands** | `openhands-t3-wrapper` | [`bin/openhands-t3-wrapper`](bin/openhands-t3-wrapper) | `openhands` | `~/.local/bin/openhands-t3-wrapper` | [Setup OpenHands](ENVIRONMENT_VARIABLES.md#12-openhands-openhands-t3-wrapper) |
| 13 | **DeerFlow** | `deerflow-t3-wrapper` | [`bin/deerflow-t3-wrapper`](bin/deerflow-t3-wrapper) | `deerflow` / `deer-flow` / `uv` | `~/.local/bin/deerflow-t3-wrapper` | [Setup DeerFlow](ENVIRONMENT_VARIABLES.md#13-deerflow-deerflow-t3-wrapper) |
| 14a | **Qwen Code** | `qwen-t3-wrapper` | [`bin/qwen-t3-wrapper`](bin/qwen-t3-wrapper) | `qwen` | `~/.local/bin/qwen-t3-wrapper` | [Setup Qwen Code](ENVIRONMENT_VARIABLES.md#14-qwen-code-qwen-t3-wrapper) |
| 14b | **Gemini CLI** | `gemini-t3-wrapper` | [`bin/gemini-t3-wrapper`](bin/gemini-t3-wrapper) | `gemini` | `~/.local/bin/gemini-t3-wrapper` | [Setup Gemini CLI](ENVIRONMENT_VARIABLES.md#15-gemini-cli-gemini-t3-wrapper) |
| 15a | **DeepSeek Shell (`dsh`)** | `dsh-t3-wrapper` | [`bin/dsh-t3-wrapper`](bin/dsh-t3-wrapper) | `dsh` | `~/.local/bin/dsh-t3-wrapper` | [Setup dsh](ENVIRONMENT_VARIABLES.md#16-deepseek-shell-dsh-t3-wrapper) |
| 15b | **ZCode** | `zcode-t3-wrapper` | [`bin/zcode-t3-wrapper`](bin/zcode-t3-wrapper) | `zcode` | `~/.local/bin/zcode-t3-wrapper` | [Setup ZCode](ENVIRONMENT_VARIABLES.md#17-zcode-zcode-t3-wrapper) |

---

## Prasyarat & Cara Setup Singkat

- **Tidak perlu Python di mesin end-user** — cukup unduh binary `t3-wrapper` sesuai OS/arsitektur dari [GitHub Releases](https://github.com/kholifanalfon/t3code-wrapper/releases) (atau compile dengan Go 1.22+ lewat `./scripts/build-release.sh`).
- CLI agent asli yang ingin digunakan (`opencode`, `claude`, `codex`, dll.) sudah terpasang di sistem.
- **T3 Code** sudah terpasang.

### Pilih Cara Unduh dari Releases

| Platform | 1 File Langsung *(tanpa extract)* | Paket Bundle / GUI *(opsional)* |
| :--- | :--- | :--- |
| **Windows** | `t3-wrapper-windows-amd64.exe` / `arm64.exe` *(klik 2x langsung jalan)* | `t3-wrapper-bundle-windows-*.zip` *(berisi 18 wrapper `.exe`)* |
| **Linux** | `t3-wrapper-linux-amd64` / `arm64` *(setelah download: `chmod +x`, klik 2x/jalankan langsung)* | `t3-wrapper-bundle-linux-*.tar.gz` *(izin `+x` terjaga + `t3-wrapper.desktop`)* |
| **macOS** | `t3-wrapper-darwin-arm64` / `amd64` *(jalankan di Terminal: `chmod +x` lalu `./t3-wrapper-darwin-*`)* | `t3-wrapper-app-darwin-*.zip` *(berisi **`T3 Wrapper.app`** siap klik)* & `t3-wrapper-bundle-darwin-*.tar.gz` |

### 1. Pasang Secara Global (`t3-wrapper install`)

**Opsi A — Multi-call Links (Direkomendasikan):**

```bash
# Linux / macOS: pasang binary + 17 link ke PATH global tanpa sudo
./t3-wrapper install

# Opsional: sekaligus isi otomatis providerInstances.*.config.binaryPath di T3 Code (membuat backup .bak)
./t3-wrapper install --apply-t3
```

Di **Windows (PowerShell / CMD)**:

```powershell
.\t3-wrapper-windows-amd64.exe install --apply-t3
```

> Installer otomatis memilih direktori optimal tanpa `sudo`/Admin:
> - **Linux**: `~/.local/bin` (atau `/usr/local/bin` jika writable / `--system`) + memperbarui `~/.profile` / `~/.bashrc` / `~/.zshrc`. Untuk cara klik langsung di Desktop GUI Linux, gunakan bundle `t3-wrapper-bundle-linux-*.tar.gz` (izin `+x` terjaga + berisi launcher `t3-wrapper.desktop` dengan `Terminal=true`).
> - **macOS**: Unduh `t3-wrapper-app-darwin-*.zip`, ekstrak untuk mendapatkan **`T3 Wrapper.app`** (klik kanan → **Open** saat pertama kali jika diminta Gatekeeper) untuk otomatis membuka `Terminal.app` dengan menu interaktif — atau lewat CLI di `/opt/homebrew/bin` / `~/.local/bin`. Jika binary CLI mentah terkena Gatekeeper, jalankan `xattr -d com.apple.quarantine ./t3-wrapper`.
> - **Windows**: `%USERPROFILE%\.local\bin` + registrasi `HKCU\Environment\Path` (`REG_EXPAND_SZ`) + broadcast `WM_SETTINGCHANGE`. Buka terminal baru setelah instalasi pertama agar `PATH` terbaru aktif.

**Opsi B — Single Binary (`T3_WRAPPER_AGENT`):**

Jika hanya ingin memasang 1 file `t3-wrapper` tanpa membuat 17 link:

```bash
./t3-wrapper install --single-only
```

Lalu di **T3 Code → Settings → Providers**, isi **Binary path** dengan path `t3-wrapper` (misal `~/.local/bin/t3-wrapper`) dan tambahkan `T3_WRAPPER_AGENT=<agent>` pada **Environment → Variables** (atau jalankan `t3-wrapper install --single-only --apply-t3`).

### 2. Salin Path & Diagnostik Cepat

```bash
# Buka Web UI lokal (127.0.0.1) untuk tombol 1-click Copy Path, Install, dan Apply to T3
t3-wrapper ui

# Atau salin path langsung dari terminal ke clipboard
t3-wrapper copy opencode

# Lihat semua path & status CLI asli
t3-wrapper paths
t3-wrapper doctor
```

> **Penting:** Jangan menimpa binary asli CLI dengan file wrapper. Jika binary asli terpasang di lokasi non-standar di luar `PATH`, set variabel `<AGENT>_REAL_BIN` (misal `OPENCODE_REAL_BIN`, `CODEX_REAL_BIN`, `CLINE_REAL_BIN`).

### 3. Build dari Source & Uji Parity

```bash
go test ./...
python3 scripts/verify-parity.py
./scripts/build-release.sh --version 1.0.0
```

### 4. Isi Environment Variables

Ikuti panduan variabel lengkap per agent di [**ENVIRONMENT_VARIABLES.md**](ENVIRONMENT_VARIABLES.md). Untuk inspeksi sebelum menjalankan agent:

```bash
<agent>-t3-wrapper --print-config
# atau via single binary:
t3-wrapper --<agent> --print-config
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
