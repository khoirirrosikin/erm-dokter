package rawatjalan_test

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"erm-dokter/internal/pkg/logger"
	"erm-dokter/internal/rawatjalan"
	"erm-dokter/internal/shared/apperror"
)

type mockRepository struct {
	daftarAntreanFunc            func(ctx context.Context, kodeDokter string, filter rawatjalan.FilterAntreanDokter) ([]rawatjalan.KunjunganRawatJalan, int, error)
	detailKunjunganFunc          func(ctx context.Context, noRawat string, kodeDokter string) (*rawatjalan.KunjunganRawatJalan, error)
	riwayatKunjunganPasienFunc       func(ctx context.Context, noRM string) ([]rawatjalan.KunjunganRawatJalan, error)
	getWaktuSelesaiLayananRalanFunc  func(ctx context.Context, noRawat, tglRegistrasi string) (string, string, string, error)
	getInfoRegistrasiFunc            func(ctx context.Context, noRawat string) (*rawatjalan.InfoRegistrasiPasien, error)
	getInfoPanggilAntreanFunc    func(ctx context.Context, noRawat string, kodeDokter string) (*rawatjalan.InfoPanggilAntrean, error)
	getInfoUpdateStatusFunc      func(ctx context.Context, noRawat string, kodeDokter string) (*rawatjalan.InfoUpdateStatusKunjungan, error)
	cekTransaksiAktifFunc        func(ctx context.Context, noRawat string) (*rawatjalan.RingkasanTransaksiKunjungan, error)
	getKodePoliByNoRawatFunc     func(ctx context.Context, noRawat string, kodeDokter string) (string, error)
	cekAksesKunjunganFunc        func(ctx context.Context, noRawat string, kodeDokter string) (bool, bool, error)
	updateStatusPemeriksaanFunc  func(ctx context.Context, noRawat string, status rawatjalan.StatusPemeriksaan) error
}

func (m *mockRepository) DaftarAntreanDokter(ctx context.Context, kodeDokter string, filter rawatjalan.FilterAntreanDokter) ([]rawatjalan.KunjunganRawatJalan, int, error) {
	if m.daftarAntreanFunc != nil {
		return m.daftarAntreanFunc(ctx, kodeDokter, filter)
	}
	return []rawatjalan.KunjunganRawatJalan{}, 0, nil
}

func (m *mockRepository) DetailKunjungan(ctx context.Context, noRawat string, kodeDokter string) (*rawatjalan.KunjunganRawatJalan, error) {
	if m.detailKunjunganFunc != nil {
		return m.detailKunjunganFunc(ctx, noRawat, kodeDokter)
	}
	return nil, nil
}

func (m *mockRepository) RiwayatKunjunganPasien(ctx context.Context, noRM string) ([]rawatjalan.KunjunganRawatJalan, error) {
	if m.riwayatKunjunganPasienFunc != nil {
		return m.riwayatKunjunganPasienFunc(ctx, noRM)
	}
	return []rawatjalan.KunjunganRawatJalan{}, nil
}

func (m *mockRepository) GetWaktuRegistrasi(ctx context.Context, noRawat string) (string, string, bool, error) {
	return "2020-01-01", "00:00:00", true, nil
}

func (m *mockRepository) GetWaktuSelesaiLayananRalan(ctx context.Context, noRawat, tglRegistrasi string) (string, string, string, error) {
	if m.getWaktuSelesaiLayananRalanFunc != nil {
		return m.getWaktuSelesaiLayananRalanFunc(ctx, noRawat, tglRegistrasi)
	}
	return "", "", "", nil
}

func (m *mockRepository) GetInfoRegistrasi(ctx context.Context, noRawat string) (*rawatjalan.InfoRegistrasiPasien, error) {
	if m.getInfoRegistrasiFunc != nil {
		return m.getInfoRegistrasiFunc(ctx, noRawat)
	}
	return &rawatjalan.InfoRegistrasiPasien{
		TanggalRegistrasi: "2020-01-01",
		JamRegistrasi:     "00:00:00",
		KodePenjamin:      "UMU",
		StatusBayar:       "Belum Bayar",
	}, nil
}

func (m *mockRepository) GetInfoPanggilAntrean(ctx context.Context, noRawat string, kodeDokter string) (*rawatjalan.InfoPanggilAntrean, error) {
	if m.getInfoPanggilAntreanFunc != nil {
		return m.getInfoPanggilAntreanFunc(ctx, noRawat, kodeDokter)
	}
	now := time.Now().Add(-15 * time.Minute)
	return &rawatjalan.InfoPanggilAntrean{
		TanggalRegistrasi: now.Format("2006-01-02"),
		JamRegistrasi:     now.Format("15:04:05"),
		StatusPemeriksaan: "Belum",
		KodeDokterAsal:    kodeDokter,
		KodePoliAsal:      "U0001",
	}, nil
}

func (m *mockRepository) GetInfoUpdateStatusKunjungan(ctx context.Context, noRawat string, kodeDokter string) (*rawatjalan.InfoUpdateStatusKunjungan, error) {
	if m.getInfoUpdateStatusFunc != nil {
		return m.getInfoUpdateStatusFunc(ctx, noRawat, kodeDokter)
	}
	now := time.Now().Add(-15 * time.Minute)
	return &rawatjalan.InfoUpdateStatusKunjungan{
		TanggalRegistrasi: now.Format("2006-01-02"),
		JamRegistrasi:     now.Format("15:04:05"),
		StatusPemeriksaan: "Belum",
		StatusLanjut:      "Ralan",
		KodePenjamin:      "UMU",
		StatusBayar:       "Belum Bayar",
		KodeDokterAsal:    kodeDokter,
	}, nil
}

func (m *mockRepository) CekTransaksiAktifKunjungan(ctx context.Context, noRawat string) (*rawatjalan.RingkasanTransaksiKunjungan, error) {
	if m.cekTransaksiAktifFunc != nil {
		return m.cekTransaksiAktifFunc(ctx, noRawat)
	}
	return &rawatjalan.RingkasanTransaksiKunjungan{}, nil
}

func (m *mockRepository) GetKodePoliByNoRawat(ctx context.Context, noRawat string, kodeDokter string) (string, error) {
	if m.getKodePoliByNoRawatFunc != nil {
		return m.getKodePoliByNoRawatFunc(ctx, noRawat, kodeDokter)
	}
	return "U0001", nil
}

func (m *mockRepository) CekAksesKunjungan(ctx context.Context, noRawat string, kodeDokter string) (bool, bool, error) {
	if m.cekAksesKunjunganFunc != nil {
		return m.cekAksesKunjunganFunc(ctx, noRawat, kodeDokter)
	}
	return true, true, nil
}

func (m *mockRepository) UpdateStatusPemeriksaan(ctx context.Context, noRawat string, status rawatjalan.StatusPemeriksaan) error {
	if m.updateStatusPemeriksaanFunc != nil {
		return m.updateStatusPemeriksaanFunc(ctx, noRawat, status)
	}
	return nil
}


func TestDaftarAntreanDokter_ValidationError(t *testing.T) {
	filter := rawatjalan.FilterAntreanDokter{
		OrderBy:   "kolom_tidak_ada",
		SortOrder: "SALAH",
	}

	validationErr := filter.Validate()
	if validationErr == nil {
		t.Fatal("expected validation error, got nil")
	}

	if _, exists := validationErr.Fields["order_by"]; !exists {
		t.Error("expected validation error for 'order_by'")
	}
	if _, exists := validationErr.Fields["sort_order"]; !exists {
		t.Error("expected validation error for 'sort_order'")
	}
}

func TestDaftarAntreanDokter_ValidOrderByOptions(t *testing.T) {
	validOrderBys := []string{
		"waktu_registrasi",
		"nama_pasien",
		"penjamin",
		"status_pemeriksaan",
		"status_lanjut",
		"status_bayar",
		"jenis_antrean",
	}

	for _, ob := range validOrderBys {
		t.Run(ob, func(t *testing.T) {
			filter := rawatjalan.FilterAntreanDokter{
				OrderBy:   ob,
				SortOrder: "ASC",
			}
			filter.Sanitize()
			if errs := filter.Validate(); errs != nil {
				t.Fatalf("expected valid filter for order_by=%s, got %v", ob, errs)
			}
		})
	}
}

func TestDaftarAntreanDokter_MinKeywordLength(t *testing.T) {
	filter := rawatjalan.FilterAntreanDokter{Keyword: "ab"}
	filter.Sanitize()

	validationErr := filter.Validate()
	if validationErr == nil {
		t.Fatal("expected validation error for short keyword, got nil")
	}

	if _, exists := validationErr.Fields["keyword"]; !exists {
		t.Error("expected validation error for 'keyword'")
	}
}

func TestDaftarAntreanDokter_Success(t *testing.T) {
	repo := &mockRepository{
		daftarAntreanFunc: func(ctx context.Context, kodeDokter string, filter rawatjalan.FilterAntreanDokter) ([]rawatjalan.KunjunganRawatJalan, int, error) {
			return []rawatjalan.KunjunganRawatJalan{
				{NoRawat: "2025/04/22/000001", NamaPasien: "Budi"},
				{NoRawat: "2025/04/22/000002", NamaPasien: "Ani"},
			}, 2, nil
		},
	}
	log := logger.New()
	uc := rawatjalan.NewService(repo, log)

	filter := rawatjalan.FilterAntreanDokter{}

	data, meta, err := uc.DaftarAntreanDokter(context.Background(), "DK001", filter)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(data) != 2 {
		t.Errorf("expected 2 results, got %d", len(data))
	}
	if meta.TotalRecords != 2 {
		t.Errorf("expected TotalRecords=2, got %d", meta.TotalRecords)
	}
}

