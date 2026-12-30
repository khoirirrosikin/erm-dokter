package pemeriksaan_test

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"erm-dokter/internal/pemeriksaan"
	"erm-dokter/internal/pkg/logger"
	"erm-dokter/internal/rawatinap"
	"erm-dokter/internal/rawatjalan"
	"erm-dokter/internal/shared"
	"erm-dokter/internal/shared/apperror"
)

type mockRepository struct {
	daftarPemeriksaanFunc func(ctx context.Context, listNoRawat []string, statusLanjut shared.StatusLanjut, filter pemeriksaan.FilterDaftarPemeriksaan) ([]pemeriksaan.Pemeriksaan, int, error)
	detailPemeriksaanFunc func(ctx context.Context, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut) (*pemeriksaan.Pemeriksaan, error)
	simpanPemeriksaanFunc func(ctx context.Context, kodeDokter string, statusLanjut shared.StatusLanjut, req pemeriksaan.SimpanPemeriksaanRequest) error
	updatePemeriksaanFunc func(ctx context.Context, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut, req pemeriksaan.UpdatePemeriksaanRequest) error
	hapusPemeriksaanFunc  func(ctx context.Context, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut) error
}

func (m *mockRepository) DaftarPemeriksaan(ctx context.Context, listNoRawat []string, statusLanjut shared.StatusLanjut, filter pemeriksaan.FilterDaftarPemeriksaan) ([]pemeriksaan.Pemeriksaan, int, error) {
	if m.daftarPemeriksaanFunc != nil {
		return m.daftarPemeriksaanFunc(ctx, listNoRawat, statusLanjut, filter)
	}
	return []pemeriksaan.Pemeriksaan{}, 0, nil
}

func (m *mockRepository) DetailPemeriksaan(ctx context.Context, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut) (*pemeriksaan.Pemeriksaan, error) {
	if m.detailPemeriksaanFunc != nil {
		return m.detailPemeriksaanFunc(ctx, id, statusLanjut)
	}
	return nil, nil
}

func (m *mockRepository) SimpanPemeriksaan(ctx context.Context, kodeDokter string, statusLanjut shared.StatusLanjut, req pemeriksaan.SimpanPemeriksaanRequest) error {
	if m.simpanPemeriksaanFunc != nil {
		return m.simpanPemeriksaanFunc(ctx, kodeDokter, statusLanjut, req)
	}
	return nil
}

func (m *mockRepository) UpdatePemeriksaan(ctx context.Context, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut, req pemeriksaan.UpdatePemeriksaanRequest) error {
	if m.updatePemeriksaanFunc != nil {
		return m.updatePemeriksaanFunc(ctx, id, statusLanjut, req)
	}
	return nil
}

func (m *mockRepository) HapusPemeriksaan(ctx context.Context, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut) error {
	if m.hapusPemeriksaanFunc != nil {
		return m.hapusPemeriksaanFunc(ctx, id, statusLanjut)
	}
	return nil
}

type mockRawatJalanService struct {
	rawatjalan.Service
	riwayatKunjunganPasienFunc func(ctx context.Context, noRM string) ([]rawatjalan.KunjunganRawatJalan, error)
	getWaktuRegistrasiFunc     func(ctx context.Context, noRawat string) (string, string, bool, error)
	getWaktuAcuanRalanFunc     func(ctx context.Context, noRawat string, waktuRegistrasi time.Time) (time.Time, string, error)
	getInfoRegistrasiFunc      func(ctx context.Context, noRawat string) (*rawatjalan.InfoRegistrasiPasien, error)
	cekAksesKunjunganFunc      func(ctx context.Context, noRawat, kodeDokter string) (bool, bool, error)
}

func (m *mockRawatJalanService) CekAksesKunjungan(ctx context.Context, noRawat, kodeDokter string) (bool, bool, error) {
	if m.cekAksesKunjunganFunc != nil {
		return m.cekAksesKunjunganFunc(ctx, noRawat, kodeDokter)
	}
	return true, true, nil
}

func (m *mockRawatJalanService) RiwayatKunjunganPasien(ctx context.Context, noRM string) ([]rawatjalan.KunjunganRawatJalan, error) {
	if m.riwayatKunjunganPasienFunc != nil {
		return m.riwayatKunjunganPasienFunc(ctx, noRM)
	}
	return []rawatjalan.KunjunganRawatJalan{}, nil
}

func (m *mockRawatJalanService) GetWaktuRegistrasi(ctx context.Context, noRawat string) (string, string, bool, error) {
	if m.getWaktuRegistrasiFunc != nil {
		return m.getWaktuRegistrasiFunc(ctx, noRawat)
	}
	now := time.Now()
	return now.Format("2006-01-02"), now.Add(-1 * time.Hour).Format("15:04:05"), true, nil
}

func (m *mockRawatJalanService) GetWaktuAcuanRalan(ctx context.Context, noRawat string, waktuRegistrasi time.Time) (time.Time, string, error) {
	if m.getWaktuAcuanRalanFunc != nil {
		return m.getWaktuAcuanRalanFunc(ctx, noRawat, waktuRegistrasi)
	}
	return waktuRegistrasi, "registrasi", nil
}

func (m *mockRawatJalanService) GetInfoRegistrasi(ctx context.Context, noRawat string) (*rawatjalan.InfoRegistrasiPasien, error) {
	if m.getInfoRegistrasiFunc != nil {
		return m.getInfoRegistrasiFunc(ctx, noRawat)
	}
	tgl, jam, exists, err := m.GetWaktuRegistrasi(ctx, noRawat)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, nil
	}
	return &rawatjalan.InfoRegistrasiPasien{
		TanggalRegistrasi: tgl,
		JamRegistrasi:     jam,
		KodePenjamin:      "UMU",
		StatusBayar:       "Belum Bayar",
		StatusPemeriksaan: "Belum",
	}, nil
}

type mockRawatInapService struct {
	rawatinap.Service
	cekStatusKamarInapFunc     func(ctx context.Context, noRawat string) (bool, bool, error)
	getWaktuKeluarTerakhirFunc func(ctx context.Context, noRawat string) (string, string, error)
}

func (m *mockRawatInapService) CekStatusKamarInap(ctx context.Context, noRawat string) (bool, bool, error) {
	if m.cekStatusKamarInapFunc != nil {
		return m.cekStatusKamarInapFunc(ctx, noRawat)
	}
	return false, false, nil
}

func (m *mockRawatInapService) GetWaktuKeluarTerakhir(ctx context.Context, noRawat string) (string, string, error) {
	if m.getWaktuKeluarTerakhirFunc != nil {
		return m.getWaktuKeluarTerakhirFunc(ctx, noRawat)
	}
	return "", "", nil
}

func TestDaftarKesadaran(t *testing.T) {
	repo := &mockRepository{}
	rjRepo := &mockRawatJalanService{}
	mockRI := &mockRawatInapService{}
	log := logger.New()
	svc := pemeriksaan.NewService(repo, rjRepo, mockRI, 48, log)

	daftar := svc.DaftarKesadaran(context.Background())
	if len(daftar) != 11 {
		t.Fatalf("expected 11 items in daftar kesadaran, got %d", len(daftar))
	}

	expectedRalan := map[string]bool{
		"Compos Mentis": true,
		"Somnolence":    true,
		"Sopor":         true,
		"Coma":          true,
		"Alert":         true,
		"Confusion":     true,
		"Voice":         true,
		"Pain":          true,
		"Unresponsive":  true,
		"Apatis":        true,
		"Delirium":      true,
	}
	for _, item := range daftar {
		if item.Value != item.Label {
			t.Errorf("expected Value == Label, got %q vs %q", item.Value, item.Label)
		}
		if !expectedRalan[item.Value] {
			t.Errorf("unexpected value %q in default/ralan daftar kesadaran", item.Value)
		}
	}

	daftarRanap := svc.DaftarKesadaranByStatus(context.Background(), shared.StatusLanjutRawatInap)
	if len(daftarRanap) != 13 {
		t.Fatalf("expected 13 items in ranap daftar kesadaran, got %d", len(daftarRanap))
	}
	foundUndersedasi := false
	foundStrip := false
	for _, item := range daftarRanap {
		if item.Value == "Undersedasi" {
			foundUndersedasi = true
		}
		if item.Value == "-" {
			foundStrip = true
		}
	}
	if !foundUndersedasi || !foundStrip {
		t.Fatalf("expected ranap daftar kesadaran to include 'Undersedasi' and '-', got %+v", daftarRanap)
	}
}

func TestSimpanPemeriksaan_SuccessRalan(t *testing.T) {
	called := false
	repo := &mockRepository{
		simpanPemeriksaanFunc: func(ctx context.Context, kodeDokter string, statusLanjut shared.StatusLanjut, req pemeriksaan.SimpanPemeriksaanRequest) error {
			called = true
			if kodeDokter != "DK001" {
				t.Errorf("expected kodeDokter 'DK001', got '%s'", kodeDokter)
			}
			if statusLanjut != shared.StatusLanjutRawatJalan {
				t.Errorf("expected statusLanjut 'Ralan', got '%s'", statusLanjut)
			}
			if req.NoRawat != "2026/04/22/036934" {
				t.Errorf("expected no_rawat '2026/04/22/036934', got '%s'", req.NoRawat)
			}
			return nil
		},
		detailPemeriksaanFunc: func(ctx context.Context, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut) (*pemeriksaan.Pemeriksaan, error) {
			return &pemeriksaan.Pemeriksaan{
				NoRawat: id.NoRawat,
				DataPemeriksaan: pemeriksaan.DataPemeriksaan{
					TanggalPemeriksaan:  id.TanggalPemeriksaan,
					JamPemeriksaan:      id.JamPemeriksaan,
					Kesadaran:           pemeriksaan.KesadaranComposMentis,
					Keluhan:             "Demam",
					Pemeriksaan:         "Normal",
					Penilaian:           "Febris",
					RencanaTindakLanjut: "Istirahat",
					Instruksi:           "Minum obat",
					Evaluasi:            "Stabil",
				},
				KodeDokterPetugas: "DK001",
				StatusLanjut:      statusLanjut,
			}, nil
		},
	}
	rjRepo := &mockRawatJalanService{}
	mockRI := &mockRawatInapService{}
	log := logger.New()
	svc := pemeriksaan.NewService(repo, rjRepo, mockRI, 48, log)

	now := time.Now()
	req := pemeriksaan.SimpanPemeriksaanRequest{
		NoRawat: "2026/04/22/036934",
		DataPemeriksaan: pemeriksaan.DataPemeriksaan{
			TanggalPemeriksaan:  now.Format("2006-01-02"),
			JamPemeriksaan:      now.Format("15:04:05"),
			Kesadaran:           pemeriksaan.KesadaranComposMentis,
			Keluhan:             "Demam",
			Pemeriksaan:         "Normal",
			Penilaian:           "Febris",
			RencanaTindakLanjut: "Istirahat",
			Instruksi:           "Minum obat",
			Evaluasi:            "Stabil",
		},
	}

	res, err := svc.SimpanPemeriksaan(context.Background(), "DK001", shared.StatusLanjutRawatJalan, req)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if !called {
		t.Error("expected repository SimpanPemeriksaan to be called")
	}
	if res == nil {
		t.Fatal("expected returned Pemeriksaan object, got nil")
	}
	if res.NoRawat != "2026/04/22/036934" {
		t.Errorf("expected NoRawat '2026/04/22/036934', got '%s'", res.NoRawat)
	}
}

func TestSimpanPemeriksaan_ValidationError(t *testing.T) {

	req := pemeriksaan.SimpanPemeriksaanRequest{
		NoRawat: "",
		DataPemeriksaan: pemeriksaan.DataPemeriksaan{
			Kesadaran: "KesadaranPalsu",
		},
	}

	valErr := req.Validate()
	if valErr == nil {
		t.Fatal("expected validation error, got nil")
	}

	if _, exists := valErr.Fields["no_rawat"]; !exists {
		t.Error("expected validation error for 'no_rawat'")
	}
	if _, exists := valErr.Fields["kesadaran"]; !exists {
		t.Error("expected validation error for 'kesadaran'")
	}
	if _, exists := valErr.Fields["keluhan"]; !exists {
		t.Error("expected validation error for 'keluhan'")
	}
}

