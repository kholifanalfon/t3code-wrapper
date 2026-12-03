# T3 Wrapper (`codex-t3-wrapper`, `claude-t3-wrapper`, & `opencode-t3-wrapper`)

Kumpulan wrapper CLI lintas-platform (Linux, macOS, dan Windows) berbasis Python standard library (tanpa dependency eksternal) untuk menghubungkan **Codex CLI**, **Claude Code CLI**, dan **OpenCode CLI** di **T3 Code** dengan gateway/provider API kustom seperti **New API** dan **Fireworks.ai**.

## Fitur Utama

- **Konfigurasi langsung dari T3 Code (`Environment → Variables`)**: Cukup isi variabel environment di pengaturan provider T3 Code tanpa perlu mengedit `~/.codex/config.toml`, `~/.t3/service.env`, atau `~/.config/opencode/opencode.json` secara manual.
- **Auto-Sync Daftar Model (Codex & Claude) + Config Bridge (OpenCode)**:
  - **Codex & Claude**: Otomatis mengambil daftar model dari endpoint `/v1/models` (OpenAI-compatible / New API) maupun endpoint serverless berpaginasi Fireworks (`/v1/accounts/<account>/models` dengan fallback `/inference/v1/models`).
  - **OpenCode**: Menyuntikkan konfigurasi provider & plugin OpenCode (`opencode-models-discovery@latest` + `opencode-newapi-variants`, atau mengaktifkan provider bawaan `fireworks-ai`) secara *in-memory* melalui `OPENCODE_CONFIG_CONTENT` tanpa merusak komentar/konfigurasi di `opencode.json`.
- **Deteksi Reasoning Otomatis dari Suffix Nama Model**: Mengelompokkan varian model bersuffix (`-none`, `-minimal`, `-low`, `-medium`, `-high`, `-xhigh`, `-max`, `-ultra`) menjadi satu entri model utama, lalu menampilkan pilihan level reasoning di UI T3 **hanya** sesuai suffix yang benar-benar tersedia.
  - Jika gateway memakai pola suffix (contoh: New API) dan suatu model tidak memiliki varian suffix sama sekali, model tersebut otomatis tampil tanpa opsi reasoning.
  - Jika provider tidak memakai pola suffix sama sekali (contoh: Fireworks.ai), mode `auto` otomatis tetap menyediakan opsi reasoning standar.
- **Cache TTL + File Locking**: Menyimpan metadata sinkronisasi (Codex & Claude) dengan TTL default `300` detik dan `fcntl.flock` agar startup paralel tetap cepat, sekaligus langsung me-refresh cache jika `base_url`, provider, atau konfigurasi berubah.
- **Dukungan Lintas OS**: Tersedia skrip executable POSIX (`codex-t3-wrapper`, `claude-t3-wrapper`, `opencode-t3-wrapper`) dan polyglot batch Windows (`.cmd`).

---

## Struktur File

| File | Platform | Fungsi |
| :--- | :--- | :--- |
| `codex-t3-wrapper` | Linux / macOS | Wrapper untuk binary `codex` (sinkronisasi `~/.codex/newapi_models.json` & injeksi flag `-c`) |
| `codex-t3-wrapper.cmd` | Windows | Wrapper polyglot `.cmd` untuk `codex.exe` / `codex.cmd` |
| `claude-t3-wrapper` | Linux / macOS | Wrapper untuk binary `claude` (sinkronisasi `customModels` ke `~/.t3/userdata/settings.json`) |
| `claude-t3-wrapper.cmd` | Windows | Wrapper polyglot `.cmd` untuk `claude.exe` / `claude.cmd` |
| `opencode-t3-wrapper` | Linux / macOS | Config bridge untuk binary `opencode` (injeksi `OPENCODE_CONFIG_CONTENT` & deteksi provider) |
| `opencode-t3-wrapper.cmd` | Windows | Wrapper polyglot `.cmd` untuk `opencode.exe` / `opencode.cmd` |

---

## Prasyarat

- **Python 3.10+** terpasang (`python3` di Linux/macOS, atau `python` / `py -3` di Windows).
- **Codex CLI** (`codex`), **Claude Code CLI** (`claude`), dan/atau **OpenCode CLI** (`opencode`) sudah terpasang dan dapat dieksekusi.
- **T3 Code** sudah terpasang.

---

## Cara Setup di T3 Code

### 1. Pasang Binary Wrapper

Salin atau arahkan path wrapper di pengaturan **Binary path** pada provider terkait di T3 Code.

**Linux / macOS:**

```bash
chmod +x codex-t3-wrapper claude-t3-wrapper opencode-t3-wrapper
mkdir -p ~/.local/bin
cp codex-t3-wrapper ~/.local/bin/codex-t3-wrapper
cp claude-t3-wrapper ~/.local/bin/claude-t3-wrapper
cp opencode-t3-wrapper ~/.local/bin/opencode-t3-wrapper
```

Lalu di T3 Code **Settings → Providers**:
- **Codex → Binary path**: `/home/<user>/.local/bin/codex-t3-wrapper`
- **Claude → Binary path**: `/home/<user>/.local/bin/claude-t3-wrapper`
- **OpenCode → Binary path**: `/home/<user>/.local/bin/opencode-t3-wrapper`

