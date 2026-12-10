# Panduan Final Konfigurasi RTK (Hybrid `AGENTS.md` + Selective Guard Hook) di T3 Code & Antigravity (macOS)

Dokumentasi ini merangkum konfigurasi teruji untuk mengaktifkan **RTK (Rust Token Killer)** pada **T3 Code** yang menggunakan provider **Google Antigravity (`antigravity-acp`)** di macOS, dengan mengombinasikan **Global Rules (`AGENTS.md` / `GEMINI.md`)** dan **Selective Guard Hook (`rtk-acp-guard.sh`)**.

---

## 1. Arsitektur & Temuan Teknis Utama

1. **Perilaku Server ACP (`antigravity-acp`):**
   - Server ACP milik Antigravity membaca konfigurasi hook dari `<profil>/config/hooks.json` dengan payload JSON berformat `.toolCall.args.CommandLine`.
   - Berbeda dengan `agy` CLI biasa, `antigravity-acp` mengabaikan modifikasi argumen langsung (`overwrite`) dari hook bawaan `rtk hook antigravity`.
2. **Perilaku Global Context (`GEMINI.md`):**
   - `antigravity-acp` di T3 Code membaca file konteks global dari `~/.t3/userdata/providers/antigravity/<hash>/GEMINI.md`.
   - **Penting:** File `GEMINI.md` di dalam folder profil **wajib berupa file reguler (`cp`)**, bukan _symlink_ (`ln -s`), karena _symlink_ diabaikan oleh parser Antigravity.
3. **Subshell Non-Interaktif macOS:**
   - Proses latar belakang T3 Code menjalankan `zsh -c` tanpa memuat `~/.zshrc`. Binary `rtk` dan `jq` wajib di-_symlink_ ke `/usr/local/bin/` agar tidak terjadi error `command not found` (exit code 127).
4. **Strategi Hybrid (Optimal Token & Waktu):**
   - **Lapisan 1 — Global Rules (`GEMINI.md`):** Mendorong model langsung menuliskan awalan `rtk` pada **percobaan pertama (1x jalan)** tanpa penalti waktu pengiriman ulang (+4–6 detik).
   - **Lapisan 2 — Selective Guard (`rtk-acp-guard.sh`):** Menjadi sabuk pengaman `PreToolUse` (`decision: "deny"`) khusus untuk **8 kategori perintah berat**, sekaligus meloloskan perintah ringan (`git status`, `ls`, `git commit`) dan proses server (`bootRun`, `dev`, `start`, `serve`, `watch`).

---

## 2. Tabel Pemetaan Ekosistem Command & Trade-Off