func TestSimpanPemeriksaan_RepoError(t *testing.T) {
	now := time.Now()
	repo := &mockRepository{
		simpanPemeriksaanFunc: func(ctx context.Context, kodeDokter string, statusLanjut shared.StatusLanjut, req pemeriksaan.SimpanPemeriksaanRequest) error {
			return errors.New("db error")
		},
	}
	rjRepo := &mockRawatJalanService{
		getWaktuRegistrasiFunc: func(ctx context.Context, noRawat string) (string, string, bool, error) {
			reg := now.Add(-1 * time.Hour)
			return reg.Format("2006-01-02"), reg.Format("15:04:05"), true, nil
		},
	}
	mockRI := &mockRawatInapService{}
	log := logger.New()
	svc := pemeriksaan.NewService(repo, rjRepo, mockRI, 48, log)

	req := pemeriksaan.SimpanPemeriksaanRequest{
		NoRawat: "2026/04/22/036934",
		DataPemeriksaan: pemeriksaan.DataPemeriksaan{
			TanggalPemeriksaan:  now.Format("2006-01-02"),
			JamPemeriksaan:      now.Format("15:04:05"),
			Kesadaran:           pemeriksaan.KesadaranComposMentis,
			Keluhan:             "Demam",
			Pemeriksaan:         "Normal",
			Penilaian:           "Febris",
			RencanaTindakLanjut: "Istirahat",
			Instruksi:           "Minum obat",
			Evaluasi:            "Stabil",
		},
	}

	_, err := svc.SimpanPemeriksaan(context.Background(), "DK001", shared.StatusLanjutRawatJalan, req)
	if err == nil {
		t.Fatal("expected repo error, got nil")
	}
}

func TestSimpanPemeriksaan_SuhuTubuhValidation(t *testing.T) {
	baseReq := pemeriksaan.SimpanPemeriksaanRequest{
		NoRawat: "2026/04/22/036934",
		DataPemeriksaan: pemeriksaan.DataPemeriksaan{
			TanggalPemeriksaan:  "2026-04-23",
			JamPemeriksaan:      "12:10:00",
			Kesadaran:           pemeriksaan.KesadaranComposMentis,
			Keluhan:             "Demam",
			Pemeriksaan:         "Normal",
			Penilaian:           "Febris",
			RencanaTindakLanjut: "Istirahat",
			Instruksi:           "Minum obat",
			Evaluasi:            "Stabil",
		},
	}

	reqNonNumeric := baseReq
	reqNonNumeric.SuhuTubuh = "36.A"
	if errs := reqNonNumeric.Validate(); errs == nil {
		t.Fatal("expected error for non-numeric suhu tubuh, got nil")
	}

	reqTooLow := baseReq
	reqTooLow.SuhuTubuh = "20.0"
	if errs := reqTooLow.Validate(); errs == nil {
		t.Fatal("expected error for too low suhu tubuh, got nil")
	}

	reqTooHigh := baseReq
	reqTooHigh.SuhuTubuh = "48.5"
	if errs := reqTooHigh.Validate(); errs == nil {
		t.Fatal("expected error for too high suhu tubuh, got nil")
	}

	reqValidComma := baseReq
	reqValidComma.SuhuTubuh = "36,8"
	reqValidComma.Sanitize()
	if errs := reqValidComma.Validate(); errs != nil {
		t.Fatalf("expected nil error for valid suhu tubuh with comma, got %v", errs)
	}
}

func TestSimpanPemeriksaan_TTVValidation(t *testing.T) {
	baseReq := pemeriksaan.SimpanPemeriksaanRequest{
		NoRawat: "2026/04/22/036934",
		DataPemeriksaan: pemeriksaan.DataPemeriksaan{
			TanggalPemeriksaan:  "2026-04-23",
			JamPemeriksaan:      "12:10:00",
			Kesadaran:           pemeriksaan.KesadaranComposMentis,
			Keluhan:             "Demam",
			Pemeriksaan:         "Normal",
			Penilaian:           "Febris",
			RencanaTindakLanjut: "Istirahat",
			Instruksi:           "Minum obat",
			Evaluasi:            "Stabil",
		},
	}

	reqTensiNoSlash := baseReq
	reqTensiNoSlash.Tensi = "12080"
	if errs := reqTensiNoSlash.Validate(); errs == nil {
		t.Fatal("expected error for tensi without slash, got nil")
	}

	reqTensiInvalid := baseReq
	reqTensiInvalid.Tensi = "80/120"
	if errs := reqTensiInvalid.Validate(); errs == nil {
		t.Fatal("expected error for sistolik <= diastolik, got nil")
	}

	reqTensiValid := baseReq
	reqTensiValid.Tensi = "120/80"
	if errs := reqTensiValid.Validate(); errs != nil {
		t.Fatalf("expected nil error for valid tensi, got %v", errs)
	}

	reqNadiInvalid := baseReq
	reqNadiInvalid.Nadi = "400"
	if errs := reqNadiInvalid.Validate(); errs == nil {
		t.Fatal("expected error for nadi > 300, got nil")
	}

	reqRespInvalid := baseReq
	reqRespInvalid.Respirasi = "150"
	if errs := reqRespInvalid.Validate(); errs == nil {
		t.Fatal("expected error for respirasi > 100, got nil")
	}

	reqTBInvalid := baseReq
	reqTBInvalid.TinggiBadan = "350"
	if errs := reqTBInvalid.Validate(); errs == nil {
		t.Fatal("expected error for tinggi badan > 250, got nil")
	}

	reqBBValid := baseReq
	reqBBValid.BeratBadan = "65,5"
	reqBBValid.Sanitize()
	if errs := reqBBValid.Validate(); errs != nil {
		t.Fatalf("expected nil error for valid berat badan, got %v", errs)
	}
}

func TestSimpanPemeriksaan_WaktuMasaDepanValidation(t *testing.T) {
	baseReq := pemeriksaan.SimpanPemeriksaanRequest{
		NoRawat: "2026/04/22/036934",
		DataPemeriksaan: pemeriksaan.DataPemeriksaan{
			Kesadaran:           pemeriksaan.KesadaranComposMentis,
			Keluhan:             "Demam",
			Pemeriksaan:         "Normal",
			Penilaian:           "Febris",
			RencanaTindakLanjut: "Istirahat",
			Instruksi:           "Minum obat",
			Evaluasi:            "Stabil",
		},
	}

	besok := time.Now().AddDate(0, 0, 1)
	reqFutureDate := baseReq
	reqFutureDate.TanggalPemeriksaan = besok.Format("2006-01-02")
	reqFutureDate.JamPemeriksaan = "10:00:00"

	valErr := reqFutureDate.Validate()
	if valErr == nil {
		t.Fatal("expected error for future examination date, got nil")
	}
	if _, exists := valErr.Fields["tanggal_pemeriksaan"]; !exists {
		t.Error("expected validation error on 'tanggal_pemeriksaan'")
	}

	nanti := time.Now().Add(2 * time.Hour)
	reqFutureTime := baseReq
	reqFutureTime.TanggalPemeriksaan = nanti.Format("2006-01-02")
	reqFutureTime.JamPemeriksaan = nanti.Format("15:04:05")

	valErr = reqFutureTime.Validate()
	if valErr == nil {
		t.Fatal("expected error for future examination time today, got nil")
	}
}

func TestSimpanPemeriksaan_WaktuSebelumRegistrasi(t *testing.T) {
	now := time.Now()
	repo := &mockRepository{}
	rjRepo := &mockRawatJalanService{
		getWaktuRegistrasiFunc: func(ctx context.Context, noRawat string) (string, string, bool, error) {
			reg := now.Add(-1 * time.Hour)
			return reg.Format("2006-01-02"), reg.Format("15:04:05"), true, nil
		},
	}
	mockRI := &mockRawatInapService{}
	log := logger.New()
	svc := pemeriksaan.NewService(repo, rjRepo, mockRI, 48, log)

	periksa := now.Add(-2 * time.Hour)
	req := pemeriksaan.SimpanPemeriksaanRequest{
		NoRawat: "2026/04/22/036934",
		DataPemeriksaan: pemeriksaan.DataPemeriksaan{
			TanggalPemeriksaan:  periksa.Format("2006-01-02"),
			JamPemeriksaan:      periksa.Format("15:04:05"),
			Kesadaran:           pemeriksaan.KesadaranComposMentis,
			Keluhan:             "Demam",
			Pemeriksaan:         "Normal",
			Penilaian:           "Febris",
			RencanaTindakLanjut: "Istirahat",
			Instruksi:           "Minum obat",
			Evaluasi:            "Stabil",
		},
	}

	_, err := svc.SimpanPemeriksaan(context.Background(), "DK001", shared.StatusLanjutRawatJalan, req)
	if err == nil {
		t.Fatal("expected error when examination time is before registration time, got nil")
	}

	valErr, ok := err.(*apperror.ValidationError)
	if !ok {
		t.Fatalf("expected apperror.ValidationError, got %T", err)
	}

	if _, exists := valErr.Fields["tanggal_pemeriksaan"]; !exists {
		t.Error("expected validation error on 'tanggal_pemeriksaan'")
	}
}

func TestSimpanPemeriksaan_RegistrasiNotFound(t *testing.T) {
	repo := &mockRepository{}
	rjRepo := &mockRawatJalanService{
		getWaktuRegistrasiFunc: func(ctx context.Context, noRawat string) (string, string, bool, error) {
			return "", "", false, nil
		},
	}
	mockRI := &mockRawatInapService{}
	log := logger.New()
	svc := pemeriksaan.NewService(repo, rjRepo, mockRI, 48, log)

	now := time.Now()
	req := pemeriksaan.SimpanPemeriksaanRequest{
		NoRawat: "2026/04/22/036934",
		DataPemeriksaan: pemeriksaan.DataPemeriksaan{
			TanggalPemeriksaan:  now.Format("2006-01-02"),
			JamPemeriksaan:      now.Format("15:04:05"),
			Kesadaran:           pemeriksaan.KesadaranComposMentis,
			Keluhan:             "Demam",
			Pemeriksaan:         "Normal",
			Penilaian:           "Febris",
			RencanaTindakLanjut: "Istirahat",
			Instruksi:           "Minum obat",
			Evaluasi:            "Stabil",
		},
	}

	_, err := svc.SimpanPemeriksaan(context.Background(), "DK001", shared.StatusLanjutRawatJalan, req)
	if err == nil {
		t.Fatal("expected NotFoundError when registration not found, got nil")
	}
}

func TestSimpanPemeriksaan_DuplicateEntry(t *testing.T) {
	now := time.Now()
	repo := &mockRepository{
		simpanPemeriksaanFunc: func(ctx context.Context, kodeDokter string, statusLanjut shared.StatusLanjut, req pemeriksaan.SimpanPemeriksaanRequest) error {
			return errors.New("Error 1062 (23000): Duplicate entry '2026/04/22/036934-2026-04-23-12:10:10' for key 'PRIMARY'")
		},
	}
	rjRepo := &mockRawatJalanService{}
	mockRI := &mockRawatInapService{}
	log := logger.New()
	svc := pemeriksaan.NewService(repo, rjRepo, mockRI, 48, log)

	req := pemeriksaan.SimpanPemeriksaanRequest{
		NoRawat: "2026/04/22/036934",
		DataPemeriksaan: pemeriksaan.DataPemeriksaan{
			TanggalPemeriksaan:  now.Format("2006-01-02"),
			JamPemeriksaan:      now.Format("15:04:05"),
			Kesadaran:           pemeriksaan.KesadaranComposMentis,
			Keluhan:             "Demam",
			Pemeriksaan:         "Normal",
			Penilaian:           "Febris",
			RencanaTindakLanjut: "Istirahat",
			Instruksi:           "Minum obat",
			Evaluasi:            "Stabil",
		},
	}

	_, err := svc.SimpanPemeriksaan(context.Background(), "DK001", shared.StatusLanjutRawatJalan, req)
	if err == nil {
		t.Fatal("expected validation error for duplicate entry, got nil")
	}

	valErr, ok := err.(*apperror.ValidationError)
	if !ok {
		t.Fatalf("expected apperror.ValidationError, got %T", err)
	}

	if _, exists := valErr.Fields["jam_pemeriksaan"]; !exists {
		t.Error("expected validation error for 'jam_pemeriksaan'")
	}
}

func TestHapusPemeriksaan_Success(t *testing.T) {
	hapusCalled := false
	now := time.Now()
	repo := &mockRepository{
		detailPemeriksaanFunc: func(ctx context.Context, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut) (*pemeriksaan.Pemeriksaan, error) {
			return &pemeriksaan.Pemeriksaan{
				NoRawat: "2026/04/22/036934",
				DataPemeriksaan: pemeriksaan.DataPemeriksaan{
					TanggalPemeriksaan: now.Format("2006-01-02"),
					JamPemeriksaan:     now.Format("15:04:05"),
				},
				KodeDokterPetugas: "DK001",
				NamaDokterPetugas: "dr. Budi",
			}, nil
		},
		hapusPemeriksaanFunc: func(ctx context.Context, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut) error {
			hapusCalled = true
			return nil
		},
	}
	rjRepo := &mockRawatJalanService{}
	mockRI := &mockRawatInapService{}
	log := logger.New()
	svc := pemeriksaan.NewService(repo, rjRepo, mockRI, 48, log)

	id := pemeriksaan.IdPemeriksaan{
		NoRawat:            "2026/04/22/036934",
		TanggalPemeriksaan: now.Format("2006-01-02"),
		JamPemeriksaan:     now.Format("15:04:05"),
	}

	err := svc.HapusPemeriksaan(context.Background(), "DK001", id, shared.StatusLanjutRawatJalan)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if !hapusCalled {
		t.Error("expected HapusPemeriksaan repository to be called")
	}
}

