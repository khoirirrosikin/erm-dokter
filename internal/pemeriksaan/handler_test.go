package pemeriksaan_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"erm-dokter/internal/middleware"
	"erm-dokter/internal/pemeriksaan"
	"erm-dokter/internal/pkg/crypto"
	"erm-dokter/internal/pkg/token"
	"erm-dokter/internal/shared"
)

const testEncKey = "bafaa956-751d-4f59-98cc-574ee9dfe9f6"

type mockPemeriksaanService struct {
	daftarPemeriksaanFn     func(ctx context.Context, noRawat string, statusLanjut shared.StatusLanjut, filter pemeriksaan.FilterDaftarPemeriksaan) ([]pemeriksaan.Pemeriksaan, shared.PaginationMeta, error)
	daftarPemeriksaanByRMFn func(ctx context.Context, noRM string, statusLanjut shared.StatusLanjut, filter pemeriksaan.FilterDaftarPemeriksaan) ([]pemeriksaan.Pemeriksaan, shared.PaginationMeta, error)
	detailPemeriksaanFn     func(ctx context.Context, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut) (*pemeriksaan.Pemeriksaan, error)
	simpanPemeriksaanFn     func(ctx context.Context, kodeDokter string, statusLanjut shared.StatusLanjut, req pemeriksaan.SimpanPemeriksaanRequest) (*pemeriksaan.Pemeriksaan, error)
	updatePemeriksaanFn       func(ctx context.Context, kodeDokter string, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut, req pemeriksaan.UpdatePemeriksaanRequest) (*pemeriksaan.Pemeriksaan, error)
	hapusPemeriksaanFn        func(ctx context.Context, kodeDokter string, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut) error
	daftarKesadaranFn         func(ctx context.Context) []pemeriksaan.OpsiReferensi
	daftarKesadaranByStatusFn func(ctx context.Context, statusLanjut shared.StatusLanjut) []pemeriksaan.OpsiReferensi
}

func (m *mockPemeriksaanService) DaftarPemeriksaan(ctx context.Context, noRawat string, statusLanjut shared.StatusLanjut, filter pemeriksaan.FilterDaftarPemeriksaan) ([]pemeriksaan.Pemeriksaan, shared.PaginationMeta, error) {
	if m.daftarPemeriksaanFn != nil {
		return m.daftarPemeriksaanFn(ctx, noRawat, statusLanjut, filter)
	}
	return nil, shared.PaginationMeta{}, nil
}

func (m *mockPemeriksaanService) DaftarPemeriksaanByRM(ctx context.Context, noRM string, statusLanjut shared.StatusLanjut, filter pemeriksaan.FilterDaftarPemeriksaan) ([]pemeriksaan.Pemeriksaan, shared.PaginationMeta, error) {
	if m.daftarPemeriksaanByRMFn != nil {
		return m.daftarPemeriksaanByRMFn(ctx, noRM, statusLanjut, filter)
	}
	return nil, shared.PaginationMeta{}, nil
}

func (m *mockPemeriksaanService) DetailPemeriksaan(ctx context.Context, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut) (*pemeriksaan.Pemeriksaan, error) {
	if m.detailPemeriksaanFn != nil {
		return m.detailPemeriksaanFn(ctx, id, statusLanjut)
	}
	return nil, nil
}

func (m *mockPemeriksaanService) SimpanPemeriksaan(ctx context.Context, kodeDokter string, statusLanjut shared.StatusLanjut, req pemeriksaan.SimpanPemeriksaanRequest) (*pemeriksaan.Pemeriksaan, error) {
	if m.simpanPemeriksaanFn != nil {
		return m.simpanPemeriksaanFn(ctx, kodeDokter, statusLanjut, req)
	}
	return nil, nil
}

func (m *mockPemeriksaanService) UpdatePemeriksaan(ctx context.Context, kodeDokter string, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut, req pemeriksaan.UpdatePemeriksaanRequest) (*pemeriksaan.Pemeriksaan, error) {
	if m.updatePemeriksaanFn != nil {
		return m.updatePemeriksaanFn(ctx, kodeDokter, id, statusLanjut, req)
	}
	return nil, nil
}

func (m *mockPemeriksaanService) HapusPemeriksaan(ctx context.Context, kodeDokter string, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut) error {
	if m.hapusPemeriksaanFn != nil {
		return m.hapusPemeriksaanFn(ctx, kodeDokter, id, statusLanjut)
	}
	return nil
}

