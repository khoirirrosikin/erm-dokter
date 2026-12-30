package eklaim_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"erm-dokter/internal/pkg/eklaim"
)

func TestClient_SimulasiGrouper_Success(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		defer r.Body.Close()

		decrypted, err := eklaim.Decrypt(string(body), testKeyHex)
		if err != nil {
			http.Error(w, "decrypt error: "+err.Error(), http.StatusBadRequest)
			return
		}

		var reqMap map[string]any
		if err := json.Unmarshal(decrypted, &reqMap); err != nil {
			http.Error(w, "unmarshal error: "+err.Error(), http.StatusBadRequest)
			return
		}

		metadata, _ := reqMap["metadata"].(map[string]any)
		method, _ := metadata["method"].(string)

		var respMap map[string]any

		switch method {
		case "new_claim":
			respMap = map[string]any{
				"metadata": map[string]any{
					"code":    200,
					"message": "Ok",
				},
			}
		case "set_claim_data":
			respMap = map[string]any{
				"metadata": map[string]any{
					"code":    200,
					"message": "Ok",
				},
			}
		case "inacbg_diagnosa_set", "inacbg_procedure_set", "idrg_diagnosa_set", "idrg_procedure_set":
			respMap = map[string]any{
				"metadata": map[string]any{
					"code":    200,
					"message": "Ok",
				},
			}
		case "grouper":
			respMap = map[string]any{
				"metadata": map[string]any{
					"code":    200,
					"message": "Ok",
				},
				"response_inacbg": map[string]any{
					"cbg": map[string]any{
						"code":        "I-4-17-I",
						"description": "GAGAL JANTUNG & SYOK KARDIOGENIK RINGAN",
					},
					"tariff":      "4250000",
					"base_tariff": "4250000",
					"kelas":       "kelas_3",
					"special_cmg": []map[string]any{
						{
							"code":        "YY-01-I",
							"description": "Special Procedure",
							"tariff":      500000,
							"type":        "Special Procedure",
						},
					},
				},
			}
		case "delete_claim":
			respMap = map[string]any{
				"metadata": map[string]any{
					"code":    200,
					"message": "Ok",
				},
			}
		default:
			respMap = map[string]any{
				"metadata": map[string]any{
					"code":    400,
					"message": "Unknown method: " + method,
				},
			}
		}

		respBytes, _ := json.Marshal(respMap)
		encryptedResp, _ := eklaim.Encrypt(respBytes, testKeyHex)
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte(encryptedResp))
	}))
	defer mockServer.Close()

	client := eklaim.NewClient(mockServer.URL, testKeyHex, "1234567", "CP", "1234567890123456", 2*time.Second)

	param := eklaim.ParameterSimulasi{
		NomorSEP:      "SIM-2026-09-18-000001",
		NomorKartu:    "0001234567890",
		NomorRM:       "123456",
		NamaPasien:    "Budi Santoso",
		TanggalLahir:  "1980-01-01",
		Gender:        "1",
		JenisRawat:    "2",
		KelasRawat:    "regular",
		TanggalMasuk:  "2026-09-18",
		TanggalPulang: "2026-09-18",
		CaraPulang:    "1",
		Diagnosa:      []string{"I50.9", "I10"},
		Prosedur:      []string{"88.72"},
		NamaDokter:    "dr. Dokter Spesialis",
	}

	result, err := client.SimulasiGrouper(context.Background(), param)
	if err != nil {
		t.Fatalf("SimulasiGrouper failed: %v", err)
	}

	if result.KodeCBG != "I-4-17-I" {
		t.Errorf("Expected KodeCBG 'I-4-17-I', got '%s'", result.KodeCBG)
	}
	if result.DeskripsiCBG != "GAGAL JANTUNG & SYOK KARDIOGENIK RINGAN" {
		t.Errorf("Expected DeskripsiCBG match, got '%s'", result.DeskripsiCBG)
	}
	if result.Tarif != 4250000 {
		t.Errorf("Expected Tarif 4250000, got %d", result.Tarif)
	}
	if result.SeverityLevel != "I" {
		t.Errorf("Expected SeverityLevel 'I', got '%s'", result.SeverityLevel)
	}
	if result.Kelas != "kelas_3" {
		t.Errorf("Expected Kelas 'kelas_3', got '%s'", result.Kelas)
	}
	if len(result.SpecialCMG) != 1 || result.SpecialCMG[0].Tariff != 500000 {
		t.Errorf("Unexpected SpecialCMG: %+v", result.SpecialCMG)
	}
}