func TestHapusPemeriksaan_ForbiddenDifferentDoctor(t *testing.T) {
	now := time.Now()
	repo := &mockRepository{
		detailPemeriksaanFunc: func(ctx context.Context, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut) (*pemeriksaan.Pemeriksaan, error) {
			return &pemeriksaan.Pemeriksaan{
				NoRawat: "2026/04/22/036934",
				DataPemeriksaan: pemeriksaan.DataPemeriksaan{
					TanggalPemeriksaan: now.Format("2006-01-02"),
					JamPemeriksaan:     now.Format("15:04:05"),
				},
				KodeDokterPetugas: "DK999",
				NamaDokterPetugas: "dr. Lain",
			}, nil
		},
	}
	rjRepo := &mockRawatJalanService{}
	mockRI := &mockRawatInapService{}
	log := logger.New()
	svc := pemeriksaan.NewService(repo, rjRepo, mockRI, 48, log)

	id := pemeriksaan.IdPemeriksaan{
		NoRawat:            "2026/04/22/036934",
		TanggalPemeriksaan: now.Format("2006-01-02"),
		JamPemeriksaan:     now.Format("15:04:05"),
	}

	err := svc.HapusPemeriksaan(context.Background(), "DK001", id, shared.StatusLanjutRawatJalan)
	if err == nil {
		t.Fatal("expected ForbiddenError when doctor does not match creator, got nil")
	}

	forbiddenErr, ok := err.(*apperror.ForbiddenError)
	if !ok {
		t.Fatalf("expected *apperror.ForbiddenError, got %T", err)
	}

	if forbiddenErr.Message == "" {
		t.Error("expected non-empty forbidden error message")
	}
}

func TestHapusPemeriksaan_MelebihiBatasWaktu(t *testing.T) {

	oldTime := time.Now().Add(-50 * time.Hour)
	repo := &mockRepository{
		detailPemeriksaanFunc: func(ctx context.Context, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut) (*pemeriksaan.Pemeriksaan, error) {
			return &pemeriksaan.Pemeriksaan{
				NoRawat: "2026/04/22/036934",
				DataPemeriksaan: pemeriksaan.DataPemeriksaan{
					TanggalPemeriksaan: oldTime.Format("2006-01-02"),
					JamPemeriksaan:     oldTime.Format("15:04:05"),
				},
				KodeDokterPetugas: "DK001",
				NamaDokterPetugas: "dr. Budi",
			}, nil
		},
	}
	rjRepo := &mockRawatJalanService{
		getWaktuRegistrasiFunc: func(ctx context.Context, noRawat string) (string, string, bool, error) {
			return oldTime.Format("2006-01-02"), oldTime.Format("15:04:05"), true, nil
		},
	}
	mockRI := &mockRawatInapService{}
	log := logger.New()
	svc := pemeriksaan.NewService(repo, rjRepo, mockRI, 48, log)

	id := pemeriksaan.IdPemeriksaan{
		NoRawat:            "2026/04/22/036934",
		TanggalPemeriksaan: oldTime.Format("2006-01-02"),
		JamPemeriksaan:     oldTime.Format("15:04:05"),
	}

	err := svc.HapusPemeriksaan(context.Background(), "DK001", id, shared.StatusLanjutRawatJalan)
	if err == nil {
		t.Fatal("expected ForbiddenError when examination is older than 48 hours, got nil")
	}

	forbiddenErr, ok := err.(*apperror.ForbiddenError)
	if !ok {
		t.Fatalf("expected *apperror.ForbiddenError, got %T", err)
	}

	if forbiddenErr.Message == "" {
		t.Error("expected non-empty forbidden error message")
	}
}

func TestHapusPemeriksaan_NotFound(t *testing.T) {
	repo := &mockRepository{
		detailPemeriksaanFunc: func(ctx context.Context, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut) (*pemeriksaan.Pemeriksaan, error) {
			return nil, nil
		},
	}
	rjRepo := &mockRawatJalanService{}
	mockRI := &mockRawatInapService{}
	log := logger.New()
	svc := pemeriksaan.NewService(repo, rjRepo, mockRI, 48, log)

	id := pemeriksaan.IdPemeriksaan{
		NoRawat:            "2026/04/22/036934",
		TanggalPemeriksaan: "2026-04-23",
		JamPemeriksaan:     "12:10:10",
	}

	err := svc.HapusPemeriksaan(context.Background(), "DK001", id, shared.StatusLanjutRawatJalan)
	if err == nil {
		t.Fatal("expected NotFoundError when examination does not exist, got nil")
	}
}

func TestUpdatePemeriksaan_SuccessRalan(t *testing.T) {
	updateCalled := false
	now := time.Now()
	repo := &mockRepository{
		detailPemeriksaanFunc: func(ctx context.Context, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut) (*pemeriksaan.Pemeriksaan, error) {
			return &pemeriksaan.Pemeriksaan{
				NoRawat: "2026/04/22/036934",
				DataPemeriksaan: pemeriksaan.DataPemeriksaan{
					TanggalPemeriksaan: now.Format("2006-01-02"),
					JamPemeriksaan:     now.Format("15:04:05"),
					Keluhan:            "Keluhan awal",
				},
				KodeDokterPetugas: "DK001",
				NamaDokterPetugas: "dr. Budi",
				StatusLanjut:      shared.StatusLanjutRawatJalan,
			}, nil
		},
		updatePemeriksaanFunc: func(ctx context.Context, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut, req pemeriksaan.UpdatePemeriksaanRequest) error {
			updateCalled = true
			if req.Keluhan != "Keluhan diperbarui" {
				t.Errorf("expected keluhan 'Keluhan diperbarui', got '%s'", req.Keluhan)
			}
			if req.TanggalPemeriksaan != now.Format("2006-01-02") {
				t.Errorf("expected tanggal_pemeriksaan '%s', got '%s'", now.Format("2006-01-02"), req.TanggalPemeriksaan)
			}
			return nil
		},
	}
	rjRepo := &mockRawatJalanService{}
	mockRI := &mockRawatInapService{}
	log := logger.New()
	svc := pemeriksaan.NewService(repo, rjRepo, mockRI, 48, log)

	id := pemeriksaan.IdPemeriksaan{
		NoRawat:            "2026/04/22/036934",
		TanggalPemeriksaan: now.Format("2006-01-02"),
		JamPemeriksaan:     now.Format("15:04:05"),
	}

	req := pemeriksaan.UpdatePemeriksaanRequest{
		DataPemeriksaan: pemeriksaan.DataPemeriksaan{
			TanggalPemeriksaan:  now.Format("2006-01-02"),
			JamPemeriksaan:      now.Format("15:04:05"),
			SuhuTubuh:           "36.8",
			Tensi:               "120/80",
			Nadi:                "80",
			Respirasi:           "20",
			TinggiBadan:         "170",
			BeratBadan:          "65",
			SpO2:                "98",
			Gcs:                 "15",
			Kesadaran:           pemeriksaan.KesadaranComposMentis,
			Keluhan:             "Keluhan diperbarui",
			Pemeriksaan:         "Pemeriksaan fisik normal",
			Alergi:              "Tidak ada",
			LingkarPerut:        "80",
			RencanaTindakLanjut: "Kontrol 1 minggu",
			Penilaian:           "Sehat",
			Instruksi:           "Minum air putih",
			Evaluasi:            "Stabil",
		},
	}

	res, err := svc.UpdatePemeriksaan(context.Background(), "DK001", id, shared.StatusLanjutRawatJalan, req)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if !updateCalled {
		t.Error("expected UpdatePemeriksaan repository to be called")
	}
	if res == nil {
		t.Fatal("expected non-nil response")
	}
}

func TestUpdatePemeriksaan_SuccessRanap(t *testing.T) {
	updateCalled := false
	now := time.Now()
	repo := &mockRepository{
		detailPemeriksaanFunc: func(ctx context.Context, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut) (*pemeriksaan.Pemeriksaan, error) {
			return &pemeriksaan.Pemeriksaan{
				NoRawat: "2026/04/22/036934",
				DataPemeriksaan: pemeriksaan.DataPemeriksaan{
					TanggalPemeriksaan: now.Format("2006-01-02"),
					JamPemeriksaan:     now.Format("15:04:05"),
					Keluhan:            "Keluhan ranap awal",
				},
				KodeDokterPetugas: "DK001",
				NamaDokterPetugas: "dr. Budi",
				StatusLanjut:      shared.StatusLanjutRawatInap,
			}, nil
		},
		updatePemeriksaanFunc: func(ctx context.Context, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut, req pemeriksaan.UpdatePemeriksaanRequest) error {
			updateCalled = true
			return nil
		},
	}
	rjRepo := &mockRawatJalanService{}
	mockRI := &mockRawatInapService{
		cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
			return true, true, nil
		},
	}
	log := logger.New()
	svc := pemeriksaan.NewService(repo, rjRepo, mockRI, 48, log)

	id := pemeriksaan.IdPemeriksaan{
		NoRawat:            "2026/04/22/036934",
		TanggalPemeriksaan: now.Format("2006-01-02"),
		JamPemeriksaan:     now.Format("15:04:05"),
	}

	req := pemeriksaan.UpdatePemeriksaanRequest{
		DataPemeriksaan: pemeriksaan.DataPemeriksaan{
			TanggalPemeriksaan:  now.Format("2006-01-02"),
			JamPemeriksaan:      now.Format("15:04:05"),
			SuhuTubuh:           "37.0",
			Tensi:               "110/70",
			Nadi:                "78",
			Respirasi:           "18",
			TinggiBadan:         "170",
			BeratBadan:          "65",
			SpO2:                "99",
			Gcs:                 "15",
			Kesadaran:           pemeriksaan.KesadaranComposMentis,
			Keluhan:             "Keluhan berkurang",
			Pemeriksaan:         "Abdomen supel",
			Alergi:              "Tidak ada",
			RencanaTindakLanjut: "Observasi TTV",
			Penilaian:           "Perbaikan",
			Instruksi:           "Terapi lanjut",
			Evaluasi:            "Segar",
		},
	}

	res, err := svc.UpdatePemeriksaan(context.Background(), "DK001", id, shared.StatusLanjutRawatInap, req)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if !updateCalled {
		t.Error("expected UpdatePemeriksaan repository to be called")
	}
	if res == nil {
		t.Fatal("expected non-nil response")
	}
}

func TestUpdatePemeriksaan_ForbiddenDifferentDoctor(t *testing.T) {
	now := time.Now()
	repo := &mockRepository{
		detailPemeriksaanFunc: func(ctx context.Context, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut) (*pemeriksaan.Pemeriksaan, error) {
			return &pemeriksaan.Pemeriksaan{
				NoRawat: "2026/04/22/036934",
				DataPemeriksaan: pemeriksaan.DataPemeriksaan{
					TanggalPemeriksaan: now.Format("2006-01-02"),
					JamPemeriksaan:     now.Format("15:04:05"),
				},
				KodeDokterPetugas: "DK999",
				NamaDokterPetugas: "dr. Lain",
			}, nil
		},
	}
	rjRepo := &mockRawatJalanService{}
	mockRI := &mockRawatInapService{}
	log := logger.New()
	svc := pemeriksaan.NewService(repo, rjRepo, mockRI, 48, log)

	id := pemeriksaan.IdPemeriksaan{
		NoRawat:            "2026/04/22/036934",
		TanggalPemeriksaan: now.Format("2006-01-02"),
		JamPemeriksaan:     now.Format("15:04:05"),
	}

	req := pemeriksaan.UpdatePemeriksaanRequest{
		DataPemeriksaan: pemeriksaan.DataPemeriksaan{
			TanggalPemeriksaan:  now.Format("2006-01-02"),
			JamPemeriksaan:      now.Format("15:04:05"),
			Kesadaran:           pemeriksaan.KesadaranComposMentis,
			Keluhan:             "Keluhan",
			Pemeriksaan:         "Pemeriksaan",
			Penilaian:           "Penilaian",
			RencanaTindakLanjut: "RTL",
			Instruksi:           "Instruksi",
			Evaluasi:            "Evaluasi",
		},
	}

	_, err := svc.UpdatePemeriksaan(context.Background(), "DK001", id, shared.StatusLanjutRawatJalan, req)
	if err == nil {
		t.Fatal("expected ForbiddenError when doctor does not match creator, got nil")
	}

	forbiddenErr, ok := err.(*apperror.ForbiddenError)
	if !ok {
		t.Fatalf("expected *apperror.ForbiddenError, got %T", err)
	}

	if forbiddenErr.Message == "" {
		t.Error("expected non-empty forbidden error message")
	}
}

