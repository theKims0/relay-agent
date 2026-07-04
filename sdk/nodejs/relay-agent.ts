/**
 * ============================================================
 *   RELAY AGENT — Node.js / TypeScript
 *   Dukung: Express, Fastify, NestJS, atau project Node.js apapun
 * ============================================================
 *
 * Install dependency:
 *   npm install ws axios
 *   # atau: yarn add ws axios
 *
 * Konfigurasi via environment variable:
 *   RELAY_SERVER_URL=ws://relay-server.com
 *   RELAY_PROJECT_ID=uuid-project-anda
 *   RELAY_TARGET_URL=http://localhost:3000
 *
 * Jalankan bersamaan dengan aplikasi Anda:
 *   node relay-agent.js
 *   # atau import ke index.ts:
 *   import './relay-agent';
 * ============================================================
 */

import WebSocket from 'ws';
import axios, { AxiosRequestConfig } from 'axios';

// ── Konfigurasi ───────────────────────────────────────────────────────────
const SERVER_URL   = process.env.RELAY_SERVER_URL   ?? 'ws://localhost:8081';
const PROJECT_ID   = process.env.RELAY_PROJECT_ID   ?? '';
const TARGET_URL   = process.env.RELAY_TARGET_URL   ?? 'http://localhost:3000';
const RECONNECT_MS = 5000;
const TIMEOUT_MS   = 29_000;

if (!PROJECT_ID) {
  console.error('[RelayAgent] ❌ RELAY_PROJECT_ID wajib diisi!');
  process.exit(1);
}

// ── Types ─────────────────────────────────────────────────────────────────
interface RelayRequest {
  messageId : string;
  method    : string;
  path      : string;
  headers   : string; // JSON string
  body      : string;
}

interface RelayResponse {
  messageId  : string;
  statusCode : number;
  headers    : string; // JSON string
  body       : string;
}

// ── Core Agent ────────────────────────────────────────────────────────────
class RelayAgent {
  private ws: WebSocket | null = null;
  private reconnectTimer: NodeJS.Timeout | null = null;

  start(): void {
    this.connect();
  }

  private connect(): void {
    const wsUrl = `${SERVER_URL}/ws/agent?projectId=${PROJECT_ID}`;
    console.log(`[RelayAgent] Menghubungkan ke ${wsUrl}`);

    this.ws = new WebSocket(wsUrl);

    this.ws.on('open', () => {
      console.log(`[RelayAgent] ✅ Terhubung — projectId: ${PROJECT_ID}`);
      if (this.reconnectTimer) clearTimeout(this.reconnectTimer);
    });

    this.ws.on('message', async (data: WebSocket.RawData) => {
      try {
        const req: RelayRequest = JSON.parse(data.toString());
        console.log(`[RelayAgent] → Forward: ${req.method} ${req.path}`);

        const response = await this.forwardToLocal(req);
        this.sendResponse(response);

        console.log(`[RelayAgent] ← Response: ${response.statusCode} untuk ${req.path}`);
      } catch (err: any) {
        console.error(`[RelayAgent] Error memproses request: ${err.message}`);
      }
    });

    this.ws.on('close', (code, reason) => {
      console.warn(`[RelayAgent] ⚠️ Koneksi terputus (${code}: ${reason}) — reconnect dalam ${RECONNECT_MS / 1000}s`);
      this.scheduleReconnect();
    });

    this.ws.on('error', (err) => {
      console.error(`[RelayAgent] WebSocket error: ${err.message}`);
    });
  }

  private async forwardToLocal(req: RelayRequest): Promise<RelayResponse> {
    let parsedHeaders: Record<string, string> = {};
    try {
      parsedHeaders = JSON.parse(req.headers ?? '{}');
    } catch { /* abaikan jika headers tidak valid */ }

    // Hapus header yang tidak perlu diteruskan
    delete parsedHeaders['host'];
    delete parsedHeaders['content-length'];
    delete parsedHeaders['transfer-encoding'];

    const config: AxiosRequestConfig = {
      method : req.method,
      url    : `${TARGET_URL}${req.path}`,
      headers: parsedHeaders,
      data   : req.body || undefined,
      timeout: TIMEOUT_MS,
      // Jangan throw error untuk HTTP 4xx/5xx agar bisa diteruskan ke caller
      validateStatus: () => true,
    };

    const res = await axios(config);

    return {
      messageId : req.messageId,
      statusCode: res.status,
      headers   : '{}',
      body      : typeof res.data === 'string' ? res.data : JSON.stringify(res.data),
    };
  }

  private sendResponse(response: RelayResponse): void {
    if (this.ws?.readyState === WebSocket.OPEN) {
      this.ws.send(JSON.stringify(response));
    }
  }

  private scheduleReconnect(): void {
    this.reconnectTimer = setTimeout(() => this.connect(), RECONNECT_MS);
  }
}

// ── Jalankan Agent ────────────────────────────────────────────────────────
const agent = new RelayAgent();
agent.start();

export default agent;
