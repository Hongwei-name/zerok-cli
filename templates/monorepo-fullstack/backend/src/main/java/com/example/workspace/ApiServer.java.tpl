package com.example.workspace;

import com.sun.net.httpserver.HttpExchange;
import com.sun.net.httpserver.HttpServer;
import java.io.IOException;
import java.io.OutputStream;
import java.net.InetSocketAddress;
import java.nio.charset.StandardCharsets;

public final class ApiServer {
    private static final int DEFAULT_PORT = 8080;
    private static final String PROJECT_NAME = "{{ .ProjectName }}";
    private static final String HEALTH_PATH = "/api/health";
    private static final String ALLOWED_METHOD = "GET";

    private ApiServer() {
    }

    public static void main(String[] args) throws IOException {
        int port = resolvePort();
        HttpServer server = HttpServer.create(new InetSocketAddress("127.0.0.1", port), 0);
        server.createContext(HEALTH_PATH, ApiServer::handleHealth);
        server.start();
        System.out.printf("Backend listening on http://127.0.0.1:%d%n", port);
    }

    private static void handleHealth(HttpExchange exchange) throws IOException {
        try {
            if (!ALLOWED_METHOD.equalsIgnoreCase(exchange.getRequestMethod())) {
                exchange.getResponseHeaders().set("Allow", ALLOWED_METHOD);
                sendJson(exchange, 405, "{\"error\":\"method not allowed\"}");
                return;
            }
            String payload = "{\"status\":\"ok\",\"project\":\"" + escapeJson(PROJECT_NAME) + "\"}";
            sendJson(exchange, 200, payload);
        } finally {
            exchange.close();
        }
    }

    private static void sendJson(HttpExchange exchange, int statusCode, String payload) throws IOException {
        byte[] body = payload.getBytes(StandardCharsets.UTF_8);
        exchange.getResponseHeaders().set("Content-Type", "application/json; charset=utf-8");
        exchange.getResponseHeaders().set("Cache-Control", "no-store");
        exchange.sendResponseHeaders(statusCode, body.length);
        try (OutputStream responseBody = exchange.getResponseBody()) {
            responseBody.write(body);
        }
    }

    private static int resolvePort() {
        String configuredPort = System.getenv().getOrDefault("BACKEND_PORT", Integer.toString(DEFAULT_PORT));
        try {
            int port = Integer.parseInt(configuredPort);
            if (port < 1 || port > 65535) {
                throw new IllegalArgumentException("BACKEND_PORT 必须在 1 到 65535 之间");
            }
            return port;
        } catch (NumberFormatException exception) {
            throw new IllegalArgumentException("BACKEND_PORT 必须是整数", exception);
        }
    }

    private static String escapeJson(String value) {
        StringBuilder escaped = new StringBuilder(value.length());
        for (int index = 0; index < value.length(); index++) {
            char character = value.charAt(index);
            switch (character) {
                case '\\':
                    escaped.append("\\\\");
                    break;
                case '"':
                    escaped.append("\\\"");
                    break;
                case '\n':
                    escaped.append("\\n");
                    break;
                case '\r':
                    escaped.append("\\r");
                    break;
                case '\t':
                    escaped.append("\\t");
                    break;
                default:
                    appendJsonCharacter(escaped, character);
                    break;
            }
        }
        return escaped.toString();
    }

    private static void appendJsonCharacter(StringBuilder escaped, char character) {
        if (character < 0x20) {
            escaped.append(String.format("\\u%04x", (int) character));
            return;
        }
        escaped.append(character);
    }
}
