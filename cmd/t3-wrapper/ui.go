package main

import (
	"context"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/t3-wrapper/t3-wrapper/internal/common"
)

//go:embed assets/index.html
var uiAssets embed.FS

type uiStatePayload struct {
	DoctorReport
	SingleBinaryPath string `json:"single_binary_path"`
}

func generateCSRFToken() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("t3-%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}

func isLoopbackOrigin(origin string) bool {
	if origin == "" {
		return true
	}
	lower := strings.ToLower(origin)
	return strings.HasPrefix(lower, "http://127.0.0.1:") ||
		strings.HasPrefix(lower, "http://localhost:") ||
		lower == "http://127.0.0.1" ||
		lower == "http://localhost"
}

func newUIHandler(csrfToken string, shutdownFn func()) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		raw, err := uiAssets.ReadFile("assets/index.html")
		if err != nil {
			http.Error(w, "failed to load UI", http.StatusInternalServerError)
			return
		}
		rendered := strings.ReplaceAll(string(raw), "__T3_CSRF_TOKEN__", csrfToken)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write([]byte(rendered))
	})

	mux.HandleFunc("/api/state", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		report := collectDoctorReport("")
		payload := uiStatePayload{
			DoctorReport:     report,
			SingleBinaryPath: filepath.Join(report.InstallDir, binaryFileName("t3-wrapper")),
		}
		writeJSONResponse(w, http.StatusOK, payload)
	})

	requirePostCSRF := func(w http.ResponseWriter, r *http.Request) bool {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return false
		}
		if !isLoopbackOrigin(r.Header.Get("Origin")) {
			http.Error(w, "forbidden origin", http.StatusForbidden)
			return false
		}
		if r.Header.Get("X-T3-CSRF") != csrfToken {
			http.Error(w, "invalid CSRF token", http.StatusForbidden)
			return false
		}
		return true
	}

	mux.HandleFunc("/api/install", func(w http.ResponseWriter, r *http.Request) {
		if !requirePostCSRF(w, r) {
			return
		}
		var body struct {
			Dir            string `json:"dir"`
			SingleOnly     bool   `json:"singleOnly"`
			Agents         string `json:"agents"`
			ApplyT3        bool   `json:"applyT3"`
			SingleBinaryT3 bool   `json:"singleBinaryT3"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		if strings.TrimSpace(body.Agents) == "" {
			body.Agents = "all"
		}
		res, err := performInstall(InstallOptions{
			Dir:            body.Dir,
			SingleOnly:     body.SingleOnly,
			AgentsCSV:      body.Agents,
			ApplyT3:        body.ApplyT3,
			SingleBinaryT3: body.SingleBinaryT3,
		})
		if err != nil {
			writeJSONResponse(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		report := collectDoctorReport(res.InstallDir)
		writeJSONResponse(w, http.StatusOK, map[string]any{
			"ok":      true,
			"install": res,
			"state": uiStatePayload{
				DoctorReport:     report,
				SingleBinaryPath: filepath.Join(report.InstallDir, binaryFileName("t3-wrapper")),
			},
		})
	})

	mux.HandleFunc("/api/apply-t3", func(w http.ResponseWriter, r *http.Request) {
		if !requirePostCSRF(w, r) {
			return
		}
		var body struct {
			Dir           string `json:"dir"`
			Agents        string `json:"agents"`
			SingleBinary  bool   `json:"singleBinary"`
			CreateMissing bool   `json:"createMissing"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		installDir := strings.TrimSpace(body.Dir)
		if installDir == "" {
			installDir = resolveActiveInstallDir()
		}
		selected, err := resolveSelectedAgents(body.Agents)
		if err != nil {
			writeJSONResponse(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		applyRes, err := applyWrappersToT3Settings(installDir, selected, body.SingleBinary, body.CreateMissing)
		if err != nil {
			writeJSONResponse(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		report := collectDoctorReport(installDir)
		writeJSONResponse(w, http.StatusOK, map[string]any{
			"ok":    true,
			"apply": applyRes,
			"state": uiStatePayload{
				DoctorReport:     report,
				SingleBinaryPath: filepath.Join(report.InstallDir, binaryFileName("t3-wrapper")),
			},
		})
	})

	mux.HandleFunc("/api/shutdown", func(w http.ResponseWriter, r *http.Request) {
		if !requirePostCSRF(w, r) {
			return
		}
		writeJSONResponse(w, http.StatusOK, map[string]any{"ok": true})
		go func() {
			time.Sleep(150 * time.Millisecond)
			shutdownFn()
		}()
	})

	return mux
}

func writeJSONResponse(w http.ResponseWriter, status int, payload any) {
	rendered, err := common.MarshalJSONPretty(payload)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(rendered))
}

func openBrowserURL(targetURL string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", targetURL)
	case "windows":
		cmd = exec.Command("cmd.exe", "/c", "start", "", targetURL)
	default:
		cmd = exec.Command("xdg-open", targetURL)
	}
	_ = cmd.Start()
}

func cmdUI(args []string) int {
	var port int
	var noOpen bool
	fs := flag.NewFlagSet("ui", flag.ContinueOnError)
	fs.IntVar(&port, "port", 0, "TCP port on 127.0.0.1 (0 = ephemeral)")
	fs.BoolVar(&noOpen, "no-open", false, "Do not automatically open the browser")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	addr := fmt.Sprintf("127.0.0.1:%d", port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to listen on %s: %v\n", addr, err)
		return 1
	}

	actualURL := "http://" + ln.Addr().String()
	csrfToken := generateCSRFToken()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var srv *http.Server
	srv = &http.Server{
		Handler: newUIHandler(csrfToken, stop),
	}

	go func() {
		<-ctx.Done()
		shutCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutCtx)
	}()

	fmt.Printf("t3-wrapper UI listening on %s\n", actualURL)
	fmt.Println("Press Ctrl+C or click Shutdown in the browser to stop.")
	if !noOpen {
		openBrowserURL(actualURL)
	}

	if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
		fmt.Fprintf(os.Stderr, "UI server error: %v\n", err)
		return 1
	}
	return 0
}