func TestDaftarAntreanDokter_Pagination(t *testing.T) {
	repo := &mockRepository{
		daftarAntreanFunc: func(ctx context.Context, kodeDokter string, filter rawatjalan.FilterAntreanDokter) ([]rawatjalan.KunjunganRawatJalan, int, error) {
			return []rawatjalan.KunjunganRawatJalan{{NoRawat: "001", NamaPasien: "Budi"}}, 15, nil
		},
	}
	log := logger.New()
	uc := rawatjalan.NewService(repo, log)

	filter := rawatjalan.FilterAntreanDokter{Page: 2, Limit: 5}

	_, meta, err := uc.DaftarAntreanDokter(context.Background(), "DK001", filter)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if meta.TotalPages != 3 {
		t.Errorf("expected TotalPages=3, got %d", meta.TotalPages)
	}
	if meta.CurrentPage != 2 {
		t.Errorf("expected CurrentPage=2, got %d", meta.CurrentPage)
	}
}

func TestDaftarAntreanDokter_EmptyKodeDokter_M2M(t *testing.T) {
	calledWithDokter := "INIT"
	repo := &mockRepository{
		daftarAntreanFunc: func(ctx context.Context, kodeDokter string, filter rawatjalan.FilterAntreanDokter) ([]rawatjalan.KunjunganRawatJalan, int, error) {
			calledWithDokter = kodeDokter
			return []rawatjalan.KunjunganRawatJalan{
				{NoRawat: "001", NamaPasien: "Pasien Umum 1"},
				{NoRawat: "002", NamaPasien: "Pasien Umum 2"},
			}, 2, nil
		},
	}
	log := logger.New()
	svc := rawatjalan.NewService(repo, log)

	filter := rawatjalan.FilterAntreanDokter{Page: 1, Limit: 20}
	data, meta, err := svc.DaftarAntreanDokter(context.Background(), "", filter)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if calledWithDokter != "" {
		t.Errorf("expected empty kodeDokter passed to repo, got %q", calledWithDokter)
	}
	if len(data) != 2 {
		t.Errorf("expected 2 items, got %d", len(data))
	}
	if meta.TotalRecords != 2 {
		t.Errorf("expected TotalRecords=2, got %d", meta.TotalRecords)
	}
}

func TestDetailKunjungan_EmptyNoRawat(t *testing.T) {
	repo := &mockRepository{}
	log := logger.New()
	uc := rawatjalan.NewService(repo, log)

	_, err := uc.DetailKunjungan(context.Background(), "", "DK001")
	if err == nil {
		t.Fatal("expected error for empty noRawat, got nil")
	}
	if err.Error() != "Nomor rawat wajib diisi" {
		t.Errorf("expected 'Nomor rawat wajib diisi', got %q", err.Error())
	}
}

func TestRiwayatKunjunganPasien_EmptyNoRM(t *testing.T) {
	repo := &mockRepository{}
	log := logger.New()
	uc := rawatjalan.NewService(repo, log)

	_, err := uc.RiwayatKunjunganPasien(context.Background(), "")
	if err == nil {
		t.Fatal("expected error for empty noRM, got nil")
	}
	if err.Error() != "Nomor rekam medis wajib diisi" {
		t.Errorf("expected 'Nomor rekam medis wajib diisi', got %q", err.Error())
	}
}

func TestGetWaktuRegistrasi_EmptyNoRawat(t *testing.T) {
	repo := &mockRepository{}
	log := logger.New()
	uc := rawatjalan.NewService(repo, log)

	_, _, _, err := uc.GetWaktuRegistrasi(context.Background(), "")
	if err == nil {
		t.Fatal("expected error for empty noRawat, got nil")
	}
	if err.Error() != "Nomor rawat wajib diisi" {
		t.Errorf("expected 'Nomor rawat wajib diisi', got %q", err.Error())
	}
}

func TestRawatJalan_StaticReferences(t *testing.T) {
	repo := &mockRepository{}
	log := logger.New()
	uc := rawatjalan.NewService(repo, log)
	ctx := context.Background()

	statusPeriksa := uc.DaftarStatusPemeriksaan(ctx)
	if len(statusPeriksa) != 8 {
		t.Errorf("expected 8 status periksa items, got %d", len(statusPeriksa))
	}

	statusLanjut := uc.DaftarStatusLanjut(ctx)
	if len(statusLanjut) != 2 {
		t.Errorf("expected 2 status lanjut items, got %d", len(statusLanjut))
	}

	statusBayar := uc.DaftarStatusBayar(ctx)
	if len(statusBayar) != 2 {
		t.Errorf("expected 2 status bayar items, got %d", len(statusBayar))
	}

	jenisAntrean := uc.DaftarJenisAntrean(ctx)
	if len(jenisAntrean) != 2 {
		t.Errorf("expected 2 jenis antrean items, got %d", len(jenisAntrean))
	}
}

func TestGetInfoRegistrasi(t *testing.T) {
	ctx := context.Background()
	log := logger.New()

	t.Run("Validasi noRawat kosong", func(t *testing.T) {
		repo := &mockRepository{}
		svc := rawatjalan.NewService(repo, log)

		_, err := svc.GetInfoRegistrasi(ctx, "")
		if err == nil {
			t.Fatal("harus error jika noRawat kosong")
		}
		if err.Error() != "Nomor rawat wajib diisi" {
			t.Errorf("pesan error tidak sesuai: %v", err)
		}
	})

	t.Run("Data tidak ditemukan", func(t *testing.T) {
		repo := &mockRepository{
			getInfoRegistrasiFunc: func(ctx context.Context, noRawat string) (*rawatjalan.InfoRegistrasiPasien, error) {
				return nil, nil
			},
		}
		svc := rawatjalan.NewService(repo, log)

		_, err := svc.GetInfoRegistrasi(ctx, "2026/09/04/000001")
		if err == nil {
			t.Fatal("harus error not found jika data nil")
		}
		if err.Error() != "Data kunjungan pasien tidak ditemukan" {
			t.Errorf("pesan error tidak sesuai: %v", err)
		}
	})

	t.Run("Sukses", func(t *testing.T) {
		repo := &mockRepository{
			getInfoRegistrasiFunc: func(ctx context.Context, noRawat string) (*rawatjalan.InfoRegistrasiPasien, error) {
				return &rawatjalan.InfoRegistrasiPasien{
					TanggalRegistrasi: "2026-09-04",
					JamRegistrasi:     "08:00:00",
					KodePenjamin:      "BPJ",
					StatusBayar:       "Sudah Bayar",
				}, nil
			},
		}
		svc := rawatjalan.NewService(repo, log)

		info, err := svc.GetInfoRegistrasi(ctx, "2026/09/04/000001")
		if err != nil {
			t.Fatalf("tidak diharapkan error: %v", err)
		}
		if info.KodePenjamin != "BPJ" || info.StatusBayar != "Sudah Bayar" {
			t.Errorf("data info registrasi tidak cocok: %+v", info)
		}
	})
}

