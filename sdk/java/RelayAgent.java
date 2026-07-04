package com.yourapp.relay; // Ganti dengan package Anda

import com.fasterxml.jackson.databind.ObjectMapper;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.boot.context.event.ApplicationReadyEvent;
import org.springframework.context.event.EventListener;
import org.springframework.stereotype.Component;
import org.springframework.web.socket.*;
import org.springframework.web.socket.client.standard.StandardWebSocketClient;
import org.springframework.web.socket.handler.TextWebSocketHandler;

import java.net.URI;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import java.time.Duration;
import java.util.Map;
import java.util.concurrent.Executors;
import java.util.concurrent.ScheduledExecutorService;
import java.util.concurrent.TimeUnit;
import java.util.logging.Logger;

/**
 * ============================================================
 *   RELAY AGENT — Java/Spring Boot
 *   Tempel file ini ke project Spring Boot Anda.
 * ============================================================
 *
 * Tambahkan ke application.properties:
 *   relay.server-url=ws://relay-server.com
 *   relay.project-id=uuid-project-anda
 *   relay.target-url=http://localhost:8080   # port service lokal Anda
 *
 * Tambahkan dependency ke pom.xml (jika belum ada):
 *   spring-boot-starter-websocket
 * ============================================================
 */
@Component
public class RelayAgent extends TextWebSocketHandler {

    private static final Logger log = Logger.getLogger(RelayAgent.class.getName());
    private static final int RECONNECT_DELAY_SECONDS = 5;
    private static final int HTTP_TIMEOUT_SECONDS = 29;

    @Value("${relay.server-url}")
    private String serverUrl;

    @Value("${relay.project-id}")
    private String projectId;

    @Value("${relay.target-url}")
    private String targetUrl;

    private final ObjectMapper objectMapper = new ObjectMapper();
    private final HttpClient httpClient = HttpClient.newBuilder()
            .connectTimeout(Duration.ofSeconds(10))
            .build();
    private final ScheduledExecutorService scheduler = Executors.newSingleThreadScheduledExecutor();

    private WebSocketSession session;

    // ── Connect saat aplikasi siap ──────────────────────────────────────
    @EventListener(ApplicationReadyEvent.class)
    public void connect() {
        String wsUrl = serverUrl + "/ws/agent?projectId=" + projectId;
        log.info("[RelayAgent] Menghubungkan ke " + wsUrl);
        try {
            new StandardWebSocketClient().execute(this, new WebSocketHttpHeaders(), URI.create(wsUrl));
        } catch (Exception e) {
            log.warning("[RelayAgent] Gagal connect: " + e.getMessage() + " — retry dalam " + RECONNECT_DELAY_SECONDS + "s");
            scheduleReconnect();
        }
    }

    // ── Lifecycle WebSocket ─────────────────────────────────────────────
    @Override
    public void afterConnectionEstablished(WebSocketSession session) {
        this.session = session;
        log.info("[RelayAgent] ✅ Terhubung ke Relay Server — projectId: " + projectId);
    }

    @Override
    public void afterConnectionClosed(WebSocketSession session, CloseStatus status) {
        log.warning("[RelayAgent] ⚠️ Koneksi terputus: " + status + " — reconnect dalam " + RECONNECT_DELAY_SECONDS + "s");
        scheduleReconnect();
    }

    @Override
    public void handleTransportError(WebSocketSession session, Throwable exception) {
        log.warning("[RelayAgent] Transport error: " + exception.getMessage());
    }

    // ── Terima request dari server & forward ke service lokal ───────────
    @Override
    protected void handleTextMessage(WebSocketSession session, TextMessage message) {
        try {
            Map<?, ?> req = objectMapper.readValue(message.getPayload(), Map.class);
            String messageId = (String) req.get("messageId");
            String method    = (String) req.get("method");
            String path      = (String) req.get("path");
            String body      = (String) req.getOrDefault("body", "");
            String headersJson = (String) req.getOrDefault("headers", "{}");

            log.info("[RelayAgent] → Forward: " + method + " " + path);

            // Forward ke service lokal
            HttpResponse<String> localResponse = forwardToLocal(method, path, headersJson, body);

            // Kirim response kembali ke server
            Map<String, Object> response = Map.of(
                    "messageId",  messageId,
                    "statusCode", localResponse.statusCode(),
                    "headers",    "{}",
                    "body",       localResponse.body() != null ? localResponse.body() : ""
            );
            String responseJson = objectMapper.writeValueAsString(response);

            synchronized (session) {
                session.sendMessage(new TextMessage(responseJson));
            }
            log.info("[RelayAgent] ← Response: " + localResponse.statusCode() + " untuk " + path);

        } catch (Exception e) {
            log.severe("[RelayAgent] Error saat memproses request: " + e.getMessage());
            sendErrorResponse(session, e.getMessage());
        }
    }

    // ── HTTP forward ke service lokal ───────────────────────────────────
    private HttpResponse<String> forwardToLocal(String method, String path,
                                                 String headersJson, String body) throws Exception {
        String url = targetUrl + path;
        HttpRequest.Builder builder = HttpRequest.newBuilder()
                .uri(URI.create(url))
                .timeout(Duration.ofSeconds(HTTP_TIMEOUT_SECONDS));

        // Set method dan body
        HttpRequest.BodyPublisher bodyPublisher = (body == null || body.isBlank())
                ? HttpRequest.BodyPublishers.noBody()
                : HttpRequest.BodyPublishers.ofString(body);

        builder.method(method, bodyPublisher);

        // Set headers dari JSON
        try {
            Map<?, ?> headers = objectMapper.readValue(headersJson, Map.class);
            headers.forEach((k, v) -> {
                String key = k.toString().toLowerCase();
                // Hindari header yang tidak boleh di-set manual
                if (!key.equals("host") && !key.equals("content-length") &&
                        !key.equals("transfer-encoding")) {
                    builder.header(k.toString(), v.toString());
                }
            });
        } catch (Exception ignored) { }

        return httpClient.send(builder.build(), HttpResponse.BodyHandlers.ofString());
    }

    // ── Helpers ─────────────────────────────────────────────────────────
    private void scheduleReconnect() {
        scheduler.schedule(this::connect, RECONNECT_DELAY_SECONDS, TimeUnit.SECONDS);
    }

    private void sendErrorResponse(WebSocketSession session, String errorMessage) {
        try {
            Map<String, Object> errorResp = Map.of(
                    "messageId",  "unknown",
                    "statusCode", 500,
                    "headers",    "{}",
                    "body",       "{\"error\":\"AGENT_ERROR\",\"message\":\"" + errorMessage + "\"}"
            );
            synchronized (session) {
                session.sendMessage(new TextMessage(objectMapper.writeValueAsString(errorResp)));
            }
        } catch (Exception ignored) { }
    }
}