| Ekosistem & Perintah RTK                                                                                                 | Rata-Rata Token Mentah | Rata-Rata Token Setelah RTK | Estimasi Penghematan Token | Estimasi Waktu (Dengan Guard vs Tanpa Guard)                | Perbandingan: `GEMINI.md` (`AGENTS.md`) vs Guard Hook                                                                                                     | Trade-Off: Metode Bawaan RTK (`overwrite`) vs Metode Guard (`deny`)                                                                                                                                            |
| :----------------------------------------------------------------------------------------------------------------------- | :--------------------: | :-------------------------: | :------------------------: | :---------------------------------------------------------- | :-------------------------------------------------------------------------------------------------------------------------------------------------------- | :------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **JVM (Java / Kotlin)**<br>`./gradlew test`, `./gradlew build`, `mvn test`, `mvn compile`                                |    ~4.000 – 20.000+    |        ~400 – 1.800         |       **80% – 90%**        | **Dengan Guard:** ~18–35 dtk<br>**Tanpa Guard:** ~14–30 dtk | **`GEMINI.md`:** 1x jalan saat patuh, berisiko bocor 20k token jika lupa.<br>**Guard:** Wajib dipakai untuk `test`/`build`/`check` _(kecuali `bootRun`)_. | **Bawaan RTK:** Langsung rewrite dalam 1x jalan tanpa _thinking_ ulang (tidak jalan di `antigravity-acp`).<br>**Guard:** Tambah +4–6 dtk saat kena `deny`, tetapi menyelamatkan puluhan ribu token di T3 Code. |
| **Git & GitHub CLI (Berat)**<br>`git diff`, `git log`, `git show`, `gh pr`, `gh run view`                                |    ~1.500 – 8.000+     |        ~450 – 2.200         |       **60% – 80%**        | **Dengan Guard:** ~12–16 dtk<br>**Tanpa Guard:** ~7–10 dtk  | **`GEMINI.md`:** Cepat di awal, rawan terlewat saat konteks panjang.<br>**Guard:** Jaring pengaman mencegah _diff_/log CI besar bocor.                    | **Bawaan RTK:** Transparan 1x jalan pada semua ukuran _diff_.<br>**Guard:** Sebanding untuk _diff_ besar, namun ada penalti +4–6 dtk jika ternyata _diff_ hanya 1–2 baris.                                     |
| **Git Ringan**<br>`git status`, `git add`, `git commit`, `git push`, `git branch`                                        |       ~50 – 250        |          ~30 – 120          |       **40% – 50%**        | **Dengan Guard:** ~14–16 dtk<br>**Tanpa Guard:** ~7–9 dtk   | **`GEMINI.md`:** Terbaik (1x jalan, 0 _overhead_).<br>**Guard:** Tidak disarankan (biaya _round-trip_ > output).                                          | **Bawaan RTK:** Tetap efisien karena 0 _overhead_ turn tambahan.<br>**Guard:** Merugikan karena memperlambat 2x lipat (~7 dtk → ~16 dtk) untuk output yang sangat kecil.                                       |
| **Pencarian Kode & Struktur**<br>`rg`, `grep`, `find`, `tree`                                                            |    ~2.000 – 10.000+    |        ~400 – 1.800         |       **70% – 85%**        | **Dengan Guard:** ~12–16 dtk<br>**Tanpa Guard:** ~7–10 dtk  | **`GEMINI.md`:** Mudah dilupakan saat pencarian beruntun.<br>**Guard:** Sangat efektif menjaga hasil ratusan baris tetap ringkas.                         | **Bawaan RTK:** Mengelompokkan hasil pencarian tanpa jeda _retry_.<br>**Guard:** Jeda +4–6 dtk terbayar lunas saat hasil pencarian ratusan baris di proyek besar.                                              |
| **Baca File / Direktori Ringan**<br>`ls`, `head`, `tail`, `wc`, `cat` _(file kecil)_                                     |       ~80 – 600        |          ~50 – 300          |       **35% – 55%**        | **Dengan Guard:** ~13–16 dtk<br>**Tanpa Guard:** ~7–9 dtk   | **`GEMINI.md`:** Terbaik (instan untuk navigasi file).<br>**Guard:** Tidak disarankan (menghambat eksplorasi cepat).                                      | **Bawaan RTK:** Kompresi langsung tanpa mengganggu ritme eksplorasi.<br>**Guard:** Tidak sepadan karena jeda +4–6 dtk lebih lama daripada membaca file kecil mentah.                                           |
| **JS / TS / Frontend**<br>`npm test`, `pnpm test`, `bun test`, `tsc`, `eslint`, `vitest`, `jest`, `playwright`, `prisma` |    ~2.000 – 12.000+    |        ~300 – 1.500         |       **75% – 88%**        | **Dengan Guard:** ~13–24 dtk<br>**Tanpa Guard:** ~9–18 dtk  | **`GEMINI.md`:** Sering terlewat saat iterasi perbaikan _type error_.<br>**Guard:** Wajib agar error TSC/ESLint tidak membanjiri konteks.                 | **Bawaan RTK:** Memangkas error linter/test secara instan di CLI.<br>**Guard:** Wajib dipakai di T3 Code meski tambah 1 _turn_ saat lupa `rtk`.                                                                |
| **Rust**<br>`cargo test`, `cargo build`, `cargo check`, `cargo clippy`                                                   |    ~2.500 – 14.000+    |        ~300 – 1.400         |       **80% – 90%**        | **Dengan Guard:** ~14–28 dtk<br>**Tanpa Guard:** ~10–22 dtk | **`GEMINI.md`:** Berisiko saat siklus _compile-fix_ berulang.<br>**Guard:** Sangat menguntungkan memangkas warning Clippy.                                | **Bawaan RTK:** Tanpa penalti waktu pada siklus kompilasi cepat.<br>**Guard:** Tambah +4–6 dtk saat kena `deny`, tetapi jauh menghemat token _warning_ kompilator.                                             |
| **Python**<br>`pytest`, `ruff`, `mypy`, `pip list`                                                                       |    ~1.800 – 10.000+    |        ~250 – 1.200         |       **75% – 90%**        | **Dengan Guard:** ~12–20 dtk<br>**Tanpa Guard:** ~8–15 dtk  | **`GEMINI.md`:** Mudah terabaikan saat debugging _traceback_.<br>**Guard:** Menguntungkan hanya menyisakan kegagalan test/linter.                         | **Bawaan RTK:** Langsung menyaring _traceback_ pytest dalam 1x jalan.<br>**Guard:** Sebanding untuk _test suite_ besar agar _traceback_ mentah tidak memenuhi konteks.                                         |
| **Go, .NET & Ruby**<br>`go test`, `go build`, `golangci-lint`, `dotnet test`, `rspec`, `rubocop`                         |    ~2.000 – 12.000+    |        ~300 – 1.400         |       **75% – 88%**        | **Dengan Guard:** ~13–22 dtk<br>**Tanpa Guard:** ~9–17 dtk  | **`GEMINI.md`:** Sering memanggil `go test ./...` mentah.<br>**Guard:** Menguntungkan memadatkan output test & linter.                                    | **Bawaan RTK:** Mem-parsing output test/linter tanpa _extra thinking_.<br>**Guard:** Tetap menguntungkan di T3 Code karena mencegah banjir baris error/JSON test.                                              |
| **Container & Infrastruktur**<br>`docker logs`, `docker ps`, `kubectl logs`, `kubectl describe`, `aws`, `terraform plan` |    ~2.500 – 15.000+    |        ~300 – 1.600         |       **75% – 90%**        | **Dengan Guard:** ~13–20 dtk<br>**Tanpa Guard:** ~8–15 dtk  | **`GEMINI.md`:** Sangat berisiko jika model lupa saat cek log pod.<br>**Guard:** Sangat wajib berkat deduplikasi log berulang.                            | **Bawaan RTK:** Deduplikasi log container secara transparan.<br>**Guard:** Sangat wajib di T3 Code karena log pod/container mentah bisa langsung menghabiskan sisa konteks.                                    |