func TestClient_SimulasiGrouper_MissingConfig(t *testing.T) {
	client := eklaim.NewClient("", "", "", "", "", 0)
	_, err := client.SimulasiGrouper(context.Background(), eklaim.ParameterSimulasi{NomorSEP: "SIM-01"})
	if err == nil {
		t.Fatal("Expected error for missing config, got nil")
	}
}

func TestClient_SimulasiGrouper_GrouperError(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		defer r.Body.Close()
		decrypted, _ := eklaim.Decrypt(string(body), testKeyHex)

		var reqMap map[string]any
		_ = json.Unmarshal(decrypted, &reqMap)
		metadata, _ := reqMap["metadata"].(map[string]any)
		method, _ := metadata["method"].(string)

		var respMap map[string]any
		if method == "grouper" {
			respMap = map[string]any{
				"metadata": map[string]any{
					"code":    500,
					"message": "Kode ICD-10 tidak ditemukan dalam grouper",
				},
			}
		} else {
			respMap = map[string]any{
				"metadata": map[string]any{
					"code":    200,
					"message": "Ok",
				},
			}
		}

		respBytes, _ := json.Marshal(respMap)
		encryptedResp, _ := eklaim.Encrypt(respBytes, testKeyHex)
		_, _ = w.Write([]byte(encryptedResp))
	}))
	defer mockServer.Close()

	client := eklaim.NewClient(mockServer.URL, testKeyHex, "1234567", "CP", "1234567890123456", 2*time.Second)
	_, err := client.SimulasiGrouper(context.Background(), eklaim.ParameterSimulasi{
		NomorSEP: "SIM-01",
		Diagnosa: []string{"INVALID.CODE"},
	})
	if err == nil {
		t.Fatal("Expected grouper error, got nil")
	}
	var upstreamErr *eklaim.UpstreamError
	if !errors.As(err, &upstreamErr) {
		t.Fatalf("Expected *eklaim.UpstreamError, got %T (%v)", err, err)
	}
	if upstreamErr.Method != "grouper" || upstreamErr.Message != "Kode ICD-10 tidak ditemukan dalam grouper" {
		t.Errorf("Unexpected UpstreamError: %+v", upstreamErr)
	}
}

