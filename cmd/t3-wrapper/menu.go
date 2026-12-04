package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"

	"github.com/t3-wrapper/t3-wrapper/internal/common"
)

type menuKeyKind int

const (
	keyNone menuKeyKind = iota
	keyUp
	keyDown
	keyEnter
	keyQuit
	keyDigit
)

type menuEvent struct {
	Kind  menuKeyKind
	Digit int
}

type menuItem struct {
	ID          string
	Title       string
	Description string
	Checked     bool
	Action      func() int
}

const (
	ansiReset   = "\033[0m"
	ansiBold    = "\033[1m"
	ansiDim     = "\033[2m"
	ansiGreen   = "\033[32m"
	ansiBrightG = "\033[1;32m"
	ansiCyan    = "\033[36m"
	ansiClear   = "\033[H\033[2J"
	ansiHideCur = "\033[?25l"
	ansiShowCur = "\033[?25h"
)

func parseANSISequence(seq []byte) menuEvent {
	if len(seq) == 0 {
		return menuEvent{Kind: keyNone}
	}
	b := seq[0]
	switch b {
	case 0x03, 'q', 'Q':
		return menuEvent{Kind: keyQuit}
	case '\r', '\n':
		return menuEvent{Kind: keyEnter}
	case 'k', 'K':
		return menuEvent{Kind: keyUp}
	case 'j', 'J':
		return menuEvent{Kind: keyDown}
	case 0x1b:
		if len(seq) == 1 {
			return menuEvent{Kind: keyQuit}
		}
		if len(seq) >= 3 && (seq[1] == '[' || seq[1] == 'O') {
			switch seq[2] {
			case 'A':
				return menuEvent{Kind: keyUp}
			case 'B':
				return menuEvent{Kind: keyDown}
			}
		}
		return menuEvent{Kind: keyNone}
	}
	if b >= '1' && b <= '9' {
		return menuEvent{Kind: keyDigit, Digit: int(b - '0')}
	}
	return menuEvent{Kind: keyNone}
}

func moveCursor(cur, delta, total int) int {
	if total <= 0 {
		return 0
	}
	next := (cur + delta) % total
	if next < 0 {
		next += total
	}
	return next
}

func buildMenuItems() ([]menuItem, DoctorReport, bool) {
	report := collectDoctorReport("")
	wrappersCount := 0
	t3Applied := false
	for _, a := range report.Agents {
		if a.WrapperInstalled {
			wrappersCount++
		}
		if a.T3BinaryPath != "" && strings.Contains(a.T3BinaryPath, "t3-wrapper") {
			t3Applied = true
		}
	}
	allWrappersReady := len(report.Agents) > 0 && wrappersCount == len(report.Agents)

	items := []menuItem{
		{
			ID:          "install-apply",
			Title:       "Install & Apply ke T3 Code",
			Description: "Pasang 17 wrapper + daftar PATH + update settings.json",
			Checked:     allWrappersReady && t3Applied,
			Action: func() int {
				return cmdInstall([]string{"--apply-t3"})
			},
		},
		{
			ID:          "install",
			Title:       "Install Wrapper saja",
			Description: "Pasang 17 wrapper + daftar PATH (tanpa ubah settings.json)",
			Checked:     allWrappersReady,
			Action: func() int {
				return cmdInstall(nil)
			},
		},
		{
			ID:          "ui",
			Title:       "Buka Web UI",
			Description: "Jalankan dashboard lokal untuk 1-click copy path & setup",
			Action: func() int {
				return cmdUI(nil)
			},
		},
		{
			ID:          "doctor",
			Title:       "Doctor (Cek Status)",
			Description: "Diagnosa PATH, T3 settings, service.env, dan 17 CLI agent",
			Action: func() int {
				return cmdDoctor(nil)
			},
		},
		{
			ID:          "paths",
			Title:       "Paths (Lihat Path Wrapper)",
			Description: "Tampilkan seluruh path wrapper & lokasi CLI asli",
			Action: func() int {
				return cmdPaths(nil)
			},
		},
		{
			ID:          "help",
			Title:       "Help (Panduan CLI)",
			Description: "Tampilkan daftar lengkap argumen command line",
			Action: func() int {
				printUsage()
				return 0
			},
		},
		{
			ID:          "exit",
			Title:       "Keluar",
			Description: "Tutup menu t3-wrapper",
			Action:      nil,
		},
	}
	return items, report, allWrappersReady
}

func renderMenuScreen(w io.Writer, items []menuItem, report DoctorReport, selected int, useColor bool) {
	pathStatus := "belum di PATH"
	if report.InstallDirInPath {
		pathStatus = "aktif di PATH"
	}
	t3Status := "belum ditemukan"
	if report.T3SettingsExists {
		t3Status = "terdeteksi"
	}

	var b strings.Builder
	if useColor {
		b.WriteString(ansiClear)
		b.WriteString(ansiBold)
		b.WriteString(fmt.Sprintf("Pilih aksi t3-wrapper (%s · %s/%s):", Version, runtime.GOOS, runtime.GOARCH))
		b.WriteString(ansiReset + "\n")
		b.WriteString(ansiDim)
		b.WriteString(fmt.Sprintf("Install dir: %s (%s) · T3 settings: %s", report.InstallDir, pathStatus, t3Status))
		b.WriteString(ansiReset + "\n\n")
	} else {
		b.WriteString(fmt.Sprintf("Pilih aksi t3-wrapper (%s · %s/%s):\n", Version, runtime.GOOS, runtime.GOARCH))
		b.WriteString(fmt.Sprintf("Install dir: %s (%s) · T3 settings: %s\n\n", report.InstallDir, pathStatus, t3Status))
	}

	for i, item := range items {
		num := i + 1
		check := ""
		if item.Checked {
			check = " ✓"
		}
		if i == selected {
			if useColor {
				b.WriteString(fmt.Sprintf("%s❯ %d. %s%s%s  %s— %s%s\n",
					ansiBrightG, num, item.Title, check, ansiReset, ansiDim, item.Description, ansiReset))
			} else {
				b.WriteString(fmt.Sprintf("> %d. %s%s  — %s\n", num, item.Title, check, item.Description))
			}
		} else {
			if useColor {
				checkCol := ""
				if item.Checked {
					checkCol = " " + ansiGreen + "✓" + ansiReset
				}
				b.WriteString(fmt.Sprintf("  %d. %s%s  %s— %s%s\n",
					num, item.Title, checkCol, ansiDim, item.Description, ansiReset))
			} else {
				b.WriteString(fmt.Sprintf("  %d. %s%s  — %s\n", num, item.Title, check, item.Description))
			}
		}
	}

	b.WriteString("\n")
	hint := fmt.Sprintf("↑/↓ atau j/k navigasi · 1-%d pilih cepat · Enter jalankan · q/Esc keluar", len(items))
	if useColor {
		b.WriteString(ansiDim + hint + ansiReset + "\n")
	} else {
		b.WriteString(hint + "\n")
	}
	_, _ = io.WriteString(w, b.String())
}

