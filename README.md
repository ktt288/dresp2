# echo-server

HTTP echo server written in Go.  
Reflects request headers back as response headers, and lets you control the response status code via a query parameter.

## Features

| Feature | Description |
|---|---|
| Header echo | All request headers are returned as `X-Echo-<HeaderName>` response headers |
| Status control | `?status=<code>` sets the response HTTP status code (100–599) |
| Query param injection | Any query parameter (except `status`) is set directly as a response header |
| Metadata headers | Method, path, query string, remote IP, protocol, and timestamp are echoed |
| JSON body | Full request details are returned as a pretty-printed JSON body |
| Image placeholder | `GET /{width}x{height}.{jpg\|png\|webp}` returns a checkerboard placeholder image |
| Health check | `GET /health` returns `{"status":"ok"}` |

## Usage

### Local

```bash
go run .
# or
go build -o echo-server . && ./echo-server
```

Default port: **8080**. Override with `PORT` env var.

### Example requests

```bash
# Basic echo – check response headers
curl -i http://localhost:8080/ \
  -H "X-My-Custom: hello" \
  -H "Authorization: Bearer test-token"

# Force a 404 response
curl -i "http://localhost:8080/not-found?status=404"

# Force a 503
curl -i "http://localhost:8080/?status=503"

# POST with a body
curl -i -X POST "http://localhost:8080/api?status=201" \
  -H "Content-Type: application/json" \
  -d '{"key":"value"}'

# Inject a custom response header via query param
curl -i "http://localhost:8080/?Cache-Control=no-cache&X-My-Header=hello"

# Image placeholder – JPEG 1000×300
curl -o placeholder.jpg "http://localhost:8080/1000x300.jpg"

# Image placeholder – PNG 200×200
curl -o placeholder.png "http://localhost:8080/200x200.png"

# Image placeholder with injected response headers
curl -i "http://localhost:8080/400x300.jpg?Cache-Control=max-age%3D3600"
```

### Response headers (example)

```
X-Echo-X-My-Custom: hello
X-Echo-Authorization: Bearer test-token
X-Echo-User-Agent: curl/8.x
X-Echo-Method: GET
X-Echo-Path: /
X-Echo-Query: status=404
X-Echo-Timestamp: 2026-03-22T10:00:00Z
```

### Query param header injection

`?status` 以外のクエリパラメータはそのままレスポンスヘッダーとして返されます。

```bash
curl -i "http://localhost:8080/?Cache-Control=no-cache&X-My-Header=hello"
# → Cache-Control: no-cache
# → X-My-Header: hello
```

画像エンドポイントでも同様に機能します。

```bash
curl -i "http://localhost:8080/400x300.jpg?Cache-Control=max-age%3D3600"
# → Cache-Control: max-age=3600
```

### Image placeholder

`/{width}x{height}.{jpg|png|webp}` にアクセスするとグレーのチェッカーボード画像が返されます。

| パラメータ | 説明 |
|---|---|
| `{width}`, `{height}` | ピクセル単位。1〜5000 の整数 |
| `{format}` | `jpg` / `jpeg` → JPEG、`png` / `webp` → PNG |

```bash
# 1000×300 の JPEG
curl -o placeholder.jpg "http://localhost:8080/1000x300.jpg"

# 200×200 の PNG
curl -o placeholder.png "http://localhost:8080/200x200.png"
```

リクエストヘッダーの echo とクエリパラメータのヘッダー注入は画像エンドポイントでも有効です。

## Deploy to Render

1. Push this repo to GitHub.
2. Go to [render.com](https://render.com) → **New Web Service**.
3. Connect your repo — Render auto-detects `render.yaml`.
4. Deploy. The `PORT` env var is set automatically by Render; `render.yaml` serves as a fallback default.

> **Note**: Render's free tier spins down after inactivity. Use the paid plan or add an uptime monitor if you need constant availability.

## Hop-by-hop headers

The following headers are intentionally **not** echoed (they are connection-scoped and must not be forwarded):
`Connection`, `TE`, `Trailers`, `Transfer-Encoding`, `Upgrade`, `Proxy-Authorization`, `Proxy-Authenticate`