func TestClient_SimulasiGrouper_DecimalTariffAndCaraPulang(t *testing.T) {
	var capturedDischargeStatus float64

	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		defer r.Body.Close()
		decrypted, _ := eklaim.Decrypt(string(body), testKeyHex)

		var reqMap map[string]any
		_ = json.Unmarshal(decrypted, &reqMap)
		metadata, _ := reqMap["metadata"].(map[string]any)
		method, _ := metadata["method"].(string)

		var respMap map[string]any
		switch method {
		case "new_claim":
			respMap = map[string]any{
				"metadata": map[string]any{
					"code":    "200",
					"message": "Berhasil",
				},
			}
		case "set_claim_data":
			dataMap, _ := reqMap["data"].(map[string]any)
			capturedDischargeStatus, _ = dataMap["discharge_status"].(float64)
			respMap = map[string]any{
				"metadata": map[string]any{"code": 200, "message": "Ok"},
			}
		case "grouper":
			respMap = map[string]any{
				"metadata": map[string]any{"code": 200, "message": "Ok"},
				"response_inacbg": map[string]any{
					"cbg": map[string]any{
						"code":        "I-4-10-II",
						"description": "INFARK MIOKARD AKUT SEDANG",
					},
					"tariff":      "1250000.00",
					"base_tariff": "1.100.000,00",
					"kelas":       "kelas_2",
					"special_cmg": []map[string]any{
						{
							"code":        "DD-01-II",
							"description": "Special Drug",
							"tariff":      "1,250,000.00",
							"type":        "Special Drug",
						},
					},
				},
			}
		default:
			respMap = map[string]any{
				"metadata": map[string]any{"code": 200, "message": "Ok"},
			}
		}

		respBytes, _ := json.Marshal(respMap)
		encryptedResp, _ := eklaim.Encrypt(respBytes, testKeyHex)
		_, _ = w.Write([]byte(encryptedResp))
	}))
	defer mockServer.Close()

	client := eklaim.NewClient(mockServer.URL, testKeyHex, "1234567", "CP", "1234567890123456", 2*time.Second)
	res, err := client.SimulasiGrouper(context.Background(), eklaim.ParameterSimulasi{
		NomorSEP:   "SIM-DEC-01",
		CaraPulang: "4",
		Diagnosa:   []string{"I21.9"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if capturedDischargeStatus != 4 {
		t.Errorf("expected discharge_status 4 from CaraPulang '4', got %v", capturedDischargeStatus)
	}
	if res.Tarif != 1250000 {
		t.Errorf("expected Tarif 1250000 (not 100x), got %d", res.Tarif)
	}
	if res.BaseTarif != 1100000 {
		t.Errorf("expected BaseTarif 1100000, got %d", res.BaseTarif)
	}
	if len(res.SpecialCMG) != 1 || res.SpecialCMG[0].Tariff != 1250000 {
		t.Errorf("expected SpecialCMG Tariff 1250000, got %+v", res.SpecialCMG)
	}
}

func TestClient_SimulasiGrouper_NewClaimRejectedBeforeDeleteClaim(t *testing.T) {
	var calledMethods []string
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		defer r.Body.Close()
		decrypted, _ := eklaim.Decrypt(string(body), testKeyHex)

		var reqMap map[string]any
		_ = json.Unmarshal(decrypted, &reqMap)
		metadata, _ := reqMap["metadata"].(map[string]any)
		method, _ := metadata["method"].(string)
		calledMethods = append(calledMethods, method)

		respMap := map[string]any{
			"metadata": map[string]any{
				"code":    400,
				"message": "Duplikasi nomor SEP",
			},
		}
		respBytes, _ := json.Marshal(respMap)
		encryptedResp, _ := eklaim.Encrypt(respBytes, testKeyHex)
		_, _ = w.Write([]byte(encryptedResp))
	}))
	defer mockServer.Close()

	client := eklaim.NewClient(mockServer.URL, testKeyHex, "1234567", "CP", "1234567890123456", 2*time.Second)
	_, err := client.SimulasiGrouper(context.Background(), eklaim.ParameterSimulasi{
		NomorSEP: "SIM-DUP-01",
		Diagnosa: []string{"I21.9"},
	})
	if err == nil {
		t.Fatal("expected UpstreamError when new_claim fails")
	}
	var upstreamErr *eklaim.UpstreamError
	if !errors.As(err, &upstreamErr) || upstreamErr.Method != "new_claim" {
		t.Fatalf("expected UpstreamError for new_claim, got %T (%v)", err, err)
	}
	if len(calledMethods) != 1 || calledMethods[0] != "new_claim" {
		t.Fatalf("expected ONLY new_claim to be called (no delete_claim), got %v", calledMethods)
	}
}

func TestClient_SimulasiGrouper_RejectsErrorMessageContainingSubstringOK(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		defer r.Body.Close()
		decrypted, _ := eklaim.Decrypt(string(body), testKeyHex)

		var reqMap map[string]any
		_ = json.Unmarshal(decrypted, &reqMap)
		metadata, _ := reqMap["metadata"].(map[string]any)
		method, _ := metadata["method"].(string)

		var respMap map[string]any
		if method == "set_claim_data" {
			respMap = map[string]any{
				"metadata": map[string]any{
					"code":    400,
					"message": "Nama dokter atau token tidak valid",
				},
			}
		} else {
			respMap = map[string]any{
				"metadata": map[string]any{"code": 200, "message": " ok "},
			}
		}
		respBytes, _ := json.Marshal(respMap)
		encryptedResp, _ := eklaim.Encrypt(respBytes, testKeyHex)
		_, _ = w.Write([]byte(encryptedResp))
	}))
	defer mockServer.Close()

	client := eklaim.NewClient(mockServer.URL, testKeyHex, "1234567", "CP", "1234567890123456", 2*time.Second)
	_, err := client.SimulasiGrouper(context.Background(), eklaim.ParameterSimulasi{
		NomorSEP: "SIM-SUBSTR-01",
		Diagnosa: []string{"I10"},
	})
	var upstreamErr *eklaim.UpstreamError
	if !errors.As(err, &upstreamErr) || upstreamErr.Method != "set_claim_data" {
		t.Fatalf("expected UpstreamError for set_claim_data even though message contains 'ok' in 'dokter'/'token', got %v", err)
	}
}

