package shared

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"

	"erm-dokter/internal/shared/apperror"
)

const (
	DefaultMaxBodyBytes = 1024 * 1024
	MaxLogPayloadBytes  = 500
)

var reSensitiveData = regexp.MustCompile(`(?i)("(?:password|pin|token|secret|api_?key)"\s*:\s*)("(?:\\[\s\S]|[^"\\])*\\?"?|[^,\}\]]*)`)

func MaskSensitiveData(raw string) string {
	return reSensitiveData.ReplaceAllString(raw, `${1}"***"`)
}

func DecodeJSON(w http.ResponseWriter, r *http.Request, target any, customClientMsg ...string) bool {
	return DecodeJSONWithLimit(w, r, target, DefaultMaxBodyBytes, customClientMsg...)
}

func DecodeJSONWithLimit(w http.ResponseWriter, r *http.Request, target any, maxBytes int64, customClientMsg ...string) bool {
	return decodeJSONBody(w, r, target, maxBytes, false, customClientMsg...)
}

func DecodeOptionalJSON(w http.ResponseWriter, r *http.Request, target any, customClientMsg ...string) bool {
	return DecodeOptionalJSONWithLimit(w, r, target, DefaultMaxBodyBytes, customClientMsg...)
}

func DecodeOptionalJSONWithLimit(w http.ResponseWriter, r *http.Request, target any, maxBytes int64, customClientMsg ...string) bool {
	return decodeJSONBody(w, r, target, maxBytes, true, customClientMsg...)
}

func decodeJSONBody(w http.ResponseWriter, r *http.Request, target any, maxBytes int64, allowEmpty bool, customClientMsg ...string) bool {
	clientMsg := "Format data yang dikirim tidak valid"
	if len(customClientMsg) > 0 && strings.TrimSpace(customClientMsg[0]) != "" {
		clientMsg = customClientMsg[0]
	}

	if r.Body == nil {
		if allowEmpty {
			return true
		}
		apperror.HandleError(w, apperror.NewBusinessError(
			clientMsg,
			"Payload request kosong (nil body)",
		))
		return false
	}

	if maxBytes <= 0 {
		maxBytes = DefaultMaxBodyBytes
	}

	limitedBody := http.MaxBytesReader(w, r.Body, maxBytes)
	bodyBytes, err := io.ReadAll(limitedBody)
	if err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			apperror.HandleError(w, apperror.NewPayloadTooLargeError(
				"Ukuran data terlalu besar",
				fmt.Sprintf("Payload melebihi batas maksimal %d bytes", maxBytesErr.Limit),
			))
			return false
		}
		apperror.HandleError(w, apperror.NewBusinessError(
			clientMsg,
			fmt.Sprintf("Gagal membaca body request: %v", err),
		))
		return false
	}

	trimmed := strings.TrimSpace(string(bodyBytes))
	if len(trimmed) == 0 {
		if allowEmpty {
			return true
		}
		apperror.HandleError(w, apperror.NewBusinessError(
			clientMsg,
			"Payload request kosong (0 bytes)",
		))
		return false
	}

	if err := json.Unmarshal(bodyBytes, target); err != nil {
		apperror.HandleError(w, apperror.NewBusinessError(
			clientMsg,
			formatJSONDecodeError(err),
		))
		return false
	}

	return true
}

func formatJSONDecodeError(err error) string {
	var syntaxErr *json.SyntaxError
	if errors.As(err, &syntaxErr) {
		return fmt.Sprintf("Gagal decode payload JSON (syntax error pada offset %d): %s", syntaxErr.Offset, syntaxErr.Error())
	}

	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &typeErr) {
		return fmt.Sprintf("Gagal decode payload JSON (tipe tidak sesuai pada field %q, target %v, offset %d)", typeErr.Field, typeErr.Type, typeErr.Offset)
	}

	if errors.Is(err, io.ErrUnexpectedEOF) {
		return "Gagal decode payload JSON (unexpected EOF)"
	}

	return fmt.Sprintf("Gagal decode payload JSON (%T)", err)
}
