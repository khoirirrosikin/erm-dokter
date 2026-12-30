package resep_test

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"erm-dokter/internal/obat"
	"erm-dokter/internal/pkg/logger"
	"erm-dokter/internal/rawatinap"
	"erm-dokter/internal/rawatjalan"
	"erm-dokter/internal/resep"
	"erm-dokter/internal/shared"
	"erm-dokter/internal/shared/apperror"
)

type mockRepository struct {
	daftarResepFunc              func(ctx context.Context, noRawat string, statusLanjut shared.StatusLanjut, filter resep.FilterDaftarResep) ([]resep.Resep, int, error)
	daftarResepByRMFunc          func(ctx context.Context, noRM string, statusLanjut shared.StatusLanjut, filter resep.FilterDaftarResep) ([]resep.Resep, int, error)
	detailResepFunc              func(ctx context.Context, noResep string) (*resep.Resep, error)
	simpanResepFunc              func(ctx context.Context, kodeDokter string, statusLanjut shared.StatusLanjut, req resep.SimpanResepRequest) (*resep.Resep, error)
	daftarAturanPakaiFunc        func(ctx context.Context, keyword string) ([]resep.AturanPakai, error)
	daftarMetodeRacikFunc        func(ctx context.Context) ([]resep.MetodeRacik, error)
	cekKeberadaanMetodeRacikFunc func(ctx context.Context, listKodeRacik []string) (map[string]bool, error)
	cekBridgingApotekBPJSFunc    func(ctx context.Context, noResep string) (bool, error)
	hapusResepFunc               func(ctx context.Context, noResep string) error
	updateResepFunc              func(ctx context.Context, noResep string, req resep.SimpanResepRequest) (*resep.Resep, error)
}

func (m *mockRepository) DaftarResep(ctx context.Context, noRawat string, statusLanjut shared.StatusLanjut, filter resep.FilterDaftarResep) ([]resep.Resep, int, error) {
	if m.daftarResepFunc != nil {
		return m.daftarResepFunc(ctx, noRawat, statusLanjut, filter)
	}
	return []resep.Resep{}, 0, nil
}

func (m *mockRepository) DaftarResepByRM(ctx context.Context, noRM string, statusLanjut shared.StatusLanjut, filter resep.FilterDaftarResep) ([]resep.Resep, int, error) {
	if m.daftarResepByRMFunc != nil {
		return m.daftarResepByRMFunc(ctx, noRM, statusLanjut, filter)
	}
	return []resep.Resep{}, 0, nil
}

func (m *mockRepository) DetailResep(ctx context.Context, noResep string) (*resep.Resep, error) {
	if m.detailResepFunc != nil {
		return m.detailResepFunc(ctx, noResep)
	}
	return nil, nil
}

func (m *mockRepository) SimpanResep(ctx context.Context, kodeDokter string, statusLanjut shared.StatusLanjut, req resep.SimpanResepRequest) (*resep.Resep, error) {
	if m.simpanResepFunc != nil {
		return m.simpanResepFunc(ctx, kodeDokter, statusLanjut, req)
	}
	return nil, nil
}

func (m *mockRepository) DaftarAturanPakai(ctx context.Context, keyword string) ([]resep.AturanPakai, error) {
	if m.daftarAturanPakaiFunc != nil {
		return m.daftarAturanPakaiFunc(ctx, keyword)
	}
	return []resep.AturanPakai{}, nil
}

func (m *mockRepository) DaftarMetodeRacik(ctx context.Context) ([]resep.MetodeRacik, error) {
	if m.daftarMetodeRacikFunc != nil {
		return m.daftarMetodeRacikFunc(ctx)
	}
	return []resep.MetodeRacik{}, nil
}

func (m *mockRepository) CekKeberadaanMetodeRacik(ctx context.Context, listKodeRacik []string) (map[string]bool, error) {
	if m.cekKeberadaanMetodeRacikFunc != nil {
		return m.cekKeberadaanMetodeRacikFunc(ctx, listKodeRacik)
	}
	res := make(map[string]bool)
	for _, k := range listKodeRacik {
		res[k] = true
	}
	return res, nil
}

func (m *mockRepository) CekBridgingApotekBPJS(ctx context.Context, noResep string) (bool, error) {
	if m.cekBridgingApotekBPJSFunc != nil {
		return m.cekBridgingApotekBPJSFunc(ctx, noResep)
	}
	return false, nil
}

func (m *mockRepository) HapusResep(ctx context.Context, noResep string) error {
	if m.hapusResepFunc != nil {
		return m.hapusResepFunc(ctx, noResep)
	}
	return nil
}

func (m *mockRepository) UpdateResep(ctx context.Context, noResep string, req resep.SimpanResepRequest) (*resep.Resep, error) {
	if m.updateResepFunc != nil {
		return m.updateResepFunc(ctx, noResep, req)
	}
	return nil, nil
}

type mockRawatJalanService struct {
	rawatjalan.Service
	getWaktuRegistrasiFunc func(ctx context.Context, noRawat string) (string, string, bool, error)
	getWaktuAcuanRalanFunc func(ctx context.Context, noRawat string, waktuRegistrasi time.Time) (time.Time, string, error)
	getInfoRegistrasiFunc  func(ctx context.Context, noRawat string) (*rawatjalan.InfoRegistrasiPasien, error)
	cekAksesKunjunganFunc  func(ctx context.Context, noRawat string, kodeDokter string) (bool, bool, error)
}

func (m *mockRawatJalanService) GetWaktuAcuanRalan(ctx context.Context, noRawat string, waktuRegistrasi time.Time) (time.Time, string, error) {
	if m.getWaktuAcuanRalanFunc != nil {
		return m.getWaktuAcuanRalanFunc(ctx, noRawat, waktuRegistrasi)
	}
	return waktuRegistrasi, "registrasi", nil
}

func (m *mockRawatJalanService) CekAksesKunjungan(ctx context.Context, noRawat string, kodeDokter string) (bool, bool, error) {
	if m.cekAksesKunjunganFunc != nil {
		return m.cekAksesKunjunganFunc(ctx, noRawat, kodeDokter)
	}
	return true, true, nil
}

func (m *mockRawatJalanService) GetWaktuRegistrasi(ctx context.Context, noRawat string) (string, string, bool, error) {
	if m.getWaktuRegistrasiFunc != nil {
		return m.getWaktuRegistrasiFunc(ctx, noRawat)
	}
	return time.Now().Format("2006-01-02"), "08:00:00", true, nil
}

func (m *mockRawatJalanService) GetInfoRegistrasi(ctx context.Context, noRawat string) (*rawatjalan.InfoRegistrasiPasien, error) {
	if m.getInfoRegistrasiFunc != nil {
		return m.getInfoRegistrasiFunc(ctx, noRawat)
	}
	tgl := time.Now().Format("2006-01-02")
	jam := "08:00:00"
	if m.getWaktuRegistrasiFunc != nil {
		t, j, exists, err := m.getWaktuRegistrasiFunc(ctx, noRawat)
		if err != nil {
			return nil, err
		}
		if !exists {
			return nil, apperror.NewNotFoundError("Data registrasi kunjungan pasien tidak ditemukan")
		}
		tgl = t
		jam = j
	}
	return &rawatjalan.InfoRegistrasiPasien{
		TanggalRegistrasi: tgl,
		JamRegistrasi:     jam,
		KodePenjamin:      "UMU",
		StatusBayar:       "Belum Bayar",
	}, nil
}

type mockObatService struct {
	obat.Service
	cekKeberadaanObatFunc func(ctx context.Context, listKodeObat []string) (map[string]bool, error)
}