func TestUpdatePemeriksaan_ForbiddenMelebihiBatasWaktu(t *testing.T) {
	oldTime := time.Now().Add(-50 * time.Hour)
	repo := &mockRepository{
		detailPemeriksaanFunc: func(ctx context.Context, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut) (*pemeriksaan.Pemeriksaan, error) {
			return &pemeriksaan.Pemeriksaan{
				NoRawat: "2026/04/22/036934",
				DataPemeriksaan: pemeriksaan.DataPemeriksaan{
					TanggalPemeriksaan: oldTime.Format("2006-01-02"),
					JamPemeriksaan:     oldTime.Format("15:04:05"),
				},
				KodeDokterPetugas: "DK001",
				NamaDokterPetugas: "dr. Budi",
			}, nil
		},
	}
	rjRepo := &mockRawatJalanService{
		getWaktuRegistrasiFunc: func(ctx context.Context, noRawat string) (string, string, bool, error) {
			return oldTime.Format("2006-01-02"), oldTime.Format("15:04:05"), true, nil
		},
	}
	mockRI := &mockRawatInapService{}
	log := logger.New()
	svc := pemeriksaan.NewService(repo, rjRepo, mockRI, 48, log)

	id := pemeriksaan.IdPemeriksaan{
		NoRawat:            "2026/04/22/036934",
		TanggalPemeriksaan: oldTime.Format("2006-01-02"),
		JamPemeriksaan:     oldTime.Format("15:04:05"),
	}

	req := pemeriksaan.UpdatePemeriksaanRequest{
		DataPemeriksaan: pemeriksaan.DataPemeriksaan{
			TanggalPemeriksaan:  time.Now().Format("2006-01-02"),
			JamPemeriksaan:      time.Now().Format("15:04:05"),
			Kesadaran:           pemeriksaan.KesadaranComposMentis,
			Keluhan:             "Keluhan",
			Pemeriksaan:         "Pemeriksaan",
			Penilaian:           "Penilaian",
			RencanaTindakLanjut: "RTL",
			Instruksi:           "Instruksi",
			Evaluasi:            "Evaluasi",
		},
	}

	_, err := svc.UpdatePemeriksaan(context.Background(), "DK001", id, shared.StatusLanjutRawatJalan, req)
	if err == nil {
		t.Fatal("expected ForbiddenError when examination is older than 48 hours, got nil")
	}

	forbiddenErr, ok := err.(*apperror.ForbiddenError)
	if !ok {
		t.Fatalf("expected *apperror.ForbiddenError, got %T", err)
	}

	if forbiddenErr.Message == "" {
		t.Error("expected non-empty forbidden error message")
	}
}

func TestUpdatePemeriksaan_NotFound(t *testing.T) {
	repo := &mockRepository{
		detailPemeriksaanFunc: func(ctx context.Context, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut) (*pemeriksaan.Pemeriksaan, error) {
			return nil, nil
		},
	}
	rjRepo := &mockRawatJalanService{}
	mockRI := &mockRawatInapService{}
	log := logger.New()
	svc := pemeriksaan.NewService(repo, rjRepo, mockRI, 48, log)

	id := pemeriksaan.IdPemeriksaan{
		NoRawat:            "2026/04/22/036934",
		TanggalPemeriksaan: "2026-04-23",
		JamPemeriksaan:     "12:10:10",
	}

	req := pemeriksaan.UpdatePemeriksaanRequest{
		DataPemeriksaan: pemeriksaan.DataPemeriksaan{
			TanggalPemeriksaan:  "2026-04-23",
			JamPemeriksaan:      "12:10:10",
			Kesadaran:           pemeriksaan.KesadaranComposMentis,
			Keluhan:             "Keluhan",
			Pemeriksaan:         "Pemeriksaan",
			Penilaian:           "Penilaian",
			RencanaTindakLanjut: "RTL",
			Instruksi:           "Instruksi",
			Evaluasi:            "Evaluasi",
		},
	}

	_, err := svc.UpdatePemeriksaan(context.Background(), "DK001", id, shared.StatusLanjutRawatJalan, req)
	if err == nil {
		t.Fatal("expected NotFoundError when examination does not exist, got nil")
	}
}

func TestUpdatePemeriksaan_ValidationErrors(t *testing.T) {
	req := pemeriksaan.UpdatePemeriksaanRequest{
		DataPemeriksaan: pemeriksaan.DataPemeriksaan{
			TanggalPemeriksaan: "bukan-tanggal",
			JamPemeriksaan:     "bukan-jam",
			Kesadaran:          "KesadaranGhoib",
			SuhuTubuh:          "999.0",
			Tensi:              "100/120",
		},
	}

	valErr := req.Validate()
	if valErr == nil {
		t.Fatal("expected ValidationError, got nil")
	}

	if _, exists := valErr.Fields["tanggal_pemeriksaan"]; !exists {
		t.Error("expected error for 'tanggal_pemeriksaan'")
	}
	if _, exists := valErr.Fields["jam_pemeriksaan"]; !exists {
		t.Error("expected error for 'jam_pemeriksaan'")
	}
	if _, exists := valErr.Fields["kesadaran"]; !exists {
		t.Error("expected error for 'kesadaran'")
	}
	if _, exists := valErr.Fields["suhu_tubuh"]; !exists {
		t.Error("expected error for 'suhu_tubuh'")
	}
	if _, exists := valErr.Fields["tensi"]; !exists {
		t.Error("expected error for 'tensi'")
	}
	if _, exists := valErr.Fields["keluhan"]; !exists {
		t.Error("expected error for 'keluhan'")
	}
}

func TestUpdatePemeriksaan_WaktuSebelumRegistrasi(t *testing.T) {
	now := time.Now()
	repo := &mockRepository{
		detailPemeriksaanFunc: func(ctx context.Context, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut) (*pemeriksaan.Pemeriksaan, error) {
			return &pemeriksaan.Pemeriksaan{
				NoRawat: "2026/04/22/036934",
				DataPemeriksaan: pemeriksaan.DataPemeriksaan{
					TanggalPemeriksaan: now.Format("2006-01-02"),
					JamPemeriksaan:     now.Format("15:04:05"),
				},
				KodeDokterPetugas: "DK001",
				NamaDokterPetugas: "dr. Budi",
			}, nil
		},
	}
	rjRepo := &mockRawatJalanService{
		getWaktuRegistrasiFunc: func(ctx context.Context, noRawat string) (string, string, bool, error) {
			reg := now.Add(-1 * time.Hour)
			return reg.Format("2006-01-02"), reg.Format("15:04:05"), true, nil
		},
	}
	mockRI := &mockRawatInapService{}
	log := logger.New()
	svc := pemeriksaan.NewService(repo, rjRepo, mockRI, 48, log)

	id := pemeriksaan.IdPemeriksaan{
		NoRawat:            "2026/04/22/036934",
		TanggalPemeriksaan: now.Format("2006-01-02"),
		JamPemeriksaan:     now.Format("15:04:05"),
	}

	periksa := now.Add(-2 * time.Hour)
	req := pemeriksaan.UpdatePemeriksaanRequest{
		DataPemeriksaan: pemeriksaan.DataPemeriksaan{
			TanggalPemeriksaan:  periksa.Format("2006-01-02"),
			JamPemeriksaan:      periksa.Format("15:04:05"),
			Kesadaran:           pemeriksaan.KesadaranComposMentis,
			Keluhan:             "Keluhan",
			Pemeriksaan:         "Pemeriksaan",
			Penilaian:           "Penilaian",
			RencanaTindakLanjut: "RTL",
			Instruksi:           "Instruksi",
			Evaluasi:            "Evaluasi",
		},
	}

	_, err := svc.UpdatePemeriksaan(context.Background(), "DK001", id, shared.StatusLanjutRawatJalan, req)
	if err == nil {
		t.Fatal("expected ValidationError for time before registration, got nil")
	}

	valErr, ok := err.(*apperror.ValidationError)
	if !ok {
		t.Fatalf("expected apperror.ValidationError, got %T", err)
	}

	if _, exists := valErr.Fields["tanggal_pemeriksaan"]; !exists {
		t.Error("expected error for 'tanggal_pemeriksaan' when before registration time")
	}
}

func TestUpdatePemeriksaan_DuplicateEntry(t *testing.T) {
	now := time.Now()
	repo := &mockRepository{
		detailPemeriksaanFunc: func(ctx context.Context, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut) (*pemeriksaan.Pemeriksaan, error) {
			return &pemeriksaan.Pemeriksaan{
				NoRawat: "2026/04/22/036934",
				DataPemeriksaan: pemeriksaan.DataPemeriksaan{
					TanggalPemeriksaan: now.Format("2006-01-02"),
					JamPemeriksaan:     now.Format("15:04:05"),
				},
				KodeDokterPetugas: "DK001",
				NamaDokterPetugas: "dr. Budi",
			}, nil
		},
		updatePemeriksaanFunc: func(ctx context.Context, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut, req pemeriksaan.UpdatePemeriksaanRequest) error {
			return errors.New("Error 1062 (23000): Duplicate entry '2026/04/22/036934-2026-04-23 12:10:10' for key 'PRIMARY'")
		},
	}
	rjRepo := &mockRawatJalanService{}
	mockRI := &mockRawatInapService{}
	log := logger.New()
	svc := pemeriksaan.NewService(repo, rjRepo, mockRI, 48, log)

	id := pemeriksaan.IdPemeriksaan{
		NoRawat:            "2026/04/22/036934",
		TanggalPemeriksaan: now.Format("2006-01-02"),
		JamPemeriksaan:     now.Format("15:04:05"),
	}

	req := pemeriksaan.UpdatePemeriksaanRequest{
		DataPemeriksaan: pemeriksaan.DataPemeriksaan{
			TanggalPemeriksaan:  now.Format("2006-01-02"),
			JamPemeriksaan:      now.Format("15:04:05"),
			Kesadaran:           pemeriksaan.KesadaranComposMentis,
			Keluhan:             "Keluhan",
			Pemeriksaan:         "Pemeriksaan",
			Penilaian:           "Penilaian",
			RencanaTindakLanjut: "RTL",
			Instruksi:           "Instruksi",
			Evaluasi:            "Evaluasi",
		},
	}

	_, err := svc.UpdatePemeriksaan(context.Background(), "DK001", id, shared.StatusLanjutRawatJalan, req)
	if err == nil {
		t.Fatal("expected ValidationError for duplicate entry, got nil")
	}

	valErr, ok := err.(*apperror.ValidationError)
	if !ok {
		t.Fatalf("expected apperror.ValidationError, got %T", err)
	}

	if _, exists := valErr.Fields["jam_pemeriksaan"]; !exists {
		t.Error("expected error for 'jam_pemeriksaan' on duplicate entry")
	}
}

func TestDetailPemeriksaan_Success(t *testing.T) {
	id := pemeriksaan.IdPemeriksaan{
		NoRawat:            "2026/04/22/036934",
		TanggalPemeriksaan: "2026-04-23",
		JamPemeriksaan:     "12:10:00",
	}

	repo := &mockRepository{
		detailPemeriksaanFunc: func(ctx context.Context, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut) (*pemeriksaan.Pemeriksaan, error) {
			return &pemeriksaan.Pemeriksaan{
				NoRawat: id.NoRawat,
				DataPemeriksaan: pemeriksaan.DataPemeriksaan{
					TanggalPemeriksaan: id.TanggalPemeriksaan,
					JamPemeriksaan:     id.JamPemeriksaan,
					Kesadaran:          pemeriksaan.KesadaranComposMentis,
				},
				StatusLanjut: statusLanjut,
			}, nil
		},
	}
	rjRepo := &mockRawatJalanService{}
	mockRI := &mockRawatInapService{}
	log := logger.New()
	svc := pemeriksaan.NewService(repo, rjRepo, mockRI, 48, log)

	res, err := svc.DetailPemeriksaan(context.Background(), id, shared.StatusLanjutRawatJalan)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res == nil || res.NoRawat != id.NoRawat {
		t.Errorf("expected pemeriksaan with NoRawat '%s', got %+v", id.NoRawat, res)
	}
}

