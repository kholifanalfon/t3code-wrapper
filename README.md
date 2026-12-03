# T3 Wrapper (`codex-t3-wrapper` & `claude-t3-wrapper`)

Kumpulan wrapper CLI lintas-platform (Linux, macOS, dan Windows) berbasis Python standard library (tanpa dependency eksternal) untuk menghubungkan **Codex CLI** dan **Claude Code CLI** di **T3 Code** dengan gateway/provider API kustom seperti **New API** dan **Fireworks.ai**.

## Fitur Utama

- **Konfigurasi langsung dari T3 Code (`Environment → Variables`)**: Cukup isi variabel environment di pengaturan provider T3 Code tanpa perlu mengedit `~/.codex/config.toml` atau `~/.t3/service.env` secara manual.
- **Auto-Sync Daftar Model**: Otomatis mengambil daftar model dari endpoint `/v1/models` (OpenAI-compatible / New API) maupun endpoint serverless berpaginasi Fireworks (`/v1/accounts/<account>/models` dengan fallback `/inference/v1/models`).
- **Deteksi Reasoning Otomatis dari Suffix Nama Model**: Mengelompokkan varian model bersuffix (`-none`, `-minimal`, `-low`, `-medium`, `-high`, `-xhigh`, `-max`, `-ultra`) menjadi satu entri model utama, lalu menampilkan pilihan level reasoning di UI T3 **hanya** sesuai suffix yang benar-benar tersedia.
  - Jika gateway memakai pola suffix (contoh: New API) dan suatu model tidak memiliki varian suffix sama sekali, model tersebut otomatis tampil tanpa opsi reasoning.
  - Jika provider tidak memakai pola suffix sama sekali (contoh: Fireworks.ai), mode `auto` otomatis tetap menyediakan opsi reasoning standar.
- **Cache TTL + File Locking**: Menyimpan metadata sinkronisasi dengan TTL default `300` detik dan `fcntl.flock` agar startup paralel tetap cepat, sekaligus langsung me-refresh cache jika `base_url`, provider, atau konfigurasi berubah.
- **Dukungan Lintas OS**: Tersedia skrip executable POSIX (`codex-t3-wrapper`, `claude-t3-wrapper`) dan polyglot batch Windows (`.cmd`).

---

## Struktur File

| File | Platform | Fungsi |
| :--- | :--- | :--- |
| `codex-t3-wrapper` | Linux / macOS | Wrapper untuk binary `codex` (sinkronisasi `~/.codex/newapi_models.json` & injeksi flag `-c`) |
| `codex-t3-wrapper.cmd` | Windows | Wrapper polyglot `.cmd` untuk `codex.exe` / `codex.cmd` |
| `claude-t3-wrapper` | Linux / macOS | Wrapper untuk binary `claude` (sinkronisasi `customModels` ke `~/.t3/userdata/settings.json`) |
| `claude-t3-wrapper.cmd` | Windows | Wrapper polyglot `.cmd` untuk `claude.exe` / `claude.cmd` |

---

## Prasyarat

- **Python 3.10+** terpasang (`python3` di Linux/macOS, atau `python` / `py -3` di Windows).
- **Codex CLI** (`codex`) dan/atau **Claude Code CLI** (`claude`) sudah terpasang dan dapat dieksekusi.
- **T3 Code** sudah terpasang.

---

## Cara Setup di T3 Code

### 1. Pasang Binary Wrapper

Salin atau arahkan path wrapper di pengaturan **Binary path** pada provider terkait di T3 Code.

**Linux / macOS:**

```bash
chmod +x codex-t3-wrapper claude-t3-wrapper
mkdir -p ~/.local/bin
cp codex-t3-wrapper ~/.local/bin/codex-t3-wrapper
cp claude-t3-wrapper ~/.local/bin/claude-t3-wrapper
```

Lalu di T3 Code **Settings → Providers**:
- **Codex → Binary path**: `/home/<user>/.local/bin/codex-t3-wrapper`
- **Claude → Binary path**: `/home/<user>/.local/bin/claude-t3-wrapper`

**Windows:**

Salin `codex-t3-wrapper.cmd` dan `claude-t3-wrapper.cmd` ke folder pilihan Anda (misalnya `C:\Users\<user>\.local\bin\`), lalu arahkan di T3 Code **Settings → Providers**:
- **Codex → Binary path**: `C:\Users\<user>\.local\bin\codex-t3-wrapper.cmd`
- **Claude → Binary path**: `C:\Users\<user>\.local\bin\claude-t3-wrapper.cmd`

#### Deteksi Binary Asli Otomatis per OS

> **Penting:** Jangan menimpa binary asli `codex` atau `claude` dengan file wrapper. Wrapper memiliki pengaman anti-loop (otomatis melewati dirinya sendiri dan nama file berawalan `codex-t3-wrapper` / `claude-t3-wrapper`) serta mencari binary asli sesuai OS dengan urutan berikut:

1. **Override Manual (`CODEX_REAL_BIN` / `CLAUDE_REAL_BIN`)** — Jika variabel ini diisi path file yang valid di `Environment → Variables`, wrapper langsung memakainya (berguna untuk lokasi instalasi custom atau portabel di luar `PATH`).
2. **Windows (`os.name == "nt"`)**:
   - `%USERPROFILE%\.local\bin\codex.exe` / `claude.exe`
   - `%LOCALAPPDATA%\Programs\codex\codex.exe` / `%LOCALAPPDATA%\Programs\claude\claude.exe`
   - `%APPDATA%\npm\codex.cmd` / `claude.cmd`
   - Fallback ke `PATH` (`codex.exe`, `codex.cmd`, `codex` atau `claude.exe`, `claude.cmd`, `claude`).
3. **Linux & macOS (POSIX)**:
   - `~/.local/bin/codex` / `claude`
   - `/opt/homebrew/bin/codex` / `claude` *(macOS Apple Silicon)*
   - `/usr/local/bin/codex` / `claude`
   - `/usr/bin/codex` / `claude`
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

---

## Cara Kerja

### Urutan Prioritas Konfigurasi

1. **Environment proses (`os.environ`)** — termasuk variabel & secret terdekripsi yang disuntikkan langsung oleh T3 Code saat menjalankan provider.
2. **T3 Settings (`~/.t3/userdata/settings.json`)** — entri `environment` yang tidak di-redact pada `providerInstances.<id>`.
3. **`~/.t3/service.env`** — file environment global milik T3 Code.
4. **Konfigurasi lokal CLI** — `~/.codex/config.toml` & `~/.codex/auth.json` (untuk Codex) atau `~/.claude/settings.json` & `settings.local.json` (untuk Claude).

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

*(Variabel global bersama: `T3CODE_HOME` default `~/.t3`, `CODEX_HOME` default `~/.codex`, `CLAUDE_CONFIG_DIR` default `~/.claude`.)*

---

## Penggunaan CLI Tambahan

Menjalankan sinkronisasi model secara manual tanpa membuka T3 Code:

```bash
# Paksa sinkronisasi ulang model Codex (abaikan TTL cache)
./codex-t3-wrapper --sync-models --force

# Paksa sinkronisasi ulang model Claude (dengan TTL custom atau menyembunyikan model bawaan)
./claude-t3-wrapper --sync-models --force
./claude-t3-wrapper --sync-models --force --hide-builtin
```
