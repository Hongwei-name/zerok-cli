import { createServer } from "node:http";
import { readFile } from "node:fs/promises";
import { extname, resolve, sep } from "node:path";
import { fileURLToPath } from "node:url";

const DEFAULT_PORT = 5173;
const DEFAULT_BACKEND_URL = "http://127.0.0.1:8080";
const BACKEND_TIMEOUT_MILLISECONDS = 5000;
const host = process.env.FRONTEND_HOST ?? "127.0.0.1";
const port = parsePort(process.env.FRONTEND_PORT);
const backendUrl = parseBackendUrl(process.env.BACKEND_URL);
const publicRoot = resolve(fileURLToPath(new URL("./public/", import.meta.url)));
const contentTypes = new Map([
    [".html", "text/html; charset=utf-8"],
    [".js", "text/javascript; charset=utf-8"],
    [".css", "text/css; charset=utf-8"],
    [".json", "application/json; charset=utf-8"],
    [".svg", "image/svg+xml"],
]);

function parsePort(rawValue) {
    const value = Number(rawValue ?? DEFAULT_PORT);
    if (!Number.isInteger(value) || value < 1 || value > 65535) {
        throw new Error("FRONTEND_PORT 必须是 1 到 65535 的整数");
    }
    return value;
}

function parseBackendUrl(rawValue) {
    const parsed = new URL(rawValue ?? DEFAULT_BACKEND_URL);
    if (parsed.protocol !== "http:" && parsed.protocol !== "https:") {
        throw new Error("BACKEND_URL 只支持 http 或 https");
    }
    return parsed;
}

function sendJson(response, statusCode, payload) {
    const body = Buffer.from(JSON.stringify(payload));
    response.writeHead(statusCode, {
        "Content-Type": "application/json; charset=utf-8",
        "Content-Length": body.length,
        "Cache-Control": "no-store",
    });
    response.end(body);
}

function sendText(response, statusCode, message) {
    const body = Buffer.from(message);
    response.writeHead(statusCode, {
        "Content-Type": "text/plain; charset=utf-8",
        "Content-Length": body.length,
        "Cache-Control": "no-store",
    });
    response.end(body);
}

async function proxyApi(request, response, requestUrl) {
    if (request.method !== "GET") {
        response.setHeader("Allow", "GET");
        sendJson(response, 405, { error: "method not allowed" });
        return;
    }
    const target = new URL(`${requestUrl.pathname}${requestUrl.search}`, backendUrl);
    try {
        const upstream = await fetch(target, {
            headers: { accept: "application/json" },
            signal: AbortSignal.timeout(BACKEND_TIMEOUT_MILLISECONDS),
        });
        const body = Buffer.from(await upstream.arrayBuffer());
        const contentType = upstream.headers.get("content-type") ?? "application/json; charset=utf-8";
        response.writeHead(upstream.status, {
            "Content-Type": contentType,
            "Content-Length": body.length,
            "Cache-Control": "no-store",
        });
        response.end(body);
    } catch (error) {
        console.error(`代理请求 ${target.href} 失败:`, error);
        if (response.headersSent) {
            response.destroy();
            return;
        }
        sendJson(response, 502, { error: "后端服务不可用" });
    }
}

function resolvePublicPath(pathname) {
    let decodedPath;
    try {
        decodedPath = decodeURIComponent(pathname);
    } catch {
        return null;
    }
    const relativePath = decodedPath === "/" ? "index.html" : decodedPath.replace(/^\/+/, "");
    const filePath = resolve(publicRoot, relativePath);
    if (filePath !== publicRoot && !filePath.startsWith(publicRoot + sep)) {
        return null;
    }
    return filePath;
}

async function serveStatic(request, response, pathname) {
    const filePath = resolvePublicPath(pathname);
    if (filePath === null) {
        sendText(response, 400, "Bad Request");
        return;
    }
    let content;
    try {
        content = await readFile(filePath);
    } catch (error) {
        if (error && typeof error === "object" && ["ENOENT", "EISDIR", "ENOTDIR"].includes(error.code)) {
            sendText(response, 404, "Not Found");
            return;
        }
        throw error;
    }
    const contentType = contentTypes.get(extname(filePath).toLowerCase()) ?? "application/octet-stream";
    response.writeHead(200, {
        "Content-Type": contentType,
        "Content-Length": content.length,
        "Cache-Control": "no-cache",
    });
    if (request.method === "HEAD") {
        response.end();
        return;
    }
    response.end(content);
}

async function handleRequest(request, response) {
    const requestUrl = new URL(request.url ?? "/", "http://localhost");
    if (requestUrl.pathname.startsWith("/api/")) {
        await proxyApi(request, response, requestUrl);
        return;
    }
    if (request.method !== "GET" && request.method !== "HEAD") {
        response.setHeader("Allow", "GET, HEAD");
        sendJson(response, 405, { error: "method not allowed" });
        return;
    }
    await serveStatic(request, response, requestUrl.pathname);
}

function handleFailure(response, error) {
    console.error("处理请求失败:", error);
    if (response.headersSent) {
        response.destroy();
        return;
    }
    sendJson(response, 500, { error: "前端服务内部错误" });
}

const server = createServer((request, response) => {
    handleRequest(request, response).catch((error) => handleFailure(response, error));
});

server.listen(port, host, () => {
    console.log(`Frontend listening on http://${host}:${port}`);
});