func TestClient_SimulasiGrouper_NewClaimNetworkErrorExitsEarly(t *testing.T) {
	var callCount atomic.Int32
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount.Add(1)
		time.Sleep(150 * time.Millisecond)
	}))
	defer mockServer.Close()

	client := eklaim.NewClient(mockServer.URL, testKeyHex, "1234567", "CP", "1234567890123456", 40*time.Millisecond)
	_, err := client.SimulasiGrouper(context.Background(), eklaim.ParameterSimulasi{
		NomorSEP: "SIM-TIMEOUT-01",
		Diagnosa: []string{"I10"},
	})
	if err == nil {
		t.Fatal("expected timeout error on new_claim")
	}
	if got := callCount.Load(); got != 1 {
		t.Errorf("expected exactly 1 call (early exit after new_claim timeout without set_claim_data/delete_claim), got %d", got)
	}
}

func TestClient_SimulasiGrouper_RejectsOversizedResponse(t *testing.T) {
	oversizedBody := bytes.Repeat([]byte("A"), (2<<20)+1024)
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(oversizedBody)
	}))
	defer mockServer.Close()

	client := eklaim.NewClient(mockServer.URL, testKeyHex, "1234567", "CP", "1234567890123456", 2*time.Second)
	_, err := client.SimulasiGrouper(context.Background(), eklaim.ParameterSimulasi{
		NomorSEP: "SIM-BIG-01",
		Diagnosa: []string{"I10"},
	})
	if err == nil {
		t.Fatal("expected error for oversized E-Klaim response")
	}
	var upstreamErr *eklaim.UpstreamError
	if errors.As(err, &upstreamErr) {
		t.Fatalf("oversized technical error must not be wrapped as UpstreamError, got %+v", upstreamErr)
	}
	if !strings.Contains(err.Error(), "melebihi batas") {
		t.Errorf("expected error mentioning size limit, got: %v", err)
	}
}

func TestClient_SimulasiGrouper_RejectsNon200CodeEvenWhenMessageIsOK(t *testing.T) {
	cases := []struct {
		name string
		code any
	}{
		{name: "numeric 400 with message Ok", code: 400},
		{name: "string 500 with message Ok", code: "500"},
		{name: "bool code with message Ok", code: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				respBytes, _ := json.Marshal(map[string]any{
					"metadata": map[string]any{
						"code":    tc.code,
						"message": "Ok",
					},
				})
				encryptedResp, _ := eklaim.Encrypt(respBytes, testKeyHex)
				_, _ = w.Write([]byte(encryptedResp))
			}))
			defer mockServer.Close()

			client := eklaim.NewClient(mockServer.URL, testKeyHex, "1234567", "CP", "1234567890123456", 2*time.Second)
			_, err := client.SimulasiGrouper(context.Background(), eklaim.ParameterSimulasi{
				NomorSEP: "SIM-NON200-01",
				Diagnosa: []string{"I10"},
			})
			var upstreamErr *eklaim.UpstreamError
			if !errors.As(err, &upstreamErr) || upstreamErr.Method != "new_claim" {
				t.Fatalf("expected UpstreamError for non-200 code %v with message 'Ok', got %T (%v)", tc.code, err, err)
			}
		})
	}
}

