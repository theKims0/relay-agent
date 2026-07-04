package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/theKims0/relay-agent/internal/agent"
)

const version = "1.0.0"
const configFile = "relay.json"

const banner = `
  ____      _
 |  _ \ ___| | __ _ _   _
 | |_) / _ \ |/ _` + "`" + ` | | | |
 |  _ <  __/ | (_| | |_| |
 |_| \_\___|_|\__,_|\__, |
  Agent              |___/  v%s

`

// configData menyimpan konfigurasi yang dibaca dari file relay.json
type configData struct {
	ProjectID string `json:"projectId"`
	ServerURL string `json:"serverUrl"`
	TargetURL string `json:"targetUrl"`
}

func main() {
	// ── CLI Flags ──────────────────────────────────────────────────────────
	var (
		projectID = flag.String("projectId", "", "UUID project dari dashboard Relay")
		serverURL = flag.String("serverUrl", "", "URL Relay Server, contoh: ws://relay-server.com")
		targetURL = flag.String("targetUrl", "", "URL service lokal, contoh: http://localhost:8080")
		showVer   = flag.Bool("version", false, "Tampilkan versi relay-agent")
		reset     = flag.Bool("reset", false, "Reset konfigurasi — hapus relay.json dan mulai wizard ulang")
	)

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, banner, version)
		fmt.Fprintln(os.Stderr, "USAGE:")
		fmt.Fprintln(os.Stderr, "  relay-agent [flags]")
		fmt.Fprintln(os.Stderr, "  relay-agent            ← baca dari relay.json (atau jalankan wizard)")
		fmt.Fprintln(os.Stderr, "\nFLAGS:")
		flag.PrintDefaults()
		fmt.Fprintln(os.Stderr, "\nENVIRONMENT VARIABLES (prioritas lebih tinggi dari relay.json):")
		fmt.Fprintln(os.Stderr, "  RELAY_PROJECT_ID, RELAY_SERVER_URL, RELAY_TARGET_URL")
	}

	flag.Parse()
	fmt.Printf(banner, version)

	if *showVer {
		fmt.Printf("relay-agent v%s\n", version)
		os.Exit(0)
	}

	// ── Reset config ───────────────────────────────────────────────────────
	if *reset {
		os.Remove(configFile)
		fmt.Println("✅ Konfigurasi direset. Menjalankan wizard...\n")
	}

	// ── Resolusi konfigurasi (prioritas: flag > env > file > wizard) ───────
	cfg := resolveConfig(*projectID, *serverURL, *targetURL)

	// ── Normalize URL ──────────────────────────────────────────────────────
	cfg.ServerURL = strings.ReplaceAll(cfg.ServerURL, "https://", "wss://")
	cfg.ServerURL = strings.ReplaceAll(cfg.ServerURL, "http://", "ws://")

	// ── Tampilkan konfigurasi aktif ────────────────────────────────────────
	fmt.Println("─────────────────────────────────────────────────")
	fmt.Printf("  Project ID  : %s\n", cfg.ProjectID)
	fmt.Printf("  Server URL  : %s\n", cfg.ServerURL)
	fmt.Printf("  Target URL  : %s\n", cfg.TargetURL)
	fmt.Println("─────────────────────────────────────────────────")
	fmt.Println()

	// ── Start agent ────────────────────────────────────────────────────────
	a := agent.New(agent.Config{
		ProjectID: cfg.ProjectID,
		ServerURL: cfg.ServerURL,
		TargetURL: cfg.TargetURL,
	})
	a.Start() // blocking
}