---

## 3. Langkah Instalasi & Konfigurasi Lengkap

### Tahap 1: Instal Binary & Ekspos ke `/usr/local/bin`

Pastikan `rtk` dan `jq` sudah terpasang (via Homebrew: `brew install rtk jq`), lalu buat symlink global agar subshell non-interaktif T3 Code dapat mengaksesnya:

```bash
sudo ln -sfn "$(which rtk)" /usr/local/bin/rtk
sudo ln -sfn "$(which jq)" /usr/local/bin/jq
```

### Tahap 2: Buat Master Global Rules (`~/.t3/userdata/AGENTS.md`) & Salin ke `GEMINI.md`

Simpan `~/.t3/userdata/AGENTS.md` sebagai satu sumber utama, lalu salin (`cp`, **bukan** symlink) ke profil Antigravity di T3 Code:

```bash
cat << 'EOF' > ~/.t3/userdata/AGENTS.md
# MANDATORY CLI RULE (RTK)
Whenever you run any of these CLI commands via `run_command`, you MUST prefix the command with `rtk` on your FIRST attempt (e.g., `rtk git status`, `rtk git log -n 5`, `rtk rg "foo" src`, `rtk ./gradlew test`):
- JVM: `./gradlew`, `gradle`, `./mvnw`, `mvn`
- Git & GitHub: `git`, `gh`
- Search & Files: `rg`, `grep`, `find`, `tree`, `ls`
- JS/TS: `npm`, `pnpm`, `yarn`, `bun`, `tsc`, `eslint`, `vitest`, `jest`, `playwright`, `prisma`
- Systems & Python: `cargo`, `pytest`, `ruff`, `mypy`, `go`, `golangci-lint`, `dotnet`
- Container & Infra: `docker`, `kubectl`, `aws`, `terraform`

Never run these commands bare without `rtk`.
EOF

for prof in ~/.t3/userdata/providers/antigravity/*; do
  [ -d "$prof" ] || continue
  rm -f "$prof/GEMINI.md"
  cp ~/.t3/userdata/AGENTS.md "$prof/GEMINI.md"
done
```