func TestPanggilAntrean(t *testing.T) {
	log := logger.New()
	ctx := context.Background()

	t.Run("Validasi No Rawat Kosong", func(t *testing.T) {
		repo := &mockRepository{}
		svc := rawatjalan.NewService(repo, log, "http://example.com/api.php")

		_, err := svc.PanggilAntrean(ctx, "", "U0001", "D001")
		if err == nil {
			t.Fatal("diharapkan error ketika no_rawat kosong")
		}
		if !strings.Contains(err.Error(), "Nomor rawat wajib diisi") {
			t.Errorf("pesan error tidak sesuai: %v", err)
		}
	})

	t.Run("Validasi URL Display Kosong Mengembalikan Internal Error (500)", func(t *testing.T) {
		repo := &mockRepository{}
		svc := rawatjalan.NewService(repo, log, "")

		_, err := svc.PanggilAntrean(ctx, "2026/09/04/000001", "U0001", "D001")
		if err == nil {
			t.Fatal("diharapkan error ketika URL display kosong")
		}
		var bizErr *apperror.BusinessError
		if errors.As(err, &bizErr) {
			t.Fatalf("expected internal error (500), got BusinessError: %v", err)
		}
		if !strings.Contains(err.Error(), "URL display antrean poli belum dikonfigurasi") {
			t.Errorf("pesan error tidak sesuai: %v", err)
		}
	})

	t.Run("Gagal Mengambil Kode Poli dari DB", func(t *testing.T) {
		now := time.Now().Add(-10 * time.Minute)
		repo := &mockRepository{
			getInfoPanggilAntreanFunc: func(ctx context.Context, noRawat string, kodeDokter string) (*rawatjalan.InfoPanggilAntrean, error) {
				return &rawatjalan.InfoPanggilAntrean{
					TanggalRegistrasi: now.Format("2006-01-02"),
					JamRegistrasi:     now.Format("15:04:05"),
					StatusPemeriksaan: "Belum",
					KodeDokterAsal:    kodeDokter,
					KodePoliAsal:      "",
				}, nil
			},
		}
		svc := rawatjalan.NewService(repo, log, "http://example.com/api.php")

		_, err := svc.PanggilAntrean(ctx, "2026/09/04/000001", "SPOOF_POLI", "D001")
		if err == nil {
			t.Fatal("diharapkan error ketika kd_poli tidak ditemukan di DB")
		}
		if !strings.Contains(err.Error(), "Kode poli tidak ditemukan") {
			t.Errorf("pesan error tidak sesuai: %v", err)
		}
	})

	t.Run("Menolak Dokter yang Tidak Berwenang (403)", func(t *testing.T) {
		now := time.Now().Add(-10 * time.Minute)
		repo := &mockRepository{
			getInfoPanggilAntreanFunc: func(ctx context.Context, noRawat string, kodeDokter string) (*rawatjalan.InfoPanggilAntrean, error) {
				return &rawatjalan.InfoPanggilAntrean{
					TanggalRegistrasi: now.Format("2006-01-02"),
					JamRegistrasi:     now.Format("15:04:05"),
					StatusPemeriksaan: "Belum",
					KodeDokterAsal:    "D001",
					KodePoliAsal:      "U0001",
				}, nil
			},
		}
		svc := rawatjalan.NewService(repo, log, "http://example.com/api.php")

		_, err := svc.PanggilAntrean(ctx, "2026/09/04/000001", "U0001", "D999")
		var forbidden *apperror.ForbiddenError
		if !errors.As(err, &forbidden) {
			t.Fatalf("expected *apperror.ForbiddenError, got %T (%v)", err, err)
		}
	})

	t.Run("Menolak Kunjungan Berstatus Batal (400)", func(t *testing.T) {
		now := time.Now().Add(-10 * time.Minute)
		repo := &mockRepository{
			getInfoPanggilAntreanFunc: func(ctx context.Context, noRawat string, kodeDokter string) (*rawatjalan.InfoPanggilAntrean, error) {
				return &rawatjalan.InfoPanggilAntrean{
					TanggalRegistrasi: now.Format("2006-01-02"),
					JamRegistrasi:     now.Format("15:04:05"),
					StatusPemeriksaan: "Batal",
					KodeDokterAsal:    "D001",
					KodePoliAsal:      "U0001",
				}, nil
			},
		}
		svc := rawatjalan.NewService(repo, log, "http://example.com/api.php")

		_, err := svc.PanggilAntrean(ctx, "2026/09/04/000001", "", "D001")
		var bizErr *apperror.BusinessError
		if !errors.As(err, &bizErr) {
			t.Fatalf("expected *apperror.BusinessError for Batal visit, got %T (%v)", err, err)
		}
	})

	t.Run("Menolak Jadwal Masa Depan tgl_registrasi > hari ini (400)", func(t *testing.T) {
		tomorrow := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
		repo := &mockRepository{
			getInfoPanggilAntreanFunc: func(ctx context.Context, noRawat string, kodeDokter string) (*rawatjalan.InfoPanggilAntrean, error) {
				return &rawatjalan.InfoPanggilAntrean{
					TanggalRegistrasi: tomorrow,
					JamRegistrasi:     "08:00:00",
					StatusPemeriksaan: "Belum",
					KodeDokterAsal:    "D001",
					KodePoliAsal:      "U0001",
				}, nil
			},
		}
		svc := rawatjalan.NewService(repo, log, "http://example.com/api.php")

		_, err := svc.PanggilAntrean(ctx, "2026/09/05/000001", "", "D001")
		var bizErr *apperror.BusinessError
		if !errors.As(err, &bizErr) {
			t.Fatalf("expected *apperror.BusinessError for future booking, got %T (%v)", err, err)
		}
	})

	t.Run("Menolak Kunjungan Lampau Melewati MAX_EDIT_REKAM_MEDIS_JAM (403)", func(t *testing.T) {
		expired := time.Now().Add(-49 * time.Hour)
		repo := &mockRepository{
			getInfoPanggilAntreanFunc: func(ctx context.Context, noRawat string, kodeDokter string) (*rawatjalan.InfoPanggilAntrean, error) {
				return &rawatjalan.InfoPanggilAntrean{
					TanggalRegistrasi: expired.Format("2006-01-02"),
					JamRegistrasi:     expired.Format("15:04:05"),
					StatusPemeriksaan: "Belum",
					KodeDokterAsal:    "D001",
					KodePoliAsal:      "U0001",
				}, nil
			},
		}
		svc := rawatjalan.NewServiceWithMaxEditJam(repo, log, 48, "http://example.com/api.php")

		_, err := svc.PanggilAntrean(ctx, "2026/09/01/000001", "", "D001")
		var forbidden *apperror.ForbiddenError
		if !errors.As(err, &forbidden) {
			t.Fatalf("expected *apperror.ForbiddenError when exceeding maxEditJam, got %T (%v)", err, err)
		}
	})

	t.Run("Opsi B & Lintas Tengah Malam IGD: Dokter Rujukan Selalu Memakai Poli Rujukan dari DB dan Mengabaikan Spoofing Body", func(t *testing.T) {
		var receivedKdPoli string
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_ = r.ParseForm()
			receivedKdPoli = r.FormValue("kd_poli")
			w.WriteHeader(http.StatusOK)
		}))
		defer server.Close()

		overnight := time.Now().Add(-6 * time.Hour)
		repo := &mockRepository{
			getInfoPanggilAntreanFunc: func(ctx context.Context, noRawat string, kodeDokter string) (*rawatjalan.InfoPanggilAntrean, error) {
				return &rawatjalan.InfoPanggilAntrean{
					TanggalRegistrasi: overnight.Format("2006-01-02"),
					JamRegistrasi:     overnight.Format("15:04:05"),
					StatusPemeriksaan: "Belum",
					KodeDokterAsal:    "D001",
					KodePoliAsal:      "IGDK",
					KodeDokterRujukan: "D002",
					KodePoliRujukan:   "U0005",
				}, nil
			},
		}
		svc := rawatjalan.NewServiceWithMaxEditJam(repo, log, 48, server.URL)

		hasil, err := svc.PanggilAntrean(ctx, "2026/11/15/000099", "POLI_PALSU", "D002")
		if err != nil {
			t.Fatalf("unexpected error for referral doctor within 48h window: %v", err)
		}
		if hasil.KodePoli != "U0005" || receivedKdPoli != "U0005" {
			t.Fatalf("expected referral poli U0005 ignoring spoofed body, got hasil=%q received=%q", hasil.KodePoli, receivedKdPoli)
		}
	})

	t.Run("Sukses Panggil Antrean ke Mock Server", func(t *testing.T) {
		var receivedMethod, receivedContentType, receivedAction, receivedNoRawat, receivedKdPoli string

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			receivedMethod = r.Method
			receivedContentType = r.Header.Get("Content-Type")
			receivedAction = r.URL.Query().Get("action")

			body, _ := io.ReadAll(r.Body)
			r.Body.Close()

			parts := strings.Split(string(body), "&")
			for _, part := range parts {
				kv := strings.SplitN(part, "=", 2)
				if len(kv) == 2 {
					switch kv[0] {
					case "no_rawat":
						receivedNoRawat = kv[1]
					case "kd_poli":
						receivedKdPoli = kv[1]
					}
				}
			}

			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"status":"success"}`))
		}))
		defer server.Close()

		repo := &mockRepository{}
		svc := rawatjalan.NewService(repo, log, server.URL+"/api.php?action=tambah")

		hasil, err := svc.PanggilAntrean(ctx, "2026/09/04/000001", "U0001", "D001")
		if err != nil {
			t.Fatalf("tidak diharapkan error: %v", err)
		}

		if hasil.NoRawat != "2026/09/04/000001" || hasil.KodePoli != "U0001" {
			t.Errorf("hasil panggil tidak sesuai: %+v", hasil)
		}
		if receivedMethod != http.MethodPost {
			t.Errorf("expected POST method, got %s", receivedMethod)
		}
		if !strings.Contains(receivedContentType, "application/x-www-form-urlencoded") {
			t.Errorf("expected Content-Type application/x-www-form-urlencoded, got %s", receivedContentType)
		}
		if receivedAction != "tambah" {
			t.Errorf("expected action query param 'tambah', got %s", receivedAction)
		}
		if receivedNoRawat != "2026%2F09%2F04%2F000001" {
			t.Errorf("expected url-encoded no_rawat, got %s", receivedNoRawat)
		}
		if receivedKdPoli != "U0001" {
			t.Errorf("expected kd_poli U0001, got %s", receivedKdPoli)
		}
	})

	t.Run("Server Display Error 500 Mengembalikan Internal Error (500)", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte("Internal Server Error"))
		}))
		defer server.Close()

		repo := &mockRepository{}
		svc := rawatjalan.NewService(repo, log, server.URL+"/api.php?action=tambah")

		_, err := svc.PanggilAntrean(ctx, "2026/09/04/000001", "U0001", "D001")
		if err == nil {
			t.Fatal("diharapkan error ketika server display merespon status 500")
		}
		var bizErr *apperror.BusinessError
		if errors.As(err, &bizErr) {
			t.Fatalf("expected internal error (500), got BusinessError: %v", err)
		}
		if !strings.Contains(err.Error(), "status error 500") {
			t.Errorf("pesan error tidak sesuai: %v", err)
		}
	})

	t.Run("Gagal Menghubungi Server Display Mengembalikan Internal Error (500)", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
		closedURL := server.URL
		server.Close()

		repo := &mockRepository{}
		svc := rawatjalan.NewService(repo, log, closedURL)

		_, err := svc.PanggilAntrean(ctx, "2026/09/04/000001", "U0001", "D001")
		if err == nil {
			t.Fatal("diharapkan error ketika gagal menghubungi server display")
		}
		var bizErr *apperror.BusinessError
		if errors.As(err, &bizErr) {
			t.Fatalf("expected internal error (500), got BusinessError: %v", err)
		}
	})

	t.Run("Default maxEditJam Ralan 24 Jam (SATUSEHAT)", func(t *testing.T) {
		expired25h := time.Now().Add(-25 * time.Hour)
		repo := &mockRepository{
			getInfoPanggilAntreanFunc: func(ctx context.Context, noRawat string, kodeDokter string) (*rawatjalan.InfoPanggilAntrean, error) {
				return &rawatjalan.InfoPanggilAntrean{
					TanggalRegistrasi: expired25h.Format("2006-01-02"),
					JamRegistrasi:     expired25h.Format("15:04:05"),
					StatusPemeriksaan: "Belum",
					KodeDokterAsal:    "D001",
					KodePoliAsal:      "U0001",
				}, nil
			},
		}
		svcDefault := rawatjalan.NewService(repo, log, "http://example.com/api.php")
		_, err := svcDefault.PanggilAntrean(ctx, "2026/09/01/000001", "", "D001")
		var forbidden *apperror.ForbiddenError
		if !errors.As(err, &forbidden) || !strings.Contains(err.Error(), "24 jam") {
			t.Fatalf("expected ForbiddenError mentioning 24 jam, got %T (%v)", err, err)
		}

		svcFallback := rawatjalan.NewServiceWithConfig(repo, log, 0, "http://example.com/api.php")
		_, err = svcFallback.PanggilAntrean(ctx, "2026/09/01/000001", "", "D001")
		if !errors.As(err, &forbidden) || !strings.Contains(err.Error(), "24 jam") {
			t.Fatalf("expected fallback ForbiddenError mentioning 24 jam, got %T (%v)", err, err)
		}
	})
}

func TestService_UpdateStatusPasien(t *testing.T) {
	log := logger.New()
	ctx := context.Background()

	freshInfo := func(dokterAsal string, mutators ...func(*rawatjalan.InfoUpdateStatusKunjungan)) *rawatjalan.InfoUpdateStatusKunjungan {
		now := time.Now().Add(-30 * time.Minute)
		info := &rawatjalan.InfoUpdateStatusKunjungan{
			TanggalRegistrasi: now.Format("2006-01-02"),
			JamRegistrasi:     now.Format("15:04:05"),
			StatusPemeriksaan: "Belum",
			StatusLanjut:      "Ralan",
			KodePenjamin:      "UMU",
			StatusBayar:       "Belum Bayar",
			KodeDokterAsal:    dokterAsal,
		}
		for _, fn := range mutators {
			fn(info)
		}
		return info
	}

	t.Run("Sukses Update Status Oleh Dokter Utama", func(t *testing.T) {
		repo := &mockRepository{
			getInfoUpdateStatusFunc: func(ctx context.Context, noRawat string, kodeDokter string) (*rawatjalan.InfoUpdateStatusKunjungan, error) {
				return freshInfo("D001"), nil
			},
			updateStatusPemeriksaanFunc: func(ctx context.Context, noRawat string, status rawatjalan.StatusPemeriksaan) error {
				if status != rawatjalan.StatusSudah {
					t.Errorf("expected status %s, got %s", rawatjalan.StatusSudah, status)
				}
				return nil
			},
		}

		svc := rawatjalan.NewService(repo, log)
		hasil, err := svc.UpdateStatusPasien(ctx, "2026/09/04/000001", "D001", rawatjalan.UpdateStatusPasienRequest{
			StatusPemeriksaan: rawatjalan.StatusSudah,
		})

		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if hasil == nil || hasil.NoRawat != "2026/09/04/000001" || hasil.StatusPemeriksaan != rawatjalan.StatusSudah {
			t.Fatalf("unexpected result: %+v", hasil)
		}
	})

	t.Run("Nomor Rawat Kosong & Kode Dokter Kosong", func(t *testing.T) {
		svc := rawatjalan.NewService(&mockRepository{}, log)
		if _, err := svc.UpdateStatusPasien(ctx, "   ", "D001", rawatjalan.UpdateStatusPasienRequest{
			StatusPemeriksaan: rawatjalan.StatusSudah,
		}); err == nil {
			t.Fatal("expected business error for empty no_rawat")
		}

		var forbidden *apperror.ForbiddenError
		_, err := svc.UpdateStatusPasien(ctx, "2026/09/04/000001", "   ", rawatjalan.UpdateStatusPasienRequest{
			StatusPemeriksaan: rawatjalan.StatusSudah,
		})
		if !errors.As(err, &forbidden) {
			t.Fatalf("expected *apperror.ForbiddenError for empty kodeDokter, got %T (%v)", err, err)
		}
	})

	t.Run("Kunjungan Tidak Ditemukan", func(t *testing.T) {
		repo := &mockRepository{
			getInfoUpdateStatusFunc: func(ctx context.Context, noRawat string, kodeDokter string) (*rawatjalan.InfoUpdateStatusKunjungan, error) {
				return nil, nil
			},
		}
		svc := rawatjalan.NewService(repo, log)
		_, err := svc.UpdateStatusPasien(ctx, "2026/09/04/000001", "D001", rawatjalan.UpdateStatusPasienRequest{
			StatusPemeriksaan: rawatjalan.StatusSudah,
		})
		var notFound *apperror.NotFoundError
		if !errors.As(err, &notFound) {
			t.Fatalf("expected *apperror.NotFoundError, got %T (%v)", err, err)
		}
	})

	t.Run("Dokter Tidak Berwenang", func(t *testing.T) {
		repo := &mockRepository{
			getInfoUpdateStatusFunc: func(ctx context.Context, noRawat string, kodeDokter string) (*rawatjalan.InfoUpdateStatusKunjungan, error) {
				return freshInfo("D001"), nil
			},
		}
		svc := rawatjalan.NewService(repo, log)
		_, err := svc.UpdateStatusPasien(ctx, "2026/09/04/000001", "D999", rawatjalan.UpdateStatusPasienRequest{
			StatusPemeriksaan: rawatjalan.StatusSudah,
		})
		var forbidden *apperror.ForbiddenError
		if !errors.As(err, &forbidden) {
			t.Fatalf("expected *apperror.ForbiddenError, got %T (%v)", err, err)
		}
	})

	t.Run("Jadwal Masa Depan (400) & Melewati Batas MAX_EDIT_REKAM_MEDIS_JAM (403)", func(t *testing.T) {
		tomorrow := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
		repoFuture := &mockRepository{
			getInfoUpdateStatusFunc: func(ctx context.Context, noRawat string, kodeDokter string) (*rawatjalan.InfoUpdateStatusKunjungan, error) {
				return freshInfo("D001", func(i *rawatjalan.InfoUpdateStatusKunjungan) {
					i.TanggalRegistrasi = tomorrow
					i.JamRegistrasi = "08:00:00"
				}), nil
			},
		}
		svcFuture := rawatjalan.NewService(repoFuture, log)
		_, err := svcFuture.UpdateStatusPasien(ctx, "2026/09/05/000001", "D001", rawatjalan.UpdateStatusPasienRequest{
			StatusPemeriksaan: rawatjalan.StatusSudah,
		})
		var bizErr *apperror.BusinessError
		if !errors.As(err, &bizErr) {
			t.Fatalf("expected *apperror.BusinessError for future booking, got %T (%v)", err, err)
		}

		expired := time.Now().Add(-49 * time.Hour)
		repoExpired := &mockRepository{
			getInfoUpdateStatusFunc: func(ctx context.Context, noRawat string, kodeDokter string) (*rawatjalan.InfoUpdateStatusKunjungan, error) {
				return freshInfo("D001", func(i *rawatjalan.InfoUpdateStatusKunjungan) {
					i.TanggalRegistrasi = expired.Format("2006-01-02")
					i.JamRegistrasi = expired.Format("15:04:05")
				}), nil
			},
		}
		svcExpired := rawatjalan.NewServiceWithMaxEditJam(repoExpired, log, 48)
		_, err = svcExpired.UpdateStatusPasien(ctx, "2026/09/01/000001", "D001", rawatjalan.UpdateStatusPasienRequest{
			StatusPemeriksaan: rawatjalan.StatusSudah,
		})
		var forbidden *apperror.ForbiddenError
		if !errors.As(err, &forbidden) {
			t.Fatalf("expected *apperror.ForbiddenError for expired visit, got %T (%v)", err, err)
		}
	})

	t.Run("Kunci Sudah Bayar: BPJS Terkunci Semua Status, Umum Sudah Bayar Hanya Ditolak Ke Batal", func(t *testing.T) {
		repoBPJ := &mockRepository{
			getInfoUpdateStatusFunc: func(ctx context.Context, noRawat string, kodeDokter string) (*rawatjalan.InfoUpdateStatusKunjungan, error) {
				return freshInfo("D001", func(i *rawatjalan.InfoUpdateStatusKunjungan) {
					i.KodePenjamin = "BPJ"
					i.StatusBayar = "Sudah Bayar"
				}), nil
			},
		}
		svcBPJ := rawatjalan.NewServiceWithConfig(repoBPJ, log, 48, "", "BPJ")
		_, err := svcBPJ.UpdateStatusPasien(ctx, "2026/09/04/000001", "D001", rawatjalan.UpdateStatusPasienRequest{
			StatusPemeriksaan: rawatjalan.StatusSudah,
		})
		var forbidden *apperror.ForbiddenError
		if !errors.As(err, &forbidden) {
			t.Fatalf("expected *apperror.ForbiddenError for paid BPJS, got %T (%v)", err, err)
		}

		repoUmum := &mockRepository{
			getInfoUpdateStatusFunc: func(ctx context.Context, noRawat string, kodeDokter string) (*rawatjalan.InfoUpdateStatusKunjungan, error) {
				return freshInfo("D001", func(i *rawatjalan.InfoUpdateStatusKunjungan) {
					i.KodePenjamin = "UMU"
					i.StatusBayar = "Sudah Bayar"
				}), nil
			},
		}
		svcUmum := rawatjalan.NewServiceWithConfig(repoUmum, log, 48, "", "BPJ")
		if _, err := svcUmum.UpdateStatusPasien(ctx, "2026/09/04/000001", "D001", rawatjalan.UpdateStatusPasienRequest{
			StatusPemeriksaan: rawatjalan.StatusSudah,
		}); err != nil {
			t.Fatalf("expected paid Umum patient to allow Sudah, got %v", err)
		}

		_, err = svcUmum.UpdateStatusPasien(ctx, "2026/09/04/000001", "D001", rawatjalan.UpdateStatusPasienRequest{
			StatusPemeriksaan: rawatjalan.StatusBatal,
		})
		if !errors.As(err, &forbidden) {
			t.Fatalf("expected *apperror.ForbiddenError when cancelling paid Umum visit, got %T (%v)", err, err)
		}
	})

	t.Run("Dokter Konsulen Boleh Sudah/Dirawat Tapi Ditolak Batal & Ditolak Memulihkan Kunjungan Batal; Dokter Utama Bisa Memulihkan Batal", func(t *testing.T) {
		repoKonsulen := &mockRepository{
			getInfoUpdateStatusFunc: func(ctx context.Context, noRawat string, kodeDokter string) (*rawatjalan.InfoUpdateStatusKunjungan, error) {
				return freshInfo("D001", func(i *rawatjalan.InfoUpdateStatusKunjungan) {
					i.IsDokterRujukan = true
				}), nil
			},
		}
		svcKonsulen := rawatjalan.NewService(repoKonsulen, log)

		if _, err := svcKonsulen.UpdateStatusPasien(ctx, "2026/09/04/000001", "D002", rawatjalan.UpdateStatusPasienRequest{
			StatusPemeriksaan: rawatjalan.StatusDirawat,
		}); err != nil {
			t.Fatalf("expected consultant doctor to succeed updating to Dirawat, got %v", err)
		}

		var forbidden *apperror.ForbiddenError
		_, err := svcKonsulen.UpdateStatusPasien(ctx, "2026/09/04/000001", "D002", rawatjalan.UpdateStatusPasienRequest{
			StatusPemeriksaan: rawatjalan.StatusBatal,
		})
		if !errors.As(err, &forbidden) {
			t.Fatalf("expected *apperror.ForbiddenError when consultant attempts Batal, got %T (%v)", err, err)
		}

		repoBatal := &mockRepository{
			getInfoUpdateStatusFunc: func(ctx context.Context, noRawat string, kodeDokter string) (*rawatjalan.InfoUpdateStatusKunjungan, error) {
				return freshInfo("D001", func(i *rawatjalan.InfoUpdateStatusKunjungan) {
					i.StatusPemeriksaan = "Batal"
					i.IsDokterRujukan = kodeDokter == "D002"
				}), nil
			},
		}
		svcBatal := rawatjalan.NewService(repoBatal, log)
		_, err = svcBatal.UpdateStatusPasien(ctx, "2026/09/04/000001", "D002", rawatjalan.UpdateStatusPasienRequest{
			StatusPemeriksaan: rawatjalan.StatusBelum,
		})
		if !errors.As(err, &forbidden) {
			t.Fatalf("expected consultant to be forbidden from recovering Batal visit, got %T (%v)", err, err)
		}

		if _, err := svcBatal.UpdateStatusPasien(ctx, "2026/09/04/000001", "D001", rawatjalan.UpdateStatusPasienRequest{
			StatusPemeriksaan: rawatjalan.StatusBelum,
		}); err != nil {
			t.Fatalf("expected main doctor to recover accidental Batal within time window, got %v", err)
		}
	})

	t.Run("Pasien Ranap Boleh Belum->Dirawat Dalam 48 Jam Tapi Ditolak Ke Batal", func(t *testing.T) {
		repoRanap := &mockRepository{
			getInfoUpdateStatusFunc: func(ctx context.Context, noRawat string, kodeDokter string) (*rawatjalan.InfoUpdateStatusKunjungan, error) {
				return freshInfo("D001", func(i *rawatjalan.InfoUpdateStatusKunjungan) {
					i.StatusLanjut = "Ranap"
					i.HasKamarInap = true
				}), nil
			},
		}
		svcRanap := rawatjalan.NewService(repoRanap, log)

		if _, err := svcRanap.UpdateStatusPasien(ctx, "2026/09/04/000001", "D001", rawatjalan.UpdateStatusPasienRequest{
			StatusPemeriksaan: rawatjalan.StatusDirawat,
		}); err != nil {
			t.Fatalf("expected Ranap visit within 48h to allow updating to Dirawat, got %v", err)
		}

		var bizErr *apperror.BusinessError
		_, err := svcRanap.UpdateStatusPasien(ctx, "2026/09/04/000001", "D001", rawatjalan.UpdateStatusPasienRequest{
			StatusPemeriksaan: rawatjalan.StatusBatal,
		})
		if !errors.As(err, &bizErr) {
			t.Fatalf("expected *apperror.BusinessError when cancelling Ranap visit, got %T (%v)", err, err)
		}
	})

	t.Run("Penolakan Batal Saat Ada Transaksi Aktif & Simulasi Race Condition Atomik", func(t *testing.T) {
		cases := []struct {
			name      string
			ringkasan rawatjalan.RingkasanTransaksiKunjungan
			substring string
		}{
			{"Rujukan Internal", rawatjalan.RingkasanTransaksiKunjungan{HasRujukanInternal: true}, "rujukan internal"},
			{"Resep Obat", rawatjalan.RingkasanTransaksiKunjungan{HasResep: true}, "resep obat"},
			{"Radiologi", rawatjalan.RingkasanTransaksiKunjungan{HasRadiologi: true}, "radiologi"},
			{"Laboratorium", rawatjalan.RingkasanTransaksiKunjungan{HasLab: true}, "laboratorium"},
		}

		for _, tc := range cases {
			repo := &mockRepository{
				getInfoUpdateStatusFunc: func(ctx context.Context, noRawat string, kodeDokter string) (*rawatjalan.InfoUpdateStatusKunjungan, error) {
					return freshInfo("D001"), nil
				},
				cekTransaksiAktifFunc: func(ctx context.Context, noRawat string) (*rawatjalan.RingkasanTransaksiKunjungan, error) {
					cp := tc.ringkasan
					return &cp, nil
				},
			}
			svc := rawatjalan.NewService(repo, log)
			_, err := svc.UpdateStatusPasien(ctx, "2026/09/04/000001", "D001", rawatjalan.UpdateStatusPasienRequest{
				StatusPemeriksaan: rawatjalan.StatusBatal,
			})
			var bizErr *apperror.BusinessError
			if !errors.As(err, &bizErr) || !strings.Contains(strings.ToLower(err.Error()), tc.substring) {
				t.Fatalf("[%s] expected BusinessError containing %q, got %T (%v)", tc.name, tc.substring, err, err)
			}
		}

		var txCalls int
		repoRace := &mockRepository{
			getInfoUpdateStatusFunc: func(ctx context.Context, noRawat string, kodeDokter string) (*rawatjalan.InfoUpdateStatusKunjungan, error) {
				return freshInfo("D001"), nil
			},
			cekTransaksiAktifFunc: func(ctx context.Context, noRawat string) (*rawatjalan.RingkasanTransaksiKunjungan, error) {
				txCalls++
				if txCalls == 1 {
					return &rawatjalan.RingkasanTransaksiKunjungan{}, nil
				}
				return &rawatjalan.RingkasanTransaksiKunjungan{HasResep: true}, nil
			},
			updateStatusPemeriksaanFunc: func(ctx context.Context, noRawat string, status rawatjalan.StatusPemeriksaan) error {
				return sql.ErrNoRows
			},
		}
		svcRace := rawatjalan.NewService(repoRace, log)
		_, err := svcRace.UpdateStatusPasien(ctx, "2026/09/04/000001", "D001", rawatjalan.UpdateStatusPasienRequest{
			StatusPemeriksaan: rawatjalan.StatusBatal,
		})
		var bizErr *apperror.BusinessError
		if !errors.As(err, &bizErr) || !strings.Contains(strings.ToLower(err.Error()), "resep obat") {
			t.Fatalf("expected race resolution BusinessError mentioning resep obat, got %T (%v)", err, err)
		}
	})

	t.Run("Error Pada Info Repo, Update Repo, & ErrNoRows Non-Batal Dipetakan Ke NotFoundError", func(t *testing.T) {
		repoInfoErr := &mockRepository{
			getInfoUpdateStatusFunc: func(ctx context.Context, noRawat string, kodeDokter string) (*rawatjalan.InfoUpdateStatusKunjungan, error) {
				return nil, io.ErrUnexpectedEOF
			},
		}
		if _, err := rawatjalan.NewService(repoInfoErr, log).UpdateStatusPasien(ctx, "2026/09/04/000001", "D001", rawatjalan.UpdateStatusPasienRequest{
			StatusPemeriksaan: rawatjalan.StatusSudah,
		}); !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Fatalf("expected io.ErrUnexpectedEOF, got %v", err)
		}

		repoUpdateErr := &mockRepository{
			getInfoUpdateStatusFunc: func(ctx context.Context, noRawat string, kodeDokter string) (*rawatjalan.InfoUpdateStatusKunjungan, error) {
				return freshInfo("D001"), nil
			},
			updateStatusPemeriksaanFunc: func(ctx context.Context, noRawat string, status rawatjalan.StatusPemeriksaan) error {
				return io.ErrClosedPipe
			},
		}
		if _, err := rawatjalan.NewService(repoUpdateErr, log).UpdateStatusPasien(ctx, "2026/09/04/000001", "D001", rawatjalan.UpdateStatusPasienRequest{
			StatusPemeriksaan: rawatjalan.StatusSudah,
		}); !errors.Is(err, io.ErrClosedPipe) {
			t.Fatalf("expected io.ErrClosedPipe, got %v", err)
		}

		repoNotFound := &mockRepository{
			getInfoUpdateStatusFunc: func(ctx context.Context, noRawat string, kodeDokter string) (*rawatjalan.InfoUpdateStatusKunjungan, error) {
				return freshInfo("D001"), nil
			},
			updateStatusPemeriksaanFunc: func(ctx context.Context, noRawat string, status rawatjalan.StatusPemeriksaan) error {
				return sql.ErrNoRows
			},
		}
		_, err := rawatjalan.NewService(repoNotFound, log).UpdateStatusPasien(ctx, "2026/09/04/000001", "D001", rawatjalan.UpdateStatusPasienRequest{
			StatusPemeriksaan: rawatjalan.StatusSudah,
		})
		var notFound *apperror.NotFoundError
		if !errors.As(err, &notFound) {
			t.Fatalf("expected *apperror.NotFoundError, got %T (%v)", err, err)
		}
	})
}

func TestService_CekAksesKunjungan(t *testing.T) {
	log := logger.New()
	ctx := context.Background()

	t.Run("Rejects empty no_rawat", func(t *testing.T) {
		svc := rawatjalan.NewService(&mockRepository{}, log)
		_, _, err := svc.CekAksesKunjungan(ctx, "   ", "D001")
		if err == nil {
			t.Fatal("expected BusinessError for empty no_rawat")
		}
	})

	t.Run("Fail-closed when kode_dokter is empty", func(t *testing.T) {
		svc := rawatjalan.NewService(&mockRepository{}, log)
		exists, authorized, err := svc.CekAksesKunjungan(ctx, "2026/11/12/000001", "   ")
		if err != nil || !exists || authorized {
			t.Fatalf("expected exists=true authorized=false err=nil, got exists=%v authorized=%v err=%v", exists, authorized, err)
		}
	})

	t.Run("Delegates trimmed no_rawat and kode_dokter to repository", func(t *testing.T) {
		repo := &mockRepository{
			cekAksesKunjunganFunc: func(_ context.Context, noRawat string, kodeDokter string) (bool, bool, error) {
				return noRawat == "2026/11/12/000001", kodeDokter == "D002", nil
			},
		}
		svc := rawatjalan.NewService(repo, log)
		exists, authorized, err := svc.CekAksesKunjungan(ctx, " 2026/11/12/000001 ", " D002 ")
		if err != nil || !exists || !authorized {
			t.Fatalf("expected exists=true authorized=true, got exists=%v authorized=%v err=%v", exists, authorized, err)
		}
	})
}

func TestService_GetWaktuAcuanRalan(t *testing.T) {
	log := logger.New()
	ctx := context.Background()

	t.Run("Ada DPO Ralan valid mengembalikan waktu pemberian_obat", func(t *testing.T) {
		waktuReg := time.Now().Add(-30 * time.Hour).Truncate(time.Second)
		waktuDPO := time.Now().Add(-4 * time.Hour).Truncate(time.Second)
		var receivedTglReg string

		repo := &mockRepository{
			getWaktuSelesaiLayananRalanFunc: func(_ context.Context, noRawat, tglRegistrasi string) (string, string, string, error) {
				receivedTglReg = tglRegistrasi
				return waktuDPO.Format("2006-01-02"), waktuDPO.Format("15:04:05"), "pemberian_obat", nil
			},
		}
		svc := rawatjalan.NewService(repo, log)

		got, sumber, err := svc.GetWaktuAcuanRalan(ctx, "2026/04/22/000001", waktuReg)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if receivedTglReg != waktuReg.Format("2006-01-02") {
			t.Errorf("expected tglRegistrasi=%s passed to repo, got %q", waktuReg.Format("2006-01-02"), receivedTglReg)
		}
		if sumber != "pemberian_obat" {
			t.Errorf("expected sumber=pemberian_obat, got %q", sumber)
		}
		if !got.Equal(waktuDPO) {
			t.Errorf("expected waktu=%v, got %v", waktuDPO, got)
		}
	})

	t.Run("Tidak ada DPO tapi ada pemeriksaan_ralan valid", func(t *testing.T) {
		waktuReg := time.Now().Add(-28 * time.Hour).Truncate(time.Second)
		waktuPeriksa := time.Now().Add(-5 * time.Hour).Truncate(time.Second)

		repo := &mockRepository{
			getWaktuSelesaiLayananRalanFunc: func(_ context.Context, noRawat, tglRegistrasi string) (string, string, string, error) {
				return waktuPeriksa.Format("2006-01-02"), waktuPeriksa.Format("15:04:05"), "pemeriksaan_ralan", nil
			},
		}
		svc := rawatjalan.NewService(repo, log)

		got, sumber, err := svc.GetWaktuAcuanRalan(ctx, "2026/04/22/000002", waktuReg)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if sumber != "pemeriksaan_ralan" {
			t.Errorf("expected sumber=pemeriksaan_ralan, got %q", sumber)
		}
		if !got.Equal(waktuPeriksa) {
			t.Errorf("expected waktu=%v, got %v", waktuPeriksa, got)
		}
	})

	t.Run("Tidak ada keduanya fallback ke waktuRegistrasi", func(t *testing.T) {
		waktuReg := time.Now().Add(-10 * time.Hour).Truncate(time.Second)
		repo := &mockRepository{
			getWaktuSelesaiLayananRalanFunc: func(_ context.Context, _, _ string) (string, string, string, error) {
				return "", "", "", nil
			},
		}
		svc := rawatjalan.NewService(repo, log)

		got, sumber, err := svc.GetWaktuAcuanRalan(ctx, "2026/04/22/000003", waktuReg)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if sumber != "registrasi" || !got.Equal(waktuReg) {
			t.Fatalf("expected fallback (%v, registrasi), got (%v, %q)", waktuReg, got, sumber)
		}
	})

	t.Run("Guard tanggal korup masa depan (tahun 5252, > now+5m) fallback ke registrasi dan toleransi <= +5m diterima", func(t *testing.T) {
		now := time.Now().Truncate(time.Second)
		waktuReg := now.Add(-10 * time.Hour)
		future10m := now.Add(10 * time.Minute)
		future26h := now.Add(26 * time.Hour)

		for _, tc := range []struct {
			name string
			tgl  string
			jam  string
		}{
			{"Tahun korup 5252", "5252-01-01", "10:00:00"},
			{"Masa depan +10 menit (> +5m)", future10m.Format("2006-01-02"), future10m.Format("15:04:05")},
			{"Masa depan +26 jam", future26h.Format("2006-01-02"), future26h.Format("15:04:05")},
		} {
			t.Run(tc.name, func(t *testing.T) {
				repo := &mockRepository{
					getWaktuSelesaiLayananRalanFunc: func(_ context.Context, _, _ string) (string, string, string, error) {
						return tc.tgl, tc.jam, "pemberian_obat", nil
					},
				}
				svc := rawatjalan.NewService(repo, log)

				got, sumber, err := svc.GetWaktuAcuanRalan(ctx, "2026/04/22/000004", waktuReg)
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if sumber != "registrasi" || !got.Equal(waktuReg) {
					t.Fatalf("expected fallback to registrasi, got (%v, %q)", got, sumber)
				}
			})
		}

		t.Run("Clock skew kecil +2 menit masih dalam toleransi +5m diterima", func(t *testing.T) {
			future2m := now.Add(2 * time.Minute)
			repo := &mockRepository{
				getWaktuSelesaiLayananRalanFunc: func(_ context.Context, _, _ string) (string, string, string, error) {
					return future2m.Format("2006-01-02"), future2m.Format("15:04:05"), "pemberian_obat", nil
				},
			}
			svc := rawatjalan.NewService(repo, log)

			got, sumber, err := svc.GetWaktuAcuanRalan(ctx, "2026/04/22/000004", waktuReg)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if sumber != "pemberian_obat" || !got.Equal(future2m) {
				t.Fatalf("expected pemberian_obat within +5m tolerance, got (%v, %q)", got, sumber)
			}
		})
	})

	t.Run("Guard pemeriksaan_ralan > waktuRegistrasi+24h fallback ke registrasi, sedangkan <=24h dan pemberian_obat tetap diterima", func(t *testing.T) {
		now := time.Now().Truncate(time.Second)
		waktuReg := now.Add(-30 * time.Hour)

		t.Run("pemeriksaan_ralan 25 jam pasca registrasi ditolak dan fallback ke registrasi", func(t *testing.T) {
			periksa25hAfterReg := waktuReg.Add(25 * time.Hour)
			repo := &mockRepository{
				getWaktuSelesaiLayananRalanFunc: func(_ context.Context, _, _ string) (string, string, string, error) {
					return periksa25hAfterReg.Format("2006-01-02"), periksa25hAfterReg.Format("15:04:05"), "pemeriksaan_ralan", nil
				},
			}
			svc := rawatjalan.NewService(repo, log)

			got, sumber, err := svc.GetWaktuAcuanRalan(ctx, "2026/04/22/000008", waktuReg)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if sumber != "registrasi" || !got.Equal(waktuReg) {
				t.Fatalf("expected fallback to registrasi when pemeriksaan_ralan > reg+24h, got (%v, %q)", got, sumber)
			}
		})

		t.Run("pemeriksaan_ralan tepat 24 jam pasca registrasi masih diterima", func(t *testing.T) {
			periksa24hAfterReg := waktuReg.Add(24 * time.Hour)
			repo := &mockRepository{
				getWaktuSelesaiLayananRalanFunc: func(_ context.Context, _, _ string) (string, string, string, error) {
					return periksa24hAfterReg.Format("2006-01-02"), periksa24hAfterReg.Format("15:04:05"), "pemeriksaan_ralan", nil
				},
			}
			svc := rawatjalan.NewService(repo, log)

			got, sumber, err := svc.GetWaktuAcuanRalan(ctx, "2026/04/22/000009", waktuReg)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if sumber != "pemeriksaan_ralan" || !got.Equal(periksa24hAfterReg) {
				t.Fatalf("expected pemeriksaan_ralan at exact +24h boundary, got (%v, %q)", got, sumber)
			}
		})

		t.Run("pemberian_obat 25 jam pasca registrasi tetap diterima", func(t *testing.T) {
			dpo25hAfterReg := waktuReg.Add(25 * time.Hour)
			repo := &mockRepository{
				getWaktuSelesaiLayananRalanFunc: func(_ context.Context, _, _ string) (string, string, string, error) {
					return dpo25hAfterReg.Format("2006-01-02"), dpo25hAfterReg.Format("15:04:05"), "pemberian_obat", nil
				},
			}
			svc := rawatjalan.NewService(repo, log)

			got, sumber, err := svc.GetWaktuAcuanRalan(ctx, "2026/04/22/000010", waktuReg)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if sumber != "pemberian_obat" || !got.Equal(dpo25hAfterReg) {
				t.Fatalf("expected pemberian_obat anchor to remain allowed > reg+24h, got (%v, %q)", got, sumber)
			}
		})
	})

	t.Run("Guard tanggal layanan sebelum registrasi fallback ke registrasi", func(t *testing.T) {
		waktuReg := time.Now().Add(-10 * time.Hour).Truncate(time.Second)
		sebelumReg := waktuReg.Add(-2 * time.Hour)

		repo := &mockRepository{
			getWaktuSelesaiLayananRalanFunc: func(_ context.Context, _, _ string) (string, string, string, error) {
				return sebelumReg.Format("2006-01-02"), sebelumReg.Format("15:04:05"), "pemeriksaan_ralan", nil
			},
		}
		svc := rawatjalan.NewService(repo, log)

		got, sumber, err := svc.GetWaktuAcuanRalan(ctx, "2026/04/22/000005", waktuReg)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if sumber != "registrasi" || !got.Equal(waktuReg) {
			t.Fatalf("expected fallback to registrasi when waktuLayanan < waktuRegistrasi, got (%v, %q)", got, sumber)
		}
	})

	t.Run("Guard format tanggal atau jam korup (parse error) fallback ke registrasi", func(t *testing.T) {
		waktuReg := time.Now().Add(-10 * time.Hour).Truncate(time.Second)

		repo := &mockRepository{
			getWaktuSelesaiLayananRalanFunc: func(_ context.Context, _, _ string) (string, string, string, error) {
				return "2026-99-99", "99:99:99", "pemberian_obat", nil
			},
		}
		svc := rawatjalan.NewService(repo, log)

		got, sumber, err := svc.GetWaktuAcuanRalan(ctx, "2026/04/22/000006", waktuReg)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if sumber != "registrasi" || !got.Equal(waktuReg) {
			t.Fatalf("expected fallback to registrasi on parse error, got (%v, %q)", got, sumber)
		}
	})

	t.Run("Error DB sungguhan dari repository diteruskan sebagai error", func(t *testing.T) {
		waktuReg := time.Now().Add(-10 * time.Hour).Truncate(time.Second)
		dbErr := errors.New("db connection refused")

		repo := &mockRepository{
			getWaktuSelesaiLayananRalanFunc: func(_ context.Context, _, _ string) (string, string, string, error) {
				return "", "", "", dbErr
			},
		}
		svc := rawatjalan.NewService(repo, log)

		_, _, err := svc.GetWaktuAcuanRalan(ctx, "2026/04/22/000007", waktuReg)
		if !errors.Is(err, dbErr) {
			t.Fatalf("expected dbErr, got %v", err)
		}
	})
}

func TestService_AnchorWaktuSelesaiLayananRalan_PadaUpdateStatusDanPanggilAntrean(t *testing.T) {
	log := logger.New()
	ctx := context.Background()

	t.Run("UpdateStatusPasien: registrasi 30 jam lalu tapi DPO Ralan 5 jam lalu tetap diizinkan", func(t *testing.T) {
		reg30h := time.Now().Add(-30 * time.Hour)
		dpo5h := time.Now().Add(-5 * time.Hour)
		repo := &mockRepository{
			getInfoUpdateStatusFunc: func(_ context.Context, _, _ string) (*rawatjalan.InfoUpdateStatusKunjungan, error) {
				return &rawatjalan.InfoUpdateStatusKunjungan{
					TanggalRegistrasi: reg30h.Format("2006-01-02"),
					JamRegistrasi:     reg30h.Format("15:04:05"),
					StatusPemeriksaan: "Belum",
					StatusLanjut:      "Ralan",
					KodePenjamin:      "UMU",
					StatusBayar:       "Belum Bayar",
					KodeDokterAsal:    "D001",
				}, nil
			},
			getWaktuSelesaiLayananRalanFunc: func(_ context.Context, _, _ string) (string, string, string, error) {
				return dpo5h.Format("2006-01-02"), dpo5h.Format("15:04:05"), "pemberian_obat", nil
			},
		}
		svc := rawatjalan.NewService(repo, log)
		res, err := svc.UpdateStatusPasien(ctx, "2026/04/21/000001", "D001", rawatjalan.UpdateStatusPasienRequest{
			StatusPemeriksaan: rawatjalan.StatusSudah,
		})
		if err != nil {
			t.Fatalf("expected update to succeed using DPO anchor, got %v", err)
		}
		if res == nil || res.StatusPemeriksaan != rawatjalan.StatusSudah {
			t.Fatalf("unexpected result: %+v", res)
		}
	})

	t.Run("UpdateStatusPasien: registrasi 50 jam lalu dan DPO 26 jam lalu ditolak dengan pesan pemberian obat", func(t *testing.T) {
		reg50h := time.Now().Add(-50 * time.Hour)
		dpo26h := time.Now().Add(-26 * time.Hour)
		repo := &mockRepository{
			getInfoUpdateStatusFunc: func(_ context.Context, _, _ string) (*rawatjalan.InfoUpdateStatusKunjungan, error) {
				return &rawatjalan.InfoUpdateStatusKunjungan{
					TanggalRegistrasi: reg50h.Format("2006-01-02"),
					JamRegistrasi:     reg50h.Format("15:04:05"),
					StatusPemeriksaan: "Belum",
					StatusLanjut:      "Ralan",
					KodePenjamin:      "UMU",
					StatusBayar:       "Belum Bayar",
					KodeDokterAsal:    "D001",
				}, nil
			},
			getWaktuSelesaiLayananRalanFunc: func(_ context.Context, _, _ string) (string, string, string, error) {
				return dpo26h.Format("2006-01-02"), dpo26h.Format("15:04:05"), "pemberian_obat", nil
			},
		}
		svc := rawatjalan.NewService(repo, log)
		_, err := svc.UpdateStatusPasien(ctx, "2026/04/20/000001", "D001", rawatjalan.UpdateStatusPasienRequest{
			StatusPemeriksaan: rawatjalan.StatusSudah,
		})
		var forbidden *apperror.ForbiddenError
		if !errors.As(err, &forbidden) || !strings.Contains(err.Error(), "pemberian obat") {
			t.Fatalf("expected ForbiddenError mentioning pemberian obat, got %T (%v)", err, err)
		}
	})

	t.Run("UpdateStatusPasien: tanggal DPO korup tahun 5252 tetap ditolak (tidak membuka kunci selamanya)", func(t *testing.T) {
		reg30h := time.Now().Add(-30 * time.Hour)
		repo := &mockRepository{
			getInfoUpdateStatusFunc: func(_ context.Context, _, _ string) (*rawatjalan.InfoUpdateStatusKunjungan, error) {
				return &rawatjalan.InfoUpdateStatusKunjungan{
					TanggalRegistrasi: reg30h.Format("2006-01-02"),
					JamRegistrasi:     reg30h.Format("15:04:05"),
					StatusPemeriksaan: "Belum",
					StatusLanjut:      "Ralan",
					KodePenjamin:      "UMU",
					StatusBayar:       "Belum Bayar",
					KodeDokterAsal:    "D001",
				}, nil
			},
			getWaktuSelesaiLayananRalanFunc: func(_ context.Context, _, _ string) (string, string, string, error) {
				return "5252-01-01", "08:00:00", "pemberian_obat", nil
			},
		}
		svc := rawatjalan.NewService(repo, log)
		_, err := svc.UpdateStatusPasien(ctx, "2026/04/21/000002", "D001", rawatjalan.UpdateStatusPasienRequest{
			StatusPemeriksaan: rawatjalan.StatusSudah,
		})
		var forbidden *apperror.ForbiddenError
		if !errors.As(err, &forbidden) || !strings.Contains(err.Error(), "registrasi") {
			t.Fatalf("expected ForbiddenError falling back to registrasi, got %T (%v)", err, err)
		}
	})

	t.Run("UpdateStatusPasien: error DB dari GetWaktuSelesaiLayananRalan diteruskan", func(t *testing.T) {
		reg30h := time.Now().Add(-30 * time.Hour)
		dbErr := errors.New("anchor db failure")
		repo := &mockRepository{
			getInfoUpdateStatusFunc: func(_ context.Context, _, _ string) (*rawatjalan.InfoUpdateStatusKunjungan, error) {
				return &rawatjalan.InfoUpdateStatusKunjungan{
					TanggalRegistrasi: reg30h.Format("2006-01-02"),
					JamRegistrasi:     reg30h.Format("15:04:05"),
					StatusPemeriksaan: "Belum",
					StatusLanjut:      "Ralan",
					KodePenjamin:      "UMU",
					StatusBayar:       "Belum Bayar",
					KodeDokterAsal:    "D001",
				}, nil
			},
			getWaktuSelesaiLayananRalanFunc: func(_ context.Context, _, _ string) (string, string, string, error) {
				return "", "", "", dbErr
			},
		}
		svc := rawatjalan.NewService(repo, log)
		_, err := svc.UpdateStatusPasien(ctx, "2026/04/21/000003", "D001", rawatjalan.UpdateStatusPasienRequest{
			StatusPemeriksaan: rawatjalan.StatusSudah,
		})
		if !errors.Is(err, dbErr) {
			t.Fatalf("expected dbErr, got %v", err)
		}
	})

	t.Run("Fast-path <=24j dari registrasi tidak memanggil GetWaktuSelesaiLayananRalan", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		}))
		defer server.Close()

		reg2h := time.Now().Add(-2 * time.Hour)
		called := false
		repo := &mockRepository{
			getInfoUpdateStatusFunc: func(_ context.Context, _, _ string) (*rawatjalan.InfoUpdateStatusKunjungan, error) {
				return &rawatjalan.InfoUpdateStatusKunjungan{
					TanggalRegistrasi: reg2h.Format("2006-01-02"),
					JamRegistrasi:     reg2h.Format("15:04:05"),
					StatusPemeriksaan: "Belum",
					StatusLanjut:      "Ralan",
					KodePenjamin:      "UMU",
					StatusBayar:       "Belum Bayar",
					KodeDokterAsal:    "D001",
				}, nil
			},
			getInfoPanggilAntreanFunc: func(_ context.Context, _, _ string) (*rawatjalan.InfoPanggilAntrean, error) {
				return &rawatjalan.InfoPanggilAntrean{
					TanggalRegistrasi: reg2h.Format("2006-01-02"),
					JamRegistrasi:     reg2h.Format("15:04:05"),
					StatusPemeriksaan: "Belum",
					KodeDokterAsal:    "D001",
					KodePoliAsal:      "U0001",
				}, nil
			},
			getWaktuSelesaiLayananRalanFunc: func(_ context.Context, _, _ string) (string, string, string, error) {
				called = true
				return "", "", "", errors.New("should not be called on <=24h fast-path")
			},
		}
		svc := rawatjalan.NewService(repo, log, server.URL)

		if _, err := svc.UpdateStatusPasien(ctx, "2026/04/22/000011", "D001", rawatjalan.UpdateStatusPasienRequest{
			StatusPemeriksaan: rawatjalan.StatusSudah,
		}); err != nil {
			t.Fatalf("expected UpdateStatusPasien fast-path to succeed, got %v", err)
		}
		if _, err := svc.PanggilAntrean(ctx, "2026/04/22/000011", "", "D001"); err != nil {
			t.Fatalf("expected PanggilAntrean fast-path to succeed, got %v", err)
		}
		if called {
			t.Fatal("expected GetWaktuSelesaiLayananRalan NOT to be called when registration <= 24h")
		}
	})

	t.Run("PanggilAntrean: registrasi 30 jam lalu tapi pemeriksaan_ralan 10 jam lalu (<=24j pasca registrasi) tetap diizinkan", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		}))
		defer server.Close()

		now := time.Now()
		reg30h := now.Add(-30 * time.Hour)
		periksa10h := now.Add(-10 * time.Hour)
		repo := &mockRepository{
			getInfoPanggilAntreanFunc: func(_ context.Context, _, _ string) (*rawatjalan.InfoPanggilAntrean, error) {
				return &rawatjalan.InfoPanggilAntrean{
					TanggalRegistrasi: reg30h.Format("2006-01-02"),
					JamRegistrasi:     reg30h.Format("15:04:05"),
					StatusPemeriksaan: "Belum",
					KodeDokterAsal:    "D001",
					KodePoliAsal:      "U0001",
				}, nil
			},
			getWaktuSelesaiLayananRalanFunc: func(_ context.Context, _, _ string) (string, string, string, error) {
				return periksa10h.Format("2006-01-02"), periksa10h.Format("15:04:05"), "pemeriksaan_ralan", nil
			},
		}
		svc := rawatjalan.NewService(repo, log, server.URL)
		hasil, err := svc.PanggilAntrean(ctx, "2026/04/21/000004", "", "D001")
		if err != nil {
			t.Fatalf("expected PanggilAntrean to succeed within 24h of pemeriksaan_ralan, got %v", err)
		}
		if hasil == nil || hasil.KodePoli != "U0001" {
			t.Fatalf("unexpected hasil: %+v", hasil)
		}
	})

	t.Run("PanggilAntrean: registrasi 46 jam lalu dan pemeriksaan_ralan 26 jam lalu (20j pasca registrasi) ditolak", func(t *testing.T) {
		now := time.Now()
		reg46h := now.Add(-46 * time.Hour)
		periksa26h := now.Add(-26 * time.Hour)
		repo := &mockRepository{
			getInfoPanggilAntreanFunc: func(_ context.Context, _, _ string) (*rawatjalan.InfoPanggilAntrean, error) {
				return &rawatjalan.InfoPanggilAntrean{
					TanggalRegistrasi: reg46h.Format("2006-01-02"),
					JamRegistrasi:     reg46h.Format("15:04:05"),
					StatusPemeriksaan: "Belum",
					KodeDokterAsal:    "D001",
					KodePoliAsal:      "U0001",
				}, nil
			},
			getWaktuSelesaiLayananRalanFunc: func(_ context.Context, _, _ string) (string, string, string, error) {
				return periksa26h.Format("2006-01-02"), periksa26h.Format("15:04:05"), "pemeriksaan_ralan", nil
			},
		}
		svc := rawatjalan.NewService(repo, log, "http://example.com/api.php")
		_, err := svc.PanggilAntrean(ctx, "2026/04/20/000005", "", "D001")
		var forbidden *apperror.ForbiddenError
		if !errors.As(err, &forbidden) || !strings.Contains(err.Error(), "pemeriksaan rawat jalan") {
			t.Fatalf("expected ForbiddenError mentioning pemeriksaan rawat jalan, got %T (%v)", err, err)
		}
	})

	t.Run("PanggilAntrean: pemeriksaan_ralan dibuat >24j pasca registrasi ditolak dan fallback ke registrasi", func(t *testing.T) {
		now := time.Now()
		reg30h := now.Add(-30 * time.Hour)
		periksa4h := now.Add(-4 * time.Hour) // 26 jam setelah registrasi (>24h hard cap)
		repo := &mockRepository{
			getInfoPanggilAntreanFunc: func(_ context.Context, _, _ string) (*rawatjalan.InfoPanggilAntrean, error) {
				return &rawatjalan.InfoPanggilAntrean{
					TanggalRegistrasi: reg30h.Format("2006-01-02"),
					JamRegistrasi:     reg30h.Format("15:04:05"),
					StatusPemeriksaan: "Belum",
					KodeDokterAsal:    "D001",
					KodePoliAsal:      "U0001",
				}, nil
			},
			getWaktuSelesaiLayananRalanFunc: func(_ context.Context, _, _ string) (string, string, string, error) {
				return periksa4h.Format("2006-01-02"), periksa4h.Format("15:04:05"), "pemeriksaan_ralan", nil
			},
		}
		svc := rawatjalan.NewService(repo, log, "http://example.com/api.php")
		_, err := svc.PanggilAntrean(ctx, "2026/04/21/000006", "", "D001")
		var forbidden *apperror.ForbiddenError
		if !errors.As(err, &forbidden) || !strings.Contains(err.Error(), "registrasi") {
			t.Fatalf("expected ForbiddenError falling back to registrasi, got %T (%v)", err, err)
		}
	})
}