func TestDetailPemeriksaan_NotFound(t *testing.T) {
	id := pemeriksaan.IdPemeriksaan{
		NoRawat:            "2026/04/22/036934",
		TanggalPemeriksaan: "2026-04-23",
		JamPemeriksaan:     "12:10:00",
	}

	repo := &mockRepository{
		detailPemeriksaanFunc: func(ctx context.Context, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut) (*pemeriksaan.Pemeriksaan, error) {
			return nil, nil
		},
	}
	rjRepo := &mockRawatJalanService{}
	mockRI := &mockRawatInapService{}
	log := logger.New()
	svc := pemeriksaan.NewService(repo, rjRepo, mockRI, 48, log)

	res, err := svc.DetailPemeriksaan(context.Background(), id, shared.StatusLanjutRawatJalan)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if res != nil {
		t.Errorf("expected nil result, got %+v", res)
	}

	var notFoundErr *apperror.NotFoundError
	if !errors.As(err, &notFoundErr) {
		t.Errorf("expected *apperror.NotFoundError, got %T (%v)", err, err)
	}
}

func TestSimpanPemeriksaan_MelebihiBatas48JamRalan(t *testing.T) {
	now := time.Now()
	oldReg := now.Add(-50 * time.Hour)
	repo := &mockRepository{}
	rjRepo := &mockRawatJalanService{
		getWaktuRegistrasiFunc: func(ctx context.Context, noRawat string) (string, string, bool, error) {
			return oldReg.Format("2006-01-02"), oldReg.Format("15:04:05"), true, nil
		},
	}
	mockRI := &mockRawatInapService{
		cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
			return false, false, nil
		},
	}
	log := logger.New()
	svc := pemeriksaan.NewService(repo, rjRepo, mockRI, 48, log)

	req := pemeriksaan.SimpanPemeriksaanRequest{
		NoRawat: "2026/04/22/036934",
		DataPemeriksaan: pemeriksaan.DataPemeriksaan{
			TanggalPemeriksaan:  now.Format("2006-01-02"),
			JamPemeriksaan:      now.Format("15:04:05"),
			Kesadaran:           pemeriksaan.KesadaranComposMentis,
			Keluhan:             "Demam",
			Pemeriksaan:         "Normal",
			Penilaian:           "Febris",
			RencanaTindakLanjut: "Istirahat",
			Instruksi:           "Minum obat",
			Evaluasi:            "Stabil",
		},
	}

	_, err := svc.SimpanPemeriksaan(context.Background(), "DK001", shared.StatusLanjutRawatJalan, req)
	if err == nil {
		t.Fatal("expected ForbiddenError when registration exceeds 48 hours, got nil")
	}
	var forbiddenErr *apperror.ForbiddenError
	if !errors.As(err, &forbiddenErr) {
		t.Fatalf("expected *apperror.ForbiddenError, got %T (%v)", err, err)
	}
}

func TestSimpanPemeriksaan_CheckoutRanap(t *testing.T) {
	now := time.Now()
	repo := &mockRepository{}
	rjRepo := &mockRawatJalanService{}
	mockRI := &mockRawatInapService{
		cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
			return false, true, nil
		},
	}
	log := logger.New()
	svc := pemeriksaan.NewService(repo, rjRepo, mockRI, 48, log)

	req := pemeriksaan.SimpanPemeriksaanRequest{
		NoRawat: "2026/04/22/036934",
		DataPemeriksaan: pemeriksaan.DataPemeriksaan{
			TanggalPemeriksaan:  now.Format("2006-01-02"),
			JamPemeriksaan:      now.Format("15:04:05"),
			Kesadaran:           pemeriksaan.KesadaranComposMentis,
			Keluhan:             "Demam",
			Pemeriksaan:         "Normal",
			Penilaian:           "Febris",
			RencanaTindakLanjut: "Istirahat",
			Instruksi:           "Minum obat",
			Evaluasi:            "Stabil",
		},
	}

	_, err := svc.SimpanPemeriksaan(context.Background(), "DK001", shared.StatusLanjutRawatInap, req)
	if err == nil {
		t.Fatal("expected BusinessError when patient checked out, got nil")
	}
	var bErr *apperror.BusinessError
	if !errors.As(err, &bErr) {
		t.Fatalf("expected *apperror.BusinessError, got %T (%v)", err, err)
	}
	if bErr.Message != "Pasien sudah keluar dari kamar inap" {
		t.Errorf("unexpected error message: %s", bErr.Message)
	}
}

func TestSimpanPemeriksaan_RanapTanpaKamar(t *testing.T) {
	now := time.Now()
	repo := &mockRepository{}
	rjRepo := &mockRawatJalanService{}
	mockRI := &mockRawatInapService{
		cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
			return false, false, nil
		},
	}
	log := logger.New()
	svc := pemeriksaan.NewService(repo, rjRepo, mockRI, 48, log)

	req := pemeriksaan.SimpanPemeriksaanRequest{
		NoRawat: "2026/04/22/036934",
		DataPemeriksaan: pemeriksaan.DataPemeriksaan{
			TanggalPemeriksaan:  now.Format("2006-01-02"),
			JamPemeriksaan:      now.Format("15:04:05"),
			Kesadaran:           pemeriksaan.KesadaranComposMentis,
			Keluhan:             "Demam",
			Pemeriksaan:         "Normal",
			Penilaian:           "Febris",
			RencanaTindakLanjut: "Istirahat",
			Instruksi:           "Minum obat",
			Evaluasi:            "Stabil",
		},
	}

	_, err := svc.SimpanPemeriksaan(context.Background(), "DK001", shared.StatusLanjutRawatInap, req)
	if err == nil {
		t.Fatal("expected BusinessError when saving Ranap without room, got nil")
	}
	var bErr *apperror.BusinessError
	if !errors.As(err, &bErr) {
		t.Fatalf("expected *apperror.BusinessError, got %T (%v)", err, err)
	}
}

func TestUpdatePemeriksaan_CheckoutRanap(t *testing.T) {
	now := time.Now()
	repo := &mockRepository{
		detailPemeriksaanFunc: func(ctx context.Context, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut) (*pemeriksaan.Pemeriksaan, error) {
			return &pemeriksaan.Pemeriksaan{
				NoRawat: "2026/04/22/036934",
				DataPemeriksaan: pemeriksaan.DataPemeriksaan{
					TanggalPemeriksaan: now.Format("2006-01-02"),
					JamPemeriksaan:     now.Format("15:04:05"),
				},
				KodeDokterPetugas: "DK001",
				NamaDokterPetugas: "dr. Budi",
				StatusLanjut:      shared.StatusLanjutRawatInap,
			}, nil
		},
	}
	rjRepo := &mockRawatJalanService{}
	mockRI := &mockRawatInapService{
		cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
			return false, true, nil
		},
	}
	log := logger.New()
	svc := pemeriksaan.NewService(repo, rjRepo, mockRI, 48, log)

	id := pemeriksaan.IdPemeriksaan{
		NoRawat:            "2026/04/22/036934",
		TanggalPemeriksaan: now.Format("2006-01-02"),
		JamPemeriksaan:     now.Format("15:04:05"),
	}

	req := pemeriksaan.UpdatePemeriksaanRequest{
		DataPemeriksaan: pemeriksaan.DataPemeriksaan{
			TanggalPemeriksaan:  now.Format("2006-01-02"),
			JamPemeriksaan:      now.Format("15:04:05"),
			Kesadaran:           pemeriksaan.KesadaranComposMentis,
			Keluhan:             "Keluhan",
			Pemeriksaan:         "Pemeriksaan",
			Penilaian:           "Penilaian",
			RencanaTindakLanjut: "RTL",
			Instruksi:           "Instruksi",
			Evaluasi:            "Evaluasi",
		},
	}

	_, err := svc.UpdatePemeriksaan(context.Background(), "DK001", id, shared.StatusLanjutRawatInap, req)
	if err == nil {
		t.Fatal("expected BusinessError when updating checked out patient, got nil")
	}
	var bErr *apperror.BusinessError
	if !errors.As(err, &bErr) {
		t.Fatalf("expected *apperror.BusinessError, got %T (%v)", err, err)
	}
}

func TestHapusPemeriksaan_CheckoutRanap(t *testing.T) {
	now := time.Now()
	repo := &mockRepository{
		detailPemeriksaanFunc: func(ctx context.Context, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut) (*pemeriksaan.Pemeriksaan, error) {
			return &pemeriksaan.Pemeriksaan{
				NoRawat: "2026/04/22/036934",
				DataPemeriksaan: pemeriksaan.DataPemeriksaan{
					TanggalPemeriksaan: now.Format("2006-01-02"),
					JamPemeriksaan:     now.Format("15:04:05"),
				},
				KodeDokterPetugas: "DK001",
				NamaDokterPetugas: "dr. Budi",
				StatusLanjut:      shared.StatusLanjutRawatInap,
			}, nil
		},
	}
	rjRepo := &mockRawatJalanService{}
	mockRI := &mockRawatInapService{
		cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
			return false, true, nil
		},
	}
	log := logger.New()
	svc := pemeriksaan.NewService(repo, rjRepo, mockRI, 48, log)

	id := pemeriksaan.IdPemeriksaan{
		NoRawat:            "2026/04/22/036934",
		TanggalPemeriksaan: now.Format("2006-01-02"),
		JamPemeriksaan:     now.Format("15:04:05"),
	}

	err := svc.HapusPemeriksaan(context.Background(), "DK001", id, shared.StatusLanjutRawatInap)
	if err == nil {
		t.Fatal("expected BusinessError when deleting checked out patient examination, got nil")
	}
	var bErr *apperror.BusinessError
	if !errors.As(err, &bErr) {
		t.Fatalf("expected *apperror.BusinessError, got %T (%v)", err, err)
	}
}

func TestUpdateAndHapusPemeriksaan_ErrNoRowsMapsToNotFound(t *testing.T) {
	now := time.Now()
	id := pemeriksaan.IdPemeriksaan{
		NoRawat:            "2026/04/22/036934",
		TanggalPemeriksaan: now.Format("2006-01-02"),
		JamPemeriksaan:     now.Format("15:04:05"),
	}

	detailExisting := func(ctx context.Context, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut) (*pemeriksaan.Pemeriksaan, error) {
		return &pemeriksaan.Pemeriksaan{
			NoRawat: id.NoRawat,
			DataPemeriksaan: pemeriksaan.DataPemeriksaan{
				TanggalPemeriksaan: id.TanggalPemeriksaan,
				JamPemeriksaan:     id.JamPemeriksaan,
			},
			KodeDokterPetugas: "DK001",
			NamaDokterPetugas: "dr. Budi",
			StatusLanjut:      shared.StatusLanjutRawatJalan,
		}, nil
	}

	t.Run("UpdatePemeriksaan maps sql.ErrNoRows to NotFoundError", func(t *testing.T) {
		repo := &mockRepository{
			detailPemeriksaanFunc: detailExisting,
			updatePemeriksaanFunc: func(ctx context.Context, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut, req pemeriksaan.UpdatePemeriksaanRequest) error {
				return sql.ErrNoRows
			},
		}
		svc := pemeriksaan.NewService(repo, &mockRawatJalanService{}, &mockRawatInapService{}, 48, logger.New())

		req := pemeriksaan.UpdatePemeriksaanRequest{
			DataPemeriksaan: pemeriksaan.DataPemeriksaan{
				TanggalPemeriksaan:  id.TanggalPemeriksaan,
				JamPemeriksaan:      id.JamPemeriksaan,
				Kesadaran:           pemeriksaan.KesadaranComposMentis,
				Keluhan:             "Keluhan",
				Pemeriksaan:         "Pemeriksaan",
				Penilaian:           "Penilaian",
				RencanaTindakLanjut: "RTL",
				Instruksi:           "Instruksi",
				Evaluasi:            "Evaluasi",
			},
		}

		_, err := svc.UpdatePemeriksaan(context.Background(), "DK001", id, shared.StatusLanjutRawatJalan, req)
		var notFound *apperror.NotFoundError
		if !errors.As(err, &notFound) {
			t.Fatalf("expected *apperror.NotFoundError, got %T (%v)", err, err)
		}
	})

	t.Run("HapusPemeriksaan maps sql.ErrNoRows to NotFoundError", func(t *testing.T) {
		repo := &mockRepository{
			detailPemeriksaanFunc: detailExisting,
			hapusPemeriksaanFunc: func(ctx context.Context, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut) error {
				return sql.ErrNoRows
			},
		}
		svc := pemeriksaan.NewService(repo, &mockRawatJalanService{}, &mockRawatInapService{}, 48, logger.New())

		err := svc.HapusPemeriksaan(context.Background(), "DK001", id, shared.StatusLanjutRawatJalan)
		var notFound *apperror.NotFoundError
		if !errors.As(err, &notFound) {
			t.Fatalf("expected *apperror.NotFoundError, got %T (%v)", err, err)
		}
	})
}

