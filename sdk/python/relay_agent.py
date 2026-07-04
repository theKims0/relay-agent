"""
============================================================
  RELAY AGENT — Python
  Dukung: Django, FastAPI, Flask, atau script Python biasa
============================================================

Install dependency:
  pip install websocket-client requests

Konfigurasi via environment variable:
  RELAY_SERVER_URL=ws://relay-server.com
  RELAY_PROJECT_ID=uuid-project-anda
  RELAY_TARGET_URL=http://localhost:8000

Cara penggunaan:

  # Opsi 1: Jalankan sebagai script terpisah
  python relay_agent.py

  # Opsi 2: Jalankan sebagai thread di dalam aplikasi Anda
  # (contoh: di manage.py Django atau main.py FastAPI)
  from relay_agent import start_relay_agent
  start_relay_agent()  # non-blocking, berjalan di background thread
============================================================
"""

import json
import os
import threading
import time
import logging
import requests
import websocket

# ── Konfigurasi ───────────────────────────────────────────────────────────
SERVER_URL   = os.getenv("RELAY_SERVER_URL",  "ws://localhost:8081")
PROJECT_ID   = os.getenv("RELAY_PROJECT_ID",  "")
TARGET_URL   = os.getenv("RELAY_TARGET_URL",  "http://localhost:8000")
RECONNECT_SEC = 5
TIMEOUT_SEC   = 29

logging.basicConfig(
    level=logging.INFO,
    format="[RelayAgent] %(asctime)s %(levelname)s: %(message)s",
    datefmt="%H:%M:%S"
)
log = logging.getLogger("relay-agent")

if not PROJECT_ID:
    raise ValueError("[RelayAgent] ❌ RELAY_PROJECT_ID wajib diisi!")


# ── HTTP Forward ke service lokal ─────────────────────────────────────────
def forward_to_local(req: dict) -> dict:
    method  = req.get("method", "GET").upper()
    path    = req.get("path", "/")
    body    = req.get("body", "")
    message_id = req.get("messageId", "")

    try:
        raw_headers = json.loads(req.get("headers", "{}"))
    except Exception:
        raw_headers = {}

    # Hapus header yang tidak perlu diteruskan
    headers = {
        k: v for k, v in raw_headers.items()
        if k.lower() not in ("host", "content-length", "transfer-encoding")
    }

    url = f"{TARGET_URL}{path}"
    log.info(f"→ Forward: {method} {url}")

    try:
        resp = requests.request(
            method=method,
            url=url,
            headers=headers,
            data=body.encode("utf-8") if body else None,
            timeout=TIMEOUT_SEC,
            allow_redirects=True,
        )
        log.info(f"← Response: {resp.status_code} untuk {path}")
        return {
            "messageId":  message_id,
            "statusCode": resp.status_code,
            "headers":    "{}",
            "body":       resp.text,
        }
    except requests.exceptions.Timeout:
        log.error(f"Timeout saat forward ke {url}")
        return error_response(message_id, 504, "Target service timeout")
    except requests.exceptions.ConnectionError:
        log.error(f"Tidak dapat terhubung ke target service: {url}")
        return error_response(message_id, 503, "Target service tidak dapat dijangkau")
    except Exception as e:
        log.error(f"Error saat forward: {e}")
        return error_response(message_id, 500, str(e))


def error_response(message_id: str, status: int, message: str) -> dict:
    return {
        "messageId":  message_id,
        "statusCode": status,
        "headers":    "{}",
        "body":       json.dumps({"error": message}),
    }


# ── WebSocket Agent ───────────────────────────────────────────────────────
class RelayAgent:
    def __init__(self):
        self.ws = None
        self._stop = False

    def on_open(self, ws):
        log.info(f"✅ Terhubung ke Relay Server — projectId: {PROJECT_ID}")

    def on_message(self, ws, message: str):
        try:
            req = json.loads(message)
            response = forward_to_local(req)
            ws.send(json.dumps(response))
        except Exception as e:
            log.error(f"Error memproses request: {e}")

    def on_error(self, ws, error):
        log.error(f"WebSocket error: {error}")

    def on_close(self, ws, close_status_code, close_msg):
        if not self._stop:
            log.warning(f"⚠️ Koneksi terputus ({close_status_code}: {close_msg}) — reconnect dalam {RECONNECT_SEC}s")
            time.sleep(RECONNECT_SEC)
            self.connect()

    def connect(self):
        ws_url = f"{SERVER_URL}/ws/agent?projectId={PROJECT_ID}"
        log.info(f"Menghubungkan ke {ws_url}")
        self.ws = websocket.WebSocketApp(
            ws_url,
            on_open=self.on_open,
            on_message=self.on_message,
            on_error=self.on_error,
            on_close=self.on_close,
        )
        self.ws.run_forever(reconnect=0)  # reconnect dihandle manual di on_close

    def stop(self):
        self._stop = True
        if self.ws:
            self.ws.close()


# ── Entry point ───────────────────────────────────────────────────────────
def start_relay_agent(daemon: bool = True):
    """
    Jalankan relay agent di background thread.
    Panggil fungsi ini dari aplikasi Anda (Django, FastAPI, dll).

    Args:
        daemon: Jika True (default), thread akan mati otomatis saat aplikasi utama berhenti.
    """
    agent = RelayAgent()
    thread = threading.Thread(target=agent.connect, daemon=daemon, name="relay-agent")
    thread.start()
    log.info("Relay Agent berjalan di background thread.")
    return agent


if __name__ == "__main__":
    # Jalankan langsung sebagai script (blocking)
    agent = RelayAgent()
    agent.connect()
