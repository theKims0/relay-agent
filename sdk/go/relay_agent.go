package relay

/*
============================================================
  RELAY AGENT — Go
  Dukung: Gin, Echo, Fiber, atau project Go apapun
============================================================

Install dependency:
  go get github.com/gorilla/websocket

Konfigurasi via environment variable:
  RELAY_SERVER_URL=ws://relay-server.com
  RELAY_PROJECT_ID=uuid-project-anda
  RELAY_TARGET_URL=http://localhost:8080

Cara penggunaan:

  // Di main.go Anda, sebelum router.Run()
  go relay.Start()

  // Atau dengan konfigurasi manual:
  agent := relay.New(relay.Config{
      ServerURL: "ws://relay-server.com",
      ProjectID: "uuid-xxx",
      TargetURL: "http://localhost:8080",
  })
  go agent.Start()
============================================================
*/

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

// ── Config & Types ────────────────────────────────────────────────────────

type Config struct {
	ServerURL string // contoh: ws://relay-server.com
	ProjectID string // UUID project dari dashboard
	TargetURL string // contoh: http://localhost:8080
}

type relayRequest struct {
	MessageID string `json:"messageId"`
	Method    string `json:"method"`
	Path      string `json:"path"`
	Headers   string `json:"headers"` // JSON string
	Body      string `json:"body"`
}

type relayResponse struct {
	MessageID  string `json:"messageId"`
	StatusCode int    `json:"statusCode"`
	Headers    string `json:"headers"` // JSON string
	Body       string `json:"body"`
}

// ── Agent ─────────────────────────────────────────────────────────────────

type Agent struct {
	config Config
	client *http.Client
}

// New membuat instance Agent baru dengan konfigurasi yang diberikan.
func New(cfg Config) *Agent {
	return &Agent{
		config: cfg,
		client: &http.Client{Timeout: 29 * time.Second},
	}
}

// Start menjalankan agent dengan membaca konfigurasi dari environment variable.
// Panggil dengan: go relay.Start()
func Start() {
	agent := New(Config{
		ServerURL: getEnv("RELAY_SERVER_URL", "ws://localhost:8081"),
		ProjectID: getEnv("RELAY_PROJECT_ID", ""),
		TargetURL: getEnv("RELAY_TARGET_URL", "http://localhost:8080"),
	})
	if agent.config.ProjectID == "" {
		log.Fatal("[RelayAgent] ❌ RELAY_PROJECT_ID wajib diisi!")
	}
	agent.Start()
}

// Start menjalankan agent dengan auto-reconnect (blocking).
func (a *Agent) Start() {
	for {
		if err := a.connect(); err != nil {
			log.Printf("[RelayAgent] ⚠️ Koneksi error: %v — reconnect dalam 5s\n", err)
		}
		time.Sleep(5 * time.Second)
	}
}

// ── Koneksi WebSocket ─────────────────────────────────────────────────────

func (a *Agent) connect() error {
	wsURL := a.config.ServerURL + "/ws/agent?projectId=" + a.config.ProjectID
	// Ganti http/https → ws/wss jika perlu
	wsURL = strings.ReplaceAll(wsURL, "http://", "ws://")
	wsURL = strings.ReplaceAll(wsURL, "https://", "wss://")

	log.Printf("[RelayAgent] Menghubungkan ke %s\n", wsURL)

	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		return err
	}
	defer conn.Close()

	log.Printf("[RelayAgent] ✅ Terhubung — projectId: %s\n", a.config.ProjectID)

	for {
		_, msgBytes, err := conn.ReadMessage()
		if err != nil {
			return err // trigger reconnect
		}

		// Proses request di goroutine terpisah agar tidak blocking
		go a.handleRequest(conn, msgBytes)
	}
}

// ── Handle Request ────────────────────────────────────────────────────────

func (a *Agent) handleRequest(conn *websocket.Conn, msgBytes []byte) {
	var req relayRequest
	if err := json.Unmarshal(msgBytes, &req); err != nil {
		log.Printf("[RelayAgent] Gagal parse request: %v\n", err)
		return
	}

	log.Printf("[RelayAgent] → Forward: %s %s\n", req.Method, req.Path)

	resp := a.forwardToLocal(req)

	respBytes, err := json.Marshal(resp)
	if err != nil {
		log.Printf("[RelayAgent] Gagal serialize response: %v\n", err)
		return
	}

	if err := conn.WriteMessage(websocket.TextMessage, respBytes); err != nil {
		log.Printf("[RelayAgent] Gagal kirim response: %v\n", err)
		return
	}

	log.Printf("[RelayAgent] ← Response: %d untuk %s\n", resp.StatusCode, req.Path)
}

// ── HTTP Forward ke service lokal ─────────────────────────────────────────

func (a *Agent) forwardToLocal(req relayRequest) relayResponse {
	url := a.config.TargetURL + req.Path

	var bodyReader io.Reader
	if req.Body != "" {
		bodyReader = strings.NewReader(req.Body)
	} else {
		bodyReader = bytes.NewReader([]byte{})
	}

	httpReq, err := http.NewRequest(req.Method, url, bodyReader)
	if err != nil {
		return errorResponse(req.MessageID, 500, "Gagal membuat HTTP request: "+err.Error())
	}

	// Set headers dari JSON string
	var headers map[string]string
	if err := json.Unmarshal([]byte(req.Headers), &headers); err == nil {
		for k, v := range headers {
			lk := strings.ToLower(k)
			if lk != "host" && lk != "content-length" && lk != "transfer-encoding" {
				httpReq.Header.Set(k, v)
			}
		}
	}

	resp, err := a.client.Do(httpReq)
	if err != nil {
		return errorResponse(req.MessageID, 502, "Tidak dapat terhubung ke target service: "+err.Error())
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(resp.Body)

	return relayResponse{
		MessageID:  req.MessageID,
		StatusCode: resp.StatusCode,
		Headers:    "{}",
		Body:       string(bodyBytes),
	}
}

// ── Helpers ───────────────────────────────────────────────────────────────

func errorResponse(messageID string, status int, msg string) relayResponse {
	body, _ := json.Marshal(map[string]string{"error": msg})
	return relayResponse{
		MessageID:  messageID,
		StatusCode: status,
		Headers:    "{}",
		Body:       string(body),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
