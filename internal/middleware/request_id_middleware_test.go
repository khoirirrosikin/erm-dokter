package middleware_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"erm-dokter/internal/middleware"
	"erm-dokter/internal/pkg/logger"
	"erm-dokter/internal/pkg/response"
)

func TestRequestIDMiddleware_AutoGenerate(t *testing.T) {
	var capturedID string
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedID = logger.GetRequestID(r.Context())
		response.Success(w, "OK", nil)
	})

	wrapped := middleware.RequestIDMiddleware(handler)

	req := httptest.NewRequest("GET", "/api/v1/test", nil)
	rr := httptest.NewRecorder()
	wrapped.ServeHTTP(rr, req)

	headerID := rr.Header().Get("X-Request-ID")
	if headerID == "" {
		t.Fatal("Expected non-empty X-Request-ID header")
	}
	if len(headerID) != 16 {
		t.Errorf("Expected 16 hex characters, got length %d ('%s')", len(headerID), headerID)
	}
	if strings.HasPrefix(headerID, "req_") {
		t.Errorf("Expected request ID without 'req_' prefix, got '%s'", headerID)
	}

	if capturedID != headerID {
		t.Errorf("Expected context ID '%s' to match header ID '%s'", capturedID, headerID)
	}

	var body map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatalf("Failed to parse JSON body: %v", err)
	}
	if _, exists := body["request_id"]; exists {
		t.Errorf("Expected JSON body not to contain request_id, got '%v'", body["request_id"])
	}
}

func TestRequestIDMiddleware_PreserveIncomingHeader(t *testing.T) {
	customID := "client-trace-id-998877"
	var capturedID string
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedID = logger.GetRequestID(r.Context())
		response.Error(w, http.StatusBadRequest, "Invalid input", nil)
	})

	wrapped := middleware.RequestIDMiddleware(handler)

	req := httptest.NewRequest("POST", "/api/v1/test", nil)
	req.Header.Set("X-Request-ID", customID)
	rr := httptest.NewRecorder()
	wrapped.ServeHTTP(rr, req)

	headerID := rr.Header().Get("X-Request-ID")
	if headerID != customID {
		t.Errorf("Expected preserved header ID '%s', got '%s'", customID, headerID)
	}
	if capturedID != customID {
		t.Errorf("Expected captured context ID '%s', got '%s'", customID, capturedID)
	}

	var body map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatalf("Failed to parse JSON body: %v", err)
	}
	if _, exists := body["request_id"]; exists {
		t.Errorf("Expected JSON body not to contain request_id, got '%v'", body["request_id"])
	}
}

func TestRequestIDMiddleware_SanitizesInvalidHeaders(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	wrapped := middleware.RequestIDMiddleware(handler)

	valid64 := strings.Repeat("aB0-_", 12) + "abcd" // 64 chars
	t.Run("Accepts 64-char alphanumeric dash underscore", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/test", nil)
		req.Header.Set("X-Request-ID", valid64)
		rr := httptest.NewRecorder()
		wrapped.ServeHTTP(rr, req)
		if got := rr.Header().Get("X-Request-ID"); got != valid64 {
			t.Errorf("expected valid 64-char request ID preserved, got %q", got)
		}
	})

	invalidIDs := []string{
		strings.Repeat("a", 65),
		"bad id with spaces",
		"bad\r\nX-Injected: true",
		"bad/path/../traversal",
		"bad;drop-table",
		"bad\"quote",
		"bad-unicode-é",
	}
	for _, bad := range invalidIDs {
		req := httptest.NewRequest("GET", "/test", nil)
		req.Header.Set("X-Request-ID", bad)
		rr := httptest.NewRecorder()
		wrapped.ServeHTTP(rr, req)

		got := rr.Header().Get("X-Request-ID")
		if got == bad || len(got) != 16 {
			t.Errorf("expected invalid X-Request-ID %q to fallback to 16-char generated ID, got %q", bad, got)
		}
	}
}