func TestPemeriksaan_PostCheckoutRanapAndWaktuKeluarCap(t *testing.T) {
	now := time.Now()
	oldReg := now.Add(-5 * 24 * time.Hour)
	checkout := now.Add(-12 * time.Hour)

	rj := &mockRawatJalanService{
		getWaktuRegistrasiFunc: func(ctx context.Context, noRawat string) (string, string, bool, error) {
			return oldReg.Format("2006-01-02"), oldReg.Format("15:04:05"), true, nil
		},
	}

	makeReq := func(ts time.Time) pemeriksaan.SimpanPemeriksaanRequest {
		return pemeriksaan.SimpanPemeriksaanRequest{
			NoRawat: "2026/08/01/000001",
			DataPemeriksaan: pemeriksaan.DataPemeriksaan{
				TanggalPemeriksaan:  ts.Format("2006-01-02"),
				JamPemeriksaan:      ts.Format("15:04:05"),
				Kesadaran:           pemeriksaan.KesadaranComposMentis,
				Keluhan:             "Keluhan",
				Pemeriksaan:         "Pemeriksaan",
				Penilaian:           "Penilaian",
				RencanaTindakLanjut: "RTL",
				Instruksi:           "Instruksi",
				Evaluasi:            "Evaluasi",
			},
		}
	}

	t.Run("Diizinkan untuk ranap dan ralan jika checkout <= 48 jam dan waktu_pemeriksaan <= waktu_keluar", func(t *testing.T) {
		inputValid := checkout.Add(-1 * time.Hour)
		repo := &mockRepository{
			detailPemeriksaanFunc: func(ctx context.Context, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut) (*pemeriksaan.Pemeriksaan, error) {
				return &pemeriksaan.Pemeriksaan{NoRawat: id.NoRawat, StatusLanjut: statusLanjut}, nil
			},
		}
		ri := &mockRawatInapService{
			cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
				return false, true, nil
			},
			getWaktuKeluarTerakhirFunc: func(ctx context.Context, noRawat string) (string, string, error) {
				return checkout.Format("2006-01-02"), checkout.Format("15:04:05"), nil
			},
		}
		svc := pemeriksaan.NewService(repo, rj, ri, 48, logger.New())

		for _, st := range []shared.StatusLanjut{shared.StatusLanjutRawatInap, shared.StatusLanjutRawatJalan} {
			if _, err := svc.SimpanPemeriksaan(context.Background(), "DK001", st, makeReq(inputValid)); err != nil {
				t.Fatalf("expected allowed for %s post-checkout <= 48h, got %v", st, err)
			}
		}
	})

	t.Run("Ditolak ValidationError jika checkout <= 48 jam tapi waktu_pemeriksaan > waktu_keluar", func(t *testing.T) {
		inputAfter := checkout.Add(30 * time.Minute)
		ri := &mockRawatInapService{
			cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
				return false, true, nil
			},
			getWaktuKeluarTerakhirFunc: func(ctx context.Context, noRawat string) (string, string, error) {
				return checkout.Format("2006-01-02"), checkout.Format("15:04:05"), nil
			},
		}
		svc := pemeriksaan.NewService(&mockRepository{}, rj, ri, 48, logger.New())

		_, err := svc.SimpanPemeriksaan(context.Background(), "DK001", shared.StatusLanjutRawatInap, makeReq(inputAfter))
		var valErr *apperror.ValidationError
		if !errors.As(err, &valErr) || valErr.Fields["tanggal_pemeriksaan"] == "" {
			t.Fatalf("expected ValidationError on tanggal_pemeriksaan when input > checkout, got %v", err)
		}
	})

	t.Run("Ditolak ForbiddenError jika checkout > 48 jam", func(t *testing.T) {
		expiredCheckout := now.Add(-50 * time.Hour)
		ri := &mockRawatInapService{
			cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
				return false, true, nil
			},
			getWaktuKeluarTerakhirFunc: func(ctx context.Context, noRawat string) (string, string, error) {
				return expiredCheckout.Format("2006-01-02"), expiredCheckout.Format("15:04:05"), nil
			},
		}
		svc := pemeriksaan.NewService(&mockRepository{}, rj, ri, 48, logger.New())

		_, err := svc.SimpanPemeriksaan(context.Background(), "DK001", shared.StatusLanjutRawatInap, makeReq(expiredCheckout.Add(-1*time.Hour)))
		var fErr *apperror.ForbiddenError
		if !errors.As(err, &fErr) {
			t.Fatalf("expected ForbiddenError when > 48h post-checkout, got %v", err)
		}
	})
}

func TestSimpanPemeriksaan_RejectsBatalVisit(t *testing.T) {
	now := time.Now().Add(-10 * time.Minute)
	rj := &mockRawatJalanService{
		getInfoRegistrasiFunc: func(ctx context.Context, noRawat string) (*rawatjalan.InfoRegistrasiPasien, error) {
			return &rawatjalan.InfoRegistrasiPasien{
				TanggalRegistrasi: now.Format("2006-01-02"),
				JamRegistrasi:     now.Format("15:04:05"),
				StatusPemeriksaan: "Batal",
			}, nil
		},
	}
	svc := pemeriksaan.NewService(&mockRepository{}, rj, &mockRawatInapService{}, 48, logger.New())

	_, err := svc.SimpanPemeriksaan(context.Background(), "DK001", shared.StatusLanjutRawatJalan, pemeriksaan.SimpanPemeriksaanRequest{
		NoRawat: "2026/11/16/000001",
		DataPemeriksaan: pemeriksaan.DataPemeriksaan{
			TanggalPemeriksaan: now.Format("2006-01-02"),
			JamPemeriksaan:     now.Add(2 * time.Minute).Format("15:04:05"),
			Kesadaran:          pemeriksaan.KesadaranComposMentis,
			Keluhan:            "Demam",
		},
	})
	var bizErr *apperror.BusinessError
	if !errors.As(err, &bizErr) {
		t.Fatalf("expected *apperror.BusinessError on Batal visit, got %T (%v)", err, err)
	}
}

func TestKesadaran_EnumSchemaParityAndModelValidation(t *testing.T) {
	now := time.Now().Add(-1 * time.Minute)
	makeBaseData := func(k pemeriksaan.Kesadaran) pemeriksaan.DataPemeriksaan {
		return pemeriksaan.DataPemeriksaan{
			TanggalPemeriksaan:  now.Format("2006-01-02"),
			JamPemeriksaan:      now.Format("15:04:05"),
			Kesadaran:           k,
			Keluhan:             "Keluhan",
			Pemeriksaan:         "Pemeriksaan",
			Penilaian:           "Penilaian",
			RencanaTindakLanjut: "RTL",
			Instruksi:           "Instruksi",
			Evaluasi:            "Evaluasi",
		}
	}

	t.Run("Sanitize menormalisasi input legacy Somnolen dan Koma ke nilai enum DB", func(t *testing.T) {
		for raw, want := range map[pemeriksaan.Kesadaran]pemeriksaan.Kesadaran{
			"Somnolen":     pemeriksaan.KesadaranSomnolence,
			"  somnolen  ": pemeriksaan.KesadaranSomnolence,
			"Koma":         pemeriksaan.KesadaranComa,
			"koma":         pemeriksaan.KesadaranComa,
		} {
			req := pemeriksaan.SimpanPemeriksaanRequest{
				NoRawat:         "2026/11/16/000001",
				DataPemeriksaan: makeBaseData(raw),
			}
			req.Sanitize()
			if req.Kesadaran != want {
				t.Fatalf("expected sanitized kesadaran %q, got %q", want, req.Kesadaran)
			}
			if errs := req.ValidateForStatus(shared.StatusLanjutRawatJalan); errs != nil {
				t.Fatalf("unexpected validation error for %q: %v", raw, errs)
			}
		}
	})

	t.Run("ValidateForStatus menolak Undersedasi dan '-' pada ralan tetapi menerima pada ranap", func(t *testing.T) {
		for _, k := range []pemeriksaan.Kesadaran{pemeriksaan.KesadaranUndersedasi, pemeriksaan.KesadaranStrip} {
			reqSimpan := pemeriksaan.SimpanPemeriksaanRequest{
				NoRawat:         "2026/11/16/000001",
				DataPemeriksaan: makeBaseData(k),
			}
			reqSimpan.Sanitize()
			errsRalan := reqSimpan.ValidateForStatus(shared.StatusLanjutRawatJalan)
			if errsRalan == nil || errsRalan.Fields["kesadaran"] == "" {
				t.Fatalf("expected ValidationError on kesadaran for ralan %q, got %v", k, errsRalan)
			}

			reqUpdate := pemeriksaan.UpdatePemeriksaanRequest{
				DataPemeriksaan: makeBaseData(k),
			}
			reqUpdate.Sanitize()
			if errsRanap := reqUpdate.ValidateForStatus(shared.StatusLanjutRawatInap); errsRanap != nil {
				t.Fatalf("expected nil validation error on ranap for %q, got %v", k, errsRanap)
			}
		}
	})
}

func TestPemeriksaan_Bug35_PutPreservesTimestampAndPostAutoClampsPostKRS(t *testing.T) {
	now := time.Now()
	oldReg := now.Add(-5 * 24 * time.Hour)
	checkout := now.Add(-12 * time.Hour)
	noRawat := "2026/11/20/000001"

	rj := &mockRawatJalanService{
		getWaktuRegistrasiFunc: func(ctx context.Context, _ string) (string, string, bool, error) {
			return oldReg.Format("2006-01-02"), oldReg.Format("15:04:05"), true, nil
		},
	}
	ri := &mockRawatInapService{
		cekStatusKamarInapFunc: func(ctx context.Context, _ string) (bool, bool, error) {
			return false, true, nil
		},
		getWaktuKeluarTerakhirFunc: func(ctx context.Context, _ string) (string, string, error) {
			return checkout.Format("2006-01-02"), checkout.Format("15:04:05"), nil
		},
	}

	t.Run("PUT tanpa tanggal/jam pada masa tenggang pasca-KRS mempertahankan PK historis", func(t *testing.T) {
		histTime := checkout.Add(-2 * time.Hour)
		origID := pemeriksaan.IdPemeriksaan{
			NoRawat:            noRawat,
			TanggalPemeriksaan: histTime.Format("2006-01-02"),
			JamPemeriksaan:     histTime.Format("15:04:05"),
		}
		var capturedReq pemeriksaan.UpdatePemeriksaanRequest
		var reloadedID pemeriksaan.IdPemeriksaan

		repo := &mockRepository{
			detailPemeriksaanFunc: func(ctx context.Context, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut) (*pemeriksaan.Pemeriksaan, error) {
				reloadedID = id
				return &pemeriksaan.Pemeriksaan{
					NoRawat:           id.NoRawat,
					KodeDokterPetugas: "DK001",
					StatusLanjut:      statusLanjut,
					DataPemeriksaan: pemeriksaan.DataPemeriksaan{
						TanggalPemeriksaan: id.TanggalPemeriksaan,
						JamPemeriksaan:     id.JamPemeriksaan,
						Keluhan:            "Keluhan update",
					},
				}, nil
			},
			updatePemeriksaanFunc: func(ctx context.Context, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut, req pemeriksaan.UpdatePemeriksaanRequest) error {
				capturedReq = req
				return nil
			},
		}

		svc := pemeriksaan.NewService(repo, rj, ri, 48, logger.New())
		req := pemeriksaan.UpdatePemeriksaanRequest{
			DataPemeriksaan: pemeriksaan.DataPemeriksaan{
				Kesadaran:           pemeriksaan.KesadaranComposMentis,
				Keluhan:             "Keluhan update",
				Pemeriksaan:         "Objektif",
				Penilaian:           "Asesmen",
				RencanaTindakLanjut: "Plan",
				Instruksi:           "Instruksi",
				Evaluasi:            "Evaluasi",
			},
		}
		req.Sanitize()

		res, err := svc.UpdatePemeriksaan(context.Background(), "DK001", origID, shared.StatusLanjutRawatInap, req)
		if err != nil {
			t.Fatalf("expected UpdatePemeriksaan post-KRS without timestamp to succeed, got %v", err)
		}
		if capturedReq.TanggalPemeriksaan != "" || capturedReq.JamPemeriksaan != "" {
			t.Fatalf("expected empty tanggal/jam forwarded to repo.UpdatePemeriksaan, got %q %q", capturedReq.TanggalPemeriksaan, capturedReq.JamPemeriksaan)
		}
		if reloadedID != origID || res.TanggalPemeriksaan != origID.TanggalPemeriksaan || res.JamPemeriksaan != origID.JamPemeriksaan {
			t.Fatalf("expected reloaded ID %+v, got %+v", origID, reloadedID)
		}
	})

	t.Run("POST tanpa tanggal/jam pada masa tenggang pasca-KRS otomatis clamp ke waktu keluar (Opsi B)", func(t *testing.T) {
		var capturedReq pemeriksaan.SimpanPemeriksaanRequest
		repo := &mockRepository{
			simpanPemeriksaanFunc: func(ctx context.Context, kodeDokter string, statusLanjut shared.StatusLanjut, req pemeriksaan.SimpanPemeriksaanRequest) error {
				capturedReq = req
				return nil
			},
			detailPemeriksaanFunc: func(ctx context.Context, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut) (*pemeriksaan.Pemeriksaan, error) {
				return &pemeriksaan.Pemeriksaan{
					NoRawat:           id.NoRawat,
					KodeDokterPetugas: "DK001",
					StatusLanjut:      statusLanjut,
					DataPemeriksaan: pemeriksaan.DataPemeriksaan{
						TanggalPemeriksaan: id.TanggalPemeriksaan,
						JamPemeriksaan:     id.JamPemeriksaan,
					},
				}, nil
			},
		}

		svc := pemeriksaan.NewService(repo, rj, ri, 48, logger.New())
		req := pemeriksaan.SimpanPemeriksaanRequest{
			NoRawat: noRawat,
			DataPemeriksaan: pemeriksaan.DataPemeriksaan{
				Kesadaran:           pemeriksaan.KesadaranComposMentis,
				Keluhan:             "Keluhan",
				Pemeriksaan:         "Objektif",
				Penilaian:           "Asesmen",
				RencanaTindakLanjut: "Plan",
				Instruksi:           "Instruksi",
				Evaluasi:            "Evaluasi",
			},
		}
		req.Sanitize()

		res, err := svc.SimpanPemeriksaan(context.Background(), "DK001", shared.StatusLanjutRawatInap, req)
		if err != nil {
			t.Fatalf("expected SimpanPemeriksaan post-KRS with omitted timestamp to auto-clamp, got %v", err)
		}
		if capturedReq.TanggalPemeriksaan != checkout.Format("2006-01-02") || capturedReq.JamPemeriksaan != checkout.Format("15:04:05") {
			t.Fatalf("expected clamped timestamp %s %s, got %s %s", checkout.Format("2006-01-02"), checkout.Format("15:04:05"), capturedReq.TanggalPemeriksaan, capturedReq.JamPemeriksaan)
		}
		if res.TanggalPemeriksaan != checkout.Format("2006-01-02") || res.JamPemeriksaan != checkout.Format("15:04:05") {
			t.Fatalf("expected returned detail to match clamped timestamp, got %s %s", res.TanggalPemeriksaan, res.JamPemeriksaan)
		}
	})
}