func (m *mockObatService) CekKeberadaanObat(ctx context.Context, listKodeObat []string) (map[string]bool, error) {
	if m.cekKeberadaanObatFunc != nil {
		return m.cekKeberadaanObatFunc(ctx, listKodeObat)
	}
	res := make(map[string]bool)
	for _, k := range listKodeObat {
		res[k] = true
	}
	return res, nil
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

func TestFilterDaftarResep_Validate(t *testing.T) {
	t.Run("Valid tanggal range", func(t *testing.T) {
		f := resep.FilterDaftarResep{
			Tanggal: "2026-04-01,2026-04-30",
			Page:    1,
			Limit:   10,
		}
		if errs := f.Validate(); errs != nil {
			t.Fatalf("expected nil validation errors, got %v", errs)
		}
	})

	t.Run("Invalid tanggal format", func(t *testing.T) {
		f := resep.FilterDaftarResep{
			Tanggal: "invalid-date",
		}
		if errs := f.Validate(); errs == nil {
			t.Fatal("expected validation error for invalid date format, got nil")
		}
	})

	t.Run("Invalid tanggal reversed range", func(t *testing.T) {
		f := resep.FilterDaftarResep{
			Tanggal: "2026-04-30,2026-04-01",
		}
		if errs := f.Validate(); errs == nil {
			t.Fatal("expected validation error for reversed date range, got nil")
		}
	})

	t.Run("Sanitize limit and page", func(t *testing.T) {
		f := resep.FilterDaftarResep{
			Page:  0,
			Limit: 200,
		}
		f.Sanitize()
		if f.Page != 1 {
			t.Errorf("expected page 1, got %d", f.Page)
		}
		if f.Limit != 100 {
			t.Errorf("expected limit 100, got %d", f.Limit)
		}
	})
}

func TestDaftarResep_Success(t *testing.T) {
	mockData := []resep.Resep{
		{
			NoResep:          "202604230001",
			NoRawat:          "2026/04/23/000001",
			TanggalPeresepan: "2026-04-23",
			JamPeresepan:     "10:00:00",
			Status:           "ralan",
			KodeDokter:       "DK001",
			NamaDokter:       "dr. Budi",
			ResepDokter: []resep.ResepDokter{
				{
					ItemObatResep: resep.ItemObatResep{
						KodeObat: "B001",
						NamaObat: "Paracetamol 500mg",
						Jumlah:   10,
						Satuan:   "TAB",
					},
					AturanPakai: "3x1",
				},
			},
			ResepDokterRacikan: []resep.ResepDokterRacikan{},
		},
	}

	mockRepo := &mockRepository{
		daftarResepFunc: func(ctx context.Context, noRawat string, statusLanjut shared.StatusLanjut, filter resep.FilterDaftarResep) ([]resep.Resep, int, error) {
			return mockData, 1, nil
		},
	}

	log := logger.New()
	mockRJ := &mockRawatJalanService{}
	mockRI := &mockRawatInapService{}
	mockObat := &mockObatService{}
	svc := resep.NewService(mockRepo, mockRJ, mockRI, mockObat, 48, log)
	ctx := context.Background()

	t.Run("Status Ralan", func(t *testing.T) {
		data, meta, err := svc.DaftarResep(ctx, "2026/04/23/000001", shared.StatusLanjutRawatJalan, resep.FilterDaftarResep{Page: 1, Limit: 5})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(data) != 1 {
			t.Fatalf("expected 1 resep, got %d", len(data))
		}
		if meta.TotalRecords != 1 {
			t.Fatalf("expected total records 1, got %d", meta.TotalRecords)
		}
	})

	t.Run("Status Semua", func(t *testing.T) {
		data, meta, err := svc.DaftarResep(ctx, "2026/04/23/000001", "Semua", resep.FilterDaftarResep{Page: 1, Limit: 5})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(data) != 1 {
			t.Fatalf("expected 1 resep, got %d", len(data))
		}
		if meta.TotalPages != 1 {
			t.Fatalf("expected total pages 1, got %d", meta.TotalPages)
		}
	})
}

func TestDaftarResep_RepoError(t *testing.T) {
	mockRepo := &mockRepository{
		daftarResepFunc: func(ctx context.Context, noRawat string, statusLanjut shared.StatusLanjut, filter resep.FilterDaftarResep) ([]resep.Resep, int, error) {
			return nil, 0, errors.New("database error")
		},
	}

	log := logger.New()
	mockRJ := &mockRawatJalanService{}
	mockRI := &mockRawatInapService{}
	mockObat := &mockObatService{}
	svc := resep.NewService(mockRepo, mockRJ, mockRI, mockObat, 48, log)
	ctx := context.Background()

	_, _, err := svc.DaftarResep(ctx, "2026/04/23/000001", shared.StatusLanjutRawatJalan, resep.FilterDaftarResep{})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestDaftarResepByRM_Success(t *testing.T) {
	mockData := []resep.Resep{
		{
			NoResep:          "202604230002",
			NoRawat:          "2026/04/23/000002",
			TanggalPeresepan: "2026-04-23",
			JamPeresepan:     "11:00:00",
			Status:           "ranap",
			KodeDokter:       "DK002",
			NamaDokter:       "dr. Siti",
			ResepDokter:      []resep.ResepDokter{},
			ResepDokterRacikan: []resep.ResepDokterRacikan{
				{
					NoRacik:         "1",
					NamaRacik:       "Puyer Flu",
					KodeMetodeRacik: "PULV",
					NamaMetodeRacik: "Puyer",
					JumlahRacikan:   10,
					AturanPakai:     "3x1 bungkus",
					Keterangan:      "Sesudah makan",
					DetailRacikan: []resep.ResepDokterRacikanDetail{
						{
							ItemObatResep: resep.ItemObatResep{
								KodeObat: "B002",
								NamaObat: "CTM",
								Jumlah:   2.5,
								Satuan:   "TAB",
							},
							Kandungan: "4mg",
						},
					},
				},
			},
		},
	}

	mockRepo := &mockRepository{
		daftarResepByRMFunc: func(ctx context.Context, noRM string, statusLanjut shared.StatusLanjut, filter resep.FilterDaftarResep) ([]resep.Resep, int, error) {
			return mockData, 1, nil
		},
	}

	log := logger.New()
	mockRJ := &mockRawatJalanService{}
	mockRI := &mockRawatInapService{}
	mockObat := &mockObatService{}
	svc := resep.NewService(mockRepo, mockRJ, mockRI, mockObat, 48, log)
	ctx := context.Background()

	t.Run("Status Ranap", func(t *testing.T) {
		data, meta, err := svc.DaftarResepByRM(ctx, "123456", shared.StatusLanjutRawatInap, resep.FilterDaftarResep{Page: 1, Limit: 5})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(data) != 1 {
			t.Fatalf("expected 1 resep, got %d", len(data))
		}
		if len(data[0].ResepDokterRacikan) != 1 {
			t.Fatalf("expected 1 racikan, got %d", len(data[0].ResepDokterRacikan))
		}
		if len(data[0].ResepDokterRacikan[0].DetailRacikan) != 1 {
			t.Fatalf("expected 1 detail racikan, got %d", len(data[0].ResepDokterRacikan[0].DetailRacikan))
		}
		if meta.TotalRecords != 1 {
			t.Fatalf("expected total records 1, got %d", meta.TotalRecords)
		}
	})

	t.Run("Status Semua", func(t *testing.T) {
		data, meta, err := svc.DaftarResepByRM(ctx, "123456", "Semua", resep.FilterDaftarResep{Page: 1, Limit: 5})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(data) != 1 {
			t.Fatalf("expected 1 resep, got %d", len(data))
		}
		if meta.TotalRecords != 1 {
			t.Fatalf("expected total records 1, got %d", meta.TotalRecords)
		}
	})
}

func TestDaftarResepByRM_RepoError(t *testing.T) {
	mockRepo := &mockRepository{
		daftarResepByRMFunc: func(ctx context.Context, noRM string, statusLanjut shared.StatusLanjut, filter resep.FilterDaftarResep) ([]resep.Resep, int, error) {
			return nil, 0, errors.New("database error")
		},
	}

	log := logger.New()
	mockRJ := &mockRawatJalanService{}
	mockRI := &mockRawatInapService{}
	mockObat := &mockObatService{}
	svc := resep.NewService(mockRepo, mockRJ, mockRI, mockObat, 48, log)
	ctx := context.Background()

	_, _, err := svc.DaftarResepByRM(ctx, "123456", shared.StatusLanjutRawatJalan, resep.FilterDaftarResep{})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestDetailResep_Success(t *testing.T) {
	mockRepo := &mockRepository{
		detailResepFunc: func(ctx context.Context, noResep string) (*resep.Resep, error) {
			return &resep.Resep{
				NoResep: noResep,
				NoRawat: "2026/08/28/000001",
			}, nil
		},
	}

	log := logger.New()
	mockRJ := &mockRawatJalanService{}
	mockRI := &mockRawatInapService{}
	mockObat := &mockObatService{}
	svc := resep.NewService(mockRepo, mockRJ, mockRI, mockObat, 48, log)

	res, err := svc.DetailResep(context.Background(), "202608280001")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.NoResep != "202608280001" {
		t.Errorf("expected 202608280001, got %s", res.NoResep)
	}
}

func TestDetailResep_NotFound(t *testing.T) {
	mockRepo := &mockRepository{
		detailResepFunc: func(ctx context.Context, noResep string) (*resep.Resep, error) {
			return nil, nil
		},
	}

	log := logger.New()
	mockRJ := &mockRawatJalanService{}
	mockRI := &mockRawatInapService{}
	mockObat := &mockObatService{}
	svc := resep.NewService(mockRepo, mockRJ, mockRI, mockObat, 48, log)

	_, err := svc.DetailResep(context.Background(), "202608280001")
	if err == nil {
		t.Fatal("expected not found error, got nil")
	}
}

func TestSimpanResep_Success(t *testing.T) {
	today := time.Now().Format("2006-01-02")
	mockRepo := &mockRepository{
		simpanResepFunc: func(ctx context.Context, kodeDokter string, statusLanjut shared.StatusLanjut, req resep.SimpanResepRequest) (*resep.Resep, error) {
			return &resep.Resep{
				NoResep:          "202608280001",
				NoRawat:          req.NoRawat,
				TanggalPeresepan: req.TanggalPeresepan,
				JamPeresepan:     req.JamPeresepan,
				KodeDokter:       kodeDokter,
				Status:           string(statusLanjut),
			}, nil
		},
	}
	mockRI := &mockRawatInapService{
		cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
			return false, false, nil
		},
	}

	mockRJ := &mockRawatJalanService{
		getWaktuRegistrasiFunc: func(ctx context.Context, noRawat string) (string, string, bool, error) {
			return today, "07:00:00", true, nil
		},
	}

	log := logger.New()
	mockObat := &mockObatService{}
	svc := resep.NewService(mockRepo, mockRJ, mockRI, mockObat, 48, log)

	req := resep.SimpanResepRequest{
		NoRawat:          "2026/08/28/000001",
		TanggalPeresepan: today,
		JamPeresepan:     "08:00:00",
		ResepDokter: []resep.ResepDokterInput{
			{
				ItemObatInput: resep.ItemObatInput{
					KodeObat: "OBAT001",
					Jumlah:   10,
				},
				AturanPakai: "3x1",
			},
		},
	}

	res, err := svc.SimpanResep(context.Background(), "DK001", shared.StatusLanjutRawatJalan, req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.NoResep != "202608280001" {
		t.Errorf("expected 202608280001, got %s", res.NoResep)
	}
}

func TestSimpanResep_RegistrationNotFound(t *testing.T) {
	mockRepo := &mockRepository{}
	mockRJ := &mockRawatJalanService{
		getWaktuRegistrasiFunc: func(ctx context.Context, noRawat string) (string, string, bool, error) {
			return "", "", false, nil
		},
	}

	log := logger.New()
	mockRI := &mockRawatInapService{}
	mockObat := &mockObatService{}
	svc := resep.NewService(mockRepo, mockRJ, mockRI, mockObat, 48, log)

	req := resep.SimpanResepRequest{
		NoRawat:          "2026/08/28/000001",
		TanggalPeresepan: time.Now().Format("2006-01-02"),
		JamPeresepan:     "08:00:00",
	}

	_, err := svc.SimpanResep(context.Background(), "DK001", shared.StatusLanjutRawatJalan, req)
	if err == nil {
		t.Fatal("expected error registration not found, got nil")
	}
}

func TestSimpanResep_WaktuSebelumRegistrasi(t *testing.T) {
	today := time.Now().Format("2006-01-02")
	mockRepo := &mockRepository{}
	mockRJ := &mockRawatJalanService{
		getWaktuRegistrasiFunc: func(ctx context.Context, noRawat string) (string, string, bool, error) {
			return today, "10:00:00", true, nil
		},
	}

	log := logger.New()
	mockRI := &mockRawatInapService{}
	mockObat := &mockObatService{}
	svc := resep.NewService(mockRepo, mockRJ, mockRI, mockObat, 48, log)

	req := resep.SimpanResepRequest{
		NoRawat:          "2026/08/28/000001",
		TanggalPeresepan: today,
		JamPeresepan:     "08:00:00",
	}

	_, err := svc.SimpanResep(context.Background(), "DK001", shared.StatusLanjutRawatJalan, req)
	if err == nil {
		t.Fatal("expected error peresepan before registration, got nil")
	}
	var valErr *apperror.ValidationError
	if !errors.As(err, &valErr) {
		t.Errorf("expected ValidationError, got %T", err)
	}
}

func TestSimpanResep_Lewat48Jam(t *testing.T) {
	threeDaysAgo := time.Now().Add(-72 * time.Hour).Format("2006-01-02")
	mockRepo := &mockRepository{}
	mockRJ := &mockRawatJalanService{
		getWaktuRegistrasiFunc: func(ctx context.Context, noRawat string) (string, string, bool, error) {
			return threeDaysAgo, "08:00:00", true, nil
		},
	}

	log := logger.New()
	mockRI := &mockRawatInapService{}
	mockObat := &mockObatService{}
	svc := resep.NewService(mockRepo, mockRJ, mockRI, mockObat, 48, log)

	req := resep.SimpanResepRequest{
		NoRawat:          "2026/08/28/000001",
		TanggalPeresepan: time.Now().Format("2006-01-02"),
		JamPeresepan:     "08:00:00",
	}

	_, err := svc.SimpanResep(context.Background(), "DK001", shared.StatusLanjutRawatJalan, req)
	if err == nil {
		t.Fatal("expected error 48 hours exceeded, got nil")
	}
}

func TestSimpanResep_PasienBPJSSudahBayar(t *testing.T) {
	today := time.Now().Format("2006-01-02")
	mockRJ := &mockRawatJalanService{
		getInfoRegistrasiFunc: func(ctx context.Context, noRawat string) (*rawatjalan.InfoRegistrasiPasien, error) {
			return &rawatjalan.InfoRegistrasiPasien{
				TanggalRegistrasi: today,
				JamRegistrasi:     "08:00:00",
				KodePenjamin:      "BPJ",
				StatusBayar:       "Sudah Bayar",
			}, nil
		},
	}
	mockRepo := &mockRepository{}
	mockRI := &mockRawatInapService{
		cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
			return false, false, nil
		},
	}
	mockObat := &mockObatService{}
	log := logger.New()
	svc := resep.NewService(mockRepo, mockRJ, mockRI, mockObat, 48, log)

	req := resep.SimpanResepRequest{
		NoRawat:          "2026/08/28/000001",
		TanggalPeresepan: today,
		JamPeresepan:     "09:00:00",
	}
	_, err := svc.SimpanResep(context.Background(), "DK001", shared.StatusLanjutRawatJalan, req)
	if err == nil {
		t.Fatal("expected error for paid BPJS patient, got nil")
	}
	if err.Error() != "Pasien BPJS sudah bayar, resep tidak dapat disimpan" {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestSimpanResep_StatusKamarInap(t *testing.T) {
	now := time.Now()
	today := now.Format("2006-01-02")
	regTime := now.Add(-2 * time.Hour)
	mockRJ := &mockRawatJalanService{
		getWaktuRegistrasiFunc: func(ctx context.Context, noRawat string) (string, string, bool, error) {
			return regTime.Format("2006-01-02"), regTime.Format("15:04:05"), true, nil
		},
	}
	log := logger.New()

	t.Run("Pasien aktif ranap tetap bisa buat resep ralan selama <= 48 jam dari registrasi", func(t *testing.T) {
		mockRepo := &mockRepository{
			simpanResepFunc: func(ctx context.Context, kodeDokter string, statusLanjut shared.StatusLanjut, req resep.SimpanResepRequest) (*resep.Resep, error) {
				return &resep.Resep{NoResep: "202608280099"}, nil
			},
		}
		mockRI := &mockRawatInapService{
			cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
				return true, true, nil
			},
		}
		svc := resep.NewService(mockRepo, mockRJ, mockRI, &mockObatService{}, 48, log)
		req := resep.SimpanResepRequest{
			NoRawat:          "2026/08/28/000001",
			TanggalPeresepan: now.Format("2006-01-02"),
			JamPeresepan:     now.Format("15:04:05"),
		}
		res, err := svc.SimpanResep(context.Background(), "DK001", shared.StatusLanjutRawatJalan, req)
		if err != nil {
			t.Fatalf("expected success for ralan prescription <= 48h, got: %v", err)
		}
		if res.NoResep != "202608280099" {
			t.Errorf("expected no_resep 202608280099, got %s", res.NoResep)
		}
	})

	t.Run("Pasien aktif ranap ditolak buat resep ralan jika registrasi > 48 jam", func(t *testing.T) {
		oldReg := now.Add(-50 * time.Hour)
		oldRJ := &mockRawatJalanService{
			getWaktuRegistrasiFunc: func(ctx context.Context, noRawat string) (string, string, bool, error) {
				return oldReg.Format("2006-01-02"), oldReg.Format("15:04:05"), true, nil
			},
		}
		mockRI := &mockRawatInapService{
			cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
				return true, true, nil
			},
		}
		svc := resep.NewService(&mockRepository{}, oldRJ, mockRI, &mockObatService{}, 48, log)
		req := resep.SimpanResepRequest{
			NoRawat:          "2026/08/28/000001",
			TanggalPeresepan: now.Format("2006-01-02"),
			JamPeresepan:     now.Format("15:04:05"),
		}
		_, err := svc.SimpanResep(context.Background(), "DK001", shared.StatusLanjutRawatJalan, req)
		var fErr *apperror.ForbiddenError
		if !errors.As(err, &fErr) {
			t.Fatalf("expected ForbiddenError for ralan > 48h even when active in ranap, got: %v", err)
		}
	})

	t.Run("Pasien checkout ranap <= 48 jam bisa buat resep ranap selama waktu_peresepan <= waktu_keluar", func(t *testing.T) {
		oldReg := now.Add(-5 * 24 * time.Hour)
		checkout := now.Add(-12 * time.Hour)
		inputTime := checkout.Add(-1 * time.Hour)
		oldRJ := &mockRawatJalanService{
			getWaktuRegistrasiFunc: func(ctx context.Context, noRawat string) (string, string, bool, error) {
				return oldReg.Format("2006-01-02"), oldReg.Format("15:04:05"), true, nil
			},
		}
		mockRepo := &mockRepository{
			simpanResepFunc: func(ctx context.Context, kodeDokter string, statusLanjut shared.StatusLanjut, req resep.SimpanResepRequest) (*resep.Resep, error) {
				return &resep.Resep{NoResep: "202608280100"}, nil
			},
		}
		mockRI := &mockRawatInapService{
			cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
				return false, true, nil
			},
			getWaktuKeluarTerakhirFunc: func(ctx context.Context, noRawat string) (string, string, error) {
				return checkout.Format("2006-01-02"), checkout.Format("15:04:05"), nil
			},
		}
		svc := resep.NewService(mockRepo, oldRJ, mockRI, &mockObatService{}, 48, log)
		req := resep.SimpanResepRequest{
			NoRawat:          "2026/08/28/000001",
			TanggalPeresepan: inputTime.Format("2006-01-02"),
			JamPeresepan:     inputTime.Format("15:04:05"),
		}
		if _, err := svc.SimpanResep(context.Background(), "DK001", shared.StatusLanjutRawatInap, req); err != nil {
			t.Fatalf("expected allowed post-checkout <= 48h with input <= checkout, got %v", err)
		}
	})

	t.Run("Pasien checkout ranap <= 48 jam ditolak jika waktu_peresepan > waktu_keluar", func(t *testing.T) {
		oldReg := now.Add(-5 * 24 * time.Hour)
		checkout := now.Add(-12 * time.Hour)
		inputAfterCheckout := checkout.Add(1 * time.Hour)
		oldRJ := &mockRawatJalanService{
			getWaktuRegistrasiFunc: func(ctx context.Context, noRawat string) (string, string, bool, error) {
				return oldReg.Format("2006-01-02"), oldReg.Format("15:04:05"), true, nil
			},
		}
		mockRI := &mockRawatInapService{
			cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
				return false, true, nil
			},
			getWaktuKeluarTerakhirFunc: func(ctx context.Context, noRawat string) (string, string, error) {
				return checkout.Format("2006-01-02"), checkout.Format("15:04:05"), nil
			},
		}
		svc := resep.NewService(&mockRepository{}, oldRJ, mockRI, &mockObatService{}, 48, log)
		req := resep.SimpanResepRequest{
			NoRawat:          "2026/08/28/000001",
			TanggalPeresepan: inputAfterCheckout.Format("2006-01-02"),
			JamPeresepan:     inputAfterCheckout.Format("15:04:05"),
		}
		_, err := svc.SimpanResep(context.Background(), "DK001", shared.StatusLanjutRawatInap, req)
		var valErr *apperror.ValidationError
		if !errors.As(err, &valErr) || valErr.Fields["tanggal_peresepan"] == "" {
			t.Fatalf("expected ValidationError on tanggal_peresepan when input > checkout, got %v", err)
		}
	})

	t.Run("Pasien checkout ranap > 48 jam tidak bisa buat resep ranap", func(t *testing.T) {
		oldReg := now.Add(-6 * 24 * time.Hour)
		checkout := now.Add(-50 * time.Hour)
		inputTime := checkout.Add(-1 * time.Hour)
		oldRJ := &mockRawatJalanService{
			getWaktuRegistrasiFunc: func(ctx context.Context, noRawat string) (string, string, bool, error) {
				return oldReg.Format("2006-01-02"), oldReg.Format("15:04:05"), true, nil
			},
		}
		mockRI := &mockRawatInapService{
			cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
				return false, true, nil
			},
			getWaktuKeluarTerakhirFunc: func(ctx context.Context, noRawat string) (string, string, error) {
				return checkout.Format("2006-01-02"), checkout.Format("15:04:05"), nil
			},
		}
		svc := resep.NewService(&mockRepository{}, oldRJ, mockRI, &mockObatService{}, 48, log)
		req := resep.SimpanResepRequest{
			NoRawat:          "2026/08/28/000001",
			TanggalPeresepan: inputTime.Format("2006-01-02"),
			JamPeresepan:     inputTime.Format("15:04:05"),
		}
		_, err := svc.SimpanResep(context.Background(), "DK001", shared.StatusLanjutRawatInap, req)
		var fErr *apperror.ForbiddenError
		if !errors.As(err, &fErr) {
			t.Fatalf("expected ForbiddenError when > 48h post-checkout, got %v", err)
		}
	})

	t.Run("Pasien tidak pernah ranap mencoba resep ranap", func(t *testing.T) {
		mockRepo := &mockRepository{}
		mockRI := &mockRawatInapService{
			cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
				return false, false, nil
			},
		}
		mockObat := &mockObatService{}
		svc := resep.NewService(mockRepo, mockRJ, mockRI, mockObat, 48, log)
		req := resep.SimpanResepRequest{
			NoRawat:          "2026/08/28/000001",
			TanggalPeresepan: today,
			JamPeresepan:     now.Format("15:04:05"),
		}
		_, err := svc.SimpanResep(context.Background(), "DK001", shared.StatusLanjutRawatInap, req)
		if err == nil {
			t.Fatal("expected error patient never in ranap, got nil")
		}
	})
}