**Windows:**

Salin `codex-t3-wrapper.cmd`, `claude-t3-wrapper.cmd`, dan `opencode-t3-wrapper.cmd` ke folder pilihan Anda (misalnya `C:\Users\<user>\.local\bin\`), lalu arahkan di T3 Code **Settings → Providers**:
- **Codex → Binary path**: `C:\Users\<user>\.local\bin\codex-t3-wrapper.cmd`
- **Claude → Binary path**: `C:\Users\<user>\.local\bin\claude-t3-wrapper.cmd`
- **OpenCode → Binary path**: `C:\Users\<user>\.local\bin\opencode-t3-wrapper.cmd`

#### Deteksi Binary Asli Otomatis per OS

> **Penting:** Jangan menimpa binary asli `codex`, `claude`, atau `opencode` dengan file wrapper. Wrapper memiliki pengaman anti-loop (otomatis melewati dirinya sendiri dan nama file berawalan `*-t3-wrapper`) serta mencari binary asli sesuai OS dengan urutan berikut:

1. **Override Manual (`CODEX_REAL_BIN` / `CLAUDE_REAL_BIN` / `OPENCODE_REAL_BIN`)** — Jika variabel ini diisi path file yang valid di `Environment → Variables`, wrapper langsung memakainya (berguna untuk lokasi instalasi custom atau portabel di luar `PATH`).
2. **Windows (`os.name == "nt"`)**:
   - `%USERPROFILE%\.opencode\bin\opencode.exe` *(khusus OpenCode)*
   - `%USERPROFILE%\.local\bin\<bin>.exe`
   - `%LOCALAPPDATA%\Programs\<app>\<bin>.exe`
   - `%APPDATA%\npm\<bin>.cmd`
   - Fallback ke `PATH` (`<bin>.exe`, `<bin>.cmd`, `<bin>`).
3. **Linux & macOS (POSIX)**:
   - `~/.opencode/bin/opencode` *(khusus OpenCode)*
   - `~/.local/bin/<bin>`
   - `/opt/homebrew/bin/<bin>` *(macOS Apple Silicon)*
   - `/usr/local/bin/<bin>`
   - `/usr/bin/<bin>`
   - Fallback ke seluruh direktori di `PATH` yang memiliki izin eksekusi (`+x`).

---

### 2. Isi `Environment → Variables` di T3 Code

#### A. Codex

**Menggunakan New API / Gateway OpenAI-compatible:**

| Variable | Contoh Value | Keterangan |
| :--- | :--- | :--- |
| `OPENAI_BASE_URL` | `https://ai-gateway.hyperdata.co.id/v1` | Endpoint API (otomatis ditambah `/v1` jika hanya domain) |
| `OPENAI_API_KEY` | `sk-...` | API key gateway (dapat ditandai sebagai secret) |
| `CODEX_MODEL` | `Hyperdata-DeepSeek-V4.1-Flash` | *(Opsional)* Override default `model` |
| `CODEX_REASONING_EFFORT` | `low` | *(Opsional)* Override default `model_reasoning_effort` |

**Menggunakan Fireworks.ai:**

| Variable | Contoh Value | Keterangan |
| :--- | :--- | :--- |
| `OPENAI_BASE_URL` | `https://api.fireworks.ai/inference/v1` | Otomatis terdeteksi sebagai provider `fireworks` (`wire_api = "responses"`) |
| `FIREWORKS_API_KEY` | `fw_...` | Gunakan API key standar Fireworks (`fw_...`), bukan Fire Pass (`fpk_...`). Bisa juga memakai `OPENAI_API_KEY` |
| `CODEX_MODEL` | `accounts/fireworks/models/deepseek-v3p2` | *(Opsional)* Override default model |

#### B. Claude Code

**Menggunakan New API (Anthropic-compatible):**

| Variable | Contoh Value | Keterangan |
| :--- | :--- | :--- |
| `ANTHROPIC_BASE_URL` | `https://ai-gateway.hyperdata.co.id` | Base URL Anthropic gateway |
| `ANTHROPIC_AUTH_TOKEN` | `sk-...` | Token/API key (dapat juga memakai `ANTHROPIC_API_KEY`) |

**Menggunakan Fireworks.ai (Anthropic-compatible):**

| Variable | Contoh Value | Keterangan |
| :--- | :--- | :--- |
| `ANTHROPIC_BASE_URL` | `https://api.fireworks.ai/inference` | Otomatis terdeteksi sebagai provider `fireworks` |
| `ANTHROPIC_AUTH_TOKEN` | `fw_...` | API key Fireworks (`fw_...`). Bisa juga memakai `ANTHROPIC_API_KEY` atau `FIREWORKS_API_KEY` |

> **Penting untuk Claude Code:** T3 Code menandai sesi Claude Code sebagai terautentikasi berdasarkan konfigurasi CLI/token yang aktif, dan membaca daftar model custom dari `providerInstances.claudeAgent.config.customModels` di `~/.t3/userdata/settings.json`. Wrapper secara otomatis memperbarui field `customModels` tersebut sambil mempertahankan entri manual yang sudah ada.

#### C. OpenCode

**Menggunakan New API / Gateway OpenAI-compatible:**

| Variable | Contoh Value | Keterangan |
| :--- | :--- | :--- |
| `OPENAI_BASE_URL` | `https://ai-gateway.hyperdata.co.id/v1` | Atau `OPENCODE_BASE_URL` (otomatis ditambah `/v1` jika hanya domain) |
| `OPENAI_API_KEY` | `sk-...` | Atau `OPENCODE_API_KEY` |
| `OPENCODE_MODEL` | `new-api/Hyperdata-DeepSeek-V4.1-Flash` | *(Opsional)* Override default `model` |

**Menggunakan Fireworks.ai:**

| Variable | Contoh Value | Keterangan |
| :--- | :--- | :--- |
| `FIREWORKS_API_KEY` | `fw_...` | Mengaktifkan provider bawaan `fireworks-ai` di OpenCode secara otomatis (bisa juga dikombinasikan dengan `OPENAI_BASE_URL=https://api.fireworks.ai/inference/v1`) |
| `OPENCODE_MODEL` | `fireworks-ai/accounts/fireworks/models/deepseek-v4p1-flash` | *(Opsional)* Override default `model` |

> **Catatan untuk OpenCode:** `opencode-t3-wrapper` bekerja sebagai *in-memory config bridge* melalui `OPENCODE_CONFIG_CONTENT`. Konfigurasi yang ada di `~/.config/opencode/opencode.json` (komentar JSONC, `plugins`, `mcp`, provider manual) tetap dipertahankan tanpa ditimpa di disk, kecuali Anda menjalankan `--sync-config` atau mengatur `OPENCODE_T3_WRITE_CONFIG=1`.

---

## Cara Kerja

### Urutan Prioritas Konfigurasi

1. **Environment proses (`os.environ`)** — termasuk variabel & secret terdekripsi yang disuntikkan langsung oleh T3 Code saat menjalankan provider.
2. **T3 Settings (`~/.t3/userdata/settings.json`)** — entri `environment` yang tidak di-redact pada `providerInstances.<id>`.
3. **`~/.t3/service.env`** — file environment global milik T3 Code.
4. **Konfigurasi lokal CLI** — `~/.codex/config.toml` & `~/.codex/auth.json` (Codex), `~/.claude/settings.json` & `settings.local.json` (Claude), atau `~/.config/opencode/opencode.json` (OpenCode).

### Alur Eksekusi

- **`codex-t3-wrapper`**:
  1. Melewati proses sinkronisasi untuk perintah utilitas seperti `--version`, `--help`, `login`, `logout`, `completion`, `doctor`, `update`.
  2. Saat `app-server` dijalankan (atau saat override environment aktif), wrapper memanggil `/models`, menyaring varian suffix ke dalam `variants_by_base`, lalu menulis katalog ke `~/.codex/newapi_models.json` serta metadata ke `~/.codex/.newapi_models_meta.json`.
  3. Menyuntikkan argumen `-c` sebelum meneruskan ke binary asli `codex`:
     - `-c model_provider=...` beserta `-c model_providers.<id>.name`, `.base_url`, `.env_key`, `.wire_api` (ketika ada override env provider).
     - `-c model=...` dan `-c model_reasoning_effort=...` (jika di-set via env).
     - `-c model_catalog_json=...` (hanya jika file katalog ada dan berisi minimal 1 model).
- **`claude-t3-wrapper`**:
  1. Jika `ANTHROPIC_BASE_URL` mengarah ke gateway pihak ketiga (bukan `api.anthropic.com`), wrapper mengambil daftar model dari gateway.
  2. Menyusun entri `customModels` beserta `capabilities.optionDescriptors` (`effort`) sesuai suffix yang terdeteksi.
  3. Menggabungkan entri sinkronisasi dengan entri `customModels` manual di `~/.t3/userdata/settings.json` secara atomik (hanya menulis jika ada perubahan), lalu meneruskan eksekusi ke binary asli `claude`.
- **`opencode-t3-wrapper`**:
  1. Melewati pemrosesan untuk perintah utilitas (`--version`, `--help`, `upgrade`, `update`, `uninstall`, `completions`).
  2. Mendeteksi jenis provider dari `Environment → Variables` (`fireworks`, `newapi` / OpenAI-compatible, atau `anthropic-compatible`) tanpa melakukan HTTP blocking call di Python.
  3. Untuk Fireworks standar, mengekspor `FIREWORKS_API_KEY` agar provider bawaan `fireworks-ai` OpenCode aktif otomatis; untuk New API / gateway kustom, menyusun patch `providers` + `plugins` (`opencode-models-discovery@latest` dan `github:kholifanalfon/opencode-newapi-variants`) lalu menggabungkannya ke `OPENCODE_CONFIG_CONTENT` sebelum memanggil binary asli `opencode` via `os.execv`.

---

## Referensi Environment Variables Lengkap

### Variabel Codex (`codex-t3-wrapper`)

| Variable | Default | Deskripsi |
| :--- | :--- | :--- |
| `OPENAI_BASE_URL` / `CODEX_BASE_URL` / `CODEX_T3_BASE_URL` | dari `config.toml` | Base URL API provider |
| `OPENAI_API_KEY` / `FIREWORKS_API_KEY` / `CODEX_API_KEY` | - | API key sesuai provider |
| `CODEX_PROVIDER` / `CODEX_MODEL_PROVIDER` / `CODEX_T3_PROVIDER` | auto | ID provider di `model_providers.<id>` |
| `CODEX_PROVIDER_NAME` / `CODEX_T3_PROVIDER_NAME` | auto | Nama tampilan provider |
| `CODEX_WIRE_API` / `CODEX_T3_WIRE_API` | `responses` | Protokol API Codex |
| `CODEX_ENV_KEY` / `CODEX_T3_ENV_KEY` | auto | Nama env var yang dibaca Codex untuk API key |
| `CODEX_MODEL` / `CODEX_T3_MODEL` | dari `config.toml` | Default model saat launch |
| `CODEX_REASONING_EFFORT` / `CODEX_T3_REASONING_EFFORT` | `low` | Default reasoning effort |
| `CODEX_MODELS_URL` / `CODEX_T3_MODELS_URL` | auto | URL kustom khusus endpoint daftar model |
| `CODEX_FILTER_MAIN_MODELS` / `CODEX_T3_FILTER_MAIN_MODELS` | `1` | `0` untuk menonaktifkan pengelompokan suffix varian |
| `CODEX_REASONING_BY_SUFFIX` / `CODEX_T3_REASONING_BY_SUFFIX` | `auto` | `auto` \| `strict` \| `off` |
| `FIREWORKS_ACCOUNT` / `CODEX_T3_FIREWORKS_ACCOUNT` | `fireworks` | Account slug untuk discovery model Fireworks |
| `CODEX_T3_INSTANCE_ID` | `codex` | ID `providerInstances` di `settings.json` |
| `CODEX_T3_TTL` | `300` | Durasi cache sync model (detik) |
| `CODEX_T3_TIMEOUT` | `3.0` | Timeout HTTP request (detik) |
| `CODEX_REAL_BIN` | auto | Path eksplisit binary `codex` asli |

### Variabel Claude (`claude-t3-wrapper`)

| Variable | Default | Deskripsi |
| :--- | :--- | :--- |
| `ANTHROPIC_BASE_URL` | - | Base URL gateway Anthropic-compatible |
| `ANTHROPIC_AUTH_TOKEN` / `ANTHROPIC_API_KEY` | - | Token autentikasi utama |
| `FIREWORKS_API_KEY` / `OPENAI_API_KEY` | - | Fallback API key sesuai provider |
| `CLAUDE_T3_PROVIDER` | `auto` | Paksa jenis provider (`auto`, `newapi`, `fireworks`) |
| `CLAUDE_T3_MODELS_URL` | auto | URL kustom khusus endpoint daftar model |
| `CLAUDE_T3_FILTER_MAIN_MODELS` | `1` | `0` untuk menonaktifkan pengelompokan suffix varian |
| `CLAUDE_T3_WITH_EFFORT` | `1` | `0` untuk menonaktifkan opsi `effort` pada `customModels` |
| `CLAUDE_T3_REASONING_BY_SUFFIX` | `auto` | `auto` \| `strict` \| `off` |
| `CLAUDE_T3_HIDE_BUILTIN` | `0` | `1` untuk menyembunyikan model bawaan Anthropic di T3 |
| `CLAUDE_T3_FIREWORKS_ACCOUNT` | `fireworks` | Account slug untuk discovery model Fireworks |
| `CLAUDE_T3_INSTANCE_ID` | `claudeAgent` | ID `providerInstances` di `settings.json` |
| `CLAUDE_T3_TTL` | `300` | Durasi cache sync model (detik) |
| `CLAUDE_T3_TIMEOUT` | `3.0` | Timeout HTTP request (detik) |
| `CLAUDE_REAL_BIN` | auto | Path eksplisit binary `claude` asli |

### Variabel OpenCode (`opencode-t3-wrapper`)

| Variable | Default | Deskripsi |
| :--- | :--- | :--- |
| `OPENCODE_BASE_URL` / `OPENCODE_T3_BASE_URL` / `OPENAI_BASE_URL` | - | Base URL gateway OpenAI-compatible |
| `ANTHROPIC_BASE_URL` | - | Fallback base URL jika memakai gateway Anthropic-compatible |
| `OPENCODE_API_KEY` / `OPENCODE_T3_API_KEY` / `OPENAI_API_KEY` | - | API key gateway |
| `FIREWORKS_API_KEY` | - | API key untuk provider bawaan `fireworks-ai` |
| `OPENCODE_MODEL` / `OPENCODE_T3_MODEL` | - | Default model (`<provider>/<model>`) |
| `OPENCODE_T3_PROVIDER` | `auto` | Paksa jenis provider (`auto`, `fireworks`, `anthropic`, `custom`) |
| `OPENCODE_T3_PROVIDER_ID` | `new-api` | ID key provider di blok `providers` OpenCode |
| `OPENCODE_T3_PROVIDER_NAME` | `New API` | Nama tampilan provider di OpenCode |
| `OPENCODE_T3_PACKAGE` | `@opencode/ai/providers/openai-compatible` | Package provider OpenCode |
| `OPENCODE_T3_DISCOVERY` | `1` | `0` untuk menonaktifkan plugin & config `modelsDiscovery` |
| `OPENCODE_T3_VARIANTS` | `1` | `0` untuk menonaktifkan plugin `opencode-newapi-variants` |
| `OPENCODE_T3_TTL` | `86400` | TTL cache `modelsDiscovery` OpenCode (detik) |
| `OPENCODE_T3_REASONING_FIELD` | `reasoning_content` | Nama field reasoning pada `compatibility` |
| `OPENCODE_T3_REQUIRE_REASONING` | `1` | Nilai `compatibility.requireReasoning` |
| `OPENCODE_T3_WRITE_CONFIG` | `0` | `1` untuk ikut menulis hasil merge ke `opencode.json` |
| `OPENCODE_T3_INSTANCE_ID` | `opencode` | ID `providerInstances` di `settings.json` |
| `OPENCODE_REAL_BIN` | auto | Path eksplisit binary `opencode` asli |

*(Variabel global bersama: `T3CODE_HOME` default `~/.t3`, `CODEX_HOME` default `~/.codex`, `CLAUDE_CONFIG_DIR` default `~/.claude`, `OPENCODE_CONFIG_DIR` / `XDG_CONFIG_HOME` default `~/.config/opencode`.)*

---

## Penggunaan CLI Tambahan

Menjalankan sinkronisasi atau inspeksi config secara manual tanpa membuka T3 Code:

```bash
# Paksa sinkronisasi ulang model Codex (abaikan TTL cache)
./codex-t3-wrapper --sync-models --force

# Paksa sinkronisasi ulang model Claude (dengan TTL custom atau menyembunyikan model bawaan)
./claude-t3-wrapper --sync-models --force
./claude-t3-wrapper --sync-models --force --hide-builtin

# Pratinjau konfigurasi OpenCode yang dihasilkan dari Environment Variables (secret otomatis disensor)
./opencode-t3-wrapper --print-config

# Tulis/merge konfigurasi OpenCode secara permanen ke ~/.config/opencode/opencode.json
./opencode-t3-wrapper --sync-config
```

---

## Ringkasan Benchmark & Strategi Multi-Agent (`Comparation Agent and Model`)

Bagian ini merangkum poin penting dari evaluasi **15 agentic coding harness** (13 parameter) dan **14 model Fireworks AI** (9 parameter) pada spreadsheet [Comparation Agent and Model](https://docs.google.com/spreadsheets/d/1ZDeWw15Hy-nEuvLUANgf9c8bxjUTnAj07IoWhUgpO0M/edit?usp=sharing).

### Poin Penting Utama

1. **OpenCode adalah Daily Driver & Multi-Model Hub #1 (`9.46 / 10`)**:
   - Overhead system prompt ringan (~8k–10k token) dengan cache hit 75%–97%, passthrough `/v1/chat/completions` murni, dukungan LSP, sub-agent, multimodal gambar/video, dan perpindahan model instan di tengah sesi.
2. **Perhatikan Kompatibilitas Protokol Gateway**:
   - **Claude Code (`8.75 / 10`)**: Auto-compaction dan sesi 1M terbaik, tetapi system prompt sangat besar (~31k–60k+ token) dan membutuhkan endpoint Anthropic `/messages`. Wajib dipasangkan dengan model berbiaya cache ultra-murah yang mendukung `/inference` native.
   - **Codex (`8.92 / 10`)**: Mengandalkan endpoint `/v1/responses`. Hindari memasangkannya dengan **MiniMax M3.1 Flash** karena menolak `/v1/responses` (error 400).
   - **Pi (`9.12 / 10`)**: Overhead paling ramping (`<1.894` token) — paling efisien untuk sub-agent paralel, linting, dan scripting otomatis.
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

### Panduan Reasoning Effort per Kategori Tugas

- **`none` / `low`**: Quick edit, linting, unit test (*Tencent Hy4-Flash* / *Nemotron 3.5 Lightning*).
- **`medium`**: Daily driver fitur harian, bug fix, frontend CSS & visual UI (*MiniMax M3.1 Flash* / *GLM-5.3-Flash*).
- **`high` / `max`**: Planning & arsitektur sistem, automated PR CI/CD code review, security audit, dan autonomous Docker sandbox.
- **`max`**: Hard coding & debugging kompleks (*DeepSeek V4.1 Flash* / *MiMo-V2.6-Pro-RL* / *Qwen 3.8 Max*).

---

## Panduan Environment Variables Seluruh Agent (15 Kandidat `1_Performa_Agent`)

Tabel dan catatan berikut merangkum konfigurasi *environment variables* resmi untuk menghubungkan seluruh **15 agent** pada sheet `1_Performa_Agent` ke API gateway kustom (seperti **New API** maupun **Fireworks.ai**).

### Ringkasan Cepat 15 Agent

| Rank | Agent | Skor | Protokol Utama | Environment Variables Kunci | Config / Catatan Penting |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 1 | **OpenCode** | 9.46 | `/chat/completions`, Anthropic | `OPENAI_BASE_URL`, `OPENAI_API_KEY`, `FIREWORKS_API_KEY`, `OPENCODE_CONFIG_CONTENT` | Pakai `opencode-t3-wrapper` atau `~/.config/opencode/opencode.json` |
| 2 | **Muse Code** | 9.18 | `/v1/responses` + `/muse-code/models` | `META_API_KEY`, `XDG_CONFIG_HOME`, `MUSE_AUTH_PATH`, `MUSE_TRANSPORT_TRACE` | Endpoint wajib diset di `~/.config/muse/settings.json` (`endpoint_transport`) |
| 3 | **Pi** | 9.12 | `/chat/completions`, `/responses`, `/messages` | `PI_CODING_AGENT_DIR`, `PI_OFFLINE`, `OPENAI_API_KEY`, `ANTHROPIC_API_KEY`, `DEEPSEEK_API_KEY` | Custom `baseUrl` didefinisikan di `~/.pi/agent/models.json` dengan `"$VAR"` |
| 4 | **Cline CLI** | 9.00 | OpenAI / Anthropic / ACP | `CLINE_API_KEY`, `CLINE_PROVIDER`, `CLINE_MODEL`, `OPENAI_API_KEY`, `ANTHROPIC_API_KEY`, `DEEPSEEK_API_KEY`, `OPENROUTER_API_KEY` | Custom base URL diset via `cline auth -b <url>` atau `OPENAI_BASE_URL` |
| 5 | **Kilo CLI** | 9.00 | `/chat/completions`, Anthropic | `KILO_CONFIG_CONTENT`, `KILO_CONFIG`, `KILO_CONFIG_DIR`, `KILO_AUTH_CONTENT`, `KILO_PROVIDER`, `KILO_API_KEY`, `OPENAI_API_KEY` | Mendukung `{env:VAR_NAME}` di `~/.config/kilo/kilo.jsonc` |
| 6 | **Claude Code** | 8.75 | Anthropic `/v1/messages` | `ANTHROPIC_BASE_URL`, `ANTHROPIC_AUTH_TOKEN`, `ANTHROPIC_API_KEY`, `FIREWORKS_API_KEY` | Pakai `claude-t3-wrapper` |
| 7 | **Codex** | 8.92 | OpenAI `/v1/responses` | `OPENAI_BASE_URL`, `OPENAI_API_KEY`, `FIREWORKS_API_KEY`, `CODEX_MODEL`, `CODEX_REASONING_EFFORT` | Pakai `codex-t3-wrapper` |
| 8 | **Goose** | 8.91 | OpenAI-compatible + MCP | `GOOSE_PROVIDER`, `GOOSE_MODEL`, `OPENAI_HOST`, `OPENAI_BASE_PATH`, `OPENAI_API_KEY` | `OPENAI_HOST` hanya origin/host tanpa `/v1` |
| 9 | **Aider** | 8.92 | LiteLLM (`/chat/completions`) | `OPENAI_API_BASE` (`AIDER_OPENAI_API_BASE`), `OPENAI_API_KEY` (`AIDER_OPENAI_API_KEY`), `AIDER_MODEL`, `AIDER_WEAK_MODEL` | Memakai `OPENAI_API_BASE` (bukan `OPENAI_BASE_URL`), model wajib prefix `openai/` |
| 10 | **Crush** | 8.80 | OpenAI-compatible / `/responses` | `OPENAI_API_ENDPOINT`, `OPENAI_API_KEY`, `ANTHROPIC_API_KEY`, `GEMINI_API_KEY`, `OPENROUTER_API_KEY` | Memakai `OPENAI_API_ENDPOINT` (bukan `OPENAI_BASE_URL`) atau `~/.config/crush/crushrc` |
| 11 | **Hermes Agent** | 8.76 | OpenAI-compatible | `OPENAI_BASE_URL`, `OPENAI_API_KEY`, `OPENROUTER_API_KEY` | Disimpan di shell / `~/.hermes/.env`; key diikat per origin/host |
| 12 | **OpenHands** | 8.72 | LiteLLM (CLI / Docker / SDK) | `LLM_BASE_URL`, `LLM_API_KEY`, `LLM_MODEL` | CLI wajib tambah flag `--override-with-envs`; model prefix `openai/` |
| 13 | **DeerFlow** | 8.62 | LangChain / OpenAI-compatible | `DEER_FLOW_ENV_FILE`, `DEER_FLOW_CONFIG_PATH`, `DEER_FLOW_PROJECT_ROOT`, `DEER_FLOW_HOME`, `OPENAI_API_KEY`, `DEEPSEEK_API_KEY`, `MINIMAX_API_KEY` | Referensi `$VAR` & `base_url` di `config.yaml` + `.env` |
| 14a | **Qwen Code** | 8.66 | OpenAI-compatible | `OPENAI_BASE_URL`, `OPENAI_API_KEY`, `OPENAI_MODEL` (atau `QWEN_MODEL`) | Mendukung `.qwen/.env` atau `~/.qwen/settings.json` |
| 14b | **Gemini CLI** | 8.66 | Gemini API | `GEMINI_API_KEY`, `GOOGLE_GEMINI_BASE_URL`, `GEMINI_MODEL` | `GOOGLE_GEMINI_BASE_URL` tanpa `/v1`, set `selectedType: "gemini-api-key"` |
| 15 | **Native Vendor CLI (`dsh` / `ZCode`)** | 8.70 | Single-vendor (`DeepSeek` / `Z.ai`) | `DEEPSEEK_API_KEY`, `DEEPSEEK_BASE_URL`, `ZAI_API_KEY`, `ZAI_CODING_CN_API_KEY`, `BIGMODEL_API_KEY`, `ZCODE_API_KEY` | Dirancang untuk vendor spesifik; kurang cocok untuk multi-model gateway |

### Detail Konfigurasi per Agent Non-Wrapper

> Untuk **OpenCode**, **Claude Code**, dan **Codex**, gunakan panduan wrapper pada bagian [Cara Setup di T3 Code](#cara-setup-di-t3-code).

1. **Muse Code (`muse`)**:
   - Muse CLI **tidak** membaca `OPENAI_BASE_URL` maupun `OPENAI_API_KEY`.
   - Set API key melalui `META_API_KEY` (atau `muse auth set --provider meta --api-key-stdin`), lalu arahkan endpoint di `~/.config/muse/settings.json`:
     ```json
     {
       "schema_version": 1,
       "model": "glm-5p3-flash",
       "provider": "meta",
       "endpoint_transport": {
         "base_url": "https://your-gateway/v1",
         "auth": "bearer"
       }
     }
     ```
   - Gateway harus mendukung `POST /v1/responses` dan `GET /muse-code/models` pada root host. Variabel diagnostik: `MUSE_TRANSPORT_TRACE=1`, `MUSE_SHELL_DROP_META_API_KEY=1`, `MUSE_AUTH_PATH`, `XDG_CONFIG_HOME`.

2. **Pi (`pi-coding-agent`)**:
   - Pi membaca API key bawaan (`OPENAI_API_KEY`, `ANTHROPIC_API_KEY`, `DEEPSEEK_API_KEY`, `OPENROUTER_API_KEY`, `GEMINI_API_KEY`, `GROQ_API_KEY`, `XAI_API_KEY`, `MISTRAL_API_KEY`, `HF_TOKEN`), plus `PI_CODING_AGENT_DIR` (default `~/.pi/agent`) dan `PI_OFFLINE=1`.
   - Endpoint custom tidak memakai `OPENAI_BASE_URL`, melainkan didefinisikan di `$PI_CODING_AGENT_DIR/models.json` dengan interpolasi `$VAR`:
     ```json
     {
       "providers": {
         "fireworks": {
           "baseUrl": "https://api.fireworks.ai/inference/v1",
           "api": "openai-completions",
           "apiKey": "$FIREWORKS_API_KEY",
           "models": [{ "id": "accounts/fireworks/models/nemotron-lightning-3p5-30b-a3b", "name": "Nemotron 3.5 Lightning" }]
         }
       }
     }
     ```

3. **Cline CLI (`cline`)**:
   - Variabel provider/auth: `CLINE_API_KEY`, `OPENAI_API_KEY`, `ANTHROPIC_API_KEY`, `DEEPSEEK_API_KEY`, `OPENROUTER_API_KEY`, `AI_GATEWAY_API_KEY`, `V0_API_KEY`, serta `AWS_ACCESS_KEY_ID` / `AWS_SECRET_ACCESS_KEY`.
   - Untuk mode ACP (`cline --acp` / T3 Code `acpRegistry_cline`): `CLINE_API_KEY`, `CLINE_PROVIDER`, `CLINE_MODEL`.
   - Untuk custom endpoint: jalankan `cline auth -p openai -k "<key>" -m "<model>" -b "https://your-gateway/v1"`. Variabel direktori/runtime: `CLINE_DIR`, `CLINE_DATA_DIR`, `CLINE_MCP_SETTINGS_PATH`, `CLINE_SANDBOX=1`.

4. **Kilo CLI / Kilo Code (`kilo` / `kilocode`)**:
   - Mendukung injeksi config murni lewat env: `KILO_CONFIG_CONTENT` (JSON inline), `KILO_CONFIG`, `KILO_CONFIG_DIR`, `KILO_AUTH_CONTENT`.
   - Override langsung: `KILO_PROVIDER`, `KILO_API_KEY`, `KILOCODE_MODEL`, `KILO_ORG_ID`, serta `OPENAI_API_KEY` / `ANTHROPIC_API_KEY`.
   - Di `~/.config/kilo/kilo.jsonc` (trusted config), gunakan `{env:VAR_NAME}` untuk menyisipkan API key pada `provider.<id>.options.apiKey` dan `options.baseURL`.

5. **Goose (`goose`)**:
   - Set variabel berikut:
     ```bash
     export GOOSE_PROVIDER="openai"
     export GOOSE_MODEL="accounts/fireworks/models/minimax-m3p1-flash"
     export OPENAI_HOST="https://api.fireworks.ai"
     export OPENAI_BASE_PATH="inference/v1/chat/completions"
     export OPENAI_API_KEY="fw_..."
     ```
   - Penting: `OPENAI_HOST` harus berupa scheme + host saja (**tanpa** `/v1`), sedangkan path lengkapnya diisi di `OPENAI_BASE_PATH` (default `v1/chat/completions`). Variabel tambahan: `GOOSE_PROVIDER__TYPE`, `GOOSE_PROVIDER__HOST`, `GOOSE_PROVIDER__API_KEY`, `GOOSE_TEMPERATURE`, `GOOSE_MAX_TOKENS`, `GOOSE_CONTEXT_LIMIT`.

6. **Aider (`aider`)**:
   - Aider memakai **`OPENAI_API_BASE`** (atau `AIDER_OPENAI_API_BASE`), **bukan** `OPENAI_BASE_URL`, dan model wajib diberi prefix `openai/`:
     ```bash
     export OPENAI_API_BASE="https://api.fireworks.ai/inference/v1"
     export OPENAI_API_KEY="fw_..."
     export AIDER_MODEL="openai/accounts/fireworks/models/deepseek-v4p1-flash-1017"
     ```
   - Variabel lain: `AIDER_OPENAI_API_KEY`, `AIDER_WEAK_MODEL`, `AIDER_EDITOR_MODEL` (juga dapat ditaruh di `~/.env` atau `.env` repo).

7. **Crush (`crush`)**:
   - Untuk override base URL via env, Crush membaca **`OPENAI_API_ENDPOINT`** (bukan `OPENAI_BASE_URL`) bersama `OPENAI_API_KEY` (atau `ANTHROPIC_API_KEY`, `GEMINI_API_KEY`, `OPENROUTER_API_KEY`, `HYPER_API_KEY`).
   - Untuk konfigurasi permanen dengan banyak provider/model, gunakan `~/.config/crush/crushrc` (`provider add <nama> --type openai-compat --base-url "..." --api-key "$OPENAI_API_KEY"`).

8. **Hermes Agent (`hermes`)**:
   - Mendukung `OPENAI_BASE_URL`, `OPENAI_API_KEY`, dan `OPENROUTER_API_KEY` di shell atau `~/.hermes/.env` (untuk Docker `/opt/data/.env`).
   - Penting: Hermes mengikat pengiriman `OPENAI_API_KEY` secara ketat hanya ke host/port/skema yang sama persis dengan `OPENAI_BASE_URL` (untuk `provider: custom` di `~/.hermes/config.yaml`, tentukan `key_env` secara eksplisit).

9. **OpenHands (`openhands`)**:
   - Variabel inti: `LLM_BASE_URL`, `LLM_API_KEY`, `LLM_MODEL` (gunakan prefix `openai/` untuk endpoint OpenAI-compatible):
     ```bash
     export LLM_BASE_URL="https://api.fireworks.ai/inference/v1"
     export LLM_API_KEY="fw_..."
     export LLM_MODEL="openai/accounts/fireworks/models/mimo-v2p6-pro-rl"
     openhands --override-with-envs
     ```
   - Catatan: Di OpenHands CLI, flag `--override-with-envs` **wajib** disertakan agar variabel env dipakai; pada Docker gunakan `-e LLM_BASE_URL=... -e LLM_API_KEY=... -e LLM_MODEL=...`.

10. **DeerFlow (`bytedance/deer-flow`)**:
    - Variabel path & runtime: `DEER_FLOW_ENV_FILE`, `DEER_FLOW_CONFIG_PATH`, `DEER_FLOW_PROJECT_ROOT`, `DEER_FLOW_HOME`, `DEER_FLOW_SKILLS_PATH`, `DEER_FLOW_EXTENSIONS_CONFIG_PATH`.
    - API key (`OPENAI_API_KEY`, `DEEPSEEK_API_KEY`, `MINIMAX_API_KEY`, `ANTHROPIC_API_KEY`, `GEMINI_API_KEY`, `TAVILY_API_KEY`) diletakkan di `.env` lalu direferensikan dengan `$VAR_NAME` bersama `base_url` pada entri model di `config.yaml`.

11. **Qwen Code (`qwen`) & Gemini CLI (`gemini`)**:
    - **Qwen Code**: Gunakan `OPENAI_BASE_URL`, `OPENAI_API_KEY`, dan `OPENAI_MODEL` (atau `QWEN_MODEL`) di shell atau `.qwen/.env` (prioritas: shell > `.qwen/.env` > `~/.qwen/settings.json`).
    - **Gemini CLI**: Gunakan `GEMINI_API_KEY`, `GOOGLE_GEMINI_BASE_URL` (HTTPS origin saja tanpa `/v1`), dan `GEMINI_MODEL` di shell atau `~/.gemini/.env`, serta pastikan `~/.gemini/settings.json` memakai `security.auth.selectedType: "gemini-api-key"` (unset `GOOGLE_API_KEY` / `GOOGLE_GENAI_USE_VERTEXAI` jika tidak memakai Vertex AI).

12. **Native Vendor CLI (`dsh` / `zcode`)**:
    - **`dsh` (`@deepseek-ai/dsh`)**: `DEEPSEEK_API_KEY`, `DEEPSEEK_BASE_URL`, `ZAI_API_KEY`, `ZAI_CODING_CN_API_KEY`, `DSH_HOME` (konfigurasi custom di `~/.dsh/settings.yaml` via `apiKeyEnv`).
    - **`zcode`**: `ZAI_API_KEY`, `BIGMODEL_API_KEY`, `ZCODE_API_KEY`, `ANTHROPIC_API_KEY` (serta `DEEPSEEK_API_KEY` / `DEEPSEEK_BASE_URL` pada varian CLI pihak ketiga).