func runInteractiveEntry(args []string) int {
	if !isInteractiveTerminal() {
		launched, err := maybeLaunchInTerminal(args)
		if launched {
			return 0
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "Catatan: tidak dapat membuka terminal otomatis (%v).\n\n", err)
		}
		printUsage()
		return 0
	}
	return runInteractiveMenu()
}

func runInteractiveMenu() int {
	restoreVT := enableConsoleVT()
	defer restoreVT()

	input, hasRaw := openMenuInput()
	if hasRaw {
		defer input.Close()
	}

	selected := 0
	for {
		items, report, _ := buildMenuItems()
		if selected >= len(items) {
			selected = 0
		}

		if hasRaw {
			input.Resume()
		}
		chosenIdx, quit := selectMenuItem(input, hasRaw, items, report, &selected)
		if quit || chosenIdx < 0 || chosenIdx >= len(items) {
			fmt.Println()
			return 0
		}
		chosen := items[chosenIdx]
		if chosen.Action == nil {
			fmt.Println()
			return 0
		}

		if hasRaw {
			input.Suspend()
		}
		fmt.Print(ansiClear)
		fmt.Printf("%s▶ %s%s\n", ansiCyan, chosen.Title, ansiReset)
		fmt.Println(strings.Repeat("─", 64))
		exitCode := chosen.Action()
		fmt.Println(strings.Repeat("─", 64))
		if exitCode != 0 {
			fmt.Printf("Selesai dengan exit code %d.\n", exitCode)
		}

		if hasRaw {
			input.Resume()
		}
		if shouldQuitAfterPause(input, hasRaw) {
			return 0
		}
	}
}

func selectMenuItem(input *menuInput, hasRaw bool, items []menuItem, report DoctorReport, selected *int) (int, bool) {
	if !hasRaw || input == nil {
		return selectMenuLineFallback(items, report, *selected)
	}

	fmt.Print(ansiHideCur)
	defer fmt.Print(ansiShowCur)

	for {
		renderMenuScreen(os.Stdout, items, report, *selected, true)
		ev, err := input.ReadEvent()
		if err != nil {
			return -1, true
		}
		switch ev.Kind {
		case keyUp:
			*selected = moveCursor(*selected, -1, len(items))
		case keyDown:
			*selected = moveCursor(*selected, +1, len(items))
		case keyEnter:
			return *selected, false
		case keyQuit:
			return -1, true
		case keyDigit:
			if ev.Digit >= 1 && ev.Digit <= len(items) {
				*selected = ev.Digit - 1
				return *selected, false
			}
		}
	}
}

func selectMenuLineFallback(items []menuItem, report DoctorReport, selected int) (int, bool) {
	renderMenuScreen(os.Stdout, items, report, selected, false)
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Printf("Pilih nomor [1-%d, q=keluar]: ", len(items))
		line, err := reader.ReadString('\n')
		if err != nil && len(line) == 0 {
			return -1, true
		}
		trimmed := strings.TrimSpace(strings.ToLower(line))
		if trimmed == "q" || trimmed == "quit" || trimmed == "exit" {
			return -1, true
		}
		if trimmed == "" {
			return selected, false
		}
		var n int
		if _, scanErr := fmt.Sscanf(trimmed, "%d", &n); scanErr == nil && n >= 1 && n <= len(items) {
			return n - 1, false
		}
		fmt.Printf("Pilihan %q tidak valid. Masukkan angka 1-%d atau 'q'.\n", trimmed, len(items))
	}
}

func shouldQuitAfterPause(input *menuInput, hasRaw bool) bool {
	fmt.Printf("\n%sTekan Enter untuk kembali ke menu (atau 'q' untuk keluar)...%s ", ansiDim, ansiReset)
	if !hasRaw || input == nil {
		reader := bufio.NewReader(os.Stdin)
		line, err := reader.ReadString('\n')
		if err != nil && len(line) == 0 {
			return true
		}
		trimmed := strings.TrimSpace(strings.ToLower(line))
		return trimmed == "q" || trimmed == "quit" || trimmed == "exit"
	}

	for {
		ev, err := input.ReadEvent()
		if err != nil {
			return true
		}
		switch ev.Kind {
		case keyEnter:
			return false
		case keyQuit:
			return true
		default:
			if ev.Kind == keyDigit {
				return false
			}
		}
	}
}

// Keep common package referenced cleanly if DoctorReport helpers change.
var _ = common.ResolveT3Home
