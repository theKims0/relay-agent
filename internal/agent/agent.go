package agent

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// ── Config & Types ──────────────────────────────────────────────────────────

// Config berisi konfigurasi relay agent.
type Config struct {
	// ProjectID adalah UUID project dari dashboard Relay.
	ProjectID string
	// ServerURL adalah WebSocket URL relay server, contoh: ws://relay-server.com
	ServerURL string
	// TargetURL adalah URL base service lokal yang akan di-forward, contoh: http://localhost:8080
	TargetURL string
}

type relayRequest struct {
	MessageID string `json:"messageId"`
	Method    string `json:"method"`
	Path      string `json:"path"`
	Headers   string `json:"headers"`
	Body      string `json:"body"`
}

type relayResponse struct {
	MessageID  string `json:"messageId"`
	StatusCode int    `json:"statusCode"`
	Headers    string `json:"headers"`
	Body       string `json:"body"`
}

// ── Agent ───────────────────────────────────────────────────────────────────

// Agent adalah relay agent yang menghubungkan Relay Server ke service lokal.
type Agent struct {
	config Config
	client *http.Client
	mu     sync.Mutex // proteksi WriteMessage agar tidak concurrent
}

// New membuat instance Agent baru.
func New(cfg Config) *Agent {
	return &Agent{
		config: cfg,
		client: &http.Client{Timeout: 29 * time.Second},
	}
}

// Start menjalankan agent dengan auto-reconnect (blocking).
// Cocok untuk dijalankan sebagai goroutine: go agent.Start()
func (a *Agent) Start() {
	for {
		if err := a.connect(); err != nil {
			log.Printf("[RelayAgent] ⚠️  Koneksi terputus: %v — reconnect dalam 5s\n", err)
		}
		time.Sleep(5 * time.Second)
	}
}

// ── WebSocket Connection ─────────────────────────────────────────────────────

func (a *Agent) connect() error {
	wsURL := a.config.ServerURL + "/ws/agent?projectId=" + a.config.ProjectID

	log.Printf("[RelayAgent] 🔌 Menghubungkan ke %s\n", wsURL)

	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		return err
	}
	defer conn.Close()

	log.Printf("[RelayAgent] ✅ Terhubung ke Relay Server\n")

	for {
		_, msgBytes, err := conn.ReadMessage()
		if err != nil {
			return err // disconnect → trigger reconnect di Start()
		}

		// Setiap request diproses di goroutine terpisah agar concurrent
		go a.handleRequest(conn, msgBytes)
	}
}

// ── Request Handler ─────────────────────────────────────────────────────────

func (a *Agent) handleRequest(conn *websocket.Conn, msgBytes []byte) {
	var req relayRequest
	if err := json.Unmarshal(msgBytes, &req); err != nil {
		log.Printf("[RelayAgent] ❌ Gagal parse request: %v\n", err)
		return
	}

	log.Printf("[RelayAgent] → %s %s\n", req.Method, req.Path)

	resp := a.forwardToLocal(req)

	respBytes, err := json.Marshal(resp)
	if err != nil {
		log.Printf("[RelayAgent] ❌ Gagal serialize response: %v\n", err)
		return
	}

	// Lock agar tidak ada dua goroutine yang write ke conn secara bersamaan
	a.mu.Lock()
	err = conn.WriteMessage(websocket.TextMessage, respBytes)
	a.mu.Unlock()

	if err != nil {
		log.Printf("[RelayAgent] ❌ Gagal kirim response: %v\n", err)
		return
	}

	log.Printf("[RelayAgent] ← %d %s\n", resp.StatusCode, req.Path)
}

// ── HTTP Forward ─────────────────────────────────────────────────────────────

func (a *Agent) forwardToLocal(req relayRequest) relayResponse {
	url := a.config.TargetURL + req.Path

	// Body
	var bodyReader io.Reader
	if req.Body != "" {
		bodyReader = strings.NewReader(req.Body)
	} else {
		bodyReader = bytes.NewReader([]byte{})
	}

	httpReq, err := http.NewRequest(req.Method, url, bodyReader)
	if err != nil {
		return errResp(req.MessageID, 500, "Gagal membuat HTTP request: "+err.Error())
	}

	// Forward headers (kecuali header internal)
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
		return errResp(req.MessageID, 502, "Target service tidak dapat dijangkau: "+err.Error())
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

// ── Helper ───────────────────────────────────────────────────────────────────

func errResp(messageID string, status int, msg string) relayResponse {
	body, _ := json.Marshal(map[string]string{"error": msg})
	return relayResponse{
		MessageID:  messageID,
		StatusCode: status,
		Headers:    "{}",
		Body:       string(body),
	}
}