func TestSimpanResep_ObatNotFound(t *testing.T) {
	today := time.Now().Format("2006-01-02")
	mockRJ := &mockRawatJalanService{
		getWaktuRegistrasiFunc: func(ctx context.Context, noRawat string) (string, string, bool, error) {
			return today, "08:00:00", true, nil
		},
	}
	mockRepo := &mockRepository{}
	mockRI := &mockRawatInapService{
		cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
			return false, false, nil
		},
	}
	mockObat := &mockObatService{
		cekKeberadaanObatFunc: func(ctx context.Context, listKodeObat []string) (map[string]bool, error) {
			return map[string]bool{
				"OBAT_ADA": true,
			}, nil
		},
	}

	log := logger.New()
	svc := resep.NewService(mockRepo, mockRJ, mockRI, mockObat, 48, log)

	req := resep.SimpanResepRequest{
		NoRawat:          "2026/08/28/000001",
		TanggalPeresepan: today,
		JamPeresepan:     "09:00:00",
		ResepDokter: []resep.ResepDokterInput{
			{
				ItemObatInput: resep.ItemObatInput{
					KodeObat: "OBAT_TIDAK_ADA",
					Jumlah:   10,
				},
				AturanPakai: "3x1",
			},
		},
		ResepRacikan: []resep.ResepRacikanInput{
			{
				NamaRacik:     "Puyer Flu",
				KodeRacik:     "PULV",
				JumlahRacikan: 10,
				AturanPakai:   "3x1",
				Detail: []resep.ResepRacikanDetailInput{
					{
						ItemObatInput: resep.ItemObatInput{
							KodeObat: "OBAT_TIDAK_ADA_2",
							Jumlah:   5,
						},
					},
				},
			},
		},
	}

	_, err := svc.SimpanResep(context.Background(), "DK001", shared.StatusLanjutRawatJalan, req)
	if err == nil {
		t.Fatal("expected ValidationError for non-existent medicines, got nil")
	}

	var valErr *apperror.ValidationError
	if !errors.As(err, &valErr) {
		t.Fatalf("expected ValidationError, got %T", err)
	}

	if _, exists := valErr.Fields["resep_dokter[0].id_obat"]; !exists {
		t.Errorf("expected error for resep_dokter[0].id_obat, got %v", valErr)
	}
	if _, exists := valErr.Fields["resep_racikan[0].detail[0].id_obat"]; !exists {
		t.Errorf("expected error for resep_racikan[0].detail[0].id_obat, got %v", valErr)
	}
}

func TestSimpanResep_MetodeRacikNotFound(t *testing.T) {
	today := time.Now().Format("2006-01-02")
	mockRJ := &mockRawatJalanService{
		getWaktuRegistrasiFunc: func(ctx context.Context, noRawat string) (string, string, bool, error) {
			return today, "08:00:00", true, nil
		},
	}
	mockRepo := &mockRepository{
		cekKeberadaanMetodeRacikFunc: func(ctx context.Context, listKodeRacik []string) (map[string]bool, error) {
			return map[string]bool{
				"PULV": true,
			}, nil
		},
	}
	mockRI := &mockRawatInapService{
		cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
			return false, false, nil
		},
	}
	mockObat := &mockObatService{
		cekKeberadaanObatFunc: func(ctx context.Context, listKodeObat []string) (map[string]bool, error) {
			return map[string]bool{
				"OBAT001": true,
			}, nil
		},
	}

	log := logger.New()
	svc := resep.NewService(mockRepo, mockRJ, mockRI, mockObat, 48, log)

	req := resep.SimpanResepRequest{
		NoRawat:          "2026/08/28/000001",
		TanggalPeresepan: today,
		JamPeresepan:     "09:00:00",
		ResepRacikan: []resep.ResepRacikanInput{
			{
				NamaRacik:     "Puyer Flu",
				KodeRacik:     "METODE_TIDAK_ADA",
				JumlahRacikan: 10,
				AturanPakai:   "3x1",
				Detail: []resep.ResepRacikanDetailInput{
					{
						ItemObatInput: resep.ItemObatInput{
							KodeObat: "OBAT001",
							Jumlah:   5,
						},
					},
				},
			},
		},
	}

	_, err := svc.SimpanResep(context.Background(), "DK001", shared.StatusLanjutRawatJalan, req)
	if err == nil {
		t.Fatal("expected ValidationError for non-existent metode racik, got nil")
	}

	var valErr *apperror.ValidationError
	if !errors.As(err, &valErr) {
		t.Fatalf("expected ValidationError, got %T", err)
	}

	if _, exists := valErr.Fields["resep_racikan[0].kode_racik"]; !exists {
		t.Errorf("expected error for resep_racikan[0].kode_racik, got %v", valErr)
	}
}

func TestDaftarAturanPakai_Success(t *testing.T) {
	mockData := []resep.AturanPakai{
		{AturanPakai: "3 x 1 tablet sesudah makan"},
		{AturanPakai: "2 x 1 tablet sesudah makan"},
	}

	mockRepo := &mockRepository{
		daftarAturanPakaiFunc: func(ctx context.Context, keyword string) ([]resep.AturanPakai, error) {
			if keyword == "3 x 1" {
				return []resep.AturanPakai{mockData[0]}, nil
			}
			return mockData, nil
		},
	}

	log := logger.New()
	mockRJ := &mockRawatJalanService{}
	mockRI := &mockRawatInapService{}
	mockObat := &mockObatService{}
	svc := resep.NewService(mockRepo, mockRJ, mockRI, mockObat, 48, log)
	ctx := context.Background()

	t.Run("Tanpa keyword", func(t *testing.T) {
		data, err := svc.DaftarAturanPakai(ctx, "")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(data) != 2 {
			t.Fatalf("expected 2 aturan pakai, got %d", len(data))
		}
	})

	t.Run("Dengan keyword", func(t *testing.T) {
		data, err := svc.DaftarAturanPakai(ctx, "3 x 1")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(data) != 1 {
			t.Fatalf("expected 1 aturan pakai, got %d", len(data))
		}
		if data[0].AturanPakai != "3 x 1 tablet sesudah makan" {
			t.Errorf("expected '3 x 1 tablet sesudah makan', got '%s'", data[0].AturanPakai)
		}
	})
}