// resolveConfig menentukan konfigurasi dengan urutan prioritas:
// 1. CLI flags (--projectId, --serverUrl, --targetUrl)
// 2. Environment variables (RELAY_PROJECT_ID, RELAY_SERVER_URL, RELAY_TARGET_URL)
// 3. File relay.json (dibaca otomatis)
// 4. Interactive wizard (jika semua sumber di atas kosong)
func resolveConfig(flagProjectID, flagServerURL, flagTargetURL string) configData {

	// Gabungkan: flag > env
	cfg := configData{
		ProjectID: firstNonEmpty(flagProjectID, os.Getenv("RELAY_PROJECT_ID")),
		ServerURL: firstNonEmpty(flagServerURL, os.Getenv("RELAY_SERVER_URL")),
		TargetURL: firstNonEmpty(flagTargetURL, os.Getenv("RELAY_TARGET_URL")),
	}

	// Kalau semua sudah terisi dari flag/env → langsung pakai
	if cfg.ProjectID != "" && cfg.ServerURL != "" && cfg.TargetURL != "" {
		return cfg
	}

	// Coba baca dari file relay.json
	fileCfg, err := readConfigFile()
	if err == nil {
		// Isi field yang kosong dengan nilai dari file
		if cfg.ProjectID == "" {
			cfg.ProjectID = fileCfg.ProjectID
		}
		if cfg.ServerURL == "" {
			cfg.ServerURL = fileCfg.ServerURL
		}
		if cfg.TargetURL == "" {
			cfg.TargetURL = fileCfg.TargetURL
		}
	}

	// Kalau masih ada yang kosong → jalankan wizard
	if cfg.ProjectID == "" || cfg.ServerURL == "" || cfg.TargetURL == "" {
		cfg = runWizard(cfg)
	}

	return cfg
}

// readConfigFile membaca konfigurasi dari file relay.json
func readConfigFile() (configData, error) {
	data, err := os.ReadFile(configFile)
	if err != nil {
		return configData{}, err
	}
	var cfg configData
	if err := json.Unmarshal(data, &cfg); err != nil {
		return configData{}, err
	}
	return cfg, nil
}

// saveConfigFile menyimpan konfigurasi ke file relay.json
func saveConfigFile(cfg configData) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(configFile, data, 0600)
}

// runWizard menjalankan setup interaktif dan menyimpan hasilnya ke relay.json
func runWizard(existing configData) configData {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("╔══════════════════════════════════════════════════╗")
	fmt.Println("║          Relay Agent — First Time Setup          ║")
	fmt.Println("╚══════════════════════════════════════════════════╝")
	fmt.Println()
	fmt.Println("  Konfigurasi ini akan disimpan ke relay.json")
	fmt.Println("  Jalankan ulang dengan --reset untuk mengubah.")
	fmt.Println()

	cfg := existing

	if cfg.ProjectID == "" {
		cfg.ProjectID = prompt(reader, "  Project ID  (dari dashboard Relay): ")
	}
	if cfg.ServerURL == "" {
		cfg.ServerURL = promptWithDefault(reader, "  Server URL  (contoh: ws://relay.example.com): ", "ws://localhost:8081")
	}
	if cfg.TargetURL == "" {
		cfg.TargetURL = promptWithDefault(reader, "  Target URL  (service lokal Anda): ", "http://localhost:8080")
	}

	fmt.Println()

	// Validasi
	if cfg.ProjectID == "" || cfg.ServerURL == "" || cfg.TargetURL == "" {
		fmt.Fprintln(os.Stderr, "❌ Project ID, Server URL, dan Target URL wajib diisi.")
		os.Exit(1)
	}

	// Simpan ke file
	if err := saveConfigFile(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "⚠️  Gagal menyimpan relay.json: %v\n", err)
	} else {
		fmt.Printf("  ✅ Konfigurasi disimpan ke %s\n", configFile)
	}
	fmt.Println()

	return cfg
}

// ── Helpers ──────────────────────────────────────────────────────────────────

func prompt(reader *bufio.Reader, label string) string {
	for {
		fmt.Print(label)
		val, _ := reader.ReadString('\n')
		val = strings.TrimSpace(val)
		if val != "" {
			return val
		}
		fmt.Println("  ⚠️  Tidak boleh kosong, coba lagi.")
	}
}

func promptWithDefault(reader *bufio.Reader, label, defaultVal string) string {
	fmt.Printf("%s [%s]: ", label, defaultVal)
	val, _ := reader.ReadString('\n')
	val = strings.TrimSpace(val)
	if val == "" {
		return defaultVal
	}
	return val
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