func TestPemeriksaan_MaxEditRalan24JamDanOtorisasiDokterDanDeduplikasi(t *testing.T) {
	now := time.Now()
	makeReq := func(ts time.Time) pemeriksaan.SimpanPemeriksaanRequest {
		return pemeriksaan.SimpanPemeriksaanRequest{
			NoRawat: "2026/11/20/000010",
			DataPemeriksaan: pemeriksaan.DataPemeriksaan{
				TanggalPemeriksaan:  ts.Format("2006-01-02"),
				JamPemeriksaan:      ts.Format("15:04:05"),
				Kesadaran:           pemeriksaan.KesadaranComposMentis,
				Keluhan:             "Demam",
				Pemeriksaan:         "Normal",
				Penilaian:           "Febris",
				RencanaTindakLanjut: "Kontrol",
				Instruksi:           "Istirahat",
				Evaluasi:            "Baik",
			},
		}
	}

	t.Run("Ralan > 24 jam (mis. 26 jam) ditolak 403 default, lalu bisa disesuaikan via SetMaxEditRalanJam", func(t *testing.T) {
		reg26h := now.Add(-26 * time.Hour)
		rj := &mockRawatJalanService{
			getWaktuRegistrasiFunc: func(ctx context.Context, noRawat string) (string, string, bool, error) {
				return reg26h.Format("2006-01-02"), reg26h.Format("15:04:05"), true, nil
			},
		}
		repo := &mockRepository{
			detailPemeriksaanFunc: func(ctx context.Context, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut) (*pemeriksaan.Pemeriksaan, error) {
				return &pemeriksaan.Pemeriksaan{NoRawat: id.NoRawat, StatusLanjut: statusLanjut}, nil
			},
		}
		svc := pemeriksaan.NewService(repo, rj, &mockRawatInapService{}, 48, logger.New())

		_, err := svc.SimpanPemeriksaan(context.Background(), "DK001", shared.StatusLanjutRawatJalan, makeReq(now.Add(-1*time.Hour)))
		var fErr *apperror.ForbiddenError
		if !errors.As(err, &fErr) {
			t.Fatalf("expected ForbiddenError for ralan 26h > 24h, got %T (%v)", err, err)
		}

		svc.SetMaxEditRalanJam(30)
		if _, err := svc.SimpanPemeriksaan(context.Background(), "DK001", shared.StatusLanjutRawatJalan, makeReq(now.Add(-1*time.Hour))); err != nil {
			t.Fatalf("expected allowed after SetMaxEditRalanJam(30), got %v", err)
		}
	})

	t.Run("Ranap pasca-pulang 30 jam tetap diizinkan karena batas Ranap 48 jam", func(t *testing.T) {
		reg := now.Add(-72 * time.Hour)
		checkout30h := now.Add(-30 * time.Hour)
		rj := &mockRawatJalanService{
			getWaktuRegistrasiFunc: func(ctx context.Context, noRawat string) (string, string, bool, error) {
				return reg.Format("2006-01-02"), reg.Format("15:04:05"), true, nil
			},
		}
		ri := &mockRawatInapService{
			cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
				return false, true, nil
			},
			getWaktuKeluarTerakhirFunc: func(ctx context.Context, noRawat string) (string, string, error) {
				return checkout30h.Format("2006-01-02"), checkout30h.Format("15:04:05"), nil
			},
		}
		repo := &mockRepository{
			detailPemeriksaanFunc: func(ctx context.Context, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut) (*pemeriksaan.Pemeriksaan, error) {
				return &pemeriksaan.Pemeriksaan{NoRawat: id.NoRawat, StatusLanjut: statusLanjut}, nil
			},
		}
		svc := pemeriksaan.NewService(repo, rj, ri, 48, logger.New())
		if _, err := svc.SimpanPemeriksaan(context.Background(), "DK001", shared.StatusLanjutRawatInap, makeReq(checkout30h.Add(-1*time.Hour))); err != nil {
			t.Fatalf("expected ranap 30h post-checkout allowed within 48h, got %v", err)
		}
	})

	t.Run("SimpanPemeriksaan Ralan menolak 403 bila dokter bukan DPJP/konsulen", func(t *testing.T) {
		reg := now.Add(-1 * time.Hour)
		rj := &mockRawatJalanService{
			getInfoRegistrasiFunc: func(ctx context.Context, noRawat string) (*rawatjalan.InfoRegistrasiPasien, error) {
				return &rawatjalan.InfoRegistrasiPasien{
					TanggalRegistrasi: reg.Format("2006-01-02"),
					JamRegistrasi:     reg.Format("15:04:05"),
					KodeDokter:        "DK_DPJP",
					StatusPemeriksaan: "Belum",
				}, nil
			},
			cekAksesKunjunganFunc: func(ctx context.Context, noRawat, kodeDokter string) (bool, bool, error) {
				return true, false, nil
			},
		}
		svc := pemeriksaan.NewService(&mockRepository{}, rj, &mockRawatInapService{}, 48, logger.New())
		_, err := svc.SimpanPemeriksaan(context.Background(), "DK_LAIN", shared.StatusLanjutRawatJalan, makeReq(now))
		var fErr *apperror.ForbiddenError
		if !errors.As(err, &fErr) {
			t.Fatalf("expected ForbiddenError for unauthorized ralan doctor, got %T (%v)", err, err)
		}
	})

	t.Run("DaftarPemeriksaanByRM melakukan deduplikasi listNoRawat", func(t *testing.T) {
		var received []string
		repo := &mockRepository{
			daftarPemeriksaanFunc: func(ctx context.Context, listNoRawat []string, statusLanjut shared.StatusLanjut, filter pemeriksaan.FilterDaftarPemeriksaan) ([]pemeriksaan.Pemeriksaan, int, error) {
				received = listNoRawat
				return []pemeriksaan.Pemeriksaan{}, 0, nil
			},
		}
		rj := &mockRawatJalanService{
			riwayatKunjunganPasienFunc: func(ctx context.Context, noRM string) ([]rawatjalan.KunjunganRawatJalan, error) {
				return []rawatjalan.KunjunganRawatJalan{
					{NoRawat: "2026/01/01/000001"},
					{NoRawat: "2026/01/01/000001"},
					{NoRawat: " 2026/01/02/000002 "},
					{NoRawat: ""},
				}, nil
			},
		}
		svc := pemeriksaan.NewService(repo, rj, &mockRawatInapService{}, 48, logger.New())
		_, _, err := svc.DaftarPemeriksaanByRM(context.Background(), "000123", shared.StatusLanjutRawatJalan, pemeriksaan.FilterDaftarPemeriksaan{Page: 1, Limit: 20})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(received) != 2 || received[0] != "2026/01/01/000001" || received[1] != "2026/01/02/000002" {
			t.Fatalf("expected deduplicated listNoRawat, got %v", received)
		}
	})
}

func TestPemeriksaan_WaktuAcuanRalan24Jam(t *testing.T) {
	now := time.Now()
	makeReq := func(ts time.Time) pemeriksaan.SimpanPemeriksaanRequest {
		return pemeriksaan.SimpanPemeriksaanRequest{
			NoRawat: "2026/04/22/000050",
			DataPemeriksaan: pemeriksaan.DataPemeriksaan{
				TanggalPemeriksaan:  ts.Format("2006-01-02"),
				JamPemeriksaan:      ts.Format("15:04:05"),
				Keluhan:             "Demam",
				Pemeriksaan:         "Normal",
				Penilaian:           "Febris",
				RencanaTindakLanjut: "Kontrol",
				Instruksi:           "Istirahat",
				Evaluasi:            "Baik",
			},
		}
	}

	newRepo := func() *mockRepository {
		return &mockRepository{
			detailPemeriksaanFunc: func(ctx context.Context, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut) (*pemeriksaan.Pemeriksaan, error) {
				return &pemeriksaan.Pemeriksaan{NoRawat: id.NoRawat, StatusLanjut: statusLanjut}, nil
			},
		}
	}

	t.Run("Diizinkan bila >24j dari registrasi tetapi <=24j dari pemberian_obat", func(t *testing.T) {
		reg30h := now.Add(-30 * time.Hour)
		acuan10h := now.Add(-10 * time.Hour)
		called := false
		rj := &mockRawatJalanService{
			getWaktuRegistrasiFunc: func(ctx context.Context, noRawat string) (string, string, bool, error) {
				return reg30h.Format("2006-01-02"), reg30h.Format("15:04:05"), true, nil
			},
			getWaktuAcuanRalanFunc: func(ctx context.Context, noRawat string, waktuRegistrasi time.Time) (time.Time, string, error) {
				called = true
				return acuan10h, "pemberian_obat", nil
			},
		}
		svc := pemeriksaan.NewService(newRepo(), rj, &mockRawatInapService{}, 48, logger.New())
		if _, err := svc.SimpanPemeriksaan(context.Background(), "DK001", shared.StatusLanjutRawatJalan, makeReq(now.Add(-1*time.Hour))); err != nil {
			t.Fatalf("expected allowed within 24h from pemberian_obat, got %v", err)
		}
		if !called {
			t.Fatal("expected GetWaktuAcuanRalan to be called when registration > 24h")
		}
	})

	t.Run("Diizinkan bila >24j dari registrasi tetapi <=24j dari pemeriksaan_ralan", func(t *testing.T) {
		reg30h := now.Add(-30 * time.Hour)
		acuan12h := now.Add(-12 * time.Hour)
		rj := &mockRawatJalanService{
			getWaktuRegistrasiFunc: func(ctx context.Context, noRawat string) (string, string, bool, error) {
				return reg30h.Format("2006-01-02"), reg30h.Format("15:04:05"), true, nil
			},
			getWaktuAcuanRalanFunc: func(ctx context.Context, noRawat string, waktuRegistrasi time.Time) (time.Time, string, error) {
				return acuan12h, "pemeriksaan_ralan", nil
			},
		}
		svc := pemeriksaan.NewService(newRepo(), rj, &mockRawatInapService{}, 48, logger.New())
		if _, err := svc.SimpanPemeriksaan(context.Background(), "DK001", shared.StatusLanjutRawatJalan, makeReq(now.Add(-1*time.Hour))); err != nil {
			t.Fatalf("expected allowed within 24h from pemeriksaan_ralan, got %v", err)
		}
	})

	t.Run("Ditolak 403 bila >24j dari pemberian_obat dan log detail memuat sumber serta waktu acuan", func(t *testing.T) {
		reg40h := now.Add(-40 * time.Hour)
		acuan26h := now.Add(-26 * time.Hour)
		rj := &mockRawatJalanService{
			getWaktuRegistrasiFunc: func(ctx context.Context, noRawat string) (string, string, bool, error) {
				return reg40h.Format("2006-01-02"), reg40h.Format("15:04:05"), true, nil
			},
			getWaktuAcuanRalanFunc: func(ctx context.Context, noRawat string, waktuRegistrasi time.Time) (time.Time, string, error) {
				return acuan26h, "pemberian_obat", nil
			},
		}
		svc := pemeriksaan.NewService(newRepo(), rj, &mockRawatInapService{}, 48, logger.New())
		_, err := svc.SimpanPemeriksaan(context.Background(), "DK001", shared.StatusLanjutRawatJalan, makeReq(now.Add(-1*time.Hour)))
		var fErr *apperror.ForbiddenError
		if !errors.As(err, &fErr) {
			t.Fatalf("expected ForbiddenError, got %T (%v)", err, err)
		}
		if !strings.Contains(fErr.LogDetail, "pemberian_obat") || !strings.Contains(fErr.LogDetail, acuan26h.Format("2006-01-02 15:04:05")) {
			t.Fatalf("expected LogDetail to contain sumberAcuan and waktuAcuan, got %q", fErr.LogDetail)
		}
	})

	t.Run("Error dari GetWaktuAcuanRalan dipropagasi", func(t *testing.T) {
		reg30h := now.Add(-30 * time.Hour)
		expectedErr := errors.New("db waktu acuan down")
		rj := &mockRawatJalanService{
			getWaktuRegistrasiFunc: func(ctx context.Context, noRawat string) (string, string, bool, error) {
				return reg30h.Format("2006-01-02"), reg30h.Format("15:04:05"), true, nil
			},
			getWaktuAcuanRalanFunc: func(ctx context.Context, noRawat string, waktuRegistrasi time.Time) (time.Time, string, error) {
				return time.Time{}, "", expectedErr
			},
		}
		svc := pemeriksaan.NewService(newRepo(), rj, &mockRawatInapService{}, 48, logger.New())
		_, err := svc.SimpanPemeriksaan(context.Background(), "DK001", shared.StatusLanjutRawatJalan, makeReq(now.Add(-1*time.Hour)))
		if !errors.Is(err, expectedErr) {
			t.Fatalf("expected error %v, got %v", expectedErr, err)
		}
	})

	t.Run("Langsung lolos tanpa memanggil GetWaktuAcuanRalan bila <=24j dari registrasi", func(t *testing.T) {
		reg2h := now.Add(-2 * time.Hour)
		called := false
		rj := &mockRawatJalanService{
			getWaktuRegistrasiFunc: func(ctx context.Context, noRawat string) (string, string, bool, error) {
				return reg2h.Format("2006-01-02"), reg2h.Format("15:04:05"), true, nil
			},
			getWaktuAcuanRalanFunc: func(ctx context.Context, noRawat string, waktuRegistrasi time.Time) (time.Time, string, error) {
				called = true
				return time.Time{}, "", errors.New("should not be called")
			},
		}
		svc := pemeriksaan.NewService(newRepo(), rj, &mockRawatInapService{}, 48, logger.New())
		if _, err := svc.SimpanPemeriksaan(context.Background(), "DK001", shared.StatusLanjutRawatJalan, makeReq(now.Add(-1*time.Hour))); err != nil {
			t.Fatalf("expected allowed within 24h from registration, got %v", err)
		}
		if called {
			t.Fatal("expected GetWaktuAcuanRalan NOT to be called when registration <= 24h")
		}
	})
}