func TestDaftarAturanPakai_RepoError(t *testing.T) {
	mockRepo := &mockRepository{
		daftarAturanPakaiFunc: func(ctx context.Context, keyword string) ([]resep.AturanPakai, error) {
			return nil, errors.New("database connection failed")
		},
	}

	log := logger.New()
	mockRJ := &mockRawatJalanService{}
	mockRI := &mockRawatInapService{}
	mockObat := &mockObatService{}
	svc := resep.NewService(mockRepo, mockRJ, mockRI, mockObat, 48, log)
	ctx := context.Background()

	_, err := svc.DaftarAturanPakai(ctx, "")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestDaftarMetodeRacik_Success(t *testing.T) {
	mockData := []resep.MetodeRacik{
		{Kode: "PULV", Nama: "Puyer / Serbuk"},
		{Kode: "CAPS", Nama: "Kapsul"},
	}

	mockRepo := &mockRepository{
		daftarMetodeRacikFunc: func(ctx context.Context) ([]resep.MetodeRacik, error) {
			return mockData, nil
		},
	}

	log := logger.New()
	mockRJ := &mockRawatJalanService{}
	mockRI := &mockRawatInapService{}
	mockObat := &mockObatService{}
	svc := resep.NewService(mockRepo, mockRJ, mockRI, mockObat, 48, log)
	ctx := context.Background()

	data, err := svc.DaftarMetodeRacik(ctx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(data) != 2 {
		t.Fatalf("expected 2 metode racik, got %d", len(data))
	}
	if data[0].Kode != "PULV" || data[0].Nama != "Puyer / Serbuk" {
		t.Errorf("expected PULV, got %+v", data[0])
	}
}

func TestDaftarMetodeRacik_RepoError(t *testing.T) {
	mockRepo := &mockRepository{
		daftarMetodeRacikFunc: func(ctx context.Context) ([]resep.MetodeRacik, error) {
			return nil, errors.New("database error")
		},
	}

	log := logger.New()
	mockRJ := &mockRawatJalanService{}
	mockRI := &mockRawatInapService{}
	mockObat := &mockObatService{}
	svc := resep.NewService(mockRepo, mockRJ, mockRI, mockObat, 48, log)
	ctx := context.Background()

	_, err := svc.DaftarMetodeRacik(ctx)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestHapusResep_Success(t *testing.T) {
	today := time.Now().Format("2006-01-02")
	mockRepo := &mockRepository{
		detailResepFunc: func(ctx context.Context, noResep string) (*resep.Resep, error) {
			return &resep.Resep{
				NoResep:           "202608280001",
				NoRawat:           "2026/08/28/000001",
				KodeDokter:        "DK001",
				NamaDokter:        "dr. Budi",
				Status:            "ralan",
				TanggalPerawatan:  "0000-00-00",
				JamPerawatan:      "00:00:00",
				TanggalPenyerahan: "0000-00-00",
				JamPenyerahan:     "00:00:00",
			}, nil
		},
		hapusResepFunc: func(ctx context.Context, noResep string) error {
			return nil
		},
	}

	mockRJ := &mockRawatJalanService{
		getWaktuRegistrasiFunc: func(ctx context.Context, noRawat string) (string, string, bool, error) {
			return today, "08:00:00", true, nil
		},
	}

	log := logger.New()
	svc := resep.NewService(mockRepo, mockRJ, &mockRawatInapService{}, &mockObatService{}, 48, log)

	err := svc.HapusResep(context.Background(), "DK001", "2026/08/28/000001", "202608280001", shared.StatusLanjutRawatJalan)
	if err != nil {
		t.Fatalf("expected nil error on success, got: %v", err)
	}
}

func TestHapusResep_NotFound(t *testing.T) {
	mockRepo := &mockRepository{
		detailResepFunc: func(ctx context.Context, noResep string) (*resep.Resep, error) {
			return nil, nil
		},
	}

	log := logger.New()
	svc := resep.NewService(mockRepo, &mockRawatJalanService{}, &mockRawatInapService{}, &mockObatService{}, 48, log)

	err := svc.HapusResep(context.Background(), "DK001", "2026/08/28/000001", "202608280001", shared.StatusLanjutRawatJalan)
	if err == nil {
		t.Fatal("expected error for not found resep, got nil")
	}

	var notFoundErr *apperror.NotFoundError
	if !errors.As(err, &notFoundErr) {
		t.Fatalf("expected NotFoundError, got %T: %v", err, err)
	}
}

func TestHapusResep_NoRawatMismatch(t *testing.T) {
	mockRepo := &mockRepository{
		detailResepFunc: func(ctx context.Context, noResep string) (*resep.Resep, error) {
			return &resep.Resep{
				NoResep:    "202608280001",
				NoRawat:    "2026/08/28/999999",
				KodeDokter: "DK001",
			}, nil
		},
	}

	log := logger.New()
	svc := resep.NewService(mockRepo, &mockRawatJalanService{}, &mockRawatInapService{}, &mockObatService{}, 48, log)

	err := svc.HapusResep(context.Background(), "DK001", "2026/08/28/000001", "202608280001", shared.StatusLanjutRawatJalan)
	if err == nil {
		t.Fatal("expected error for no_rawat mismatch, got nil")
	}

	var notFoundErr *apperror.NotFoundError
	if !errors.As(err, &notFoundErr) {
		t.Fatalf("expected NotFoundError, got %T: %v", err, err)
	}
}

func TestHapusResep_ForbiddenOtherDoctor(t *testing.T) {
	mockRepo := &mockRepository{
		detailResepFunc: func(ctx context.Context, noResep string) (*resep.Resep, error) {
			return &resep.Resep{
				NoResep:    "202608280001",
				NoRawat:    "2026/08/28/000001",
				KodeDokter: "DK002",
				NamaDokter: "dr. Lain",
				Status:     "ralan",
			}, nil
		},
	}

	log := logger.New()
	svc := resep.NewService(mockRepo, &mockRawatJalanService{}, &mockRawatInapService{}, &mockObatService{}, 48, log)

	err := svc.HapusResep(context.Background(), "DK001", "2026/08/28/000001", "202608280001", shared.StatusLanjutRawatJalan)
	if err == nil {
		t.Fatal("expected error when deleting other doctor's prescription, got nil")
	}

	var forbiddenErr *apperror.ForbiddenError
	if !errors.As(err, &forbiddenErr) {
		t.Fatalf("expected ForbiddenError, got %T: %v", err, err)
	}
}

func TestHapusResep_ForbiddenAlreadyValidatedFarmasi(t *testing.T) {
	mockRepo := &mockRepository{
		detailResepFunc: func(ctx context.Context, noResep string) (*resep.Resep, error) {
			return &resep.Resep{
				NoResep:          "202608280001",
				NoRawat:          "2026/08/28/000001",
				KodeDokter:       "DK001",
				Status:           "ralan",
				TanggalPerawatan: "2026-08-28",
				JamPerawatan:     "10:00:00",
			}, nil
		},
	}

	log := logger.New()
	svc := resep.NewService(mockRepo, &mockRawatJalanService{}, &mockRawatInapService{}, &mockObatService{}, 48, log)

	err := svc.HapusResep(context.Background(), "DK001", "2026/08/28/000001", "202608280001", shared.StatusLanjutRawatJalan)
	if err == nil {
		t.Fatal("expected error when prescription is already validated by pharmacy, got nil")
	}

	var forbiddenErr *apperror.ForbiddenError
	if !errors.As(err, &forbiddenErr) {
		t.Fatalf("expected ForbiddenError, got %T: %v", err, err)
	}
}

func TestHapusResep_ForbiddenAlreadyHandedOverFarmasi(t *testing.T) {
	mockRepo := &mockRepository{
		detailResepFunc: func(ctx context.Context, noResep string) (*resep.Resep, error) {
			return &resep.Resep{
				NoResep:           "202608280001",
				NoRawat:           "2026/08/28/000001",
				KodeDokter:        "DK001",
				Status:            "ralan",
				TanggalPenyerahan: "2026-08-28",
				JamPenyerahan:     "11:00:00",
			}, nil
		},
	}

	log := logger.New()
	svc := resep.NewService(mockRepo, &mockRawatJalanService{}, &mockRawatInapService{}, &mockObatService{}, 48, log)

	err := svc.HapusResep(context.Background(), "DK001", "2026/08/28/000001", "202608280001", shared.StatusLanjutRawatJalan)
	if err == nil {
		t.Fatal("expected error when prescription is already handed over by pharmacy, got nil")
	}

	var forbiddenErr *apperror.ForbiddenError
	if !errors.As(err, &forbiddenErr) {
		t.Fatalf("expected ForbiddenError, got %T: %v", err, err)
	}
}

func TestHapusResep_ForbiddenOver48HoursRalan(t *testing.T) {
	oldDate := time.Now().Add(-50 * time.Hour).Format("2006-01-02")
	mockRepo := &mockRepository{
		detailResepFunc: func(ctx context.Context, noResep string) (*resep.Resep, error) {
			return &resep.Resep{
				NoResep:           "202608280001",
				NoRawat:           "2026/08/28/000001",
				KodeDokter:        "DK001",
				Status:            "ralan",
				TanggalPerawatan:  "0000-00-00",
				JamPerawatan:      "00:00:00",
				TanggalPenyerahan: "0000-00-00",
				JamPenyerahan:     "00:00:00",
			}, nil
		},
	}

	mockRJ := &mockRawatJalanService{
		getWaktuRegistrasiFunc: func(ctx context.Context, noRawat string) (string, string, bool, error) {
			return oldDate, "08:00:00", true, nil
		},
	}

	log := logger.New()
	svc := resep.NewService(mockRepo, mockRJ, &mockRawatInapService{}, &mockObatService{}, 48, log)

	err := svc.HapusResep(context.Background(), "DK001", "2026/08/28/000001", "202608280001", shared.StatusLanjutRawatJalan)
	if err == nil {
		t.Fatal("expected error when deleting prescription over 48 hours for Ralan, got nil")
	}

	var forbiddenErr *apperror.ForbiddenError
	if !errors.As(err, &forbiddenErr) {
		t.Fatalf("expected ForbiddenError, got %T: %v", err, err)
	}
}

func TestHapusResep_ForbiddenInactiveRanap(t *testing.T) {
	mockRepo := &mockRepository{
		detailResepFunc: func(ctx context.Context, noResep string) (*resep.Resep, error) {
			return &resep.Resep{
				NoResep:           "202608280001",
				NoRawat:           "2026/08/28/000001",
				KodeDokter:        "DK001",
				Status:            "ranap",
				TanggalPerawatan:  "0000-00-00",
				JamPerawatan:      "00:00:00",
				TanggalPenyerahan: "0000-00-00",
				JamPenyerahan:     "00:00:00",
			}, nil
		},
	}
	mockRI := &mockRawatInapService{
		cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {

			return false, true, nil
		},
	}

	log := logger.New()
	svc := resep.NewService(mockRepo, &mockRawatJalanService{}, mockRI, &mockObatService{}, 48, log)

	err := svc.HapusResep(context.Background(), "DK001", "2026/08/28/000001", "202608280001", shared.StatusLanjutRawatInap)
	if err == nil {
		t.Fatal("expected error when deleting prescription for checked-out Ranap patient, got nil")
	}

	var bizErr *apperror.BusinessError
	if !errors.As(err, &bizErr) {
		t.Fatalf("expected BusinessError, got %T: %v", err, err)
	}
}

func TestHapusResep_ForbiddenBPJSSudahBayar(t *testing.T) {
	today := time.Now().Format("2006-01-02")
	mockRepo := &mockRepository{
		detailResepFunc: func(ctx context.Context, noResep string) (*resep.Resep, error) {
			return &resep.Resep{
				NoResep:           "202608280001",
				NoRawat:           "2026/08/28/000001",
				KodeDokter:        "DK001",
				Status:            "ralan",
				TanggalPerawatan:  "0000-00-00",
				JamPerawatan:      "00:00:00",
				TanggalPenyerahan: "0000-00-00",
				JamPenyerahan:     "00:00:00",
			}, nil
		},
	}
	mockRJ := &mockRawatJalanService{
		getInfoRegistrasiFunc: func(ctx context.Context, noRawat string) (*rawatjalan.InfoRegistrasiPasien, error) {
			return &rawatjalan.InfoRegistrasiPasien{
				TanggalRegistrasi: today,
				JamRegistrasi:     "08:00:00",
				KodePenjamin:      "BPJ",
				StatusBayar:       "Sudah Bayar",
			}, nil
		},
	}

	log := logger.New()
	svc := resep.NewService(mockRepo, mockRJ, &mockRawatInapService{}, &mockObatService{}, 48, log)

	err := svc.HapusResep(context.Background(), "DK001", "2026/08/28/000001", "202608280001", shared.StatusLanjutRawatJalan)
	if err == nil {
		t.Fatal("expected error when deleting prescription for paid BPJS patient, got nil")
	}

	var bizErr *apperror.BusinessError
	if !errors.As(err, &bizErr) {
		t.Fatalf("expected BusinessError, got %T: %v", err, err)
	}
}

func TestUpdateResep_Success(t *testing.T) {
	today := time.Now().Format("2006-01-02")
	mockRepo := &mockRepository{
		detailResepFunc: func(ctx context.Context, noResep string) (*resep.Resep, error) {
			return &resep.Resep{
				NoResep:           "202608280001",
				NoRawat:           "2026/08/28/000001",
				KodeDokter:        "DK001",
				NamaDokter:        "dr. Budi",
				Status:            "ralan",
				TanggalPerawatan:  "0000-00-00",
				JamPerawatan:      "00:00:00",
				TanggalPenyerahan: "0000-00-00",
				JamPenyerahan:     "00:00:00",
			}, nil
		},
		updateResepFunc: func(ctx context.Context, noResep string, req resep.SimpanResepRequest) (*resep.Resep, error) {
			return &resep.Resep{
				NoResep:          noResep,
				NoRawat:          req.NoRawat,
				TanggalPeresepan: req.TanggalPeresepan,
				JamPeresepan:     req.JamPeresepan,
				KodeDokter:       "DK001",
			}, nil
		},
	}

	mockRJ := &mockRawatJalanService{
		getWaktuRegistrasiFunc: func(ctx context.Context, noRawat string) (string, string, bool, error) {
			return today, "08:00:00", true, nil
		},
	}

	mockObat := &mockObatService{
		cekKeberadaanObatFunc: func(ctx context.Context, listKode []string) (map[string]bool, error) {
			return map[string]bool{"OBAT01": true}, nil
		},
	}

	log := logger.New()
	mockRI := &mockRawatInapService{}
	svc := resep.NewService(mockRepo, mockRJ, mockRI, mockObat, 48, log)

	req := resep.SimpanResepRequest{
		NoRawat:          "2026/08/28/000001",
		TanggalPeresepan: today,
		JamPeresepan:     "09:00:00",
		ResepDokter: []resep.ResepDokterInput{
			{ItemObatInput: resep.ItemObatInput{KodeObat: "OBAT01", Jumlah: 10}, AturanPakai: "3 x 1"},
		},
	}

	res, err := svc.UpdateResep(context.Background(), "DK001", "2026/08/28/000001", "202608280001", shared.StatusLanjutRawatJalan, req)
	if err != nil {
		t.Fatalf("expected nil error on success, got: %v", err)
	}
	if res.NoResep != "202608280001" {
		t.Errorf("expected no_resep 202608280001, got %s", res.NoResep)
	}
}

func TestUpdateResep_NotFound(t *testing.T) {
	mockRepo := &mockRepository{
		detailResepFunc: func(ctx context.Context, noResep string) (*resep.Resep, error) {
			return nil, nil
		},
	}

	log := logger.New()
	svc := resep.NewService(mockRepo, &mockRawatJalanService{}, &mockRawatInapService{}, &mockObatService{}, 48, log)

	req := resep.SimpanResepRequest{
		NoRawat:          "2026/08/28/000001",
		TanggalPeresepan: "2026-08-28",
		JamPeresepan:     "09:00:00",
		ResepDokter: []resep.ResepDokterInput{
			{ItemObatInput: resep.ItemObatInput{KodeObat: "OBAT01", Jumlah: 10}, AturanPakai: "3 x 1"},
		},
	}

	_, err := svc.UpdateResep(context.Background(), "DK001", "2026/08/28/000001", "202608280001", shared.StatusLanjutRawatJalan, req)
	if err == nil {
		t.Fatal("expected error for not found resep, got nil")
	}

	var notFoundErr *apperror.NotFoundError
	if !errors.As(err, &notFoundErr) {
		t.Fatalf("expected NotFoundError, got %T: %v", err, err)
	}
}

func TestUpdateResep_ForbiddenOtherDoctor(t *testing.T) {
	mockRepo := &mockRepository{
		detailResepFunc: func(ctx context.Context, noResep string) (*resep.Resep, error) {
			return &resep.Resep{
				NoResep:    "202608280001",
				NoRawat:    "2026/08/28/000001",
				KodeDokter: "DK002",
				NamaDokter: "dr. Lain",
				Status:     "ralan",
			}, nil
		},
	}

	log := logger.New()
	svc := resep.NewService(mockRepo, &mockRawatJalanService{}, &mockRawatInapService{}, &mockObatService{}, 48, log)

	req := resep.SimpanResepRequest{
		NoRawat:          "2026/08/28/000001",
		TanggalPeresepan: "2026-08-28",
		JamPeresepan:     "09:00:00",
		ResepDokter: []resep.ResepDokterInput{
			{ItemObatInput: resep.ItemObatInput{KodeObat: "OBAT01", Jumlah: 10}, AturanPakai: "3 x 1"},
		},
	}

	_, err := svc.UpdateResep(context.Background(), "DK001", "2026/08/28/000001", "202608280001", shared.StatusLanjutRawatJalan, req)
	if err == nil {
		t.Fatal("expected error when updating other doctor's prescription, got nil")
	}

	var forbiddenErr *apperror.ForbiddenError
	if !errors.As(err, &forbiddenErr) {
		t.Fatalf("expected ForbiddenError, got %T: %v", err, err)
	}
}

func TestUpdateResep_ForbiddenAlreadyValidatedFarmasi(t *testing.T) {
	mockRepo := &mockRepository{
		detailResepFunc: func(ctx context.Context, noResep string) (*resep.Resep, error) {
			return &resep.Resep{
				NoResep:          "202608280001",
				NoRawat:          "2026/08/28/000001",
				KodeDokter:       "DK001",
				Status:           "ralan",
				TanggalPerawatan: "2026-08-28",
				JamPerawatan:     "10:00:00",
			}, nil
		},
	}

	log := logger.New()
	svc := resep.NewService(mockRepo, &mockRawatJalanService{}, &mockRawatInapService{}, &mockObatService{}, 48, log)

	req := resep.SimpanResepRequest{
		NoRawat:          "2026/08/28/000001",
		TanggalPeresepan: "2026-08-28",
		JamPeresepan:     "09:00:00",
		ResepDokter: []resep.ResepDokterInput{
			{ItemObatInput: resep.ItemObatInput{KodeObat: "OBAT01", Jumlah: 10}, AturanPakai: "3 x 1"},
		},
	}

	_, err := svc.UpdateResep(context.Background(), "DK001", "2026/08/28/000001", "202608280001", shared.StatusLanjutRawatJalan, req)
	if err == nil {
		t.Fatal("expected error when updating validated prescription, got nil")
	}

	var forbiddenErr *apperror.ForbiddenError
	if !errors.As(err, &forbiddenErr) {
		t.Fatalf("expected ForbiddenError, got %T: %v", err, err)
	}
}

func TestUpdateResep_ForbiddenAlreadyHandedOverFarmasi(t *testing.T) {
	mockRepo := &mockRepository{
		detailResepFunc: func(ctx context.Context, noResep string) (*resep.Resep, error) {
			return &resep.Resep{
				NoResep:           "202608280001",
				NoRawat:           "2026/08/28/000001",
				KodeDokter:        "DK001",
				Status:            "ralan",
				TanggalPenyerahan: "2026-08-28",
				JamPenyerahan:     "11:00:00",
			}, nil
		},
	}

	log := logger.New()
	svc := resep.NewService(mockRepo, &mockRawatJalanService{}, &mockRawatInapService{}, &mockObatService{}, 48, log)

	req := resep.SimpanResepRequest{
		NoRawat:          "2026/08/28/000001",
		TanggalPeresepan: "2026-08-28",
		JamPeresepan:     "09:00:00",
		ResepDokter: []resep.ResepDokterInput{
			{ItemObatInput: resep.ItemObatInput{KodeObat: "OBAT01", Jumlah: 10}, AturanPakai: "3 x 1"},
		},
	}

	_, err := svc.UpdateResep(context.Background(), "DK001", "2026/08/28/000001", "202608280001", shared.StatusLanjutRawatJalan, req)
	if err == nil {
		t.Fatal("expected error when updating handed-over prescription, got nil")
	}

	var forbiddenErr *apperror.ForbiddenError
	if !errors.As(err, &forbiddenErr) {
		t.Fatalf("expected ForbiddenError, got %T: %v", err, err)
	}
}

func TestUpdateResep_NoRawatMismatch(t *testing.T) {
	mockRepo := &mockRepository{
		detailResepFunc: func(ctx context.Context, noResep string) (*resep.Resep, error) {
			return &resep.Resep{
				NoResep:    "202608280001",
				NoRawat:    "2026/08/28/999999",
				KodeDokter: "DK001",
			}, nil
		},
	}

	log := logger.New()
	svc := resep.NewService(mockRepo, &mockRawatJalanService{}, &mockRawatInapService{}, &mockObatService{}, 48, log)

	req := resep.SimpanResepRequest{
		NoRawat:          "2026/08/28/000001",
		TanggalPeresepan: "2026-08-28",
		JamPeresepan:     "09:00:00",
		ResepDokter: []resep.ResepDokterInput{
			{ItemObatInput: resep.ItemObatInput{KodeObat: "OBAT01", Jumlah: 10}, AturanPakai: "3 x 1"},
		},
	}

	_, err := svc.UpdateResep(context.Background(), "DK001", "2026/08/28/000001", "202608280001", shared.StatusLanjutRawatJalan, req)
	if err == nil {
		t.Fatal("expected error for no_rawat mismatch, got nil")
	}

	var notFoundErr *apperror.NotFoundError
	if !errors.As(err, &notFoundErr) {
		t.Fatalf("expected NotFoundError, got %T: %v", err, err)
	}
}

func TestUpdateResep_ForbiddenOver48HoursRalan(t *testing.T) {
	oldDate := time.Now().Add(-50 * time.Hour).Format("2006-01-02")
	mockRepo := &mockRepository{
		detailResepFunc: func(ctx context.Context, noResep string) (*resep.Resep, error) {
			return &resep.Resep{
				NoResep:           "202608280001",
				NoRawat:           "2026/08/28/000001",
				KodeDokter:        "DK001",
				Status:            "ralan",
				TanggalPerawatan:  "0000-00-00",
				JamPerawatan:      "00:00:00",
				TanggalPenyerahan: "0000-00-00",
				JamPenyerahan:     "00:00:00",
			}, nil
		},
	}

	mockRJ := &mockRawatJalanService{
		getWaktuRegistrasiFunc: func(ctx context.Context, noRawat string) (string, string, bool, error) {
			return oldDate, "08:00:00", true, nil
		},
	}

	log := logger.New()
	svc := resep.NewService(mockRepo, mockRJ, &mockRawatInapService{}, &mockObatService{}, 48, log)

	req := resep.SimpanResepRequest{
		NoRawat:          "2026/08/28/000001",
		TanggalPeresepan: oldDate,
		JamPeresepan:     "09:00:00",
		ResepDokter: []resep.ResepDokterInput{
			{ItemObatInput: resep.ItemObatInput{KodeObat: "OBAT01", Jumlah: 10}, AturanPakai: "3 x 1"},
		},
	}

	_, err := svc.UpdateResep(context.Background(), "DK001", "2026/08/28/000001", "202608280001", shared.StatusLanjutRawatJalan, req)
	if err == nil {
		t.Fatal("expected error when updating prescription over 48 hours for Ralan, got nil")
	}

	var forbiddenErr *apperror.ForbiddenError
	if !errors.As(err, &forbiddenErr) {
		t.Fatalf("expected ForbiddenError, got %T: %v", err, err)
	}
}

func TestUpdateResep_ForbiddenInactiveRanap(t *testing.T) {
	today := time.Now().Format("2006-01-02")
	mockRepo := &mockRepository{
		detailResepFunc: func(ctx context.Context, noResep string) (*resep.Resep, error) {
			return &resep.Resep{
				NoResep:           "202608280001",
				NoRawat:           "2026/08/28/000001",
				KodeDokter:        "DK001",
				Status:            "ranap",
				TanggalPerawatan:  "0000-00-00",
				JamPerawatan:      "00:00:00",
				TanggalPenyerahan: "0000-00-00",
				JamPenyerahan:     "00:00:00",
			}, nil
		},
	}
	mockRI := &mockRawatInapService{
		cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {

			return false, true, nil
		},
	}

	log := logger.New()
	svc := resep.NewService(mockRepo, &mockRawatJalanService{}, mockRI, &mockObatService{}, 48, log)

	req := resep.SimpanResepRequest{
		NoRawat:          "2026/08/28/000001",
		TanggalPeresepan: today,
		JamPeresepan:     "09:00:00",
		ResepDokter: []resep.ResepDokterInput{
			{ItemObatInput: resep.ItemObatInput{KodeObat: "OBAT01", Jumlah: 10}, AturanPakai: "3 x 1"},
		},
	}

	_, err := svc.UpdateResep(context.Background(), "DK001", "2026/08/28/000001", "202608280001", shared.StatusLanjutRawatInap, req)
	if err == nil {
		t.Fatal("expected error when updating prescription for checked-out Ranap patient, got nil")
	}

	var bizErr *apperror.BusinessError
	if !errors.As(err, &bizErr) {
		t.Fatalf("expected BusinessError, got %T: %v", err, err)
	}
}

func TestUpdateResep_ObatNotFound(t *testing.T) {
	today := time.Now().Format("2006-01-02")
	mockRepo := &mockRepository{
		detailResepFunc: func(ctx context.Context, noResep string) (*resep.Resep, error) {
			return &resep.Resep{
				NoResep:           "202608280001",
				NoRawat:           "2026/08/28/000001",
				KodeDokter:        "DK001",
				Status:            "ralan",
				TanggalPerawatan:  "0000-00-00",
				JamPerawatan:      "00:00:00",
				TanggalPenyerahan: "0000-00-00",
				JamPenyerahan:     "00:00:00",
			}, nil
		},
	}

	mockRJ := &mockRawatJalanService{
		getWaktuRegistrasiFunc: func(ctx context.Context, noRawat string) (string, string, bool, error) {
			return today, "08:00:00", true, nil
		},
	}

	mockObat := &mockObatService{
		cekKeberadaanObatFunc: func(ctx context.Context, listKode []string) (map[string]bool, error) {
			return map[string]bool{"OBAT01": false}, nil
		},
	}

	log := logger.New()
	mockRI := &mockRawatInapService{}
	svc := resep.NewService(mockRepo, mockRJ, mockRI, mockObat, 48, log)

	req := resep.SimpanResepRequest{
		NoRawat:          "2026/08/28/000001",
		TanggalPeresepan: today,
		JamPeresepan:     "09:00:00",
		ResepDokter: []resep.ResepDokterInput{
			{ItemObatInput: resep.ItemObatInput{KodeObat: "OBAT01", Jumlah: 10}, AturanPakai: "3 x 1"},
		},
	}

	_, err := svc.UpdateResep(context.Background(), "DK001", "2026/08/28/000001", "202608280001", shared.StatusLanjutRawatJalan, req)
	if err == nil {
		t.Fatal("expected error when obat is not found, got nil")
	}

	var valErr *apperror.ValidationError
	if !errors.As(err, &valErr) {
		t.Fatalf("expected ValidationError, got %T: %v", err, err)
	}
}

func TestUpdateResep_MetodeRacikNotFound(t *testing.T) {
	today := time.Now().Format("2006-01-02")
	mockRepo := &mockRepository{
		detailResepFunc: func(ctx context.Context, noResep string) (*resep.Resep, error) {
			return &resep.Resep{
				NoResep:           "202608280001",
				NoRawat:           "2026/08/28/000001",
				KodeDokter:        "DK001",
				Status:            "ralan",
				TanggalPerawatan:  "0000-00-00",
				JamPerawatan:      "00:00:00",
				TanggalPenyerahan: "0000-00-00",
				JamPenyerahan:     "00:00:00",
			}, nil
		},
		cekKeberadaanMetodeRacikFunc: func(ctx context.Context, listKodeRacik []string) (map[string]bool, error) {
			return map[string]bool{"NONEXISTENT": false}, nil
		},
	}

	mockRJ := &mockRawatJalanService{
		getWaktuRegistrasiFunc: func(ctx context.Context, noRawat string) (string, string, bool, error) {
			return today, "08:00:00", true, nil
		},
	}

	mockObat := &mockObatService{
		cekKeberadaanObatFunc: func(ctx context.Context, listKode []string) (map[string]bool, error) {
			return map[string]bool{"OBAT01": true}, nil
		},
	}

	log := logger.New()
	mockRI := &mockRawatInapService{}
	svc := resep.NewService(mockRepo, mockRJ, mockRI, mockObat, 48, log)

	req := resep.SimpanResepRequest{
		NoRawat:          "2026/08/28/000001",
		TanggalPeresepan: today,
		JamPeresepan:     "09:00:00",
		ResepRacikan: []resep.ResepRacikanInput{
			{
				NamaRacik:     "Puyer A",
				KodeRacik:     "NONEXISTENT",
				JumlahRacikan: 10,
				AturanPakai:   "3x1",
				Detail: []resep.ResepRacikanDetailInput{
					{ItemObatInput: resep.ItemObatInput{KodeObat: "OBAT01", Jumlah: 5}},
				},
			},
		},
	}

	_, err := svc.UpdateResep(context.Background(), "DK001", "2026/08/28/000001", "202608280001", shared.StatusLanjutRawatJalan, req)
	if err == nil {
		t.Fatal("expected error when metode racik is not found, got nil")
	}

	var valErr *apperror.ValidationError
	if !errors.As(err, &valErr) {
		t.Fatalf("expected ValidationError, got %T: %v", err, err)
	}
}

func TestUpdateAndHapusResep_ErrNoRowsMapsToNotFound(t *testing.T) {
	now := time.Now()
	regTime := now.Add(-1 * time.Hour)
	existingDetail := func(ctx context.Context, noResep string) (*resep.Resep, error) {
		return &resep.Resep{
			NoResep:           noResep,
			NoRawat:           "2026/08/28/000001",
			KodeDokter:        "DK001",
			Status:            "ralan",
			TanggalPerawatan:  "0000-00-00",
			JamPerawatan:      "00:00:00",
			TanggalPenyerahan: "0000-00-00",
			JamPenyerahan:     "00:00:00",
		}, nil
	}

	mockRJ := &mockRawatJalanService{
		getWaktuRegistrasiFunc: func(ctx context.Context, noRawat string) (string, string, bool, error) {
			return regTime.Format("2006-01-02"), regTime.Format("15:04:05"), true, nil
		},
	}

	t.Run("UpdateResep maps sql.ErrNoRows to NotFoundError", func(t *testing.T) {
		mockRepo := &mockRepository{
			detailResepFunc: existingDetail,
			updateResepFunc: func(ctx context.Context, noResep string, req resep.SimpanResepRequest) (*resep.Resep, error) {
				return nil, sql.ErrNoRows
			},
		}
		svc := resep.NewService(mockRepo, mockRJ, &mockRawatInapService{}, &mockObatService{}, 48, logger.New())

		req := resep.SimpanResepRequest{
			NoRawat:          "2026/08/28/000001",
			TanggalPeresepan: now.Format("2006-01-02"),
			JamPeresepan:     now.Format("15:04:05"),
			ResepDokter: []resep.ResepDokterInput{
				{
					ItemObatInput: resep.ItemObatInput{KodeObat: "OBAT001", Jumlah: 10},
					AturanPakai:   "3x1",
				},
			},
		}

		_, err := svc.UpdateResep(context.Background(), "DK001", "2026/08/28/000001", "202608280001", shared.StatusLanjutRawatJalan, req)
		var notFound *apperror.NotFoundError
		if !errors.As(err, &notFound) {
			t.Fatalf("expected *apperror.NotFoundError, got %T (%v)", err, err)
		}
	})

	t.Run("HapusResep maps sql.ErrNoRows to NotFoundError", func(t *testing.T) {
		mockRepo := &mockRepository{
			detailResepFunc: existingDetail,
			hapusResepFunc: func(ctx context.Context, noResep string) error {
				return sql.ErrNoRows
			},
		}
		svc := resep.NewService(mockRepo, mockRJ, &mockRawatInapService{}, &mockObatService{}, 48, logger.New())

		err := svc.HapusResep(context.Background(), "DK001", "2026/08/28/000001", "202608280001", shared.StatusLanjutRawatJalan)
		var notFound *apperror.NotFoundError
		if !errors.As(err, &notFound) {
			t.Fatalf("expected *apperror.NotFoundError, got %T (%v)", err, err)
		}
	})
}

func TestUpdateAndHapusResep_StatusLanjutMismatchAndMultiPenjamin(t *testing.T) {
	now := time.Now()
	regTime := now.Add(-1 * time.Hour)

	t.Run("UpdateResep dan HapusResep ditolak NotFoundError jika status_lanjut URL tidak cocok", func(t *testing.T) {
		mockRepo := &mockRepository{
			detailResepFunc: func(ctx context.Context, noResep string) (*resep.Resep, error) {
				return &resep.Resep{
					NoResep:           noResep,
					NoRawat:           "2026/08/28/000001",
					KodeDokter:        "DK001",
					Status:            "ralan",
					TanggalPerawatan:  "0000-00-00",
					JamPerawatan:      "00:00:00",
					TanggalPenyerahan: "0000-00-00",
					JamPenyerahan:     "00:00:00",
				}, nil
			},
		}
		svc := resep.NewService(mockRepo, &mockRawatJalanService{}, &mockRawatInapService{}, &mockObatService{}, 48, logger.New())

		_, err := svc.UpdateResep(context.Background(), "DK001", "2026/08/28/000001", "202608280001", shared.StatusLanjutRawatInap, resep.SimpanResepRequest{
			NoRawat:          "2026/08/28/000001",
			TanggalPeresepan: now.Format("2006-01-02"),
			JamPeresepan:     now.Format("15:04:05"),
		})
		var notFound *apperror.NotFoundError
		if !errors.As(err, &notFound) {
			t.Fatalf("expected NotFoundError on UpdateResep status mismatch, got %v", err)
		}

		err = svc.HapusResep(context.Background(), "DK001", "2026/08/28/000001", "202608280001", shared.StatusLanjutRawatInap)
		if !errors.As(err, &notFound) {
			t.Fatalf("expected NotFoundError on HapusResep status mismatch, got %v", err)
		}
	})

	t.Run("Multi kode penjamin kunci bayar (BPJ, UMU) mengunci Umum saat Sudah Bayar", func(t *testing.T) {
		mockRJ := &mockRawatJalanService{
			getInfoRegistrasiFunc: func(ctx context.Context, noRawat string) (*rawatjalan.InfoRegistrasiPasien, error) {
				return &rawatjalan.InfoRegistrasiPasien{
					TanggalRegistrasi: regTime.Format("2006-01-02"),
					JamRegistrasi:     regTime.Format("15:04:05"),
					KodePenjamin:      "UMU",
					StatusBayar:       "Sudah Bayar",
				}, nil
			},
		}
		svc := resep.NewService(&mockRepository{}, mockRJ, &mockRawatInapService{}, &mockObatService{}, 48, logger.New(), "BPJ", "UMU")

		_, err := svc.SimpanResep(context.Background(), "DK001", shared.StatusLanjutRawatJalan, resep.SimpanResepRequest{
			NoRawat:          "2026/08/28/000001",
			TanggalPeresepan: now.Format("2006-01-02"),
			JamPeresepan:     now.Format("15:04:05"),
		})
		var bizErr *apperror.BusinessError
		if !errors.As(err, &bizErr) {
			t.Fatalf("expected BusinessError when UMU configured in KODE_PENJAMIN_KUNCI_BAYAR, got %v", err)
		}
		if bizErr.Error() != "Tagihan kunjungan sudah dibayar, resep tidak dapat disimpan" {
			t.Errorf("unexpected error message: %s", bizErr.Error())
		}
	})
}

func TestResep_FarmasiValidationLock_MidnightAndEmptyString(t *testing.T) {
	now := time.Now()
	regTime := now.Add(-1 * time.Hour)

	mockRJ := &mockRawatJalanService{
		getInfoRegistrasiFunc: func(ctx context.Context, noRawat string) (*rawatjalan.InfoRegistrasiPasien, error) {
			return &rawatjalan.InfoRegistrasiPasien{
				TanggalRegistrasi: regTime.Format("2006-01-02"),
				JamRegistrasi:     regTime.Format("15:04:05"),
				KodePenjamin:      "UMU",
				StatusBayar:       "Belum Bayar",
			}, nil
		},
	}

	t.Run("Validasi farmasi tepat pukul 00:00:00 tetap mengunci hapus & update", func(t *testing.T) {
		mockRepo := &mockRepository{
			detailResepFunc: func(ctx context.Context, noResep string) (*resep.Resep, error) {
				return &resep.Resep{
					NoResep:           noResep,
					NoRawat:           "2026/08/28/000001",
					KodeDokter:        "DK001",
					Status:            "ralan",
					TanggalPerawatan:  "2026-08-29",
					JamPerawatan:      "00:00:00",
					TanggalPenyerahan: "0000-00-00",
					JamPenyerahan:     "00:00:00",
				}, nil
			},
		}
		svc := resep.NewService(mockRepo, mockRJ, &mockRawatInapService{}, &mockObatService{}, 48, logger.New())

		err := svc.HapusResep(context.Background(), "DK001", "2026/08/28/000001", "202608280001", shared.StatusLanjutRawatJalan)
		var forbidden *apperror.ForbiddenError
		if !errors.As(err, &forbidden) {
			t.Fatalf("expected ForbiddenError when validated at 00:00:00, got %v", err)
		}
	})

	t.Run("Penyerahan obat tepat pukul 00:00:00 tetap mengunci hapus & update", func(t *testing.T) {
		mockRepo := &mockRepository{
			detailResepFunc: func(ctx context.Context, noResep string) (*resep.Resep, error) {
				return &resep.Resep{
					NoResep:           noResep,
					NoRawat:           "2026/08/28/000001",
					KodeDokter:        "DK001",
					Status:            "ralan",
					TanggalPerawatan:  "0000-00-00",
					JamPerawatan:      "00:00:00",
					TanggalPenyerahan: "2026-08-29",
					JamPenyerahan:     "00:00:00",
				}, nil
			},
		}
		svc := resep.NewService(mockRepo, mockRJ, &mockRawatInapService{}, &mockObatService{}, 48, logger.New())

		err := svc.HapusResep(context.Background(), "DK001", "2026/08/28/000001", "202608280001", shared.StatusLanjutRawatJalan)
		var forbidden *apperror.ForbiddenError
		if !errors.As(err, &forbidden) {
			t.Fatalf("expected ForbiddenError when handed over at 00:00:00, got %v", err)
		}
	})

	t.Run("Field farmasi kosong string tidak memicu false lock", func(t *testing.T) {
		mockRepo := &mockRepository{
			detailResepFunc: func(ctx context.Context, noResep string) (*resep.Resep, error) {
				return &resep.Resep{
					NoResep:           noResep,
					NoRawat:           "2026/08/28/000001",
					KodeDokter:        "DK001",
					Status:            "ralan",
					TanggalPerawatan:  "",
					JamPerawatan:      "",
					TanggalPenyerahan: "",
					JamPenyerahan:     "",
				}, nil
			},
			hapusResepFunc: func(ctx context.Context, noResep string) error {
				return nil
			},
		}
		svc := resep.NewService(mockRepo, mockRJ, &mockRawatInapService{}, &mockObatService{}, 48, logger.New())

		if err := svc.HapusResep(context.Background(), "DK001", "2026/08/28/000001", "202608280001", shared.StatusLanjutRawatJalan); err != nil {
			t.Fatalf("expected empty pharmacy fields not to lock, got %v", err)
		}
	})
}

func TestSimpanResep_DuplicateKodeObatValidation(t *testing.T) {
	now := time.Now().Add(-5 * time.Minute)
	tgl := now.Format("2006-01-02")
	jam := now.Format("15:04:05")
	noRawat := "2026/08/28/000001"

	mockRepo := &mockRepository{
		simpanResepFunc: func(ctx context.Context, kodeDokter string, statusLanjut shared.StatusLanjut, req resep.SimpanResepRequest) (*resep.Resep, error) {
			return &resep.Resep{NoResep: "202608280001", NoRawat: req.NoRawat, Status: "ralan"}, nil
		},
	}
	svc := resep.NewService(mockRepo, &mockRawatJalanService{}, &mockRawatInapService{}, &mockObatService{}, 48, logger.New())

	t.Run("Duplikat KodeObat pada ResepDokter mengembalikan ValidationError", func(t *testing.T) {
		_, err := svc.SimpanResep(context.Background(), "DK001", shared.StatusLanjutRawatJalan, resep.SimpanResepRequest{
			NoRawat:          noRawat,
			TanggalPeresepan: tgl,
			JamPeresepan:     jam,
			ResepDokter: []resep.ResepDokterInput{
				{ItemObatInput: resep.ItemObatInput{KodeObat: "OB001", Jumlah: 5}, AturanPakai: "3x1"},
				{ItemObatInput: resep.ItemObatInput{KodeObat: "OB001", Jumlah: 10}, AturanPakai: "2x1"},
			},
		})
		var valErr *apperror.ValidationError
		if !errors.As(err, &valErr) || valErr.Fields["resep_dokter[1].id_obat"] == "" {
			t.Fatalf("expected ValidationError on resep_dokter[1].id_obat, got %v", err)
		}
	})

	t.Run("Duplikat KodeObat dalam satu ResepRacikan mengembalikan ValidationError", func(t *testing.T) {
		_, err := svc.SimpanResep(context.Background(), "DK001", shared.StatusLanjutRawatJalan, resep.SimpanResepRequest{
			NoRawat:          noRawat,
			TanggalPeresepan: tgl,
			JamPeresepan:     jam,
			ResepRacikan: []resep.ResepRacikanInput{
				{
					NamaRacik:     "Puyer",
					KodeRacik:     "R01",
					JumlahRacikan: 10,
					AturanPakai:   "3x1",
					Detail: []resep.ResepRacikanDetailInput{
						{ItemObatInput: resep.ItemObatInput{KodeObat: "OB001", Jumlah: 5}},
						{ItemObatInput: resep.ItemObatInput{KodeObat: "OB001", Jumlah: 2}},
					},
				},
			},
		})
		var valErr *apperror.ValidationError
		if !errors.As(err, &valErr) || valErr.Fields["resep_racikan[0].detail[1].id_obat"] == "" {
			t.Fatalf("expected ValidationError on resep_racikan[0].detail[1].id_obat, got %v", err)
		}
	})

	t.Run("KodeObat sama antara non-racikan dan racikan berbeda tetap sukses", func(t *testing.T) {
		_, err := svc.SimpanResep(context.Background(), "DK001", shared.StatusLanjutRawatJalan, resep.SimpanResepRequest{
			NoRawat:          noRawat,
			TanggalPeresepan: tgl,
			JamPeresepan:     jam,
			ResepDokter: []resep.ResepDokterInput{
				{ItemObatInput: resep.ItemObatInput{KodeObat: "OB001", Jumlah: 5}, AturanPakai: "3x1"},
			},
			ResepRacikan: []resep.ResepRacikanInput{
				{
					NamaRacik:     "Puyer 1",
					KodeRacik:     "R01",
					JumlahRacikan: 10,
					AturanPakai:   "1x1",
					Detail:        []resep.ResepRacikanDetailInput{{ItemObatInput: resep.ItemObatInput{KodeObat: "OB001", Jumlah: 5}}},
				},
				{
					NamaRacik:     "Puyer 2",
					KodeRacik:     "R01",
					JumlahRacikan: 10,
					AturanPakai:   "1x1",
					Detail:        []resep.ResepRacikanDetailInput{{ItemObatInput: resep.ItemObatInput{KodeObat: "OB001", Jumlah: 5}}},
				},
			},
		})
		if err != nil {
			t.Fatalf("expected success across separate racikan/non-racikan, got %v", err)
		}
	})
}

func TestSimpanDanUpdateResep_NilRepoResultDoesNotPanic(t *testing.T) {
	now := time.Now().Add(-5 * time.Minute)
	tgl := now.Format("2006-01-02")
	jam := now.Format("15:04:05")
	noRawat := "2026/08/28/000001"

	mockRepo := &mockRepository{
		simpanResepFunc: func(ctx context.Context, kodeDokter string, statusLanjut shared.StatusLanjut, req resep.SimpanResepRequest) (*resep.Resep, error) {
			return nil, nil
		},
		detailResepFunc: func(ctx context.Context, noResep string) (*resep.Resep, error) {
			return &resep.Resep{
				NoResep:           noResep,
				NoRawat:           noRawat,
				Status:            "ralan",
				KodeDokter:        "DK001",
				TanggalPerawatan:  "0000-00-00",
				JamPerawatan:      "00:00:00",
				TanggalPenyerahan: "0000-00-00",
				JamPenyerahan:     "00:00:00",
			}, nil
		},
		updateResepFunc: func(ctx context.Context, noResep string, req resep.SimpanResepRequest) (*resep.Resep, error) {
			return nil, nil
		},
	}

	svc := resep.NewService(mockRepo, &mockRawatJalanService{}, &mockRawatInapService{}, &mockObatService{}, 48, logger.New())
	req := resep.SimpanResepRequest{
		NoRawat:          noRawat,
		TanggalPeresepan: tgl,
		JamPeresepan:     jam,
		ResepDokter: []resep.ResepDokterInput{
			{ItemObatInput: resep.ItemObatInput{KodeObat: "OB001", Jumlah: 5}, AturanPakai: "3x1"},
		},
	}

	if _, err := svc.SimpanResep(context.Background(), "DK001", shared.StatusLanjutRawatJalan, req); err == nil {
		t.Fatal("expected error instead of panic when repo.SimpanResep returns (nil, nil)")
	}
	if _, err := svc.UpdateResep(context.Background(), "DK001", noRawat, "202608280001", shared.StatusLanjutRawatJalan, req); err == nil {
		t.Fatal("expected NotFoundError instead of panic when repo.UpdateResep returns (nil, nil)")
	}
}

func TestSimpanResep_RejectsBatalVisit(t *testing.T) {
	now := time.Now().Add(-10 * time.Minute)
	noRawat := "2026/11/16/000001"
	rj := &mockRawatJalanService{
		getInfoRegistrasiFunc: func(ctx context.Context, nr string) (*rawatjalan.InfoRegistrasiPasien, error) {
			return &rawatjalan.InfoRegistrasiPasien{
				TanggalRegistrasi: now.Format("2006-01-02"),
				JamRegistrasi:     now.Format("15:04:05"),
				KodePenjamin:      "UMU",
				StatusBayar:       "Belum Bayar",
				StatusPemeriksaan: "Batal",
			}, nil
		},
	}
	svc := resep.NewService(&mockRepository{}, rj, &mockRawatInapService{}, &mockObatService{}, 48, logger.New())

	_, err := svc.SimpanResep(context.Background(), "DK001", shared.StatusLanjutRawatJalan, resep.SimpanResepRequest{
		NoRawat:          noRawat,
		TanggalPeresepan: now.Format("2006-01-02"),
		JamPeresepan:     now.Add(2 * time.Minute).Format("15:04:05"),
		ResepDokter: []resep.ResepDokterInput{
			{ItemObatInput: resep.ItemObatInput{KodeObat: "OB001", Jumlah: 5}, AturanPakai: "3x1"},
		},
	})
	var bizErr *apperror.BusinessError
	if !errors.As(err, &bizErr) {
		t.Fatalf("expected *apperror.BusinessError on Batal visit, got %T (%v)", err, err)
	}
}

func TestUpdateAndHapusResep_ConcurrentPharmacyRaceAndFK1451(t *testing.T) {
	now := time.Now().Add(-10 * time.Minute)
	noRawat := "2026/11/16/000001"
	noResep := "202611160001"

	rj := &mockRawatJalanService{
		getInfoRegistrasiFunc: func(ctx context.Context, _ string) (*rawatjalan.InfoRegistrasiPasien, error) {
			return &rawatjalan.InfoRegistrasiPasien{
				TanggalRegistrasi: now.Format("2006-01-02"),
				JamRegistrasi:     now.Format("15:04:05"),
				KodePenjamin:      "BPJ",
				StatusBayar:       "Belum Bayar",
				StatusPemeriksaan: "Belum",
			}, nil
		},
	}

	t.Run("UpdateResep resolves concurrent pharmacy validation race to 403 ForbiddenError instead of 404", func(t *testing.T) {
		detailCalls := 0
		repo := &mockRepository{
			detailResepFunc: func(ctx context.Context, _ string) (*resep.Resep, error) {
				detailCalls++
				if detailCalls == 1 {
					return &resep.Resep{
						NoResep:          noResep,
						NoRawat:          noRawat,
						KodeDokter:       "DK001",
						Status:           "ralan",
						TanggalPerawatan: "0000-00-00",
						JamPerawatan:     "00:00:00",
					}, nil
				}
				return &resep.Resep{
					NoResep:          noResep,
					NoRawat:          noRawat,
					KodeDokter:       "DK001",
					Status:           "ralan",
					TanggalPerawatan: now.Format("2006-01-02"),
					JamPerawatan:     now.Add(1 * time.Minute).Format("15:04:05"),
				}, nil
			},
			updateResepFunc: func(ctx context.Context, _ string, _ resep.SimpanResepRequest) (*resep.Resep, error) {
				return nil, sql.ErrNoRows
			},
		}

		svc := resep.NewService(repo, rj, &mockRawatInapService{}, &mockObatService{}, 48, logger.New())
		_, err := svc.UpdateResep(context.Background(), "DK001", noRawat, noResep, shared.StatusLanjutRawatJalan, resep.SimpanResepRequest{
			NoRawat:          noRawat,
			TanggalPeresepan: now.Format("2006-01-02"),
			JamPeresepan:     now.Add(1 * time.Minute).Format("15:04:05"),
			ResepDokter: []resep.ResepDokterInput{
				{ItemObatInput: resep.ItemObatInput{KodeObat: "OB001", Jumlah: 5}, AturanPakai: "3x1"},
			},
		})
		var fErr *apperror.ForbiddenError
		if !errors.As(err, &fErr) {
			t.Fatalf("expected *apperror.ForbiddenError on concurrent pharmacy validation, got %T (%v)", err, err)
		}
	})

	t.Run("HapusResep maps MySQL FK 1451 (bridging_resep_apotek_bpjs) to 403 ForbiddenError instead of 500", func(t *testing.T) {
		repo := &mockRepository{
			detailResepFunc: func(ctx context.Context, _ string) (*resep.Resep, error) {
				return &resep.Resep{
					NoResep:          noResep,
					NoRawat:          noRawat,
					KodeDokter:       "DK001",
					Status:           "ralan",
					TanggalPerawatan: "0000-00-00",
					JamPerawatan:     "00:00:00",
				}, nil
			},
			hapusResepFunc: func(ctx context.Context, _ string) error {
				return errors.New("Error 1451 (23000): Cannot delete or update a parent row: a foreign key constraint fails (`sik`.`bridging_resep_apotek_bpjs`)")
			},
		}

		svc := resep.NewService(repo, rj, &mockRawatInapService{}, &mockObatService{}, 48, logger.New())
		err := svc.HapusResep(context.Background(), "DK001", noRawat, noResep, shared.StatusLanjutRawatJalan)
		var fErr *apperror.ForbiddenError
		if !errors.As(err, &fErr) {
			t.Fatalf("expected *apperror.ForbiddenError on FK 1451, got %T (%v)", err, err)
		}
	})
}

func TestResep_Bug35_PutPreservesTimestampAndPostAutoClampsPostKRS(t *testing.T) {
	now := time.Now()
	oldReg := now.Add(-5 * 24 * time.Hour)
	checkout := now.Add(-12 * time.Hour)
	noRawat := "2026/11/20/000001"
	noResep := "202611200001"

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

	t.Run("PUT tanpa tanggal dan jam saat masa tenggang pasca-KRS mempertahankan waktu historis", func(t *testing.T) {
		histTime := checkout.Add(-2 * time.Hour)
		var capturedReq resep.SimpanResepRequest
		repo := &mockRepository{
			detailResepFunc: func(ctx context.Context, _ string) (*resep.Resep, error) {
				return &resep.Resep{
					NoResep:          noResep,
					NoRawat:          noRawat,
					TanggalPeresepan: histTime.Format("2006-01-02"),
					JamPeresepan:     histTime.Format("15:04:05"),
					KodeDokter:       "DK001",
					Status:           "ranap",
					TanggalPerawatan: "0000-00-00",
					JamPerawatan:     "00:00:00",
				}, nil
			},
			updateResepFunc: func(ctx context.Context, _ string, req resep.SimpanResepRequest) (*resep.Resep, error) {
				capturedReq = req
				return &resep.Resep{
					NoResep:          noResep,
					NoRawat:          noRawat,
					TanggalPeresepan: histTime.Format("2006-01-02"),
					JamPeresepan:     histTime.Format("15:04:05"),
					KodeDokter:       "DK001",
					Status:           "ranap",
				}, nil
			},
		}

		svc := resep.NewService(repo, rj, ri, &mockObatService{}, 48, logger.New())
		req := resep.SimpanResepRequest{
			NoRawat: noRawat,
			ResepDokter: []resep.ResepDokterInput{
				{ItemObatInput: resep.ItemObatInput{IdObat: "enc-1", KodeObat: "OB001", Jumlah: 10}, AturanPakai: "2x1"},
			},
		}
		req.SanitizeForUpdate()
		req.ResepDokter[0].KodeObat = "OB001"

		res, err := svc.UpdateResep(context.Background(), "DK001", noRawat, noResep, shared.StatusLanjutRawatInap, req)
		if err != nil {
			t.Fatalf("expected UpdateResep post-KRS without timestamp to succeed, got %v", err)
		}
		if capturedReq.TanggalPeresepan != "" || capturedReq.JamPeresepan != "" {
			t.Fatalf("expected empty tanggal/jam forwarded to repo.UpdateResep, got %q %q", capturedReq.TanggalPeresepan, capturedReq.JamPeresepan)
		}
		if res.TanggalPeresepan != histTime.Format("2006-01-02") {
			t.Fatalf("expected preserved historical tanggal %s, got %s", histTime.Format("2006-01-02"), res.TanggalPeresepan)
		}
	})

	t.Run("POST tanpa tanggal dan jam saat masa tenggang pasca-KRS otomatis clamp ke waktu keluar (Opsi B)", func(t *testing.T) {
		var capturedReq resep.SimpanResepRequest
		repo := &mockRepository{
			simpanResepFunc: func(ctx context.Context, kodeDokter string, statusLanjut shared.StatusLanjut, req resep.SimpanResepRequest) (*resep.Resep, error) {
				capturedReq = req
				return &resep.Resep{
					NoResep:          noResep,
					NoRawat:          req.NoRawat,
					TanggalPeresepan: req.TanggalPeresepan,
					JamPeresepan:     req.JamPeresepan,
					KodeDokter:       kodeDokter,
					Status:           "ranap",
				}, nil
			},
		}

		svc := resep.NewService(repo, rj, ri, &mockObatService{}, 48, logger.New())
		req := resep.SimpanResepRequest{
			NoRawat: noRawat,
			ResepDokter: []resep.ResepDokterInput{
				{ItemObatInput: resep.ItemObatInput{IdObat: "enc-1", Jumlah: 5}, AturanPakai: "3x1"},
			},
		}
		req.Sanitize()
		req.ResepDokter[0].KodeObat = "OB001"

		if _, err := svc.SimpanResep(context.Background(), "DK001", shared.StatusLanjutRawatInap, req); err != nil {
			t.Fatalf("expected SimpanResep post-KRS with default timestamp to auto-clamp and succeed, got %v", err)
		}
		if capturedReq.TanggalPeresepan != checkout.Format("2006-01-02") || capturedReq.JamPeresepan != checkout.Format("15:04:05") {
			t.Fatalf("expected clamped timestamp %s %s, got %s %s", checkout.Format("2006-01-02"), checkout.Format("15:04:05"), capturedReq.TanggalPeresepan, capturedReq.JamPeresepan)
		}
	})
}

func TestResep_Batch4PolicyAuthBridgingAndDaftar404(t *testing.T) {
	noRawat := "2026/09/05/000001"
	noResep := "202609050001"

	t.Run("Ralan default 24 jam menolak pada 25 jam dan SetMaxEditRalanJam dapat override", func(t *testing.T) {
		reg25h := time.Now().Add(-25 * time.Hour)
		rj := &mockRawatJalanService{
			getInfoRegistrasiFunc: func(ctx context.Context, nr string) (*rawatjalan.InfoRegistrasiPasien, error) {
				return &rawatjalan.InfoRegistrasiPasien{
					TanggalRegistrasi: reg25h.Format("2006-01-02"),
					JamRegistrasi:     reg25h.Format("15:04:05"),
					KodeDokter:        "DK001",
					KodePenjamin:      "UMU",
					StatusBayar:       "Belum Bayar",
				}, nil
			},
		}
		repo := &mockRepository{
			simpanResepFunc: func(ctx context.Context, kd string, st shared.StatusLanjut, req resep.SimpanResepRequest) (*resep.Resep, error) {
				return &resep.Resep{NoResep: noResep, NoRawat: req.NoRawat, KodeDokter: kd, Status: "ralan"}, nil
			},
		}

		svc := resep.NewService(repo, rj, &mockRawatInapService{}, &mockObatService{}, 48, logger.New())
		req := resep.SimpanResepRequest{
			NoRawat:          noRawat,
			TanggalPeresepan: time.Now().Add(-1 * time.Hour).Format("2006-01-02"),
			JamPeresepan:     time.Now().Add(-1 * time.Hour).Format("15:04:05"),
			ResepDokter:      []resep.ResepDokterInput{{ItemObatInput: resep.ItemObatInput{KodeObat: "OB01", Jumlah: 5}, AturanPakai: "3x1"}},
		}

		_, err := svc.SimpanResep(context.Background(), "DK001", shared.StatusLanjutRawatJalan, req)
		var forbidden *apperror.ForbiddenError
		if !errors.As(err, &forbidden) || !strings.Contains(err.Error(), "24 jam") {
			t.Fatalf("expected ForbiddenError mentioning 24 jam, got %v", err)
		}

		svc.SetMaxEditRalanJam(30)
		if _, err := svc.SimpanResep(context.Background(), "DK001", shared.StatusLanjutRawatJalan, req); err != nil {
			t.Fatalf("expected success after SetMaxEditRalanJam(30), got %v", err)
		}

		svc.SetMaxEditRalanJam(0) // reset ke default 24
		_, err = svc.SimpanResep(context.Background(), "DK001", shared.StatusLanjutRawatJalan, req)
		if !errors.As(err, &forbidden) {
			t.Fatalf("expected ForbiddenError after resetting maxEditRalanJam to default 24, got %v", err)
		}
	})

	t.Run("Ranap pasca-keluar tetap menggunakan batas 48 jam meski Ralan 24 jam", func(t *testing.T) {
		reg := time.Now().Add(-72 * time.Hour)
		checkout30h := time.Now().Add(-30 * time.Hour)
		rj := &mockRawatJalanService{
			getInfoRegistrasiFunc: func(ctx context.Context, nr string) (*rawatjalan.InfoRegistrasiPasien, error) {
				return &rawatjalan.InfoRegistrasiPasien{
					TanggalRegistrasi: reg.Format("2006-01-02"),
					JamRegistrasi:     reg.Format("15:04:05"),
					KodePenjamin:      "UMU",
					StatusBayar:       "Belum Bayar",
				}, nil
			},
		}
		ri := &mockRawatInapService{
			cekStatusKamarInapFunc: func(ctx context.Context, nr string) (bool, bool, error) {
				return false, true, nil
			},
			getWaktuKeluarTerakhirFunc: func(ctx context.Context, nr string) (string, string, error) {
				return checkout30h.Format("2006-01-02"), checkout30h.Format("15:04:05"), nil
			},
		}
		repo := &mockRepository{
			simpanResepFunc: func(ctx context.Context, kd string, st shared.StatusLanjut, req resep.SimpanResepRequest) (*resep.Resep, error) {
				return &resep.Resep{NoResep: noResep, NoRawat: req.NoRawat, KodeDokter: kd, Status: "ranap"}, nil
			},
		}

		svc := resep.NewService(repo, rj, ri, &mockObatService{}, 48, logger.New())
		waktuInput := checkout30h.Add(-1 * time.Hour)
		req := resep.SimpanResepRequest{
			NoRawat:          noRawat,
			TanggalPeresepan: waktuInput.Format("2006-01-02"),
			JamPeresepan:     waktuInput.Format("15:04:05"),
			ResepDokter:      []resep.ResepDokterInput{{ItemObatInput: resep.ItemObatInput{KodeObat: "OB01", Jumlah: 5}, AturanPakai: "3x1"}},
		}

		if _, err := svc.SimpanResep(context.Background(), "DK001", shared.StatusLanjutRawatInap, req); err != nil {
			t.Fatalf("expected Ranap at 30h post-checkout to be allowed within 48h window, got %v", err)
		}
	})

	t.Run("SimpanResep Ralan menolak 403 jika dokter bukan DPJP/konsulen", func(t *testing.T) {
		now := time.Now().Add(-1 * time.Hour)
		rj := &mockRawatJalanService{
			getInfoRegistrasiFunc: func(ctx context.Context, nr string) (*rawatjalan.InfoRegistrasiPasien, error) {
				return &rawatjalan.InfoRegistrasiPasien{
					TanggalRegistrasi: now.Format("2006-01-02"),
					JamRegistrasi:     now.Format("15:04:05"),
					KodeDokter:        "DK_DPJP",
					KodePenjamin:      "UMU",
					StatusBayar:       "Belum Bayar",
				}, nil
			},
			cekAksesKunjunganFunc: func(ctx context.Context, nr, kd string) (bool, bool, error) {
				return true, false, nil
			},
		}

		svc := resep.NewService(&mockRepository{}, rj, &mockRawatInapService{}, &mockObatService{}, 48, logger.New())
		req := resep.SimpanResepRequest{
			NoRawat:          noRawat,
			TanggalPeresepan: time.Now().Format("2006-01-02"),
			JamPeresepan:     time.Now().Format("15:04:05"),
			ResepDokter:      []resep.ResepDokterInput{{ItemObatInput: resep.ItemObatInput{KodeObat: "OB01", Jumlah: 5}, AturanPakai: "3x1"}},
		}

		_, err := svc.SimpanResep(context.Background(), "DK_LAIN", shared.StatusLanjutRawatJalan, req)
		var forbidden *apperror.ForbiddenError
		if !errors.As(err, &forbidden) {
			t.Fatalf("expected ForbiddenError for unauthorized Ralan doctor, got %v", err)
		}
	})

	t.Run("UpdateResep ditolak 403 jika terhubung bridging Apotek BPJS (preflight dan race fallback)", func(t *testing.T) {
		now := time.Now().Add(-1 * time.Hour)
		baseResep := &resep.Resep{
			NoResep:          noResep,
			NoRawat:          noRawat,
			TanggalPeresepan: now.Format("2006-01-02"),
			JamPeresepan:     now.Format("15:04:05"),
			KodeDokter:       "DK001",
			Status:           "ralan",
		}
		rj := &mockRawatJalanService{
			getInfoRegistrasiFunc: func(ctx context.Context, nr string) (*rawatjalan.InfoRegistrasiPasien, error) {
				return &rawatjalan.InfoRegistrasiPasien{
					TanggalRegistrasi: now.Format("2006-01-02"),
					JamRegistrasi:     now.Format("15:04:05"),
					KodeDokter:        "DK001",
					KodePenjamin:      "UMU",
					StatusBayar:       "Belum Bayar",
				}, nil
			},
		}
		req := resep.SimpanResepRequest{
			NoRawat:     noRawat,
			ResepDokter: []resep.ResepDokterInput{{ItemObatInput: resep.ItemObatInput{KodeObat: "OB01", Jumlah: 5}, AturanPakai: "3x1"}},
		}

		// Preflight check
		repoPreflight := &mockRepository{
			detailResepFunc: func(ctx context.Context, nr string) (*resep.Resep, error) {
				return baseResep, nil
			},
			cekBridgingApotekBPJSFunc: func(ctx context.Context, nr string) (bool, error) {
				return true, nil
			},
		}
		svc1 := resep.NewService(repoPreflight, rj, &mockRawatInapService{}, &mockObatService{}, 48, logger.New())
		_, err := svc1.UpdateResep(context.Background(), "DK001", noRawat, noResep, shared.StatusLanjutRawatJalan, req)
		var forbidden *apperror.ForbiddenError
		if !errors.As(err, &forbidden) {
			t.Fatalf("expected ForbiddenError on bridged resep preflight, got %v", err)
		}

		// Race fallback: preflight false, UPDATE returns sql.ErrNoRows, re-check bridged true
		checkCount := 0
		repoRace := &mockRepository{
			detailResepFunc: func(ctx context.Context, nr string) (*resep.Resep, error) {
				return baseResep, nil
			},
			cekBridgingApotekBPJSFunc: func(ctx context.Context, nr string) (bool, error) {
				checkCount++
				return checkCount > 1, nil
			},
			updateResepFunc: func(ctx context.Context, nr string, r resep.SimpanResepRequest) (*resep.Resep, error) {
				return nil, sql.ErrNoRows
			},
		}
		svc2 := resep.NewService(repoRace, rj, &mockRawatInapService{}, &mockObatService{}, 48, logger.New())
		_, err = svc2.UpdateResep(context.Background(), "DK001", noRawat, noResep, shared.StatusLanjutRawatJalan, req)
		if !errors.As(err, &forbidden) {
			t.Fatalf("expected ForbiddenError on bridged resep race fallback, got %v", err)
		}
	})

	t.Run("DaftarResep mengembalikan 404 jika kunjungan tidak ditemukan", func(t *testing.T) {
		rj := &mockRawatJalanService{
			getInfoRegistrasiFunc: func(ctx context.Context, nr string) (*rawatjalan.InfoRegistrasiPasien, error) {
				return nil, apperror.NewNotFoundError("Data registrasi kunjungan pasien tidak ditemukan")
			},
		}
		svc := resep.NewService(&mockRepository{}, rj, &mockRawatInapService{}, &mockObatService{}, 48, logger.New())
		_, _, err := svc.DaftarResep(context.Background(), "2026/99/99/999999", shared.StatusLanjutRawatJalan, resep.FilterDaftarResep{Page: 1, Limit: 5})
		var notFound *apperror.NotFoundError
		if !errors.As(err, &notFound) {
			t.Fatalf("expected NotFoundError when visit does not exist, got %v", err)
		}
	})
}

func TestHapusResep_BridgingApotekBPJSGuard(t *testing.T) {
	now := time.Now().Add(-1 * time.Hour)
	noRawat := "2026/09/05/000001"
	noResep := "202609050001"
	baseResep := &resep.Resep{
		NoResep:          noResep,
		NoRawat:          noRawat,
		TanggalPeresepan: now.Format("2006-01-02"),
		JamPeresepan:     now.Format("15:04:05"),
		KodeDokter:       "DK001",
		Status:           "ralan",
	}
	rj := &mockRawatJalanService{
		getInfoRegistrasiFunc: func(ctx context.Context, nr string) (*rawatjalan.InfoRegistrasiPasien, error) {
			return &rawatjalan.InfoRegistrasiPasien{
				TanggalRegistrasi: now.Format("2006-01-02"),
				JamRegistrasi:     now.Format("15:04:05"),
				KodeDokter:        "DK001",
				KodePenjamin:      "UMU",
				StatusBayar:       "Belum Bayar",
			}, nil
		},
	}

	t.Run("Preflight CekBridgingApotekBPJS=true menolak 403 dan tidak memanggil repo.HapusResep", func(t *testing.T) {
		deleteCalled := false
		repo := &mockRepository{
			detailResepFunc: func(ctx context.Context, nr string) (*resep.Resep, error) {
				return baseResep, nil
			},
			cekBridgingApotekBPJSFunc: func(ctx context.Context, nr string) (bool, error) {
				return true, nil
			},
			hapusResepFunc: func(ctx context.Context, nr string) error {
				deleteCalled = true
				return nil
			},
		}
		svc := resep.NewService(repo, rj, &mockRawatInapService{}, &mockObatService{}, 48, logger.New())
		err := svc.HapusResep(context.Background(), "DK001", noRawat, noResep, shared.StatusLanjutRawatJalan)
		var forbidden *apperror.ForbiddenError
		if !errors.As(err, &forbidden) {
			t.Fatalf("expected ForbiddenError on bridged resep preflight delete, got %T (%v)", err, err)
		}
		if !strings.Contains(err.Error(), "bridging Apotek BPJS") {
			t.Errorf("expected bridging message, got %q", err.Error())
		}
		if deleteCalled {
			t.Fatal("expected repo.HapusResep not to be called when preflight bridging check is true")
		}
	})

	t.Run("Preflight CekBridgingApotekBPJS error diteruskan tanpa memanggil repo.HapusResep", func(t *testing.T) {
		deleteCalled := false
		repo := &mockRepository{
			detailResepFunc: func(ctx context.Context, nr string) (*resep.Resep, error) {
				return baseResep, nil
			},
			cekBridgingApotekBPJSFunc: func(ctx context.Context, nr string) (bool, error) {
				return false, errors.New("db error")
			},
			hapusResepFunc: func(ctx context.Context, nr string) error {
				deleteCalled = true
				return nil
			},
		}
		svc := resep.NewService(repo, rj, &mockRawatInapService{}, &mockObatService{}, 48, logger.New())
		if err := svc.HapusResep(context.Background(), "DK001", noRawat, noResep, shared.StatusLanjutRawatJalan); err == nil {
			t.Fatal("expected error when CekBridgingApotekBPJS fails, got nil")
		}
		if deleteCalled {
			t.Fatal("expected repo.HapusResep not to be called when CekBridgingApotekBPJS fails")
		}
	})

	t.Run("Race fallback: preflight false, DELETE sql.ErrNoRows karena bridging serentak -> 403 ForbiddenError", func(t *testing.T) {
		checkCount := 0
		repo := &mockRepository{
			detailResepFunc: func(ctx context.Context, nr string) (*resep.Resep, error) {
				return baseResep, nil
			},
			cekBridgingApotekBPJSFunc: func(ctx context.Context, nr string) (bool, error) {
				checkCount++
				return checkCount > 1, nil
			},
			hapusResepFunc: func(ctx context.Context, nr string) error {
				return sql.ErrNoRows
			},
		}
		svc := resep.NewService(repo, rj, &mockRawatInapService{}, &mockObatService{}, 48, logger.New())
		err := svc.HapusResep(context.Background(), "DK001", noRawat, noResep, shared.StatusLanjutRawatJalan)
		var forbidden *apperror.ForbiddenError
		if !errors.As(err, &forbidden) {
			t.Fatalf("expected ForbiddenError on bridged resep race fallback delete, got %T (%v)", err, err)
		}
		if !strings.Contains(err.Error(), "bridging Apotek BPJS") {
			t.Errorf("expected bridging message, got %q", err.Error())
		}
	})
}

func TestUpdateResep_UsesNoRawatParamForRegistrationValidation(t *testing.T) {
	now := time.Now().Add(-1 * time.Hour)
	paramNoRawat := "2026/09/05/000001"
	noResep := "202609050001"
	var validatedNoRawat string

	repo := &mockRepository{
		detailResepFunc: func(ctx context.Context, nr string) (*resep.Resep, error) {
			return &resep.Resep{
				NoResep:          noResep,
				NoRawat:          paramNoRawat,
				TanggalPeresepan: now.Format("2006-01-02"),
				JamPeresepan:     now.Format("15:04:05"),
				KodeDokter:       "DK001",
				Status:           "ralan",
			}, nil
		},
		updateResepFunc: func(ctx context.Context, nr string, req resep.SimpanResepRequest) (*resep.Resep, error) {
			return &resep.Resep{
				NoResep:          nr,
				NoRawat:          paramNoRawat,
				TanggalPeresepan: now.Format("2006-01-02"),
				JamPeresepan:     now.Format("15:04:05"),
				KodeDokter:       "DK001",
				Status:           "ralan",
			}, nil
		},
	}
	rj := &mockRawatJalanService{
		getInfoRegistrasiFunc: func(ctx context.Context, nr string) (*rawatjalan.InfoRegistrasiPasien, error) {
			validatedNoRawat = nr
			return &rawatjalan.InfoRegistrasiPasien{
				TanggalRegistrasi: now.Format("2006-01-02"),
				JamRegistrasi:     now.Format("15:04:05"),
				KodeDokter:        "DK001",
				KodePenjamin:      "UMU",
				StatusBayar:       "Belum Bayar",
			}, nil
		},
	}

	svc := resep.NewService(repo, rj, &mockRawatInapService{}, &mockObatService{}, 48, logger.New())
	req := resep.SimpanResepRequest{
		NoRawat: "2026/09/05/999999", // berbeda/kosong pada body; service harus memakai parameter noRawat
		ResepDokter: []resep.ResepDokterInput{
			{
				ItemObatInput: resep.ItemObatInput{KodeObat: "OBAT001", Jumlah: 5},
				AturanPakai:   "3x1",
			},
		},
	}

	if _, err := svc.UpdateResep(context.Background(), "DK001", paramNoRawat, noResep, shared.StatusLanjutRawatJalan, req); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if validatedNoRawat != paramNoRawat {
		t.Errorf("expected validasiRegistrasiDanStatus to use param noRawat %q, got %q", paramNoRawat, validatedNoRawat)
	}
}

func TestResepRalan_UpdateAndHapus_CekAksesKunjungan(t *testing.T) {
	now := time.Now().Add(-1 * time.Hour)
	noRawat := "2026/09/05/000010"
	noResep := "202609050010"
	dokterDPJP := "DK_DPJP"
	dokterKonsulen := "DK_KONSULEN"

	baseResep := &resep.Resep{
		NoResep:          noResep,
		NoRawat:          noRawat,
		TanggalPeresepan: now.Format("2006-01-02"),
		JamPeresepan:     now.Format("15:04:05"),
		KodeDokter:       dokterKonsulen,
		Status:           "ralan",
	}

	reqUpdate := resep.SimpanResepRequest{
		NoRawat: noRawat,
		ResepDokter: []resep.ResepDokterInput{
			{ItemObatInput: resep.ItemObatInput{KodeObat: "OB001", Jumlah: 5}, AturanPakai: "3x1"},
		},
	}

	t.Run("UpdateResep Ralan menolak 403 saat rujukan konsulen sudah dicabut", func(t *testing.T) {
		updateCalled := false
		cekAksesCalled := false
		repo := &mockRepository{
			detailResepFunc: func(ctx context.Context, nr string) (*resep.Resep, error) {
				return baseResep, nil
			},
			updateResepFunc: func(ctx context.Context, nr string, req resep.SimpanResepRequest) (*resep.Resep, error) {
				updateCalled = true
				return baseResep, nil
			},
		}
		rj := &mockRawatJalanService{
			getInfoRegistrasiFunc: func(ctx context.Context, nr string) (*rawatjalan.InfoRegistrasiPasien, error) {
				return &rawatjalan.InfoRegistrasiPasien{
					TanggalRegistrasi: now.Format("2006-01-02"),
					JamRegistrasi:     now.Format("15:04:05"),
					KodeDokter:        dokterDPJP,
					KodePenjamin:      "UMU",
					StatusBayar:       "Belum Bayar",
				}, nil
			},
			cekAksesKunjunganFunc: func(ctx context.Context, nr, kd string) (bool, bool, error) {
				cekAksesCalled = true
				if nr != noRawat || kd != dokterKonsulen {
					t.Errorf("unexpected CekAksesKunjungan args: noRawat=%q kodeDokter=%q", nr, kd)
				}
				return true, false, nil
			},
		}

		svc := resep.NewService(repo, rj, &mockRawatInapService{}, &mockObatService{}, 48, logger.New())
		_, err := svc.UpdateResep(context.Background(), dokterKonsulen, noRawat, noResep, shared.StatusLanjutRawatJalan, reqUpdate)
		var forbidden *apperror.ForbiddenError
		if !errors.As(err, &forbidden) {
			t.Fatalf("expected ForbiddenError when konsulen access revoked on UpdateResep, got %T (%v)", err, err)
		}
		if !strings.Contains(err.Error(), "mengubah resep") {
			t.Errorf("expected error message mentioning 'mengubah resep', got %q", err.Error())
		}
		if !cekAksesCalled {
			t.Fatal("expected CekAksesKunjungan to be called on UpdateResep Ralan")
		}
		if updateCalled {
			t.Fatal("expected repo.UpdateResep not to be called when access is revoked")
		}
	})

	t.Run("HapusResep Ralan menolak 403 saat rujukan konsulen sudah dicabut", func(t *testing.T) {
		deleteCalled := false
		cekAksesCalled := false
		repo := &mockRepository{
			detailResepFunc: func(ctx context.Context, nr string) (*resep.Resep, error) {
				return baseResep, nil
			},
			hapusResepFunc: func(ctx context.Context, nr string) error {
				deleteCalled = true
				return nil
			},
		}
		rj := &mockRawatJalanService{
			getInfoRegistrasiFunc: func(ctx context.Context, nr string) (*rawatjalan.InfoRegistrasiPasien, error) {
				return &rawatjalan.InfoRegistrasiPasien{
					TanggalRegistrasi: now.Format("2006-01-02"),
					JamRegistrasi:     now.Format("15:04:05"),
					KodeDokter:        dokterDPJP,
					KodePenjamin:      "UMU",
					StatusBayar:       "Belum Bayar",
				}, nil
			},
			cekAksesKunjunganFunc: func(ctx context.Context, nr, kd string) (bool, bool, error) {
				cekAksesCalled = true
				if nr != noRawat || kd != dokterKonsulen {
					t.Errorf("unexpected CekAksesKunjungan args: noRawat=%q kodeDokter=%q", nr, kd)
				}
				return true, false, nil
			},
		}

		svc := resep.NewService(repo, rj, &mockRawatInapService{}, &mockObatService{}, 48, logger.New())
		err := svc.HapusResep(context.Background(), dokterKonsulen, noRawat, noResep, shared.StatusLanjutRawatJalan)
		var forbidden *apperror.ForbiddenError
		if !errors.As(err, &forbidden) {
			t.Fatalf("expected ForbiddenError when konsulen access revoked on HapusResep, got %T (%v)", err, err)
		}
		if !strings.Contains(err.Error(), "menghapus resep") {
			t.Errorf("expected error message mentioning 'menghapus resep', got %q", err.Error())
		}
		if !cekAksesCalled {
			t.Fatal("expected CekAksesKunjungan to be called on HapusResep Ralan")
		}
		if deleteCalled {
			t.Fatal("expected repo.HapusResep not to be called when access is revoked")
		}
	})

	t.Run("UpdateResep dan HapusResep Ralan berhasil saat konsulen masih memiliki rujukan aktif", func(t *testing.T) {
		cekAksesCalls := 0
		repo := &mockRepository{
			detailResepFunc: func(ctx context.Context, nr string) (*resep.Resep, error) {
				return baseResep, nil
			},
			updateResepFunc: func(ctx context.Context, nr string, req resep.SimpanResepRequest) (*resep.Resep, error) {
				return baseResep, nil
			},
			hapusResepFunc: func(ctx context.Context, nr string) error {
				return nil
			},
		}
		rj := &mockRawatJalanService{
			getInfoRegistrasiFunc: func(ctx context.Context, nr string) (*rawatjalan.InfoRegistrasiPasien, error) {
				return &rawatjalan.InfoRegistrasiPasien{
					TanggalRegistrasi: now.Format("2006-01-02"),
					JamRegistrasi:     now.Format("15:04:05"),
					KodeDokter:        dokterDPJP,
					KodePenjamin:      "UMU",
					StatusBayar:       "Belum Bayar",
				}, nil
			},
			cekAksesKunjunganFunc: func(ctx context.Context, nr, kd string) (bool, bool, error) {
				cekAksesCalls++
				return true, true, nil
			},
		}

		svc := resep.NewService(repo, rj, &mockRawatInapService{}, &mockObatService{}, 48, logger.New())
		if _, err := svc.UpdateResep(context.Background(), dokterKonsulen, noRawat, noResep, shared.StatusLanjutRawatJalan, reqUpdate); err != nil {
			t.Fatalf("expected UpdateResep to succeed for active konsulen, got %v", err)
		}
		if err := svc.HapusResep(context.Background(), dokterKonsulen, noRawat, noResep, shared.StatusLanjutRawatJalan); err != nil {
			t.Fatalf("expected HapusResep to succeed for active konsulen, got %v", err)
		}
		if cekAksesCalls != 2 {
			t.Fatalf("expected CekAksesKunjungan called 2 times, got %d", cekAksesCalls)
		}
	})
}

func TestResepRalan_Batas24JamWaktuAcuanRalan(t *testing.T) {
	noRawat := "2026/09/05/000088"
	reg30h := time.Now().Add(-30 * time.Hour)
	now := time.Now().Add(-1 * time.Hour)

	makeReq := func() resep.SimpanResepRequest {
		return resep.SimpanResepRequest{
			NoRawat:          noRawat,
			TanggalPeresepan: now.Format("2006-01-02"),
			JamPeresepan:     now.Format("15:04:05"),
			ResepDokter: []resep.ResepDokterInput{
				{ItemObatInput: resep.ItemObatInput{KodeObat: "OB001", Jumlah: 5}, AturanPakai: "3x1"},
			},
		}
	}

	makeRepo := func() *mockRepository {
		return &mockRepository{
			simpanResepFunc: func(ctx context.Context, kd string, st shared.StatusLanjut, req resep.SimpanResepRequest) (*resep.Resep, error) {
				return &resep.Resep{
					NoResep:          "202609050088",
					NoRawat:          req.NoRawat,
					TanggalPeresepan: req.TanggalPeresepan,
					JamPeresepan:     req.JamPeresepan,
					KodeDokter:       kd,
					Status:           "ralan",
				}, nil
			},
		}
	}

	t.Run("<=24j dari registrasi langsung lolos tanpa memanggil GetWaktuAcuanRalan", func(t *testing.T) {
		reg2h := time.Now().Add(-2 * time.Hour)
		acuanCalled := false
		rj := &mockRawatJalanService{
			getInfoRegistrasiFunc: func(ctx context.Context, nr string) (*rawatjalan.InfoRegistrasiPasien, error) {
				return &rawatjalan.InfoRegistrasiPasien{
					TanggalRegistrasi: reg2h.Format("2006-01-02"),
					JamRegistrasi:     reg2h.Format("15:04:05"),
					KodeDokter:        "DK001",
					KodePenjamin:      "UMU",
					StatusBayar:       "Belum Bayar",
				}, nil
			},
			getWaktuAcuanRalanFunc: func(ctx context.Context, nr string, wr time.Time) (time.Time, string, error) {
				acuanCalled = true
				return wr, "registrasi", nil
			},
		}

		svc := resep.NewService(makeRepo(), rj, &mockRawatInapService{}, &mockObatService{}, 48, logger.New())
		if _, err := svc.SimpanResep(context.Background(), "DK001", shared.StatusLanjutRawatJalan, makeReq()); err != nil {
			t.Fatalf("expected success within 24h of registrasi, got %v", err)
		}
		if acuanCalled {
			t.Fatal("expected GetWaktuAcuanRalan NOT to be called when within 24h of registrasi")
		}
	})

	t.Run(">24j dari registrasi tetapi <=24j dari pemberian_obat diizinkan", func(t *testing.T) {
		acuan8h := time.Now().Add(-8 * time.Hour)
		acuanCalled := false
		rj := &mockRawatJalanService{
			getInfoRegistrasiFunc: func(ctx context.Context, nr string) (*rawatjalan.InfoRegistrasiPasien, error) {
				return &rawatjalan.InfoRegistrasiPasien{
					TanggalRegistrasi: reg30h.Format("2006-01-02"),
					JamRegistrasi:     reg30h.Format("15:04:05"),
					KodeDokter:        "DK001",
					KodePenjamin:      "UMU",
					StatusBayar:       "Belum Bayar",
				}, nil
			},
			getWaktuAcuanRalanFunc: func(ctx context.Context, nr string, wr time.Time) (time.Time, string, error) {
				acuanCalled = true
				return acuan8h, "pemberian_obat", nil
			},
		}

		svc := resep.NewService(makeRepo(), rj, &mockRawatInapService{}, &mockObatService{}, 48, logger.New())
		if _, err := svc.SimpanResep(context.Background(), "DK001", shared.StatusLanjutRawatJalan, makeReq()); err != nil {
			t.Fatalf("expected allowed when <=24h from pemberian_obat, got %v", err)
		}
		if !acuanCalled {
			t.Fatal("expected GetWaktuAcuanRalan to be called")
		}
	})

	t.Run(">24j dari pemeriksaan_ralan ditolak 403 dengan detail log sumber dan waktu acuan", func(t *testing.T) {
		acuan26h := time.Now().Add(-26 * time.Hour)
		rj := &mockRawatJalanService{
			getInfoRegistrasiFunc: func(ctx context.Context, nr string) (*rawatjalan.InfoRegistrasiPasien, error) {
				return &rawatjalan.InfoRegistrasiPasien{
					TanggalRegistrasi: reg30h.Format("2006-01-02"),
					JamRegistrasi:     reg30h.Format("15:04:05"),
					KodeDokter:        "DK001",
					KodePenjamin:      "UMU",
					StatusBayar:       "Belum Bayar",
				}, nil
			},
			getWaktuAcuanRalanFunc: func(ctx context.Context, nr string, wr time.Time) (time.Time, string, error) {
				return acuan26h, "pemeriksaan_ralan", nil
			},
		}

		svc := resep.NewService(makeRepo(), rj, &mockRawatInapService{}, &mockObatService{}, 48, logger.New())
		_, err := svc.SimpanResep(context.Background(), "DK001", shared.StatusLanjutRawatJalan, makeReq())
		var forbidden *apperror.ForbiddenError
		if !errors.As(err, &forbidden) {
			t.Fatalf("expected ForbiddenError, got %T (%v)", err, err)
		}
		wantMsg := "Resep obat tidak dapat disimpan, melewati batas 24 jam"
		if forbidden.Message != wantMsg {
			t.Errorf("expected user message %q, got %q", wantMsg, forbidden.Message)
		}
		if !strings.Contains(forbidden.LogDetail, "pemeriksaan_ralan") || !strings.Contains(forbidden.LogDetail, acuan26h.Format("2006-01-02 15:04:05")) {
			t.Errorf("expected LogDetail to contain sumberAcuan and waktuAcuan, got %q", forbidden.LogDetail)
		}
	})

	t.Run("Error dari GetWaktuAcuanRalan dipropagasi", func(t *testing.T) {
		dbErr := errors.New("db error waktu acuan resep")
		rj := &mockRawatJalanService{
			getInfoRegistrasiFunc: func(ctx context.Context, nr string) (*rawatjalan.InfoRegistrasiPasien, error) {
				return &rawatjalan.InfoRegistrasiPasien{
					TanggalRegistrasi: reg30h.Format("2006-01-02"),
					JamRegistrasi:     reg30h.Format("15:04:05"),
					KodeDokter:        "DK001",
					KodePenjamin:      "UMU",
					StatusBayar:       "Belum Bayar",
				}, nil
			},
			getWaktuAcuanRalanFunc: func(ctx context.Context, nr string, wr time.Time) (time.Time, string, error) {
				return time.Time{}, "", dbErr
			},
		}

		svc := resep.NewService(makeRepo(), rj, &mockRawatInapService{}, &mockObatService{}, 48, logger.New())
		_, err := svc.SimpanResep(context.Background(), "DK001", shared.StatusLanjutRawatJalan, makeReq())
		if !errors.Is(err, dbErr) {
			t.Fatalf("expected propagated error %v, got %v", dbErr, err)
		}
	})
}