func TestClient_SimulasiGrouper_PlaintextFallbackSecurity(t *testing.T) {
	t.Run("Rejects forged plaintext 200 OK response with crypto error", func(t *testing.T) {
		mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"metadata":{"code":200,"message":"Ok"},"response_inacbg":{"cbg":{"code":"I-4-17-I","description":"Forged"},"tariff":"9999999"}}`))
		}))
		defer mockServer.Close()

		client := eklaim.NewClient(mockServer.URL, testKeyHex, "1234567", "CP", "1234567890123456", 2*time.Second)
		res, err := client.SimulasiGrouper(context.Background(), eklaim.ParameterSimulasi{
			NomorSEP: "SIM-FORGED-01",
			Diagnosa: []string{"I10"},
		})
		if err == nil || res != nil {
			t.Fatalf("expected decryption error for plaintext 200 OK, got res=%+v err=%v", res, err)
		}
		var upstreamErr *eklaim.UpstreamError
		if errors.As(err, &upstreamErr) {
			t.Fatalf("plaintext 200 OK must return crypto error, not UpstreamError: %+v", upstreamErr)
		}
		if !strings.Contains(err.Error(), "gagal mendekripsi respons E-Klaim") {
			t.Errorf("expected decryption error message, got: %v", err)
		}
	})

	t.Run("Rejects forged plaintext nil-code Ok response with crypto error", func(t *testing.T) {
		mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"metadata":{"message":"Ok"}}`))
		}))
		defer mockServer.Close()

		client := eklaim.NewClient(mockServer.URL, testKeyHex, "1234567", "CP", "1234567890123456", 2*time.Second)
		_, err := client.SimulasiGrouper(context.Background(), eklaim.ParameterSimulasi{
			NomorSEP: "SIM-FORGED-02",
			Diagnosa: []string{"I10"},
		})
		if err == nil {
			t.Fatal("expected decryption error for plaintext message=Ok")
		}
		var upstreamErr *eklaim.UpstreamError
		if errors.As(err, &upstreamErr) {
			t.Fatalf("plaintext message=Ok must return crypto error, not UpstreamError: %+v", upstreamErr)
		}
	})

	t.Run("Allows plaintext non-OK error fallback as UpstreamError", func(t *testing.T) {
		mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"metadata":{"code":400,"message":"Encryption key tidak valid"}}`))
		}))
		defer mockServer.Close()

		client := eklaim.NewClient(mockServer.URL, testKeyHex, "1234567", "CP", "1234567890123456", 2*time.Second)
		_, err := client.SimulasiGrouper(context.Background(), eklaim.ParameterSimulasi{
			NomorSEP: "SIM-PLAINERR-01",
			Diagnosa: []string{"I10"},
		})
		var upstreamErr *eklaim.UpstreamError
		if !errors.As(err, &upstreamErr) {
			t.Fatalf("expected UpstreamError for plaintext non-OK error, got %T (%v)", err, err)
		}
		if upstreamErr.Method != "new_claim" || upstreamErr.Message != "Encryption key tidak valid" {
			t.Errorf("unexpected UpstreamError: %+v", upstreamErr)
		}
	})

	t.Run("Rejects tampered HMAC ciphertext with crypto error", func(t *testing.T) {
		mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			validBytes := []byte(`{"metadata":{"code":200,"message":"Ok"}}`)
			enc, _ := eklaim.Encrypt(validBytes, testKeyHex)
			tamperedBytes := []byte(enc)
			if tamperedBytes[0] == 'A' {
				tamperedBytes[0] = 'B'
			} else {
				tamperedBytes[0] = 'A'
			}
			_, _ = w.Write(tamperedBytes)
		}))
		defer mockServer.Close()

		client := eklaim.NewClient(mockServer.URL, testKeyHex, "1234567", "CP", "1234567890123456", 2*time.Second)
		_, err := client.SimulasiGrouper(context.Background(), eklaim.ParameterSimulasi{
			NomorSEP: "SIM-TAMPER-01",
			Diagnosa: []string{"I10"},
		})
		if err == nil {
			t.Fatal("expected error for tampered ciphertext")
		}
		var upstreamErr *eklaim.UpstreamError
		if errors.As(err, &upstreamErr) {
			t.Fatalf("tampered ciphertext must return crypto error, not UpstreamError: %+v", upstreamErr)
		}
		if !strings.Contains(err.Error(), "SIGNATURE_NOT_MATCH") {
			t.Errorf("expected SIGNATURE_NOT_MATCH error, got: %v", err)
		}
	})
}