func TestPemeriksaan_BlokirSlidingWindowRalan_VectorADanVectorB(t *testing.T) {
	now := time.Now().Truncate(time.Second)
	reg30h := now.Add(-30 * time.Hour)
	anchorTime := now.Add(-10 * time.Hour) // 20 jam setelah registrasi (<=24j), masih <=24j dari sekarang
	newerRowTime := now.Add(-4 * time.Hour)
	noRawat := "2026/04/22/000099"

	makeRJ := func() *mockRawatJalanService {
		return &mockRawatJalanService{
			getWaktuRegistrasiFunc: func(ctx context.Context, _ string) (string, string, bool, error) {
				return reg30h.Format("2006-01-02"), reg30h.Format("15:04:05"), true, nil
			},
			getWaktuAcuanRalanFunc: func(ctx context.Context, _ string, _ time.Time) (time.Time, string, error) {
				return anchorTime, "pemeriksaan_ralan", nil
			},
		}
	}

	makeUpdateReq := func(tgl, jam string) pemeriksaan.UpdatePemeriksaanRequest {
		return pemeriksaan.UpdatePemeriksaanRequest{
			DataPemeriksaan: pemeriksaan.DataPemeriksaan{
				TanggalPemeriksaan:  tgl,
				JamPemeriksaan:      jam,
				Kesadaran:           pemeriksaan.KesadaranComposMentis,
				Keluhan:             "Keluhan diperbarui",
				Pemeriksaan:         "Objektif",
				Penilaian:           "Asesmen",
				RencanaTindakLanjut: "Plan",
				Instruksi:           "Instruksi",
				Evaluasi:            "Evaluasi",
			},
		}
	}

	t.Run("Vector A: PUT memajukan waktu pemeriksaan ralan setelah >24j registrasi ditolak 403", func(t *testing.T) {
		updateCalled := false
		idAnchor := pemeriksaan.IdPemeriksaan{
			NoRawat:            noRawat,
			TanggalPemeriksaan: anchorTime.Format("2006-01-02"),
			JamPemeriksaan:     anchorTime.Format("15:04:05"),
		}
		repo := &mockRepository{
			detailPemeriksaanFunc: func(ctx context.Context, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut) (*pemeriksaan.Pemeriksaan, error) {
				return &pemeriksaan.Pemeriksaan{
					NoRawat:           id.NoRawat,
					KodeDokterPetugas: "DK001",
					StatusLanjut:      statusLanjut,
					DataPemeriksaan: pemeriksaan.DataPemeriksaan{
						TanggalPemeriksaan: id.TanggalPemeriksaan,
						JamPemeriksaan:     id.JamPemeriksaan,
					},
				}, nil
			},
			updatePemeriksaanFunc: func(ctx context.Context, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut, req pemeriksaan.UpdatePemeriksaanRequest) error {
				updateCalled = true
				return nil
			},
		}

		svc := pemeriksaan.NewService(repo, makeRJ(), &mockRawatInapService{}, 48, logger.New())
		advanced := anchorTime.Add(2 * time.Hour)
		_, err := svc.UpdatePemeriksaan(context.Background(), "DK001", idAnchor, shared.StatusLanjutRawatJalan, makeUpdateReq(advanced.Format("2006-01-02"), advanced.Format("15:04:05")))

		var fErr *apperror.ForbiddenError
		if !errors.As(err, &fErr) {
			t.Fatalf("expected ForbiddenError (403) when advancing ralan timestamp after reg+24h, got %T (%v)", err, err)
		}
		if updateCalled {
			t.Fatal("expected repo.UpdatePemeriksaan NOT to be called when rejected by Vector A guard")
		}
	})

	t.Run("Vector A: PUT tanpa memajukan waktu (timestamp sama atau dikosongkan) tetap diizinkan", func(t *testing.T) {
		idAnchor := pemeriksaan.IdPemeriksaan{
			NoRawat:            noRawat,
			TanggalPemeriksaan: anchorTime.Format("2006-01-02"),
			JamPemeriksaan:     anchorTime.Format("15:04:05"),
		}

		for _, tc := range []struct {
			name string
			tgl  string
			jam  string
		}{
			{"Timestamp sama persis", idAnchor.TanggalPemeriksaan, idAnchor.JamPemeriksaan},
			{"Timestamp dikosongkan (hanya edit klinis)", "", ""},
			{"Timestamp dimundurkan (masih >= registrasi)", anchorTime.Add(-1 * time.Hour).Format("2006-01-02"), anchorTime.Add(-1 * time.Hour).Format("15:04:05")},
		} {
			t.Run(tc.name, func(t *testing.T) {
				updateCalled := false
				repo := &mockRepository{
					detailPemeriksaanFunc: func(ctx context.Context, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut) (*pemeriksaan.Pemeriksaan, error) {
						return &pemeriksaan.Pemeriksaan{
							NoRawat:           id.NoRawat,
							KodeDokterPetugas: "DK001",
							StatusLanjut:      statusLanjut,
							DataPemeriksaan: pemeriksaan.DataPemeriksaan{
								TanggalPemeriksaan: id.TanggalPemeriksaan,
								JamPemeriksaan:     id.JamPemeriksaan,
							},
						}, nil
					},
					updatePemeriksaanFunc: func(ctx context.Context, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut, req pemeriksaan.UpdatePemeriksaanRequest) error {
						updateCalled = true
						return nil
					},
				}

				svc := pemeriksaan.NewService(repo, makeRJ(), &mockRawatInapService{}, 48, logger.New())
				res, err := svc.UpdatePemeriksaan(context.Background(), "DK001", idAnchor, shared.StatusLanjutRawatJalan, makeUpdateReq(tc.tgl, tc.jam))
				if err != nil {
					t.Fatalf("expected UpdatePemeriksaan without advancing timestamp to succeed, got %v", err)
				}
				if !updateCalled || res == nil {
					t.Fatal("expected repo.UpdatePemeriksaan to be called and return updated detail")
				}
			})
		}
	})

	t.Run("Vector B: DELETE baris anchor setelah >24j registrasi ditolak 403", func(t *testing.T) {
		hapusCalled := false
		idAnchor := pemeriksaan.IdPemeriksaan{
			NoRawat:            noRawat,
			TanggalPemeriksaan: anchorTime.Format("2006-01-02"),
			JamPemeriksaan:     anchorTime.Format("15:04:05"),
		}
		repo := &mockRepository{
			detailPemeriksaanFunc: func(ctx context.Context, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut) (*pemeriksaan.Pemeriksaan, error) {
				return &pemeriksaan.Pemeriksaan{
					NoRawat:           id.NoRawat,
					KodeDokterPetugas: "DK001",
					StatusLanjut:      statusLanjut,
					DataPemeriksaan: pemeriksaan.DataPemeriksaan{
						TanggalPemeriksaan: id.TanggalPemeriksaan,
						JamPemeriksaan:     id.JamPemeriksaan,
					},
				}, nil
			},
			hapusPemeriksaanFunc: func(ctx context.Context, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut) error {
				hapusCalled = true
				return nil
			},
		}

		svc := pemeriksaan.NewService(repo, makeRJ(), &mockRawatInapService{}, 48, logger.New())
		err := svc.HapusPemeriksaan(context.Background(), "DK001", idAnchor, shared.StatusLanjutRawatJalan)

		var fErr *apperror.ForbiddenError
		if !errors.As(err, &fErr) {
			t.Fatalf("expected ForbiddenError (403) when deleting anchor row after reg+24h, got %T (%v)", err, err)
		}
		if hapusCalled {
			t.Fatal("expected repo.HapusPemeriksaan NOT to be called when rejected by Vector B guard")
		}
	})

	t.Run("Vector B: DELETE baris lebih baru bukan anchor tetap diizinkan", func(t *testing.T) {
		hapusCalled := false
		idNewer := pemeriksaan.IdPemeriksaan{
			NoRawat:            noRawat,
			TanggalPemeriksaan: newerRowTime.Format("2006-01-02"),
			JamPemeriksaan:     newerRowTime.Format("15:04:05"),
		}
		repo := &mockRepository{
			detailPemeriksaanFunc: func(ctx context.Context, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut) (*pemeriksaan.Pemeriksaan, error) {
				return &pemeriksaan.Pemeriksaan{
					NoRawat:           id.NoRawat,
					KodeDokterPetugas: "DK001",
					StatusLanjut:      statusLanjut,
					DataPemeriksaan: pemeriksaan.DataPemeriksaan{
						TanggalPemeriksaan: id.TanggalPemeriksaan,
						JamPemeriksaan:     id.JamPemeriksaan,
					},
				}, nil
			},
			hapusPemeriksaanFunc: func(ctx context.Context, id pemeriksaan.IdPemeriksaan, statusLanjut shared.StatusLanjut) error {
				hapusCalled = true
				return nil
			},
		}

		svc := pemeriksaan.NewService(repo, makeRJ(), &mockRawatInapService{}, 48, logger.New())
		if err := svc.HapusPemeriksaan(context.Background(), "DK001", idNewer, shared.StatusLanjutRawatJalan); err != nil {
			t.Fatalf("expected deleting non-anchor newer row to succeed, got %v", err)
		}
		if !hapusCalled {
			t.Fatal("expected repo.HapusPemeriksaan to be called for non-anchor row")
		}
	})
}
