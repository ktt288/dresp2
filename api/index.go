package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/your-username/echo-server/imagehandler"
)

func Handler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/health" {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintln(w, `{"status":"ok"}`)
		return
	}
	if _, _, _, ok := imagehandler.ParsePath(r.URL.Path); ok {
		imagehandler.Handle(w, r)
		return
	}
	handleEcho(w, r)
}

func handleEcho(w http.ResponseWriter, r *http.Request) {
	// --- 1. Resolve status code from ?status= query param ---
	statusCode := http.StatusOK
	if s := r.URL.Query().Get("status"); s != "" {
		if code, err := strconv.Atoi(s); err == nil && code >= 100 && code <= 599 {
			statusCode = code
		} else {
			http.Error(w, "invalid ?status value: must be an integer 100-599", http.StatusBadRequest)
			return
		}
	}

	// --- 2. Echo request headers into response headers ---
	for name, values := range r.Header {
		lower := strings.ToLower(name)
		if lower == "connection" || lower == "te" || lower == "trailers" ||
			lower == "transfer-encoding" || lower == "upgrade" ||
			lower == "proxy-authorization" || lower == "proxy-authenticate" {
			continue
		}
		echoKey := "X-Echo-" + name
		for _, v := range values {
			w.Header().Add(echoKey, v)
		}
	}

	// --- 3. Inject query params as response headers (except "status") ---
	for k, vals := range r.URL.Query() {
		if strings.ToLower(k) == "status" {
			continue
		}
		w.Header().Set(k, strings.Join(vals, ", "))
	}

	// --- 4. Add metadata headers ---
	w.Header().Set("X-Echo-Method", r.Method)
	w.Header().Set("X-Echo-Path", r.URL.Path)
	w.Header().Set("X-Echo-Query", r.URL.RawQuery)
	w.Header().Set("X-Echo-RemoteAddr", r.RemoteAddr)
	w.Header().Set("X-Echo-Proto", r.Proto)
	w.Header().Set("X-Echo-Timestamp", time.Now().UTC().Format(time.RFC3339))
	w.Header().Set("Content-Type", "application/json")

	// --- 4. Write status code ---
	w.WriteHeader(statusCode)

	// --- 5. Build JSON response body ---
	reqHeaders := make(map[string]string, len(r.Header))
	for name, values := range r.Header {
		reqHeaders[name] = strings.Join(values, ", ")
	}

	queryParams := make(map[string]string)
	for k, v := range r.URL.Query() {
		queryParams[k] = strings.Join(v, ", ")
	}

	body := map[string]any{
		"method":      r.Method,
		"path":        r.URL.Path,
		"query":       queryParams,
		"proto":       r.Proto,
		"remote_addr": r.RemoteAddr,
		"status_code": statusCode,
		"headers":     reqHeaders,
		"timestamp":   time.Now().UTC().Format(time.RFC3339),
		"echo_note":   "Request headers are echoed back as X-Echo-<HeaderName> in the response headers.",
	}

	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(body); err != nil {
		return
	}
}
