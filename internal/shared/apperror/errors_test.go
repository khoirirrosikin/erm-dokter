package apperror_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"erm-dokter/internal/pkg/logger"
	"erm-dokter/internal/shared/apperror"
)

func TestAppErrors(t *testing.T) {
	apperror.SetLogger(logger.New())

	tests := []struct {
		name         string
		err          error
		expectedCode int
		checkMsg     string
	}{
		{
			name:         "BusinessError",
			err:          apperror.NewBusinessError("Stok obat tidak mencukupi"),
			expectedCode: http.StatusBadRequest,
			checkMsg:     "Stok obat tidak mencukupi",
		},
		{
			name: "ValidationError",
			err: apperror.NewValidationError(map[string]string{
				"nama": "wajib diisi",
			}),
			expectedCode: http.StatusBadRequest,
			checkMsg:     "Validasi gagal",
		},
		{
			name:         "UnauthorizedError",
			err:          apperror.NewUnauthorizedError("Token kedaluwarsa"),
			expectedCode: http.StatusUnauthorized,
			checkMsg:     "Token kedaluwarsa",
		},
		{
			name:         "ForbiddenError",
			err:          apperror.NewForbiddenError("Bukan dokter pemeriksa"),
			expectedCode: http.StatusForbidden,
			checkMsg:     "Bukan dokter pemeriksa",
		},
		{
			name:         "NotFoundError",
			err:          apperror.NewNotFoundError("Data pasien tidak ditemukan"),
			expectedCode: http.StatusNotFound,
			checkMsg:     "Data pasien tidak ditemukan",
		},
		{
			name:         "PayloadTooLargeError",
			err:          apperror.NewPayloadTooLargeError("Ukuran data terlalu besar"),
			expectedCode: http.StatusRequestEntityTooLarge,
			checkMsg:     "Ukuran data terlalu besar",
		},
		{
			name:         "InternalServerError (Generic)",
			err:          errors.New("unexpected database connection dropped"),
			expectedCode: http.StatusInternalServerError,
			checkMsg:     "Terjadi kesalahan pada server",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if tc.err.Error() == "" {
				t.Error("Expected non-empty error message")
			}

			rr := httptest.NewRecorder()
			apperror.HandleError(rr, tc.err)

			if rr.Code != tc.expectedCode {
				t.Errorf("Expected status %d, got %d", tc.expectedCode, rr.Code)
			}

			var resp struct {
				Success bool   `json:"success"`
				Message string `json:"message"`
			}
			if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
				t.Fatalf("Failed to unmarshal JSON response: %v", err)
			}

			if resp.Success {
				t.Errorf("Expected success to be false, got true")
			}
			if resp.Message != tc.checkMsg {
				t.Errorf("Expected message '%s', got '%s'", tc.checkMsg, resp.Message)
			}
		})
	}
}

func TestValidationError_JSONShapeAndComparability(t *testing.T) {
	apperror.SetLogger(logger.New())

	var err1 error = apperror.NewValidationError(map[string]string{"nama": "wajib diisi"})
	var err2 error = apperror.NewValidationError(map[string]string{"nama": "wajib diisi"})
	if err1 == err2 {
		t.Fatal("expected distinct *ValidationError pointers not to be equal")
	}

	rr := httptest.NewRecorder()
	apperror.HandleError(rr, err1)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}

	var resp struct {
		Success bool              `json:"success"`
		Message string            `json:"message"`
		Error   map[string]string `json:"error"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if resp.Error["nama"] != "wajib diisi" {
		t.Fatalf("expected error map {\"nama\":\"wajib diisi\"}, got %+v", resp.Error)
	}
}

func TestHandleError_WithContextMetadata(t *testing.T) {
	var buf bytes.Buffer
	testLogger := logger.NewWithOptions(&buf, "json", slog.LevelDebug, "erm-dokter")
	apperror.SetLogger(testLogger)

	rr := httptest.NewRecorder()
	rr.Header().Set("X-Request-ID", "test-req-12345678")
	rr.Header().Set("X-User-ID", "DRBUDI")
	rr.Header().Set("X-Request-Method", "GET")
	rr.Header().Set("X-Request-Path", "/api/v1/penilaian-medis/ralan/test")

	apperror.HandleError(rr, apperror.NewNotFoundError("Data penilaian awal medis rawat jalan tidak ditemukan"))

	var logEntry map[string]any
	if err := json.Unmarshal(buf.Bytes(), &logEntry); err != nil {
		t.Fatalf("Failed to parse log JSON: %v, raw: %s", err, buf.String())
	}

	if logEntry["request_id"] != "test-req-12345678" {
		t.Errorf("Expected request_id 'test-req-12345678', got '%v'", logEntry["request_id"])
	}
	if logEntry["user"] != "DRBUDI" {
		t.Errorf("Expected user 'DRBUDI', got '%v'", logEntry["user"])
	}
	if logEntry["method"] != "GET" {
		t.Errorf("Expected method 'GET', got '%v'", logEntry["method"])
	}
	if logEntry["path"] != "/api/v1/penilaian-medis/ralan/test" {
		t.Errorf("Expected path '/api/v1/penilaian-medis/ralan/test', got '%v'", logEntry["path"])
	}

	if rr.Header().Get("X-User-ID") != "" {
		t.Errorf("Expected X-User-ID to be cleaned from response headers")
	}
	if rr.Header().Get("X-Request-Method") != "" {
		t.Errorf("Expected X-Request-Method to be cleaned from response headers")
	}
}