func (m *mockPemeriksaanService) DaftarKesadaran(ctx context.Context) []pemeriksaan.OpsiReferensi {
	if m.daftarKesadaranFn != nil {
		return m.daftarKesadaranFn(ctx)
	}
	return []pemeriksaan.OpsiReferensi{{Label: "Compos Mentis", Value: "Compos Mentis"}}
}

func (m *mockPemeriksaanService) DaftarKesadaranByStatus(ctx context.Context, statusLanjut shared.StatusLanjut) []pemeriksaan.OpsiReferensi {
	if m.daftarKesadaranByStatusFn != nil {
		return m.daftarKesadaranByStatusFn(ctx, statusLanjut)
	}
	return m.DaftarKesadaran(ctx)
}

func (m *mockPemeriksaanService) SetMaxEditRalanJam(jam int) {}

func authMw(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := context.WithValue(r.Context(), middleware.UserClaimKey, &token.Claims{KodeDokter: "DR01"})
		next.ServeHTTP(w, r.WithContext(ctx))
	}
}

func TestPemeriksaanHandler_DaftarPemeriksaan(t *testing.T) {
	encKunjungan, _ := crypto.Encrypt("2026/09/03/000001", testEncKey)
	mockSvc := &mockPemeriksaanService{
		daftarPemeriksaanFn: func(ctx context.Context, noRawat string, statusLanjut shared.StatusLanjut, filter pemeriksaan.FilterDaftarPemeriksaan) ([]pemeriksaan.Pemeriksaan, shared.PaginationMeta, error) {
			return []pemeriksaan.Pemeriksaan{
				{
					NoRawat: noRawat,
					DataPemeriksaan: pemeriksaan.DataPemeriksaan{
						TanggalPemeriksaan: "2026-09-03",
						JamPemeriksaan:     "09:00:00",
						SuhuTubuh:          "36.5",
						Tensi:              "120/80",
						Kesadaran:          "Compos Mentis",
					},
				},
			}, shared.NewPaginationMeta(1, 1, 20), nil
		},
	}

	handler := pemeriksaan.NewHandler(mockSvc, testEncKey)
	mux := http.NewServeMux()
	noOpMw := func(next http.HandlerFunc) http.HandlerFunc { return next }
	handler.RegisterRoutes(mux, authMw, noOpMw)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/pemeriksaan/ralan/"+encKunjungan+"?page=1&limit=20", nil)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %d", rr.Code)
	}

	var resp struct {
		Success bool                      `json:"success"`
		Data    []pemeriksaan.Pemeriksaan `json:"data"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if len(resp.Data) != 1 || resp.Data[0].Id == "" {
		t.Errorf("Expected encrypted Id in pemeriksaan response, got %+v", resp.Data)
	}
}

func TestPemeriksaanHandler_SimpanPemeriksaan(t *testing.T) {
	encKunjungan, _ := crypto.Encrypt("2026/09/03/000001", testEncKey)
	now := time.Now()

	mockSvc := &mockPemeriksaanService{
		simpanPemeriksaanFn: func(ctx context.Context, kodeDokter string, statusLanjut shared.StatusLanjut, req pemeriksaan.SimpanPemeriksaanRequest) (*pemeriksaan.Pemeriksaan, error) {
			return &pemeriksaan.Pemeriksaan{
				NoRawat: req.NoRawat,
				DataPemeriksaan: pemeriksaan.DataPemeriksaan{
					TanggalPemeriksaan: req.TanggalPemeriksaan,
					JamPemeriksaan:     req.JamPemeriksaan,
					Keluhan:            req.Keluhan,
				},
			}, nil
		},
	}

	handler := pemeriksaan.NewHandler(mockSvc, testEncKey)
	mux := http.NewServeMux()
	noOpMw := func(next http.HandlerFunc) http.HandlerFunc { return next }
	handler.RegisterRoutes(mux, authMw, noOpMw)

	body, _ := json.Marshal(pemeriksaan.SimpanPemeriksaanRequest{
		NoRawat: "2026/09/03/000001",
		DataPemeriksaan: pemeriksaan.DataPemeriksaan{
			TanggalPemeriksaan:  now.Format("2006-01-02"),
			JamPemeriksaan:      now.Format("15:04:05"),
			Kesadaran:           pemeriksaan.KesadaranComposMentis,
			Keluhan:             "Nyeri dada",
			Pemeriksaan:         "Cor dbn",
			Penilaian:           "Atypical chest pain",
			Instruksi:           "Bed rest",
			RencanaTindakLanjut: "Observasi IGD",
			Evaluasi:            "Keluhan berkurang",
		},
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/pemeriksaan/ralan/"+encKunjungan, bytes.NewReader(body))
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("Expected status 201 Created, got %d: %s", rr.Code, rr.Body.String())
	}
}

func TestPemeriksaanHandler_DetailDanHapusPemeriksaan(t *testing.T) {
	encKunjungan, _ := crypto.Encrypt("2026/09/03/000001", testEncKey)
	plainIdPem := "2026/09/03/000001~2026-09-03~09:00:00"
	encIdPem, _ := crypto.Encrypt(plainIdPem, testEncKey)

	mockSvc := &mockPemeriksaanService{
		detailPemeriksaanFn: func(ctx context.Context, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut) (*pemeriksaan.Pemeriksaan, error) {
			return &pemeriksaan.Pemeriksaan{
				NoRawat: id.NoRawat,
				DataPemeriksaan: pemeriksaan.DataPemeriksaan{
					TanggalPemeriksaan: id.TanggalPemeriksaan,
					JamPemeriksaan:     id.JamPemeriksaan,
					Kesadaran:          pemeriksaan.KesadaranComposMentis,
				},
			}, nil
		},
		hapusPemeriksaanFn: func(ctx context.Context, kodeDokter string, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut) error {
			return nil
		},
	}

	handler := pemeriksaan.NewHandler(mockSvc, testEncKey)
	mux := http.NewServeMux()
	noOpMw := func(next http.HandlerFunc) http.HandlerFunc { return next }
	handler.RegisterRoutes(mux, authMw, noOpMw)

	reqDetail := httptest.NewRequest(http.MethodGet, "/api/v1/pemeriksaan/ralan/"+encKunjungan+"/"+encIdPem, nil)
	rrDetail := httptest.NewRecorder()
	mux.ServeHTTP(rrDetail, reqDetail)
	if rrDetail.Code != http.StatusOK {
		t.Fatalf("Expected detail 200, got %d: %s", rrDetail.Code, rrDetail.Body.String())
	}

	reqHapus := httptest.NewRequest(http.MethodDelete, "/api/v1/pemeriksaan/ralan/"+encKunjungan+"/"+encIdPem, nil)
	rrHapus := httptest.NewRecorder()
	mux.ServeHTTP(rrHapus, reqHapus)
	if rrHapus.Code != http.StatusOK {
		t.Fatalf("Expected hapus 200, got %d: %s", rrHapus.Code, rrHapus.Body.String())
	}

	reqInvalid := httptest.NewRequest(http.MethodGet, "/api/v1/pemeriksaan/invalid_unit/"+encKunjungan, nil)
	rrInvalid := httptest.NewRecorder()
	mux.ServeHTTP(rrInvalid, reqInvalid)
	if rrInvalid.Code != http.StatusBadRequest {
		t.Fatalf("Expected status 400 Bad Request for invalid status_lanjut, got %d: %s", rrInvalid.Code, rrInvalid.Body.String())
	}
}

func TestPemeriksaanHandler_KesadaranEnumAndStatusLanjut(t *testing.T) {
	encKunjungan, _ := crypto.Encrypt("2026/09/03/000001", testEncKey)
	plainIdPem := "2026/09/03/000001~2026-09-03~09:00:00"
	encIdPem, _ := crypto.Encrypt(plainIdPem, testEncKey)
	now := time.Now()

	var capturedKesadaran pemeriksaan.Kesadaran
	mockSvc := &mockPemeriksaanService{
		daftarKesadaranFn: func(ctx context.Context) []pemeriksaan.OpsiReferensi {
			return []pemeriksaan.OpsiReferensi{{Value: "Somnolence", Label: "Somnolence"}}
		},
		daftarKesadaranByStatusFn: func(ctx context.Context, statusLanjut shared.StatusLanjut) []pemeriksaan.OpsiReferensi {
			if statusLanjut == shared.StatusLanjutRawatInap {
				return []pemeriksaan.OpsiReferensi{
					{Value: "Somnolence", Label: "Somnolence"},
					{Value: "Undersedasi", Label: "Undersedasi"},
					{Value: "-", Label: "-"},
				}
			}
			return []pemeriksaan.OpsiReferensi{{Value: "Somnolence", Label: "Somnolence"}}
		},
		simpanPemeriksaanFn: func(ctx context.Context, kodeDokter string, statusLanjut shared.StatusLanjut, req pemeriksaan.SimpanPemeriksaanRequest) (*pemeriksaan.Pemeriksaan, error) {
			capturedKesadaran = req.Kesadaran
			return &pemeriksaan.Pemeriksaan{NoRawat: req.NoRawat, DataPemeriksaan: req.DataPemeriksaan}, nil
		},
		updatePemeriksaanFn: func(ctx context.Context, kodeDokter string, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut, req pemeriksaan.UpdatePemeriksaanRequest) (*pemeriksaan.Pemeriksaan, error) {
			capturedKesadaran = req.Kesadaran
			return &pemeriksaan.Pemeriksaan{NoRawat: id.NoRawat, DataPemeriksaan: req.DataPemeriksaan}, nil
		},
	}

	handler := pemeriksaan.NewHandler(mockSvc, testEncKey)
	mux := http.NewServeMux()
	noOpMw := func(next http.HandlerFunc) http.HandlerFunc { return next }
	handler.RegisterRoutes(mux, authMw, noOpMw)

	t.Run("GET /kesadaran mendukung query opsional status_lanjut dan menolak nilai tidak valid", func(t *testing.T) {
		rrDefault := httptest.NewRecorder()
		mux.ServeHTTP(rrDefault, httptest.NewRequest(http.MethodGet, "/api/v1/pemeriksaan/kesadaran", nil))
		if rrDefault.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", rrDefault.Code)
		}

		rrRanap := httptest.NewRecorder()
		mux.ServeHTTP(rrRanap, httptest.NewRequest(http.MethodGet, "/api/v1/pemeriksaan/kesadaran?status_lanjut=ranap", nil))
		if rrRanap.Code != http.StatusOK {
			t.Fatalf("expected 200 for ranap, got %d", rrRanap.Code)
		}

		rrBad := httptest.NewRecorder()
		mux.ServeHTTP(rrBad, httptest.NewRequest(http.MethodGet, "/api/v1/pemeriksaan/kesadaran?status_lanjut=igd_salah", nil))
		if rrBad.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 for invalid status_lanjut, got %d", rrBad.Code)
		}
	})

	t.Run("POST ralan menormalisasi Somnolen -> Somnolence dan Koma -> Coma", func(t *testing.T) {
		for legacy, expected := range map[string]pemeriksaan.Kesadaran{
			"Somnolen": pemeriksaan.KesadaranSomnolence,
			"Koma":     pemeriksaan.KesadaranComa,
		} {
			body, _ := json.Marshal(map[string]any{
				"no_rawat":              "2026/09/03/000001",
				"tanggal_pemeriksaan":   now.Format("2006-01-02"),
				"jam_pemeriksaan":       now.Add(-1 * time.Minute).Format("15:04:05"),
				"kesadaran":             legacy,
				"keluhan":               "Lemas",
				"pemeriksaan":           "TD turun",
				"penilaian":             "Penurunan kesadaran",
				"rencana_tindak_lanjut": "Observasi",
				"instruksi":             "O2",
				"evaluasi":              "Ketat",
			})
			rr := httptest.NewRecorder()
			mux.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/v1/pemeriksaan/ralan/"+encKunjungan, bytes.NewReader(body)))
			if rr.Code != http.StatusCreated {
				t.Fatalf("expected 201 for legacy %q, got %d: %s", legacy, rr.Code, rr.Body.String())
			}
			if capturedKesadaran != expected {
				t.Fatalf("expected normalized kesadaran %q, got %q", expected, capturedKesadaran)
			}
		}
	})

	t.Run("POST ralan menolak Undersedasi dan '-', sedangkan PUT ranap mengizinkannya", func(t *testing.T) {
		for _, ranapOnly := range []string{"Undersedasi", "-"} {
			bodyPost, _ := json.Marshal(map[string]any{
				"no_rawat":              "2026/09/03/000001",
				"tanggal_pemeriksaan":   now.Format("2006-01-02"),
				"jam_pemeriksaan":       now.Add(-1 * time.Minute).Format("15:04:05"),
				"kesadaran":             ranapOnly,
				"keluhan":               "Keluhan",
				"pemeriksaan":           "Pemeriksaan",
				"penilaian":             "Penilaian",
				"rencana_tindak_lanjut": "RTL",
				"instruksi":             "Instruksi",
				"evaluasi":              "Evaluasi",
			})
			rrRalan := httptest.NewRecorder()
			mux.ServeHTTP(rrRalan, httptest.NewRequest(http.MethodPost, "/api/v1/pemeriksaan/ralan/"+encKunjungan, bytes.NewReader(bodyPost)))
			if rrRalan.Code != http.StatusBadRequest {
				t.Fatalf("expected 400 on ralan for %q, got %d", ranapOnly, rrRalan.Code)
			}

			rrRanap := httptest.NewRecorder()
			mux.ServeHTTP(rrRanap, httptest.NewRequest(http.MethodPut, "/api/v1/pemeriksaan/ranap/"+encKunjungan+"/"+encIdPem, bytes.NewReader(bodyPost)))
			if rrRanap.Code != http.StatusOK {
				t.Fatalf("expected 200 on ranap for %q, got %d: %s", ranapOnly, rrRanap.Code, rrRanap.Body.String())
			}
		}
	})
}

func TestPemeriksaanHandler_SimpanOrderSanitizeValidateThenNoRawatCheck(t *testing.T) {
	encKunjungan, _ := crypto.Encrypt("2026/09/03/000001", testEncKey)
	now := time.Now()
	mockSvc := &mockPemeriksaanService{
		simpanPemeriksaanFn: func(ctx context.Context, kodeDokter string, statusLanjut shared.StatusLanjut, req pemeriksaan.SimpanPemeriksaanRequest) (*pemeriksaan.Pemeriksaan, error) {
			return &pemeriksaan.Pemeriksaan{NoRawat: req.NoRawat, DataPemeriksaan: req.DataPemeriksaan}, nil
		},
	}

	handler := pemeriksaan.NewHandler(mockSvc, testEncKey)
	mux := http.NewServeMux()
	noOpMw := func(next http.HandlerFunc) http.HandlerFunc { return next }
	handler.RegisterRoutes(mux, authMw, noOpMw)

	t.Run("no_rawat dengan spasi tetap lolos karena Sanitize dijalankan sebelum cek mismatch", func(t *testing.T) {
		body, _ := json.Marshal(map[string]any{
			"no_rawat":              "  2026/09/03/000001  ",
			"tanggal_pemeriksaan":   now.Format("2006-01-02"),
			"jam_pemeriksaan":       now.Format("15:04:05"),
			"kesadaran":             "Compos Mentis",
			"keluhan":               "Demam",
			"pemeriksaan":           "Normal",
			"penilaian":             "Febris",
			"rencana_tindak_lanjut": "Kontrol",
			"instruksi":             "Istirahat",
			"evaluasi":              "Baik",
		})
		rr := httptest.NewRecorder()
		mux.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/v1/pemeriksaan/ralan/"+encKunjungan, bytes.NewReader(body)))
		if rr.Code != http.StatusCreated {
			t.Fatalf("expected 201, got %d: %s", rr.Code, rr.Body.String())
		}
	})

	t.Run("no_rawat kosong mengembalikan validation error bukan mismatch", func(t *testing.T) {
		body, _ := json.Marshal(map[string]any{
			"no_rawat":              "",
			"kesadaran":             "Compos Mentis",
			"keluhan":               "Demam",
			"pemeriksaan":           "Normal",
			"penilaian":             "Febris",
			"rencana_tindak_lanjut": "Kontrol",
			"instruksi":             "Istirahat",
			"evaluasi":              "Baik",
		})
		rr := httptest.NewRecorder()
		mux.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/v1/pemeriksaan/ralan/"+encKunjungan, bytes.NewReader(body)))
		if rr.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d: %s", rr.Code, rr.Body.String())
		}
		var resp struct {
			Message string            `json:"message"`
			Errors  map[string]string `json:"errors"`
		}
		_ = json.Unmarshal(rr.Body.Bytes(), &resp)
		if resp.Message != "Validasi gagal" {
			t.Fatalf("expected validation error message, got %q (%s)", resp.Message, rr.Body.String())
		}
	})

	t.Run("no_rawat tidak cocok mengembalikan pesan mismatch yang benar", func(t *testing.T) {
		body, _ := json.Marshal(map[string]any{
			"no_rawat":              "2026/09/03/999999",
			"tanggal_pemeriksaan":   now.Format("2006-01-02"),
			"jam_pemeriksaan":       now.Format("15:04:05"),
			"kesadaran":             "Compos Mentis",
			"keluhan":               "Demam",
			"pemeriksaan":           "Normal",
			"penilaian":             "Febris",
			"rencana_tindak_lanjut": "Kontrol",
			"instruksi":             "Istirahat",
			"evaluasi":              "Baik",
		})
		rr := httptest.NewRecorder()
		mux.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/v1/pemeriksaan/ralan/"+encKunjungan, bytes.NewReader(body)))
		if rr.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d: %s", rr.Code, rr.Body.String())
		}
		var resp struct {
			Message string `json:"message"`
		}
		_ = json.Unmarshal(rr.Body.Bytes(), &resp)
		if resp.Message != "Nomor rawat pada data pemeriksaan tidak sesuai dengan ID kunjungan" {
			t.Fatalf("unexpected mismatch message: %q", resp.Message)
		}
	})
}