### Tahap 3: Pasang Selective Guard Hook (`rtk-acp-guard.sh` + `hooks.json`)

Salin file [`rtk-acp-guard.sh`](file:///Users/kholifanalfon/Projects/Tools/T3%20Wrapper/rtk-acp-guard.sh) (yang sudah menggunakan `/usr/local/bin/jq -nc` agar aman dari karakter tanda kutip ganda `"` dan memiliki pesan `reason` ringkas) ke setiap folder konfigurasi profil, lalu buat `hooks.json`:

```bash
for cfg in ~/.t3/userdata/providers/antigravity/*/config; do
  [ -d "$cfg" ] || continue

  cp ./rtk-acp-guard.sh "$cfg/rtk-acp-guard.sh"
  chmod +x "$cfg/rtk-acp-guard.sh"

  cat << EOF > "$cfg/hooks.json"
{
  "rtk_acp": {
    "PreToolUse": [
      {
        "matcher": "run_command",
        "hooks": [
          {
            "type": "command",
            "command": "$cfg/rtk-acp-guard.sh"
          }
        ]
      }
    ]
  }
}
EOF
done

pkill -f antigravity-acp || true
```

### Tahap 4: Izinkan `command(rtk)` di `config.json` (Opsional)

Pastikan aturan izin di `~/.gemini/config/config.json` menggunakan sintaks baru `command(...)` (bukan `unsandboxed(...)`) dan sudah di-_symlink_ ke profil T3 Code:

```bash
for cfg in ~/.t3/userdata/providers/antigravity/*/config; do
  [ -d "$cfg" ] || continue
  [ -f ~/.gemini/config/config.json ] && ln -sfn ~/.gemini/config/config.json "$cfg/config.json"
done
```

---

## 4. Pengujian & Pemeliharaan

- **Tes Validasi JSON Kutipan Ganda:**
  ```bash
  for cfg in ~/.t3/userdata/providers/antigravity/*/config; do
    [ -d "$cfg" ] || continue
    echo '{"toolCall":{"name":"run_command","args":{"CommandLine":"rg -n "RbacController" src"}}}'       | "$cfg/rtk-acp-guard.sh"       | /usr/local/bin/jq .
  done
  ```
- **Cek Penghematan Token RTK:**
  ```bash
  rtk gain --history
  ```
- **Sinkronisasi Ulang Setelah Edit `AGENTS.md`:**
  Setiap kali mengubah isi `~/.t3/userdata/AGENTS.md`, jalankan kembali:
  ```bash
  for prof in ~/.t3/userdata/providers/antigravity/*; do
    [ -d "$prof" ] || continue
    rm -f "$prof/GEMINI.md"
    cp ~/.t3/userdata/AGENTS.md "$prof/GEMINI.md"
  done
  ```

