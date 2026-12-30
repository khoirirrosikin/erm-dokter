package penilaianmedis

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"

	"erm-dokter/internal/pkg/logger"
	"erm-dokter/internal/rawatinap"
	"erm-dokter/internal/rawatjalan"
	"erm-dokter/internal/shared"
	"erm-dokter/internal/shared/apperror"
)

type mockRepository struct {
	detailData      *PenilaianMedisRalan
	detailErr       error
	riwayatData     []PenilaianMedisRalan
	riwayatErr      error
	adaResult       bool
	adaErr          error
	simpanErr       error
	updateErr       error
	hapusErr        error
	simpanCalledReq SimpanPenilaianMedisRalanRequest
	updateCalledReq UpdatePenilaianMedisRalanRequest
	hapusCalledNo   string

	detailIGDData      *PenilaianMedisIGD
	detailIGDErr       error
	riwayatIGDData     []PenilaianMedisIGD
	riwayatIGDErr      error
	adaIGDResult       bool
	adaIGDErr          error
	simpanIGDErr       error
	updateIGDErr       error
	hapusIGDErr        error
	simpanIGDCalledReq SimpanPenilaianMedisIGDRequest
	updateIGDCalledReq UpdatePenilaianMedisIGDRequest
	hapusIGDCalledNo   string

	detailRanapData      *PenilaianMedisRanap
	detailRanapErr       error
	riwayatRanapData     []PenilaianMedisRanap
	riwayatRanapErr      error
	adaRanapResult       bool
	adaRanapErr          error
	simpanRanapErr       error
	updateRanapErr       error
	hapusRanapErr        error
	simpanRanapCalledReq SimpanPenilaianMedisRanapRequest
	updateRanapCalledReq UpdatePenilaianMedisRanapRequest
	hapusRanapCalledNo   string

	detailRalanKandunganData      *PenilaianMedisRalanKandungan
	detailRalanKandunganErr       error
	riwayatRalanKandunganData     []PenilaianMedisRalanKandungan
	riwayatRalanKandunganErr      error
	adaRalanKandunganResult       bool
	adaRalanKandunganErr          error
	simpanRalanKandunganErr       error
	updateRalanKandunganErr       error
	hapusRalanKandunganErr        error
	simpanRalanKandunganCalledReq SimpanPenilaianMedisRalanKandunganRequest
	updateRalanKandunganCalledReq UpdatePenilaianMedisRalanKandunganRequest
	hapusRalanKandunganCalledNo   string

	detailRanapKandunganData      *PenilaianMedisRanapKandungan
	detailRanapKandunganErr       error
	riwayatRanapKandunganData     []PenilaianMedisRanapKandungan
	riwayatRanapKandunganErr      error
	adaRanapKandunganResult       bool
	adaRanapKandunganErr          error
	simpanRanapKandunganErr       error
	updateRanapKandunganErr       error
	hapusRanapKandunganErr        error
	simpanRanapKandunganCalledReq SimpanPenilaianMedisRanapKandunganRequest
	updateRanapKandunganCalledReq UpdatePenilaianMedisRanapKandunganRequest
	hapusRanapKandunganCalledNo   string
}

func (m *mockRepository) DetailPenilaianMedisRalan(ctx context.Context, noRawat string) (*PenilaianMedisRalan, error) {
	return m.detailData, m.detailErr
}

func (m *mockRepository) RiwayatPenilaianMedisRalanByNoRM(ctx context.Context, noRM string) ([]PenilaianMedisRalan, error) {
	return m.riwayatData, m.riwayatErr
}

func (m *mockRepository) CekPenilaianMedisRalanAda(ctx context.Context, noRawat string) (bool, error) {
	return m.adaResult, m.adaErr
}

func (m *mockRepository) SimpanPenilaianMedisRalan(ctx context.Context, noRawat, kodeDokter string, req SimpanPenilaianMedisRalanRequest) error {
	m.simpanCalledReq = req
	return m.simpanErr
}

func (m *mockRepository) UpdatePenilaianMedisRalan(ctx context.Context, noRawat string, req UpdatePenilaianMedisRalanRequest) error {
	m.updateCalledReq = req
	return m.updateErr
}

func (m *mockRepository) HapusPenilaianMedisRalan(ctx context.Context, noRawat string) error {
	m.hapusCalledNo = noRawat
	return m.hapusErr
}

func (m *mockRepository) DetailPenilaianMedisIGD(ctx context.Context, noRawat string) (*PenilaianMedisIGD, error) {
	return m.detailIGDData, m.detailIGDErr
}

func (m *mockRepository) RiwayatPenilaianMedisIGDByNoRM(ctx context.Context, noRM string) ([]PenilaianMedisIGD, error) {
	return m.riwayatIGDData, m.riwayatIGDErr
}

func (m *mockRepository) CekPenilaianMedisIGDAda(ctx context.Context, noRawat string) (bool, error) {
	return m.adaIGDResult, m.adaIGDErr
}

func (m *mockRepository) SimpanPenilaianMedisIGD(ctx context.Context, noRawat, kodeDokter string, req SimpanPenilaianMedisIGDRequest) error {
	m.simpanIGDCalledReq = req
	return m.simpanIGDErr
}

func (m *mockRepository) UpdatePenilaianMedisIGD(ctx context.Context, noRawat string, req UpdatePenilaianMedisIGDRequest) error {
	m.updateIGDCalledReq = req
	return m.updateIGDErr
}

func (m *mockRepository) HapusPenilaianMedisIGD(ctx context.Context, noRawat string) error {
	m.hapusIGDCalledNo = noRawat
	return m.hapusIGDErr
}

func (m *mockRepository) DetailPenilaianMedisRanap(ctx context.Context, noRawat string) (*PenilaianMedisRanap, error) {
	return m.detailRanapData, m.detailRanapErr
}

func (m *mockRepository) RiwayatPenilaianMedisRanapByNoRM(ctx context.Context, noRM string) ([]PenilaianMedisRanap, error) {
	return m.riwayatRanapData, m.riwayatRanapErr
}

func (m *mockRepository) CekPenilaianMedisRanapAda(ctx context.Context, noRawat string) (bool, error) {
	return m.adaRanapResult, m.adaRanapErr
}

func (m *mockRepository) SimpanPenilaianMedisRanap(ctx context.Context, noRawat, kodeDokter string, req SimpanPenilaianMedisRanapRequest) error {
	m.simpanRanapCalledReq = req
	return m.simpanRanapErr
}

func (m *mockRepository) UpdatePenilaianMedisRanap(ctx context.Context, noRawat string, req UpdatePenilaianMedisRanapRequest) error {
	m.updateRanapCalledReq = req
	return m.updateRanapErr
}

func (m *mockRepository) HapusPenilaianMedisRanap(ctx context.Context, noRawat string) error {
	m.hapusRanapCalledNo = noRawat
	return m.hapusRanapErr
}

func (m *mockRepository) DetailPenilaianMedisRalanKandungan(ctx context.Context, noRawat string) (*PenilaianMedisRalanKandungan, error) {
	return m.detailRalanKandunganData, m.detailRalanKandunganErr
}

func (m *mockRepository) RiwayatPenilaianMedisRalanKandunganByNoRM(ctx context.Context, noRM string) ([]PenilaianMedisRalanKandungan, error) {
	return m.riwayatRalanKandunganData, m.riwayatRalanKandunganErr
}

func (m *mockRepository) CekPenilaianMedisRalanKandunganAda(ctx context.Context, noRawat string) (bool, error) {
	return m.adaRalanKandunganResult, m.adaRalanKandunganErr
}

func (m *mockRepository) SimpanPenilaianMedisRalanKandungan(ctx context.Context, noRawat, kodeDokter string, req SimpanPenilaianMedisRalanKandunganRequest) error {
	m.simpanRalanKandunganCalledReq = req
	return m.simpanRalanKandunganErr
}

func (m *mockRepository) UpdatePenilaianMedisRalanKandungan(ctx context.Context, noRawat string, req UpdatePenilaianMedisRalanKandunganRequest) error {
	m.updateRalanKandunganCalledReq = req
	return m.updateRalanKandunganErr
}

func (m *mockRepository) HapusPenilaianMedisRalanKandungan(ctx context.Context, noRawat string) error {
	m.hapusRalanKandunganCalledNo = noRawat
	return m.hapusRalanKandunganErr
}

func (m *mockRepository) DetailPenilaianMedisRanapKandungan(ctx context.Context, noRawat string) (*PenilaianMedisRanapKandungan, error) {
	return m.detailRanapKandunganData, m.detailRanapKandunganErr
}

func (m *mockRepository) RiwayatPenilaianMedisRanapKandunganByNoRM(ctx context.Context, noRM string) ([]PenilaianMedisRanapKandungan, error) {
	return m.riwayatRanapKandunganData, m.riwayatRanapKandunganErr
}

func (m *mockRepository) CekPenilaianMedisRanapKandunganAda(ctx context.Context, noRawat string) (bool, error) {
	return m.adaRanapKandunganResult, m.adaRanapKandunganErr
}

func (m *mockRepository) SimpanPenilaianMedisRanapKandungan(ctx context.Context, noRawat, kodeDokter string, req SimpanPenilaianMedisRanapKandunganRequest) error {
	m.simpanRanapKandunganCalledReq = req
	return m.simpanRanapKandunganErr
}

func (m *mockRepository) UpdatePenilaianMedisRanapKandungan(ctx context.Context, noRawat string, req UpdatePenilaianMedisRanapKandunganRequest) error {
	m.updateRanapKandunganCalledReq = req
	return m.updateRanapKandunganErr
}

func (m *mockRepository) HapusPenilaianMedisRanapKandungan(ctx context.Context, noRawat string) error {
	m.hapusRanapKandunganCalledNo = noRawat
	return m.hapusRanapKandunganErr
}

type mockRawatJalanService struct {
	rawatjalan.Service
	tglReg, jamReg       string
	stts                 string
	kodeDokter           string
	exists               bool
	err                  error
	cekAksesFn           func(ctx context.Context, noRawat, kodeDokter string) (bool, bool, error)
	getWaktuAcuanRalanFn func(ctx context.Context, noRawat string, waktuRegistrasi time.Time) (time.Time, string, error)
}

func (m *mockRawatJalanService) CekAksesKunjungan(ctx context.Context, noRawat, kodeDokter string) (bool, bool, error) {
	if m.cekAksesFn != nil {
		return m.cekAksesFn(ctx, noRawat, kodeDokter)
	}
	return true, true, nil
}

func (m *mockRawatJalanService) DaftarAntreanDokter(ctx context.Context, kodeDokter string, filter rawatjalan.FilterAntreanDokter) ([]rawatjalan.KunjunganRawatJalan, shared.PaginationMeta, error) {
	return nil, shared.PaginationMeta{}, nil
}
func (m *mockRawatJalanService) DetailKunjungan(ctx context.Context, noRawat string, kodeDokter string) (*rawatjalan.KunjunganRawatJalan, error) {
	return nil, nil
}
func (m *mockRawatJalanService) RiwayatKunjunganPasien(ctx context.Context, noRM string) ([]rawatjalan.KunjunganRawatJalan, error) {
	return nil, nil
}
func (m *mockRawatJalanService) GetWaktuRegistrasi(ctx context.Context, noRawat string) (string, string, bool, error) {
	return m.tglReg, m.jamReg, m.exists, m.err
}
func (m *mockRawatJalanService) GetWaktuAcuanRalan(ctx context.Context, noRawat string, waktuRegistrasi time.Time) (time.Time, string, error) {
	if m.getWaktuAcuanRalanFn != nil {
		return m.getWaktuAcuanRalanFn(ctx, noRawat, waktuRegistrasi)
	}
	return waktuRegistrasi, "registrasi", nil
}
func (m *mockRawatJalanService) GetInfoRegistrasi(ctx context.Context, noRawat string) (*rawatjalan.InfoRegistrasiPasien, error) {
	if m.err != nil {
		return nil, m.err
	}
	if !m.exists {
		return nil, nil
	}
	stts := m.stts
	if stts == "" {
		stts = "Belum"
	}
	return &rawatjalan.InfoRegistrasiPasien{
		TanggalRegistrasi: m.tglReg,
		JamRegistrasi:     m.jamReg,
		KodeDokter:        m.kodeDokter,
		StatusPemeriksaan: stts,
	}, nil
}
func (m *mockRawatJalanService) DaftarStatusPemeriksaan(ctx context.Context) []rawatjalan.OpsiReferensi {
	return nil
}
func (m *mockRawatJalanService) DaftarStatusLanjut(ctx context.Context) []rawatjalan.OpsiReferensi {
	return nil
}
func (m *mockRawatJalanService) DaftarStatusBayar(ctx context.Context) []rawatjalan.OpsiReferensi {
	return nil
}
func (m *mockRawatJalanService) DaftarJenisAntrean(ctx context.Context) []rawatjalan.OpsiReferensi {
	return nil
}

type mockRawatInapService struct {
	rawatinap.Service
	cekStatusKamarInapFunc     func(ctx context.Context, noRawat string) (bool, bool, error)
	cekAksesKunjunganRanapFunc func(ctx context.Context, noRawat, kodeDokter string) (bool, error)
	getWaktuKeluarTerakhirFunc func(ctx context.Context, noRawat string) (string, string, error)
}

func (m *mockRawatInapService) CekStatusKamarInap(ctx context.Context, noRawat string) (bool, bool, error) {
	if m.cekStatusKamarInapFunc != nil {
		return m.cekStatusKamarInapFunc(ctx, noRawat)
	}
	return false, false, nil
}

func (m *mockRawatInapService) CekAksesKunjunganRanap(ctx context.Context, noRawat, kodeDokter string) (bool, error) {
	if m.cekAksesKunjunganRanapFunc != nil {
		return m.cekAksesKunjunganRanapFunc(ctx, noRawat, kodeDokter)
	}
	return true, nil
}

func (m *mockRawatInapService) GetWaktuKeluarTerakhir(ctx context.Context, noRawat string) (string, string, error) {
	if m.getWaktuKeluarTerakhirFunc != nil {
		return m.getWaktuKeluarTerakhirFunc(ctx, noRawat)
	}
	return "", "", nil
}

func TestService_Referensi(t *testing.T) {
	log := logger.New()
	svc := NewService(&mockRepository{}, &mockRawatJalanService{}, &mockRawatInapService{}, 48, log)
	ref := svc.Referensi(context.Background())

	if len(ref.Anamnesis) == 0 || len(ref.Keadaan) == 0 || len(ref.Kesadaran) == 0 || len(ref.StatusFisik) == 0 || len(ref.Kontraksi) == 0 {
		t.Errorf("expected all reference options to be non-empty, got: %+v", ref)
	}
}

func TestService_DetailPenilaianMedisRalan_Success(t *testing.T) {
	log := logger.New()
	repo := &mockRepository{
		detailData: &PenilaianMedisRalan{
			NoRawat:    "2026/04/22/000001",
			KodeDokter: "DR001",
			NamaDokter: "dr. Budi",
			DataPenilaianMedisRalan: DataPenilaianMedisRalan{
				KeluhanUtama: "Batuk",
			},
		},
	}
	svc := NewService(repo, &mockRawatJalanService{}, &mockRawatInapService{}, 48, log)

	result, err := svc.DetailPenilaianMedisRalan(context.Background(), "2026/04/22/000001")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.NoRawat != "2026/04/22/000001" {
		t.Errorf("expected no_rawat 2026/04/22/000001, got %s", result.NoRawat)
	}
}

func TestService_DetailPenilaianMedisRalan_NotFound(t *testing.T) {
	log := logger.New()
	repo := &mockRepository{
		detailErr: sql.ErrNoRows,
	}
	svc := NewService(repo, &mockRawatJalanService{}, &mockRawatInapService{}, 48, log)

	_, err := svc.DetailPenilaianMedisRalan(context.Background(), "2026/04/22/999999")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	var notFound *apperror.NotFoundError
	if !errors.As(err, &notFound) {
		t.Fatalf("expected NotFoundError, got %v", err)
	}
}

func TestService_RiwayatPenilaianMedisRalanByNoRM_Success(t *testing.T) {
	log := logger.New()
	repo := &mockRepository{
		riwayatData: []PenilaianMedisRalan{
			{
				NoRawat: "2026/04/22/000001",
			},
			{
				NoRawat: "2026/04/21/000002",
			},
		},
	}
	svc := NewService(repo, &mockRawatJalanService{}, &mockRawatInapService{}, 48, log)

	list, err := svc.RiwayatPenilaianMedisRalanByNoRM(context.Background(), "123456")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("expected 2 items, got %d", len(list))
	}
}

func TestService_SimpanPenilaianMedisRalan_Expired48Hours(t *testing.T) {
	log := logger.New()
	repo := &mockRepository{}
	rjSvc := &mockRawatJalanService{tglReg: "2020-01-01", jamReg: "10:00:00", exists: true}
	svc := NewService(repo, rjSvc, &mockRawatInapService{}, 48, log)

	req := SimpanPenilaianMedisRalanRequest{
		NoRawat: "2026/04/22/000001",
		DataPenilaianMedisRalan: DataPenilaianMedisRalan{
			TanggalPenilaian: "2026-04-22 09:30:00",
			KeluhanUtama:     "Demam",
			Diagnosis:        "Febris",
			TataLaksana:      "Paracetamol",
		},
	}

	_, err := svc.SimpanPenilaianMedisRalan(context.Background(), "DR001", "2026/04/22/000001", req)
	if err == nil {
		t.Fatal("expected 48-hour expiration error, got nil")
	}
	var forbErr *apperror.ForbiddenError
	if !errors.As(err, &forbErr) {
		t.Fatalf("expected ForbiddenError, got %v", err)
	}
}

func TestService_SimpanPenilaianMedisRalan_EarlierThanRegistration(t *testing.T) {
	log := logger.New()
	today := time.Now().Format("2006-01-02")
	repo := &mockRepository{}
	rjSvc := &mockRawatJalanService{tglReg: today, jamReg: "10:00:00", exists: true}
	svc := NewService(repo, rjSvc, &mockRawatInapService{}, 48, log)

	req := SimpanPenilaianMedisRalanRequest{
		NoRawat: "2026/04/22/000001",
		DataPenilaianMedisRalan: DataPenilaianMedisRalan{
			TanggalPenilaian: today + " 08:00:00",
			KeluhanUtama:     "Demam",
			Diagnosis:        "Febris",
			TataLaksana:      "Paracetamol",
		},
	}

	_, err := svc.SimpanPenilaianMedisRalan(context.Background(), "DR001", "2026/04/22/000001", req)
	if err == nil {
		t.Fatal("expected validation error when waktu penilaian is before waktu_registrasi")
	}
	var valErr *apperror.ValidationError
	if !errors.As(err, &valErr) {
		t.Fatalf("expected ValidationError, got %v", err)
	}
	if valErr.Fields["tanggal_penilaian"] == "" {
		t.Errorf("expected error on tanggal_penilaian, got: %+v", valErr)
	}
}

func TestService_SimpanPenilaianMedisRalan_Success(t *testing.T) {
	log := logger.New()
	today := time.Now().Format("2006-01-02")
	repo := &mockRepository{
		adaResult: false,
		detailData: &PenilaianMedisRalan{
			NoRawat:    "2026/04/22/000001",
			KodeDokter: "DR001",
		},
	}
	rjSvc := &mockRawatJalanService{tglReg: today, jamReg: "08:00:00", exists: true}
	svc := NewService(repo, rjSvc, &mockRawatInapService{}, 48, log)

	req := SimpanPenilaianMedisRalanRequest{
		NoRawat: "2026/04/22/000001",
		DataPenilaianMedisRalan: DataPenilaianMedisRalan{
			TanggalPenilaian: today + " 09:00:00",
			KeluhanUtama:     "Demam",
			Diagnosis:        "Febris",
			TataLaksana:      "Paracetamol",
		},
	}

	result, err := svc.SimpanPenilaianMedisRalan(context.Background(), "DR001", "2026/04/22/000001", req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.NoRawat != "2026/04/22/000001" {
		t.Errorf("expected no_rawat 2026/04/22/000001, got %s", result.NoRawat)
	}
}

func TestService_SimpanPenilaianMedisRalan_Duplicate(t *testing.T) {
	log := logger.New()
	today := time.Now().Format("2006-01-02")
	repo := &mockRepository{
		adaResult: true,
	}
	rjSvc := &mockRawatJalanService{tglReg: today, jamReg: "08:00:00", exists: true}
	svc := NewService(repo, rjSvc, &mockRawatInapService{}, 48, log)

	req := SimpanPenilaianMedisRalanRequest{
		NoRawat: "2026/04/22/000001",
		DataPenilaianMedisRalan: DataPenilaianMedisRalan{
			TanggalPenilaian: today + " 09:00:00",
			KeluhanUtama:     "Demam",
			Diagnosis:        "Febris",
			TataLaksana:      "Paracetamol",
		},
	}

	_, err := svc.SimpanPenilaianMedisRalan(context.Background(), "DR001", "2026/04/22/000001", req)
	if err == nil {
		t.Fatal("expected duplicate error, got nil")
	}
	var busErr *apperror.BusinessError
	if !errors.As(err, &busErr) {
		t.Fatalf("expected BusinessError, got %v", err)
	}
}

func TestService_UpdatePenilaianMedisRalan_Forbidden(t *testing.T) {
	log := logger.New()
	today := time.Now().Format("2006-01-02")
	repo := &mockRepository{
		detailData: &PenilaianMedisRalan{
			NoRawat:    "2026/04/22/000001",
			KodeDokter: "DR001",
			NamaDokter: "dr. Budi",
		},
	}
	rjSvc := &mockRawatJalanService{tglReg: today, jamReg: "08:00:00", exists: true}
	svc := NewService(repo, rjSvc, &mockRawatInapService{}, 48, log)

	req := UpdatePenilaianMedisRalanRequest{
		DataPenilaianMedisRalan: DataPenilaianMedisRalan{
			TanggalPenilaian: today + " 09:00:00",
			KeluhanUtama:     "Demam berkurang",
			Diagnosis:        "Febris H2",
			TataLaksana:      "Lanjut Paracetamol",
		},
	}

	_, err := svc.UpdatePenilaianMedisRalan(context.Background(), "DR002", "2026/04/22/000001", req)
	if err == nil {
		t.Fatal("expected forbidden error, got nil")
	}
	var forbErr *apperror.ForbiddenError
	if !errors.As(err, &forbErr) {
		t.Fatalf("expected ForbiddenError, got %v", err)
	}
}

func TestService_UpdatePenilaianMedisRalan_Success(t *testing.T) {
	log := logger.New()
	today := time.Now().Format("2006-01-02")
	repo := &mockRepository{
		detailData: &PenilaianMedisRalan{
			NoRawat:    "2026/04/22/000001",
			KodeDokter: "DR001",
			NamaDokter: "dr. Budi",
		},
	}
	rjSvc := &mockRawatJalanService{tglReg: today, jamReg: "08:00:00", exists: true}
	svc := NewService(repo, rjSvc, &mockRawatInapService{}, 48, log)

	req := UpdatePenilaianMedisRalanRequest{
		DataPenilaianMedisRalan: DataPenilaianMedisRalan{
			TanggalPenilaian: today + " 09:00:00",
			KeluhanUtama:     "Demam berkurang",
			Diagnosis:        "Febris H2",
			TataLaksana:      "Lanjut Paracetamol",
		},
	}

	result, err := svc.UpdatePenilaianMedisRalan(context.Background(), "DR001", "2026/04/22/000001", req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.NoRawat != "2026/04/22/000001" {
		t.Errorf("expected no_rawat 2026/04/22/000001, got %s", result.NoRawat)
	}
}

func TestService_HapusPenilaianMedisRalan_Success(t *testing.T) {
	log := logger.New()
	today := time.Now().Format("2006-01-02")
	repo := &mockRepository{
		detailData: &PenilaianMedisRalan{
			NoRawat:    "2026/04/22/000001",
			KodeDokter: "DR001",
			NamaDokter: "dr. Budi",
		},
	}
	rjSvc := &mockRawatJalanService{tglReg: today, jamReg: "08:00:00", exists: true}
	svc := NewService(repo, rjSvc, &mockRawatInapService{}, 48, log)

	err := svc.HapusPenilaianMedisRalan(context.Background(), "DR001", "2026/04/22/000001")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.hapusCalledNo != "2026/04/22/000001" {
		t.Errorf("expected hapusCalledNo to be 2026/04/22/000001, got %s", repo.hapusCalledNo)
	}
}

func TestService_HapusPenilaianMedisRalan_Forbidden(t *testing.T) {
	log := logger.New()
	today := time.Now().Format("2006-01-02")
	repo := &mockRepository{
		detailData: &PenilaianMedisRalan{
			NoRawat:    "2026/04/22/000001",
			KodeDokter: "DR001",
			NamaDokter: "dr. Budi",
		},
	}
	rjSvc := &mockRawatJalanService{tglReg: today, jamReg: "08:00:00", exists: true}
	svc := NewService(repo, rjSvc, &mockRawatInapService{}, 48, log)

	err := svc.HapusPenilaianMedisRalan(context.Background(), "DR002", "2026/04/22/000001")
	if err == nil {
		t.Fatal("expected forbidden error, got nil")
	}
	var forbErr *apperror.ForbiddenError
	if !errors.As(err, &forbErr) {
		t.Fatalf("expected ForbiddenError, got %v", err)
	}
}

func TestService_DetailPenilaianMedisIGD_Success(t *testing.T) {
	log := logger.New()
	repo := &mockRepository{
		detailIGDData: &PenilaianMedisIGD{
			NoRawat:    "2026/04/22/000002",
			KodeDokter: "DR001",
			NamaDokter: "dr. Budi",
			DataPenilaianMedisIGD: DataPenilaianMedisIGD{
				KeluhanUtama: "Sesak Napas Akut",
				EKG:          "Sinus Takikardia",
			},
		},
	}
	svc := NewService(repo, &mockRawatJalanService{}, &mockRawatInapService{}, 48, log)

	result, err := svc.DetailPenilaianMedisIGD(context.Background(), "2026/04/22/000002")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.NoRawat != "2026/04/22/000002" {
		t.Errorf("expected no_rawat 2026/04/22/000002, got %s", result.NoRawat)
	}
}

func TestService_DetailPenilaianMedisIGD_NotFound(t *testing.T) {
	log := logger.New()
	repo := &mockRepository{
		detailIGDErr: sql.ErrNoRows,
	}
	svc := NewService(repo, &mockRawatJalanService{}, &mockRawatInapService{}, 48, log)

	_, err := svc.DetailPenilaianMedisIGD(context.Background(), "2026/04/22/999999")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	var notFound *apperror.NotFoundError
	if !errors.As(err, &notFound) {
		t.Fatalf("expected NotFoundError, got %v", err)
	}
}

func TestService_RiwayatPenilaianMedisIGDByNoRM_Success(t *testing.T) {
	log := logger.New()
	repo := &mockRepository{
		riwayatIGDData: []PenilaianMedisIGD{
			{NoRawat: "2026/04/22/000002"},
		},
	}
	svc := NewService(repo, &mockRawatJalanService{}, &mockRawatInapService{}, 48, log)

	list, err := svc.RiwayatPenilaianMedisIGDByNoRM(context.Background(), "654321")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 item, got %d", len(list))
	}
}

func TestService_SimpanPenilaianMedisIGD_Success(t *testing.T) {
	log := logger.New()
	today := time.Now().Format("2006-01-02")
	repo := &mockRepository{
		adaIGDResult: false,
		detailIGDData: &PenilaianMedisIGD{
			NoRawat:    "2026/04/22/000002",
			KodeDokter: "DR001",
		},
	}
	rjSvc := &mockRawatJalanService{tglReg: today, jamReg: "08:00:00", exists: true}
	svc := NewService(repo, rjSvc, &mockRawatInapService{}, 48, log)

	req := SimpanPenilaianMedisIGDRequest{
		NoRawat: "2026/04/22/000002",
		DataPenilaianMedisIGD: DataPenilaianMedisIGD{
			TanggalPenilaian: today + " 09:00:00",
			KeluhanUtama:     "Nyeri dada hebat",
			Diagnosis:        "STEMI",
			TataLaksana:      "Oksigen + Aspilet",
			EKG:              "ST Elevasi V1-V4",
		},
	}

	result, err := svc.SimpanPenilaianMedisIGD(context.Background(), "DR001", "2026/04/22/000002", req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.NoRawat != "2026/04/22/000002" {
		t.Errorf("expected no_rawat 2026/04/22/000002, got %s", result.NoRawat)
	}
}

func TestService_SimpanPenilaianMedisIGD_Duplicate(t *testing.T) {
	log := logger.New()
	today := time.Now().Format("2006-01-02")
	repo := &mockRepository{
		adaIGDResult: true,
	}
	rjSvc := &mockRawatJalanService{tglReg: today, jamReg: "08:00:00", exists: true}
	svc := NewService(repo, rjSvc, &mockRawatInapService{}, 48, log)

	req := SimpanPenilaianMedisIGDRequest{
		NoRawat: "2026/04/22/000002",
		DataPenilaianMedisIGD: DataPenilaianMedisIGD{
			TanggalPenilaian: today + " 09:00:00",
			KeluhanUtama:     "Nyeri dada hebat",
			Diagnosis:        "STEMI",
			TataLaksana:      "Oksigen",
		},
	}

	_, err := svc.SimpanPenilaianMedisIGD(context.Background(), "DR001", "2026/04/22/000002", req)
	if err == nil {
		t.Fatal("expected duplicate error for IGD, got nil")
	}
	var busErr *apperror.BusinessError
	if !errors.As(err, &busErr) {
		t.Fatalf("expected BusinessError, got %v", err)
	}
}

func TestService_UpdatePenilaianMedisIGD_Forbidden(t *testing.T) {
	log := logger.New()
	today := time.Now().Format("2006-01-02")
	repo := &mockRepository{
		detailIGDData: &PenilaianMedisIGD{
			NoRawat:    "2026/04/22/000002",
			KodeDokter: "DR001",
			NamaDokter: "dr. Budi",
		},
	}
	rjSvc := &mockRawatJalanService{tglReg: today, jamReg: "08:00:00", exists: true}
	svc := NewService(repo, rjSvc, &mockRawatInapService{}, 48, log)

	req := UpdatePenilaianMedisIGDRequest{
		DataPenilaianMedisIGD: DataPenilaianMedisIGD{
			TanggalPenilaian: today + " 09:00:00",
			KeluhanUtama:     "Nyeri dada membaik",
			Diagnosis:        "STEMI Post PCI",
			TataLaksana:      "Lanjut terapi",
		},
	}

	_, err := svc.UpdatePenilaianMedisIGD(context.Background(), "DR002", "2026/04/22/000002", req)
	if err == nil {
		t.Fatal("expected forbidden error for IGD, got nil")
	}
	var forbErr *apperror.ForbiddenError
	if !errors.As(err, &forbErr) {
		t.Fatalf("expected ForbiddenError, got %v", err)
	}
}

func TestService_UpdatePenilaianMedisIGD_Success(t *testing.T) {
	log := logger.New()
	today := time.Now().Format("2006-01-02")
	repo := &mockRepository{
		detailIGDData: &PenilaianMedisIGD{
			NoRawat:    "2026/04/22/000002",
			KodeDokter: "DR001",
			NamaDokter: "dr. Budi",
		},
	}
	rjSvc := &mockRawatJalanService{tglReg: today, jamReg: "08:00:00", exists: true}
	svc := NewService(repo, rjSvc, &mockRawatInapService{}, 48, log)

	req := UpdatePenilaianMedisIGDRequest{
		DataPenilaianMedisIGD: DataPenilaianMedisIGD{
			TanggalPenilaian: today + " 09:00:00",
			KeluhanUtama:     "Nyeri dada membaik",
			Diagnosis:        "STEMI Post PCI",
			TataLaksana:      "Lanjut terapi",
		},
	}

	result, err := svc.UpdatePenilaianMedisIGD(context.Background(), "DR001", "2026/04/22/000002", req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.NoRawat != "2026/04/22/000002" {
		t.Errorf("expected no_rawat 2026/04/22/000002, got %s", result.NoRawat)
	}
}

func TestService_HapusPenilaianMedisIGD_Success(t *testing.T) {
	log := logger.New()
	today := time.Now().Format("2006-01-02")
	repo := &mockRepository{
		detailIGDData: &PenilaianMedisIGD{
			NoRawat:    "2026/04/22/000002",
			KodeDokter: "DR001",
			NamaDokter: "dr. Budi",
		},
	}
	rjSvc := &mockRawatJalanService{tglReg: today, jamReg: "08:00:00", exists: true}
	svc := NewService(repo, rjSvc, &mockRawatInapService{}, 48, log)

	err := svc.HapusPenilaianMedisIGD(context.Background(), "DR001", "2026/04/22/000002")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.hapusIGDCalledNo != "2026/04/22/000002" {
		t.Errorf("expected hapusIGDCalledNo to be 2026/04/22/000002, got %s", repo.hapusIGDCalledNo)
	}
}

func TestService_HapusPenilaianMedisIGD_Forbidden(t *testing.T) {
	log := logger.New()
	today := time.Now().Format("2006-01-02")
	repo := &mockRepository{
		detailIGDData: &PenilaianMedisIGD{
			NoRawat:    "2026/04/22/000002",
			KodeDokter: "DR001",
			NamaDokter: "dr. Budi",
		},
	}
	rjSvc := &mockRawatJalanService{tglReg: today, jamReg: "08:00:00", exists: true}
	svc := NewService(repo, rjSvc, &mockRawatInapService{}, 48, log)

	err := svc.HapusPenilaianMedisIGD(context.Background(), "DR002", "2026/04/22/000002")
	if err == nil {
		t.Fatal("expected forbidden error for IGD, got nil")
	}
	var forbErr *apperror.ForbiddenError
	if !errors.As(err, &forbErr) {
		t.Fatalf("expected ForbiddenError, got %v", err)
	}
}

func TestService_SimpanPenilaianMedisRalan_RanapCheckout_Ditolak(t *testing.T) {
	log := logger.New()
	today := time.Now().Format("2006-01-02")
	repo := &mockRepository{}
	rjSvc := &mockRawatJalanService{tglReg: today, jamReg: "08:00:00", exists: true}
	mockRI := &mockRawatInapService{
		cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
			return false, true, nil
		},
	}
	svc := NewService(repo, rjSvc, mockRI, 48, log)

	req := SimpanPenilaianMedisRalanRequest{
		NoRawat: "2026/04/22/000001",
		DataPenilaianMedisRalan: DataPenilaianMedisRalan{
			TanggalPenilaian: today + " 09:00:00",
			KeluhanUtama:     "Demam",
			Diagnosis:        "Febris",
			TataLaksana:      "Paracetamol",
		},
	}

	_, err := svc.SimpanPenilaianMedisRalan(context.Background(), "DR001", "2026/04/22/000001", req)
	if err == nil {
		t.Fatal("expected BusinessError when patient checked out of rawat inap, got nil")
	}
	var busErr *apperror.BusinessError
	if !errors.As(err, &busErr) {
		t.Fatalf("expected BusinessError, got %v", err)
	}
	if busErr.Message != "Pasien sudah keluar dari kamar inap" {
		t.Errorf("unexpected error message: %s", busErr.Message)
	}
}

func TestService_SimpanPenilaianMedisRalan_RanapAktif_Diizinkan(t *testing.T) {
	log := logger.New()

	repo := &mockRepository{
		adaResult: false,
		detailData: &PenilaianMedisRalan{
			NoRawat:    "2026/04/22/000001",
			KodeDokter: "DR001",
		},
	}
	rjSvc := &mockRawatJalanService{tglReg: "2026-04-15", jamReg: "08:00:00", exists: true}
	mockRI := &mockRawatInapService{
		cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
			return true, true, nil
		},
	}
	svc := NewService(repo, rjSvc, mockRI, 48, log)

	req := SimpanPenilaianMedisRalanRequest{
		NoRawat: "2026/04/22/000001",
		DataPenilaianMedisRalan: DataPenilaianMedisRalan{
			TanggalPenilaian: "2026-04-16 09:00:00",
			KeluhanUtama:     "Demam",
			Diagnosis:        "Febris",
			TataLaksana:      "Paracetamol",
		},
	}

	res, err := svc.SimpanPenilaianMedisRalan(context.Background(), "DR001", "2026/04/22/000001", req)
	if err != nil {
		t.Fatalf("expected success for active ranap patient, got %v", err)
	}
	if res == nil {
		t.Fatal("expected non-nil result")
	}
}

func TestService_UpdatePenilaianMedisRalan_RanapCheckout_Ditolak(t *testing.T) {
	log := logger.New()
	today := time.Now().Format("2006-01-02")
	repo := &mockRepository{
		detailData: &PenilaianMedisRalan{
			NoRawat:    "2026/04/22/000001",
			KodeDokter: "DR001",
			NamaDokter: "dr. Budi",
		},
	}
	rjSvc := &mockRawatJalanService{tglReg: today, jamReg: "08:00:00", exists: true}
	mockRI := &mockRawatInapService{
		cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
			return false, true, nil
		},
	}
	svc := NewService(repo, rjSvc, mockRI, 48, log)

	req := UpdatePenilaianMedisRalanRequest{
		DataPenilaianMedisRalan: DataPenilaianMedisRalan{
			TanggalPenilaian: today + " 09:00:00",
			KeluhanUtama:     "Demam berkurang",
			Diagnosis:        "Febris H2",
			TataLaksana:      "Lanjut Paracetamol",
		},
	}

	_, err := svc.UpdatePenilaianMedisRalan(context.Background(), "DR001", "2026/04/22/000001", req)
	if err == nil {
		t.Fatal("expected BusinessError when updating checkout patient, got nil")
	}
	var busErr *apperror.BusinessError
	if !errors.As(err, &busErr) {
		t.Fatalf("expected BusinessError, got %v", err)
	}
}

func TestService_HapusPenilaianMedisRalan_RanapCheckout_Ditolak(t *testing.T) {
	log := logger.New()
	today := time.Now().Format("2006-01-02")
	repo := &mockRepository{
		detailData: &PenilaianMedisRalan{
			NoRawat:    "2026/04/22/000001",
			KodeDokter: "DR001",
			NamaDokter: "dr. Budi",
		},
	}
	rjSvc := &mockRawatJalanService{tglReg: today, jamReg: "08:00:00", exists: true}
	mockRI := &mockRawatInapService{
		cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
			return false, true, nil
		},
	}
	svc := NewService(repo, rjSvc, mockRI, 48, log)

	err := svc.HapusPenilaianMedisRalan(context.Background(), "DR001", "2026/04/22/000001")
	if err == nil {
		t.Fatal("expected BusinessError when deleting checkout patient, got nil")
	}
	var busErr *apperror.BusinessError
	if !errors.As(err, &busErr) {
		t.Fatalf("expected BusinessError, got %v", err)
	}
}

func TestService_SimpanPenilaianMedisIGD_RanapCheckout_Ditolak(t *testing.T) {
	log := logger.New()
	today := time.Now().Format("2006-01-02")
	repo := &mockRepository{}
	rjSvc := &mockRawatJalanService{tglReg: today, jamReg: "08:00:00", exists: true}
	mockRI := &mockRawatInapService{
		cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
			return false, true, nil
		},
	}
	svc := NewService(repo, rjSvc, mockRI, 48, log)

	req := SimpanPenilaianMedisIGDRequest{
		NoRawat: "2026/04/22/000002",
		DataPenilaianMedisIGD: DataPenilaianMedisIGD{
			TanggalPenilaian: today + " 09:00:00",
			KeluhanUtama:     "Nyeri dada hebat",
			Diagnosis:        "STEMI",
			TataLaksana:      "Oksigen + Aspilet",
			EKG:              "ST Elevasi V1-V4",
		},
	}

	_, err := svc.SimpanPenilaianMedisIGD(context.Background(), "DR001", "2026/04/22/000002", req)
	if err == nil {
		t.Fatal("expected BusinessError when saving checked out patient IGD assessment, got nil")
	}
	var busErr *apperror.BusinessError
	if !errors.As(err, &busErr) {
		t.Fatalf("expected BusinessError, got %v", err)
	}
}

func TestService_SimpanPenilaianMedisIGD_RanapAktif_Diizinkan(t *testing.T) {
	log := logger.New()
	repo := &mockRepository{
		adaIGDResult: false,
		detailIGDData: &PenilaianMedisIGD{
			NoRawat:    "2026/04/22/000002",
			KodeDokter: "DR001",
		},
	}
	rjSvc := &mockRawatJalanService{tglReg: "2026-04-15", jamReg: "08:00:00", exists: true}
	mockRI := &mockRawatInapService{
		cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
			return true, true, nil
		},
	}
	svc := NewService(repo, rjSvc, mockRI, 48, log)

	req := SimpanPenilaianMedisIGDRequest{
		NoRawat: "2026/04/22/000002",
		DataPenilaianMedisIGD: DataPenilaianMedisIGD{
			TanggalPenilaian: "2026-04-16 09:00:00",
			KeluhanUtama:     "Nyeri dada hebat",
			Diagnosis:        "STEMI",
			TataLaksana:      "Oksigen + Aspilet",
			EKG:              "ST Elevasi V1-V4",
		},
	}

	res, err := svc.SimpanPenilaianMedisIGD(context.Background(), "DR001", "2026/04/22/000002", req)
	if err != nil {
		t.Fatalf("expected success for active ranap patient IGD assessment, got %v", err)
	}
	if res == nil {
		t.Fatal("expected non-nil result")
	}
}

func TestService_UpdatePenilaianMedisIGD_RanapCheckout_Ditolak(t *testing.T) {
	log := logger.New()
	today := time.Now().Format("2006-01-02")
	repo := &mockRepository{
		detailIGDData: &PenilaianMedisIGD{
			NoRawat:    "2026/04/22/000002",
			KodeDokter: "DR001",
			NamaDokter: "dr. Budi",
		},
	}
	rjSvc := &mockRawatJalanService{tglReg: today, jamReg: "08:00:00", exists: true}
	mockRI := &mockRawatInapService{
		cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
			return false, true, nil
		},
	}
	svc := NewService(repo, rjSvc, mockRI, 48, log)

	req := UpdatePenilaianMedisIGDRequest{
		DataPenilaianMedisIGD: DataPenilaianMedisIGD{
			TanggalPenilaian: today + " 09:00:00",
			KeluhanUtama:     "Nyeri dada membaik",
			Diagnosis:        "STEMI Post PCI",
			TataLaksana:      "Lanjut terapi",
		},
	}

	_, err := svc.UpdatePenilaianMedisIGD(context.Background(), "DR001", "2026/04/22/000002", req)
	if err == nil {
		t.Fatal("expected BusinessError when updating checkout patient IGD assessment, got nil")
	}
	var busErr *apperror.BusinessError
	if !errors.As(err, &busErr) {
		t.Fatalf("expected BusinessError, got %v", err)
	}
}

func TestService_HapusPenilaianMedisIGD_RanapCheckout_Ditolak(t *testing.T) {
	log := logger.New()
	today := time.Now().Format("2006-01-02")
	repo := &mockRepository{
		detailIGDData: &PenilaianMedisIGD{
			NoRawat:    "2026/04/22/000002",
			KodeDokter: "DR001",
			NamaDokter: "dr. Budi",
		},
	}
	rjSvc := &mockRawatJalanService{tglReg: today, jamReg: "08:00:00", exists: true}
	mockRI := &mockRawatInapService{
		cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
			return false, true, nil
		},
	}
	svc := NewService(repo, rjSvc, mockRI, 48, log)

	err := svc.HapusPenilaianMedisIGD(context.Background(), "DR001", "2026/04/22/000002")
	if err == nil {
		t.Fatal("expected BusinessError when deleting checkout patient IGD assessment, got nil")
	}
	var busErr *apperror.BusinessError
	if !errors.As(err, &busErr) {
		t.Fatalf("expected BusinessError, got %v", err)
	}
}

func TestService_DetailPenilaianMedisRanap_Success(t *testing.T) {
	log := logger.New()
	expected := &PenilaianMedisRanap{
		NoRawat:    "2026/04/22/000003",
		KodeDokter: "DR001",
		NamaDokter: "dr. Budi",
		DataPenilaianMedisRanap: DataPenilaianMedisRanap{
			KeluhanUtama: "Sesak nafas dan batuk",
			Diagnosis:    "Pneumonia",
			TataLaksana:  "O2 nasal canul 3 lpm",
		},
	}
	repo := &mockRepository{detailRanapData: expected}
	rjSvc := &mockRawatJalanService{tglReg: "2026-04-22", jamReg: "08:00:00", exists: true}
	mockRI := &mockRawatInapService{}
	svc := NewService(repo, rjSvc, mockRI, 48, log)

	res, err := svc.DetailPenilaianMedisRanap(context.Background(), "2026/04/22/000003")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.NoRawat != expected.NoRawat || res.Diagnosis != expected.Diagnosis {
		t.Errorf("expected %+v, got %+v", expected, res)
	}
}

func TestService_DetailPenilaianMedisRanap_NotFound(t *testing.T) {
	log := logger.New()
	repo := &mockRepository{detailRanapErr: sql.ErrNoRows}
	rjSvc := &mockRawatJalanService{}
	mockRI := &mockRawatInapService{}
	svc := NewService(repo, rjSvc, mockRI, 48, log)

	_, err := svc.DetailPenilaianMedisRanap(context.Background(), "2026/04/22/000099")
	if err == nil {
		t.Fatal("expected NotFoundError, got nil")
	}
	var notFound *apperror.NotFoundError
	if !errors.As(err, &notFound) {
		t.Fatalf("expected NotFoundError, got %v", err)
	}
}

func TestService_RiwayatPenilaianMedisRanapByNoRM_Success(t *testing.T) {
	log := logger.New()
	expectedList := []PenilaianMedisRanap{
		{
			NoRawat:    "2026/04/22/000003",
			KodeDokter: "DR001",
			NamaDokter: "dr. Budi",
		},
	}
	repo := &mockRepository{riwayatRanapData: expectedList}
	rjSvc := &mockRawatJalanService{}
	mockRI := &mockRawatInapService{}
	svc := NewService(repo, rjSvc, mockRI, 48, log)

	list, err := svc.RiwayatPenilaianMedisRanapByNoRM(context.Background(), "123456")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 item, got %d", len(list))
	}
}

func TestService_SimpanPenilaianMedisRanap_Success(t *testing.T) {
	log := logger.New()
	today := time.Now().Format("2006-01-02")
	expected := &PenilaianMedisRanap{
		NoRawat:    "2026/04/22/000003",
		KodeDokter: "DR001",
		NamaDokter: "dr. Budi",
		DataPenilaianMedisRanap: DataPenilaianMedisRanap{
			TanggalPenilaian: fmt.Sprintf("%s 09:00:00", today),
			KeluhanUtama:     "Nyeri dada hebat",
			Diagnosis:        "STEMI",
			TataLaksana:      "ISDN sublingual, rujuk ICCU",
		},
	}
	repo := &mockRepository{
		adaRanapResult:  false,
		detailRanapData: expected,
	}
	rjSvc := &mockRawatJalanService{tglReg: today, jamReg: "08:00:00", exists: true}
	mockRI := &mockRawatInapService{
		cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
			return true, true, nil
		},
	}
	svc := NewService(repo, rjSvc, mockRI, 48, log)

	req := SimpanPenilaianMedisRanapRequest{
		NoRawat: "2026/04/22/000003",
		DataPenilaianMedisRanap: DataPenilaianMedisRanap{
			TanggalPenilaian: fmt.Sprintf("%s 09:00:00", today),
			KeluhanUtama:     "Nyeri dada hebat",
			Diagnosis:        "STEMI",
			TataLaksana:      "ISDN sublingual, rujuk ICCU",
		},
	}

	res, err := svc.SimpanPenilaianMedisRanap(context.Background(), "DR001", "2026/04/22/000003", req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.NoRawat != "2026/04/22/000003" {
		t.Errorf("expected no_rawat 2026/04/22/000003, got %s", res.NoRawat)
	}
}

func TestService_SimpanPenilaianMedisRanap_BelumTerdaftarKamarInap(t *testing.T) {
	log := logger.New()
	today := time.Now().Format("2006-01-02")
	repo := &mockRepository{}
	rjSvc := &mockRawatJalanService{tglReg: today, jamReg: "08:00:00", exists: true}
	mockRI := &mockRawatInapService{
		cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
			return false, false, nil
		},
	}
	svc := NewService(repo, rjSvc, mockRI, 48, log)

	req := SimpanPenilaianMedisRanapRequest{
		NoRawat: "2026/04/22/000003",
		DataPenilaianMedisRanap: DataPenilaianMedisRanap{
			TanggalPenilaian: fmt.Sprintf("%s 09:00:00", today),
			KeluhanUtama:     "Nyeri dada",
			Diagnosis:        "STEMI",
			TataLaksana:      "ISDN",
		},
	}

	_, err := svc.SimpanPenilaianMedisRanap(context.Background(), "DR001", "2026/04/22/000003", req)
	if err == nil {
		t.Fatal("expected error when patient not admitted to inpatient, got nil")
	}
	var busErr *apperror.BusinessError
	if !errors.As(err, &busErr) {
		t.Fatalf("expected BusinessError, got %v", err)
	}
}

func TestService_SimpanPenilaianMedisRanap_CheckoutKamarInap(t *testing.T) {
	log := logger.New()
	today := time.Now().Format("2006-01-02")
	repo := &mockRepository{}
	rjSvc := &mockRawatJalanService{tglReg: today, jamReg: "08:00:00", exists: true}
	mockRI := &mockRawatInapService{
		cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
			return false, true, nil
		},
	}
	svc := NewService(repo, rjSvc, mockRI, 48, log)

	req := SimpanPenilaianMedisRanapRequest{
		NoRawat: "2026/04/22/000003",
		DataPenilaianMedisRanap: DataPenilaianMedisRanap{
			TanggalPenilaian: fmt.Sprintf("%s 09:00:00", today),
			KeluhanUtama:     "Nyeri dada",
			Diagnosis:        "STEMI",
			TataLaksana:      "ISDN",
		},
	}

	_, err := svc.SimpanPenilaianMedisRanap(context.Background(), "DR001", "2026/04/22/000003", req)
	if err == nil {
		t.Fatal("expected error when patient already checked out from inpatient, got nil")
	}
	var busErr *apperror.BusinessError
	if !errors.As(err, &busErr) {
		t.Fatalf("expected BusinessError, got %v", err)
	}
}

func TestService_SimpanPenilaianMedisRanap_Duplikasi(t *testing.T) {
	log := logger.New()
	today := time.Now().Format("2006-01-02")
	repo := &mockRepository{adaRanapResult: true}
	rjSvc := &mockRawatJalanService{tglReg: today, jamReg: "08:00:00", exists: true}
	mockRI := &mockRawatInapService{
		cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
			return true, true, nil
		},
	}
	svc := NewService(repo, rjSvc, mockRI, 48, log)

	req := SimpanPenilaianMedisRanapRequest{
		NoRawat: "2026/04/22/000003",
		DataPenilaianMedisRanap: DataPenilaianMedisRanap{
			TanggalPenilaian: fmt.Sprintf("%s 09:00:00", today),
			KeluhanUtama:     "Nyeri dada",
			Diagnosis:        "STEMI",
			TataLaksana:      "ISDN",
		},
	}

	_, err := svc.SimpanPenilaianMedisRanap(context.Background(), "DR001", "2026/04/22/000003", req)
	if err == nil {
		t.Fatal("expected BusinessError on duplicate assessment, got nil")
	}
	var busErr *apperror.BusinessError
	if !errors.As(err, &busErr) {
		t.Fatalf("expected BusinessError, got %v", err)
	}
}

func TestService_UpdatePenilaianMedisRanap_Success(t *testing.T) {
	log := logger.New()
	today := time.Now().Format("2006-01-02")
	existing := &PenilaianMedisRanap{
		NoRawat:    "2026/04/22/000003",
		KodeDokter: "DR001",
		NamaDokter: "dr. Budi",
	}
	repo := &mockRepository{detailRanapData: existing}
	rjSvc := &mockRawatJalanService{tglReg: today, jamReg: "08:00:00", exists: true}
	mockRI := &mockRawatInapService{
		cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
			return true, true, nil
		},
	}
	svc := NewService(repo, rjSvc, mockRI, 48, log)

	req := UpdatePenilaianMedisRanapRequest{
		DataPenilaianMedisRanap: DataPenilaianMedisRanap{
			TanggalPenilaian: fmt.Sprintf("%s 10:00:00", today),
			KeluhanUtama:     "Keluhan membaik",
			Diagnosis:        "STEMI perbaikan",
			TataLaksana:      "Lanjut terapi oral",
		},
	}

	res, err := svc.UpdatePenilaianMedisRanap(context.Background(), "DR001", "2026/04/22/000003", req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.NoRawat != "2026/04/22/000003" {
		t.Errorf("expected no_rawat 2026/04/22/000003, got %s", res.NoRawat)
	}
}

func TestService_UpdatePenilaianMedisRanap_DokterLain(t *testing.T) {
	log := logger.New()
	today := time.Now().Format("2006-01-02")
	existing := &PenilaianMedisRanap{
		NoRawat:    "2026/04/22/000003",
		KodeDokter: "DR001",
		NamaDokter: "dr. Budi",
	}
	repo := &mockRepository{detailRanapData: existing}
	rjSvc := &mockRawatJalanService{tglReg: today, jamReg: "08:00:00", exists: true}
	mockRI := &mockRawatInapService{
		cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
			return true, true, nil
		},
	}
	svc := NewService(repo, rjSvc, mockRI, 48, log)

	req := UpdatePenilaianMedisRanapRequest{
		DataPenilaianMedisRanap: DataPenilaianMedisRanap{
			TanggalPenilaian: fmt.Sprintf("%s 10:00:00", today),
			KeluhanUtama:     "Keluhan membaik",
			Diagnosis:        "STEMI perbaikan",
			TataLaksana:      "Lanjut terapi oral",
		},
	}

	_, err := svc.UpdatePenilaianMedisRanap(context.Background(), "DR002", "2026/04/22/000003", req)
	if err == nil {
		t.Fatal("expected ForbiddenError when updated by different doctor, got nil")
	}
	var fErr *apperror.ForbiddenError
	if !errors.As(err, &fErr) {
		t.Fatalf("expected ForbiddenError, got %v", err)
	}
}

func TestService_HapusPenilaianMedisRanap_Success(t *testing.T) {
	log := logger.New()
	today := time.Now().Format("2006-01-02")
	existing := &PenilaianMedisRanap{
		NoRawat:    "2026/04/22/000003",
		KodeDokter: "DR001",
		NamaDokter: "dr. Budi",
	}
	repo := &mockRepository{detailRanapData: existing}
	rjSvc := &mockRawatJalanService{tglReg: today, jamReg: "08:00:00", exists: true}
	mockRI := &mockRawatInapService{
		cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
			return true, true, nil
		},
	}
	svc := NewService(repo, rjSvc, mockRI, 48, log)

	err := svc.HapusPenilaianMedisRanap(context.Background(), "DR001", "2026/04/22/000003")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.hapusRanapCalledNo != "2026/04/22/000003" {
		t.Errorf("expected repo.Hapus called with 2026/04/22/000003, got %s", repo.hapusRanapCalledNo)
	}
}

func TestService_HapusPenilaianMedisRanap_DokterLain(t *testing.T) {
	log := logger.New()
	today := time.Now().Format("2006-01-02")
	existing := &PenilaianMedisRanap{
		NoRawat:    "2026/04/22/000003",
		KodeDokter: "DR001",
		NamaDokter: "dr. Budi",
	}
	repo := &mockRepository{detailRanapData: existing}
	rjSvc := &mockRawatJalanService{tglReg: today, jamReg: "08:00:00", exists: true}
	mockRI := &mockRawatInapService{
		cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
			return true, true, nil
		},
	}
	svc := NewService(repo, rjSvc, mockRI, 48, log)

	err := svc.HapusPenilaianMedisRanap(context.Background(), "DR002", "2026/04/22/000003")
	if err == nil {
		t.Fatal("expected ForbiddenError when deleted by different doctor, got nil")
	}
	var fErr *apperror.ForbiddenError
	if !errors.As(err, &fErr) {
		t.Fatalf("expected ForbiddenError, got %v", err)
	}
}

func TestService_DetailPenilaianMedisRalanKandungan_Success(t *testing.T) {
	log := logger.New()
	expected := &PenilaianMedisRalanKandungan{
		NoRawat:    "2026/04/22/000004",
		KodeDokter: "DR001",
		NamaDokter: "dr. Budi",
		DataPenilaianMedisRalanKandungan: DataPenilaianMedisRalanKandungan{
			KeluhanUtama: "Mules-mules",
			Diagnosis:    "G1P0A0",
			TataLaksana:  "Observasi",
			Kontraksi:    KontraksiAda,
		},
	}
	repo := &mockRepository{detailRalanKandunganData: expected}
	svc := NewService(repo, &mockRawatJalanService{}, &mockRawatInapService{}, 48, log)

	res, err := svc.DetailPenilaianMedisRalanKandungan(context.Background(), "2026/04/22/000004")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.NoRawat != "2026/04/22/000004" || res.Kontraksi != KontraksiAda {
		t.Errorf("unexpected result: %+v", res)
	}
}

func TestService_DetailPenilaianMedisRalanKandungan_NotFound(t *testing.T) {
	log := logger.New()
	repo := &mockRepository{detailRalanKandunganErr: sql.ErrNoRows}
	svc := NewService(repo, &mockRawatJalanService{}, &mockRawatInapService{}, 48, log)

	_, err := svc.DetailPenilaianMedisRalanKandungan(context.Background(), "2026/04/22/999999")
	if err == nil {
		t.Fatal("expected NotFoundError, got nil")
	}
	var nfErr *apperror.NotFoundError
	if !errors.As(err, &nfErr) {
		t.Fatalf("expected NotFoundError, got %v", err)
	}
}

func TestService_RiwayatPenilaianMedisRalanKandunganByNoRM_Success(t *testing.T) {
	log := logger.New()
	expected := []PenilaianMedisRalanKandungan{
		{
			NoRawat: "2026/04/22/000004",
			DataPenilaianMedisRalanKandungan: DataPenilaianMedisRalanKandungan{
				KeluhanUtama: "Kontrol kehamilan",
				Kontraksi:    KontraksiTidak,
			},
		},
	}
	repo := &mockRepository{riwayatRalanKandunganData: expected}
	svc := NewService(repo, &mockRawatJalanService{}, &mockRawatInapService{}, 48, log)

	res, err := svc.RiwayatPenilaianMedisRalanKandunganByNoRM(context.Background(), "123456")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res) != 1 || res[0].Kontraksi != KontraksiTidak {
		t.Errorf("unexpected result: %+v", res)
	}
}

func TestService_SimpanPenilaianMedisRalanKandungan_Success(t *testing.T) {
	log := logger.New()
	today := time.Now().Format("2006-01-02")
	repo := &mockRepository{
		adaRalanKandunganResult: false,
		detailRalanKandunganData: &PenilaianMedisRalanKandungan{
			NoRawat:    "2026/04/22/000004",
			KodeDokter: "DR001",
			DataPenilaianMedisRalanKandungan: DataPenilaianMedisRalanKandungan{
				KeluhanUtama: "Perut kencang",
				Kontraksi:    KontraksiAda,
			},
		},
	}
	rjSvc := &mockRawatJalanService{tglReg: today, jamReg: "08:00:00", exists: true}
	mockRI := &mockRawatInapService{
		cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
			return false, false, nil
		},
	}
	svc := NewService(repo, rjSvc, mockRI, 48, log)

	req := SimpanPenilaianMedisRalanKandunganRequest{
		NoRawat: "2026/04/22/000004",
		DataPenilaianMedisRalanKandungan: DataPenilaianMedisRalanKandungan{
			TanggalPenilaian: fmt.Sprintf("%s 09:00:00", today),
			KeluhanUtama:     "Perut kencang",
			Diagnosis:        "G1P0A0",
			TataLaksana:      "Observasi",
			Kontraksi:        KontraksiAda,
		},
	}

	res, err := svc.SimpanPenilaianMedisRalanKandungan(context.Background(), "DR001", "2026/04/22/000004", req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.NoRawat != "2026/04/22/000004" {
		t.Errorf("expected no_rawat 2026/04/22/000004, got %s", res.NoRawat)
	}
	if repo.simpanRalanKandunganCalledReq.KeluhanUtama != "Perut kencang" {
		t.Errorf("expected repo called with KeluhanUtama, got %s", repo.simpanRalanKandunganCalledReq.KeluhanUtama)
	}
}

func TestService_SimpanPenilaianMedisRalanKandungan_Duplikasi(t *testing.T) {
	log := logger.New()
	today := time.Now().Format("2006-01-02")
	repo := &mockRepository{adaRalanKandunganResult: true}
	rjSvc := &mockRawatJalanService{tglReg: today, jamReg: "08:00:00", exists: true}
	mockRI := &mockRawatInapService{
		cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
			return false, false, nil
		},
	}
	svc := NewService(repo, rjSvc, mockRI, 48, log)

	req := SimpanPenilaianMedisRalanKandunganRequest{
		NoRawat: "2026/04/22/000004",
		DataPenilaianMedisRalanKandungan: DataPenilaianMedisRalanKandungan{
			TanggalPenilaian: fmt.Sprintf("%s 09:00:00", today),
			KeluhanUtama:     "Perut kencang",
			Diagnosis:        "G1P0A0",
			TataLaksana:      "Observasi",
		},
	}

	_, err := svc.SimpanPenilaianMedisRalanKandungan(context.Background(), "DR001", "2026/04/22/000004", req)
	if err == nil {
		t.Fatal("expected BusinessError on duplicate, got nil")
	}
	var bErr *apperror.BusinessError
	if !errors.As(err, &bErr) {
		t.Fatalf("expected BusinessError, got %v", err)
	}
}

func TestService_SimpanPenilaianMedisRalanKandungan_Lewat48Jam(t *testing.T) {
	log := logger.New()
	threeDaysAgo := time.Now().Add(-72 * time.Hour).Format("2006-01-02")
	repo := &mockRepository{adaRalanKandunganResult: false}
	rjSvc := &mockRawatJalanService{tglReg: threeDaysAgo, jamReg: "08:00:00", exists: true}
	mockRI := &mockRawatInapService{
		cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
			return false, false, nil
		},
	}
	svc := NewService(repo, rjSvc, mockRI, 48, log)

	req := SimpanPenilaianMedisRalanKandunganRequest{
		NoRawat: "2026/04/22/000004",
		DataPenilaianMedisRalanKandungan: DataPenilaianMedisRalanKandungan{
			TanggalPenilaian: fmt.Sprintf("%s 09:00:00", threeDaysAgo),
			KeluhanUtama:     "Perut kencang",
			Diagnosis:        "G1P0A0",
			TataLaksana:      "Observasi",
		},
	}

	_, err := svc.SimpanPenilaianMedisRalanKandungan(context.Background(), "DR001", "2026/04/22/000004", req)
	if err == nil {
		t.Fatal("expected ForbiddenError when > 48h, got nil")
	}
	var fErr *apperror.ForbiddenError
	if !errors.As(err, &fErr) {
		t.Fatalf("expected ForbiddenError, got %v", err)
	}
}

func TestService_UpdatePenilaianMedisRalanKandungan_Success(t *testing.T) {
	log := logger.New()
	today := time.Now().Format("2006-01-02")
	existing := &PenilaianMedisRalanKandungan{
		NoRawat:    "2026/04/22/000004",
		KodeDokter: "DR001",
		NamaDokter: "dr. Budi",
	}
	repo := &mockRepository{detailRalanKandunganData: existing}
	rjSvc := &mockRawatJalanService{tglReg: today, jamReg: "08:00:00", exists: true}
	mockRI := &mockRawatInapService{
		cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
			return false, false, nil
		},
	}
	svc := NewService(repo, rjSvc, mockRI, 48, log)

	req := UpdatePenilaianMedisRalanKandunganRequest{
		DataPenilaianMedisRalanKandungan: DataPenilaianMedisRalanKandungan{
			TanggalPenilaian: fmt.Sprintf("%s 10:00:00", today),
			KeluhanUtama:     "Mules-mules berkurang",
			Diagnosis:        "G1P0A0 belum inpartu",
			TataLaksana:      "Rawat jalan",
			Kontraksi:        KontraksiTidak,
		},
	}

	res, err := svc.UpdatePenilaianMedisRalanKandungan(context.Background(), "DR001", "2026/04/22/000004", req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.NoRawat != "2026/04/22/000004" {
		t.Errorf("expected no_rawat 2026/04/22/000004, got %s", res.NoRawat)
	}
}

func TestService_UpdatePenilaianMedisRalanKandungan_DokterLain(t *testing.T) {
	log := logger.New()
	today := time.Now().Format("2006-01-02")
	existing := &PenilaianMedisRalanKandungan{
		NoRawat:    "2026/04/22/000004",
		KodeDokter: "DR001",
		NamaDokter: "dr. Budi",
	}
	repo := &mockRepository{detailRalanKandunganData: existing}
	rjSvc := &mockRawatJalanService{tglReg: today, jamReg: "08:00:00", exists: true}
	mockRI := &mockRawatInapService{
		cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
			return false, false, nil
		},
	}
	svc := NewService(repo, rjSvc, mockRI, 48, log)

	req := UpdatePenilaianMedisRalanKandunganRequest{
		DataPenilaianMedisRalanKandungan: DataPenilaianMedisRalanKandungan{
			TanggalPenilaian: fmt.Sprintf("%s 10:00:00", today),
			KeluhanUtama:     "Mules-mules berkurang",
			Diagnosis:        "G1P0A0 belum inpartu",
			TataLaksana:      "Rawat jalan",
		},
	}

	_, err := svc.UpdatePenilaianMedisRalanKandungan(context.Background(), "DR002", "2026/04/22/000004", req)
	if err == nil {
		t.Fatal("expected ForbiddenError when updated by different doctor, got nil")
	}
	var fErr *apperror.ForbiddenError
	if !errors.As(err, &fErr) {
		t.Fatalf("expected ForbiddenError, got %v", err)
	}
}

func TestService_HapusPenilaianMedisRalanKandungan_Success(t *testing.T) {
	log := logger.New()
	today := time.Now().Format("2006-01-02")
	existing := &PenilaianMedisRalanKandungan{
		NoRawat:    "2026/04/22/000004",
		KodeDokter: "DR001",
		NamaDokter: "dr. Budi",
	}
	repo := &mockRepository{detailRalanKandunganData: existing}
	rjSvc := &mockRawatJalanService{tglReg: today, jamReg: "08:00:00", exists: true}
	mockRI := &mockRawatInapService{
		cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
			return false, false, nil
		},
	}
	svc := NewService(repo, rjSvc, mockRI, 48, log)

	err := svc.HapusPenilaianMedisRalanKandungan(context.Background(), "DR001", "2026/04/22/000004")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.hapusRalanKandunganCalledNo != "2026/04/22/000004" {
		t.Errorf("expected repo.Hapus called with 2026/04/22/000004, got %s", repo.hapusRalanKandunganCalledNo)
	}
}

func TestService_HapusPenilaianMedisRalanKandungan_DokterLain(t *testing.T) {
	log := logger.New()
	today := time.Now().Format("2006-01-02")
	existing := &PenilaianMedisRalanKandungan{
		NoRawat:    "2026/04/22/000004",
		KodeDokter: "DR001",
		NamaDokter: "dr. Budi",
	}
	repo := &mockRepository{detailRalanKandunganData: existing}
	rjSvc := &mockRawatJalanService{tglReg: today, jamReg: "08:00:00", exists: true}
	mockRI := &mockRawatInapService{
		cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
			return false, false, nil
		},
	}
	svc := NewService(repo, rjSvc, mockRI, 48, log)

	err := svc.HapusPenilaianMedisRalanKandungan(context.Background(), "DR002", "2026/04/22/000004")
	if err == nil {
		t.Fatal("expected ForbiddenError when deleted by different doctor, got nil")
	}
	var fErr *apperror.ForbiddenError
	if !errors.As(err, &fErr) {
		t.Fatalf("expected ForbiddenError, got %v", err)
	}
}

func TestService_DetailPenilaianMedisRanapKandungan_Success(t *testing.T) {
	log := logger.New()
	expected := &PenilaianMedisRanapKandungan{
		NoRawat:    "2026/04/22/000005",
		KodeDokter: "DR001",
		NamaDokter: "dr. Budi",
		DataPenilaianMedisRanapKandungan: DataPenilaianMedisRanapKandungan{
			KeluhanUtama: "Mules-mules teratur",
			Diagnosis:    "G2P1A0 inpartu",
			TataLaksana:  "Observasi persalinan",
			Kontraksi:    KontraksiAda,
			Edukasi:      "Edukasi proses melahirkan",
		},
	}
	repo := &mockRepository{detailRanapKandunganData: expected}
	svc := NewService(repo, &mockRawatJalanService{}, &mockRawatInapService{}, 48, log)

	res, err := svc.DetailPenilaianMedisRanapKandungan(context.Background(), "2026/04/22/000005")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.NoRawat != "2026/04/22/000005" || res.Kontraksi != KontraksiAda || res.Edukasi != "Edukasi proses melahirkan" {
		t.Errorf("unexpected result: %+v", res)
	}
}

func TestService_DetailPenilaianMedisRanapKandungan_NotFound(t *testing.T) {
	log := logger.New()
	repo := &mockRepository{detailRanapKandunganErr: sql.ErrNoRows}
	svc := NewService(repo, &mockRawatJalanService{}, &mockRawatInapService{}, 48, log)

	_, err := svc.DetailPenilaianMedisRanapKandungan(context.Background(), "2026/04/22/999999")
	if err == nil {
		t.Fatal("expected NotFoundError, got nil")
	}
	var nfErr *apperror.NotFoundError
	if !errors.As(err, &nfErr) {
		t.Fatalf("expected NotFoundError, got %v", err)
	}
}

func TestService_RiwayatPenilaianMedisRanapKandunganByNoRM_Success(t *testing.T) {
	log := logger.New()
	expected := []PenilaianMedisRanapKandungan{
		{
			NoRawat: "2026/04/22/000005",
			DataPenilaianMedisRanapKandungan: DataPenilaianMedisRanapKandungan{
				KeluhanUtama: "Inpartu kala I",
				Kontraksi:    KontraksiAda,
			},
		},
	}
	repo := &mockRepository{riwayatRanapKandunganData: expected}
	svc := NewService(repo, &mockRawatJalanService{}, &mockRawatInapService{}, 48, log)

	res, err := svc.RiwayatPenilaianMedisRanapKandunganByNoRM(context.Background(), "123456")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res) != 1 || res[0].Kontraksi != KontraksiAda {
		t.Errorf("unexpected result: %+v", res)
	}
}

func TestService_SimpanPenilaianMedisRanapKandungan_Success(t *testing.T) {
	log := logger.New()
	today := time.Now().Format("2006-01-02")
	repo := &mockRepository{
		adaRanapKandunganResult: false,
		detailRanapKandunganData: &PenilaianMedisRanapKandungan{
			NoRawat:    "2026/04/22/000005",
			KodeDokter: "DR001",
			DataPenilaianMedisRanapKandungan: DataPenilaianMedisRanapKandungan{
				KeluhanUtama: "Mules teratur",
				Kontraksi:    KontraksiAda,
			},
		},
	}
	rjSvc := &mockRawatJalanService{tglReg: today, jamReg: "08:00:00", exists: true}
	mockRI := &mockRawatInapService{
		cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
			return true, true, nil
		},
	}
	svc := NewService(repo, rjSvc, mockRI, 48, log)

	req := SimpanPenilaianMedisRanapKandunganRequest{
		NoRawat: "2026/04/22/000005",
		DataPenilaianMedisRanapKandungan: DataPenilaianMedisRanapKandungan{
			TanggalPenilaian: fmt.Sprintf("%s 09:00:00", today),
			KeluhanUtama:     "Mules teratur",
			Diagnosis:        "G2P1A0 inpartu",
			TataLaksana:      "Observasi ketat",
			Kontraksi:        KontraksiAda,
			Edukasi:          "Edukasi proses melahirkan",
		},
	}

	res, err := svc.SimpanPenilaianMedisRanapKandungan(context.Background(), "DR001", "2026/04/22/000005", req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.NoRawat != "2026/04/22/000005" {
		t.Errorf("expected no_rawat 2026/04/22/000005, got %s", res.NoRawat)
	}
	if repo.simpanRanapKandunganCalledReq.KeluhanUtama != "Mules teratur" {
		t.Errorf("expected repo called with KeluhanUtama, got %s", repo.simpanRanapKandunganCalledReq.KeluhanUtama)
	}
}

func TestService_SimpanPenilaianMedisRanapKandungan_BelumTerdaftarKamarInap(t *testing.T) {
	log := logger.New()
	today := time.Now().Format("2006-01-02")
	repo := &mockRepository{adaRanapKandunganResult: false}
	rjSvc := &mockRawatJalanService{tglReg: today, jamReg: "08:00:00", exists: true}
	mockRI := &mockRawatInapService{
		cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
			return false, false, nil
		},
	}
	svc := NewService(repo, rjSvc, mockRI, 48, log)

	req := SimpanPenilaianMedisRanapKandunganRequest{
		NoRawat: "2026/04/22/000005",
		DataPenilaianMedisRanapKandungan: DataPenilaianMedisRanapKandungan{
			TanggalPenilaian: fmt.Sprintf("%s 09:00:00", today),
			KeluhanUtama:     "Mules teratur",
			Diagnosis:        "G2P1A0",
			TataLaksana:      "Observasi",
		},
	}

	_, err := svc.SimpanPenilaianMedisRanapKandungan(context.Background(), "DR001", "2026/04/22/000005", req)
	if err == nil {
		t.Fatal("expected BusinessError when not registered in kamar inap, got nil")
	}
	var bErr *apperror.BusinessError
	if !errors.As(err, &bErr) {
		t.Fatalf("expected BusinessError, got %v", err)
	}
}

func TestService_SimpanPenilaianMedisRanapKandungan_CheckoutKamarInap(t *testing.T) {
	log := logger.New()
	today := time.Now().Format("2006-01-02")
	repo := &mockRepository{adaRanapKandunganResult: false}
	rjSvc := &mockRawatJalanService{tglReg: today, jamReg: "08:00:00", exists: true}
	mockRI := &mockRawatInapService{
		cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
			return false, true, nil
		},
	}
	svc := NewService(repo, rjSvc, mockRI, 48, log)

	req := SimpanPenilaianMedisRanapKandunganRequest{
		NoRawat: "2026/04/22/000005",
		DataPenilaianMedisRanapKandungan: DataPenilaianMedisRanapKandungan{
			TanggalPenilaian: fmt.Sprintf("%s 09:00:00", today),
			KeluhanUtama:     "Mules teratur",
			Diagnosis:        "G2P1A0",
			TataLaksana:      "Observasi",
		},
	}

	_, err := svc.SimpanPenilaianMedisRanapKandungan(context.Background(), "DR001", "2026/04/22/000005", req)
	if err == nil {
		t.Fatal("expected BusinessError when already checked out, got nil")
	}
	var bErr *apperror.BusinessError
	if !errors.As(err, &bErr) {
		t.Fatalf("expected BusinessError, got %v", err)
	}
}

func TestService_SimpanPenilaianMedisRanapKandungan_Duplikasi(t *testing.T) {
	log := logger.New()
	today := time.Now().Format("2006-01-02")
	repo := &mockRepository{adaRanapKandunganResult: true}
	rjSvc := &mockRawatJalanService{tglReg: today, jamReg: "08:00:00", exists: true}
	mockRI := &mockRawatInapService{
		cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
			return true, true, nil
		},
	}
	svc := NewService(repo, rjSvc, mockRI, 48, log)

	req := SimpanPenilaianMedisRanapKandunganRequest{
		NoRawat: "2026/04/22/000005",
		DataPenilaianMedisRanapKandungan: DataPenilaianMedisRanapKandungan{
			TanggalPenilaian: fmt.Sprintf("%s 09:00:00", today),
			KeluhanUtama:     "Mules teratur",
			Diagnosis:        "G2P1A0",
			TataLaksana:      "Observasi",
		},
	}

	_, err := svc.SimpanPenilaianMedisRanapKandungan(context.Background(), "DR001", "2026/04/22/000005", req)
	if err == nil {
		t.Fatal("expected BusinessError on duplicate, got nil")
	}
	var bErr *apperror.BusinessError
	if !errors.As(err, &bErr) {
		t.Fatalf("expected BusinessError, got %v", err)
	}
}

func TestService_UpdatePenilaianMedisRanapKandungan_Success(t *testing.T) {
	log := logger.New()
	today := time.Now().Format("2006-01-02")
	existing := &PenilaianMedisRanapKandungan{
		NoRawat:    "2026/04/22/000005",
		KodeDokter: "DR001",
		NamaDokter: "dr. Budi",
	}
	repo := &mockRepository{detailRanapKandunganData: existing}
	rjSvc := &mockRawatJalanService{tglReg: today, jamReg: "08:00:00", exists: true}
	mockRI := &mockRawatInapService{
		cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
			return true, true, nil
		},
	}
	svc := NewService(repo, rjSvc, mockRI, 48, log)

	req := UpdatePenilaianMedisRanapKandunganRequest{
		DataPenilaianMedisRanapKandungan: DataPenilaianMedisRanapKandungan{
			TanggalPenilaian: fmt.Sprintf("%s 10:00:00", today),
			KeluhanUtama:     "Mules-mules bertambah kuat",
			Diagnosis:        "G2P1A0 inpartu kala I fase aktif",
			TataLaksana:      "Observasi ketat",
			Kontraksi:        KontraksiAda,
			Edukasi:          "Edukasi pendamping persalinan",
		},
	}

	res, err := svc.UpdatePenilaianMedisRanapKandungan(context.Background(), "DR001", "2026/04/22/000005", req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.NoRawat != "2026/04/22/000005" {
		t.Errorf("expected no_rawat 2026/04/22/000005, got %s", res.NoRawat)
	}
}

func TestService_UpdatePenilaianMedisRanapKandungan_DokterLain(t *testing.T) {
	log := logger.New()
	today := time.Now().Format("2006-01-02")
	existing := &PenilaianMedisRanapKandungan{
		NoRawat:    "2026/04/22/000005",
		KodeDokter: "DR001",
		NamaDokter: "dr. Budi",
	}
	repo := &mockRepository{detailRanapKandunganData: existing}
	rjSvc := &mockRawatJalanService{tglReg: today, jamReg: "08:00:00", exists: true}
	mockRI := &mockRawatInapService{
		cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
			return true, true, nil
		},
	}
	svc := NewService(repo, rjSvc, mockRI, 48, log)

	req := UpdatePenilaianMedisRanapKandunganRequest{
		DataPenilaianMedisRanapKandungan: DataPenilaianMedisRanapKandungan{
			TanggalPenilaian: fmt.Sprintf("%s 10:00:00", today),
			KeluhanUtama:     "Mules-mules bertambah kuat",
			Diagnosis:        "G2P1A0 inpartu",
			TataLaksana:      "Observasi",
		},
	}

	_, err := svc.UpdatePenilaianMedisRanapKandungan(context.Background(), "DR002", "2026/04/22/000005", req)
	if err == nil {
		t.Fatal("expected ForbiddenError when updated by different doctor, got nil")
	}
	var fErr *apperror.ForbiddenError
	if !errors.As(err, &fErr) {
		t.Fatalf("expected ForbiddenError, got %v", err)
	}
}

func TestService_HapusPenilaianMedisRanapKandungan_Success(t *testing.T) {
	log := logger.New()
	today := time.Now().Format("2006-01-02")
	existing := &PenilaianMedisRanapKandungan{
		NoRawat:    "2026/04/22/000005",
		KodeDokter: "DR001",
		NamaDokter: "dr. Budi",
	}
	repo := &mockRepository{detailRanapKandunganData: existing}
	rjSvc := &mockRawatJalanService{tglReg: today, jamReg: "08:00:00", exists: true}
	mockRI := &mockRawatInapService{
		cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
			return true, true, nil
		},
	}
	svc := NewService(repo, rjSvc, mockRI, 48, log)

	err := svc.HapusPenilaianMedisRanapKandungan(context.Background(), "DR001", "2026/04/22/000005")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.hapusRanapKandunganCalledNo != "2026/04/22/000005" {
		t.Errorf("expected repo.Hapus called with 2026/04/22/000005, got %s", repo.hapusRanapKandunganCalledNo)
	}
}

func TestService_HapusPenilaianMedisRanapKandungan_DokterLain(t *testing.T) {
	log := logger.New()
	today := time.Now().Format("2006-01-02")
	existing := &PenilaianMedisRanapKandungan{
		NoRawat:    "2026/04/22/000005",
		KodeDokter: "DR001",
		NamaDokter: "dr. Budi",
	}
	repo := &mockRepository{detailRanapKandunganData: existing}
	rjSvc := &mockRawatJalanService{tglReg: today, jamReg: "08:00:00", exists: true}
	mockRI := &mockRawatInapService{
		cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
			return true, true, nil
		},
	}
	svc := NewService(repo, rjSvc, mockRI, 48, log)

	err := svc.HapusPenilaianMedisRanapKandungan(context.Background(), "DR002", "2026/04/22/000005")
	if err == nil {
		t.Fatal("expected ForbiddenError when deleted by different doctor, got nil")
	}
	var fErr *apperror.ForbiddenError
	if !errors.As(err, &fErr) {
		t.Fatalf("expected ForbiddenError, got %v", err)
	}
}

func TestService_ValidasiKepemilikanDokter_StandardizedMessage(t *testing.T) {
	log := logger.New()
	today := time.Now().Format("2006-01-02")

	t.Run("Update Ralan by different doctor", func(t *testing.T) {
		repo := &mockRepository{
			detailData: &PenilaianMedisRalan{
				NoRawat:    "2026/04/22/000001",
				KodeDokter: "DR001",
				NamaDokter: "dr. Budi",
			},
		}
		rjSvc := &mockRawatJalanService{tglReg: today, jamReg: "08:00:00", exists: true}
		svc := NewService(repo, rjSvc, &mockRawatInapService{}, 48, log)

		_, err := svc.UpdatePenilaianMedisRalan(context.Background(), "DR002", "2026/04/22/000001", UpdatePenilaianMedisRalanRequest{})
		if err == nil {
			t.Fatal("expected forbidden error, got nil")
		}
		var fErr *apperror.ForbiddenError
		if !errors.As(err, &fErr) {
			t.Fatalf("expected ForbiddenError, got %v", err)
		}
		if fErr.Message != "Penilaian medis dokter lain tidak dapat diubah" {
			t.Errorf("expected 'Penilaian medis dokter lain tidak dapat diubah', got: %s", fErr.Message)
		}
	})

	t.Run("Hapus Ralan by different doctor", func(t *testing.T) {
		repo := &mockRepository{
			detailData: &PenilaianMedisRalan{
				NoRawat:    "2026/04/22/000001",
				KodeDokter: "DR001",
				NamaDokter: "dr. Budi",
			},
		}
		rjSvc := &mockRawatJalanService{tglReg: today, jamReg: "08:00:00", exists: true}
		svc := NewService(repo, rjSvc, &mockRawatInapService{}, 48, log)

		err := svc.HapusPenilaianMedisRalan(context.Background(), "DR002", "2026/04/22/000001")
		if err == nil {
			t.Fatal("expected forbidden error, got nil")
		}
		var fErr *apperror.ForbiddenError
		if !errors.As(err, &fErr) {
			t.Fatalf("expected ForbiddenError, got %v", err)
		}
		if fErr.Message != "Penilaian medis dokter lain tidak dapat dihapus" {
			t.Errorf("expected 'Penilaian medis dokter lain tidak dapat dihapus', got: %s", fErr.Message)
		}
	})

	t.Run("Update IGD by different doctor", func(t *testing.T) {
		repo := &mockRepository{
			detailIGDData: &PenilaianMedisIGD{
				NoRawat:    "2026/04/22/000002",
				KodeDokter: "DR001",
				NamaDokter: "dr. Budi",
			},
		}
		rjSvc := &mockRawatJalanService{tglReg: today, jamReg: "08:00:00", exists: true}
		svc := NewService(repo, rjSvc, &mockRawatInapService{}, 48, log)

		_, err := svc.UpdatePenilaianMedisIGD(context.Background(), "DR002", "2026/04/22/000002", UpdatePenilaianMedisIGDRequest{})
		if err == nil {
			t.Fatal("expected forbidden error, got nil")
		}
		var fErr *apperror.ForbiddenError
		if !errors.As(err, &fErr) {
			t.Fatalf("expected ForbiddenError, got %v", err)
		}
		if fErr.Message != "Penilaian medis dokter lain tidak dapat diubah" {
			t.Errorf("expected 'Penilaian medis dokter lain tidak dapat diubah', got: %s", fErr.Message)
		}
	})

	t.Run("Hapus IGD by different doctor", func(t *testing.T) {
		repo := &mockRepository{
			detailIGDData: &PenilaianMedisIGD{
				NoRawat:    "2026/04/22/000002",
				KodeDokter: "DR001",
				NamaDokter: "dr. Budi",
			},
		}
		rjSvc := &mockRawatJalanService{tglReg: today, jamReg: "08:00:00", exists: true}
		svc := NewService(repo, rjSvc, &mockRawatInapService{}, 48, log)

		err := svc.HapusPenilaianMedisIGD(context.Background(), "DR002", "2026/04/22/000002")
		if err == nil {
			t.Fatal("expected forbidden error, got nil")
		}
		var fErr *apperror.ForbiddenError
		if !errors.As(err, &fErr) {
			t.Fatalf("expected ForbiddenError, got %v", err)
		}
		if fErr.Message != "Penilaian medis dokter lain tidak dapat dihapus" {
			t.Errorf("expected 'Penilaian medis dokter lain tidak dapat dihapus', got: %s", fErr.Message)
		}
	})
}

func TestService_UpdateAndHapus_ErrNoRowsMapsToNotFound(t *testing.T) {
	log := logger.New()
	regTime := time.Now().Add(-1 * time.Hour)
	rjSvc := &mockRawatJalanService{tglReg: regTime.Format("2006-01-02"), jamReg: regTime.Format("15:04:05"), exists: true}
	riSvc := &mockRawatInapService{
		cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
			return true, true, nil
		},
	}

	assertNotFound := func(t *testing.T, err error) {
		t.Helper()
		if err == nil {
			t.Fatal("expected NotFoundError, got nil")
		}
		var nfErr *apperror.NotFoundError
		if !errors.As(err, &nfErr) {
			t.Fatalf("expected *apperror.NotFoundError, got %T: %v", err, err)
		}
	}

	t.Run("Ralan Update and Hapus", func(t *testing.T) {
		repo := &mockRepository{
			detailData: &PenilaianMedisRalan{NoRawat: "2026/04/22/000001", KodeDokter: "DR001"},
			updateErr:  sql.ErrNoRows,
			hapusErr:   sql.ErrNoRows,
		}
		svc := NewService(repo, rjSvc, &mockRawatInapService{}, 48, log)

		_, err := svc.UpdatePenilaianMedisRalan(context.Background(), "DR001", "2026/04/22/000001", UpdatePenilaianMedisRalanRequest{})
		assertNotFound(t, err)

		err = svc.HapusPenilaianMedisRalan(context.Background(), "DR001", "2026/04/22/000001")
		assertNotFound(t, err)
	})

	t.Run("IGD Update and Hapus", func(t *testing.T) {
		repo := &mockRepository{
			detailIGDData: &PenilaianMedisIGD{NoRawat: "2026/04/22/000001", KodeDokter: "DR001"},
			updateIGDErr:  sql.ErrNoRows,
			hapusIGDErr:   sql.ErrNoRows,
		}
		svc := NewService(repo, rjSvc, &mockRawatInapService{}, 48, log)

		_, err := svc.UpdatePenilaianMedisIGD(context.Background(), "DR001", "2026/04/22/000001", UpdatePenilaianMedisIGDRequest{})
		assertNotFound(t, err)

		err = svc.HapusPenilaianMedisIGD(context.Background(), "DR001", "2026/04/22/000001")
		assertNotFound(t, err)
	})

	t.Run("Ranap Update and Hapus", func(t *testing.T) {
		repo := &mockRepository{
			detailRanapData: &PenilaianMedisRanap{NoRawat: "2026/04/22/000001", KodeDokter: "DR001"},
			updateRanapErr:  sql.ErrNoRows,
			hapusRanapErr:   sql.ErrNoRows,
		}
		svc := NewService(repo, rjSvc, riSvc, 48, log)

		_, err := svc.UpdatePenilaianMedisRanap(context.Background(), "DR001", "2026/04/22/000001", UpdatePenilaianMedisRanapRequest{})
		assertNotFound(t, err)

		err = svc.HapusPenilaianMedisRanap(context.Background(), "DR001", "2026/04/22/000001")
		assertNotFound(t, err)
	})

	t.Run("RalanKandungan Update and Hapus", func(t *testing.T) {
		repo := &mockRepository{
			detailRalanKandunganData: &PenilaianMedisRalanKandungan{NoRawat: "2026/04/22/000001", KodeDokter: "DR001"},
			updateRalanKandunganErr:  sql.ErrNoRows,
			hapusRalanKandunganErr:   sql.ErrNoRows,
		}
		svc := NewService(repo, rjSvc, &mockRawatInapService{}, 48, log)

		_, err := svc.UpdatePenilaianMedisRalanKandungan(context.Background(), "DR001", "2026/04/22/000001", UpdatePenilaianMedisRalanKandunganRequest{})
		assertNotFound(t, err)

		err = svc.HapusPenilaianMedisRalanKandungan(context.Background(), "DR001", "2026/04/22/000001")
		assertNotFound(t, err)
	})

	t.Run("RanapKandungan Update and Hapus", func(t *testing.T) {
		repo := &mockRepository{
			detailRanapKandunganData: &PenilaianMedisRanapKandungan{NoRawat: "2026/04/22/000001", KodeDokter: "DR001"},
			updateRanapKandunganErr:  sql.ErrNoRows,
			hapusRanapKandunganErr:   sql.ErrNoRows,
		}
		svc := NewService(repo, rjSvc, riSvc, 48, log)

		_, err := svc.UpdatePenilaianMedisRanapKandungan(context.Background(), "DR001", "2026/04/22/000001", UpdatePenilaianMedisRanapKandunganRequest{})
		assertNotFound(t, err)

		err = svc.HapusPenilaianMedisRanapKandungan(context.Background(), "DR001", "2026/04/22/000001")
		assertNotFound(t, err)
	})
}

func TestPenilaianMedis_PostCheckoutRanapAndWaktuKeluarCap(t *testing.T) {
	now := time.Now()
	oldReg := now.Add(-5 * 24 * time.Hour)
	checkout := now.Add(-12 * time.Hour)
	log := logger.New()

	rjSvc := &mockRawatJalanService{
		tglReg: oldReg.Format("2006-01-02"),
		jamReg: oldReg.Format("15:04:05"),
		exists: true,
	}

	t.Run("Ralan, IGD, dan Ranap diizinkan jika checkout <= 48 jam dan tanggal_penilaian <= waktu_keluar", func(t *testing.T) {
		inputValid := checkout.Add(-1 * time.Hour).Format("2006-01-02 15:04:05")
		repo := &mockRepository{
			detailData:      &PenilaianMedisRalan{NoRawat: "2026/04/22/000001", KodeDokter: "DR001"},
			detailIGDData:   &PenilaianMedisIGD{NoRawat: "2026/04/22/000001", KodeDokter: "DR001"},
			detailRanapData: &PenilaianMedisRanap{NoRawat: "2026/04/22/000001", KodeDokter: "DR001"},
		}
		riSvc := &mockRawatInapService{
			cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
				return false, true, nil
			},
			getWaktuKeluarTerakhirFunc: func(ctx context.Context, noRawat string) (string, string, error) {
				return checkout.Format("2006-01-02"), checkout.Format("15:04:05"), nil
			},
		}
		svc := NewService(repo, rjSvc, riSvc, 48, log)

		if _, err := svc.SimpanPenilaianMedisRalan(context.Background(), "DR001", "2026/04/22/000001", SimpanPenilaianMedisRalanRequest{
			NoRawat:                 "2026/04/22/000001",
			DataPenilaianMedisRalan: DataPenilaianMedisRalan{TanggalPenilaian: inputValid, KeluhanUtama: "Demam", Diagnosis: "Febris", TataLaksana: "PCT"},
		}); err != nil {
			t.Fatalf("expected Ralan penilaian medis allowed post-checkout <= 48h, got %v", err)
		}

		if _, err := svc.SimpanPenilaianMedisIGD(context.Background(), "DR001", "2026/04/22/000001", SimpanPenilaianMedisIGDRequest{
			NoRawat:               "2026/04/22/000001",
			DataPenilaianMedisIGD: DataPenilaianMedisIGD{TanggalPenilaian: inputValid, KeluhanUtama: "Demam", Diagnosis: "Febris", TataLaksana: "PCT"},
		}); err != nil {
			t.Fatalf("expected IGD penilaian medis allowed post-checkout <= 48h, got %v", err)
		}

		if _, err := svc.SimpanPenilaianMedisRanap(context.Background(), "DR001", "2026/04/22/000001", SimpanPenilaianMedisRanapRequest{
			NoRawat:                 "2026/04/22/000001",
			DataPenilaianMedisRanap: DataPenilaianMedisRanap{TanggalPenilaian: inputValid, KeluhanUtama: "Demam", Diagnosis: "Febris", TataLaksana: "PCT"},
		}); err != nil {
			t.Fatalf("expected Ranap penilaian medis allowed post-checkout <= 48h, got %v", err)
		}
	})

	t.Run("Ditolak ValidationError jika tanggal_penilaian > waktu_keluar", func(t *testing.T) {
		inputAfter := checkout.Add(1 * time.Hour).Format("2006-01-02 15:04:05")
		riSvc := &mockRawatInapService{
			cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
				return false, true, nil
			},
			getWaktuKeluarTerakhirFunc: func(ctx context.Context, noRawat string) (string, string, error) {
				return checkout.Format("2006-01-02"), checkout.Format("15:04:05"), nil
			},
		}
		svc := NewService(&mockRepository{}, rjSvc, riSvc, 48, log)

		_, err := svc.SimpanPenilaianMedisRanap(context.Background(), "DR001", "2026/04/22/000001", SimpanPenilaianMedisRanapRequest{
			NoRawat:                 "2026/04/22/000001",
			DataPenilaianMedisRanap: DataPenilaianMedisRanap{TanggalPenilaian: inputAfter, KeluhanUtama: "Demam", Diagnosis: "Febris", TataLaksana: "PCT"},
		})
		var valErr *apperror.ValidationError
		if !errors.As(err, &valErr) || valErr.Fields["tanggal_penilaian"] == "" {
			t.Fatalf("expected ValidationError on tanggal_penilaian when input > checkout, got %v", err)
		}
	})

	t.Run("Ditolak ForbiddenError jika checkout > 48 jam", func(t *testing.T) {
		expired := now.Add(-50 * time.Hour)
		riSvc := &mockRawatInapService{
			cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
				return false, true, nil
			},
			getWaktuKeluarTerakhirFunc: func(ctx context.Context, noRawat string) (string, string, error) {
				return expired.Format("2006-01-02"), expired.Format("15:04:05"), nil
			},
		}
		svc := NewService(&mockRepository{}, rjSvc, riSvc, 48, log)

		_, err := svc.SimpanPenilaianMedisRanap(context.Background(), "DR001", "2026/04/22/000001", SimpanPenilaianMedisRanapRequest{
			NoRawat:                 "2026/04/22/000001",
			DataPenilaianMedisRanap: DataPenilaianMedisRanap{TanggalPenilaian: expired.Add(-1 * time.Hour).Format("2006-01-02 15:04:05"), KeluhanUtama: "Demam", Diagnosis: "Febris", TataLaksana: "PCT"},
		})
		var fErr *apperror.ForbiddenError
		if !errors.As(err, &fErr) {
			t.Fatalf("expected ForbiddenError when > 48h post-checkout, got %v", err)
		}
	})
}

func TestService_SimpanPenilaianMedis_DuplicateEntry1062ReturnsBusinessError(t *testing.T) {
	now := time.Now()
	regTime := now.Add(-1 * time.Hour)
	inputTime := now.Add(-10 * time.Minute).Format("2006-01-02 15:04:05")
	noRawat := "2026/04/22/000001"
	dupErr := &mysql.MySQLError{Number: 1062, Message: "Duplicate entry"}

	rjSvc := &mockRawatJalanService{
		tglReg: regTime.Format("2006-01-02"),
		jamReg: regTime.Format("15:04:05"),
		exists: true,
	}
	riSvc := &mockRawatInapService{
		cekStatusKamarInapFunc: func(ctx context.Context, nr string) (bool, bool, error) {
			return true, true, nil
		},
	}
	repo := &mockRepository{
		simpanErr:               dupErr,
		simpanIGDErr:            dupErr,
		simpanRanapErr:          dupErr,
		simpanRalanKandunganErr: dupErr,
		simpanRanapKandunganErr: dupErr,
	}
	svc := NewService(repo, rjSvc, riSvc, 48, logger.New())

	assertBiz := func(label string, err error) {
		t.Helper()
		var bizErr *apperror.BusinessError
		if !errors.As(err, &bizErr) {
			t.Fatalf("%s: expected *apperror.BusinessError on MySQL 1062, got %T (%v)", label, err, err)
		}
	}

	_, err := svc.SimpanPenilaianMedisRalan(context.Background(), "DR001", noRawat, SimpanPenilaianMedisRalanRequest{
		NoRawat:                 noRawat,
		DataPenilaianMedisRalan: DataPenilaianMedisRalan{TanggalPenilaian: inputTime, KeluhanUtama: "Demam", Diagnosis: "Febris", TataLaksana: "PCT"},
	})
	assertBiz("Ralan", err)

	_, err = svc.SimpanPenilaianMedisRalanKandungan(context.Background(), "DR001", noRawat, SimpanPenilaianMedisRalanKandunganRequest{
		NoRawat:                          noRawat,
		DataPenilaianMedisRalanKandungan: DataPenilaianMedisRalanKandungan{TanggalPenilaian: inputTime, KeluhanUtama: "Kontrol", Diagnosis: "G1P0A0", TataLaksana: "Vitamin"},
	})
	assertBiz("RalanKandungan", err)

	_, err = svc.SimpanPenilaianMedisIGD(context.Background(), "DR001", noRawat, SimpanPenilaianMedisIGDRequest{
		NoRawat:               noRawat,
		DataPenilaianMedisIGD: DataPenilaianMedisIGD{TanggalPenilaian: inputTime, KeluhanUtama: "Demam", Diagnosis: "Febris", TataLaksana: "PCT"},
	})
	assertBiz("IGD", err)

	_, err = svc.SimpanPenilaianMedisRanap(context.Background(), "DR001", noRawat, SimpanPenilaianMedisRanapRequest{
		NoRawat:                 noRawat,
		DataPenilaianMedisRanap: DataPenilaianMedisRanap{TanggalPenilaian: inputTime, KeluhanUtama: "Demam", Diagnosis: "Febris", TataLaksana: "PCT"},
	})
	assertBiz("Ranap", err)

	_, err = svc.SimpanPenilaianMedisRanapKandungan(context.Background(), "DR001", noRawat, SimpanPenilaianMedisRanapKandunganRequest{
		NoRawat:                          noRawat,
		DataPenilaianMedisRanapKandungan: DataPenilaianMedisRanapKandungan{TanggalPenilaian: inputTime, KeluhanUtama: "Mules", Diagnosis: "G2P1A0", TataLaksana: "Observasi"},
	})
	assertBiz("RanapKandungan", err)
}

func TestSimpanPenilaianMedis_RejectsBatalVisit(t *testing.T) {
	now := time.Now().Add(-15 * time.Minute)
	noRawat := "2026/11/16/000001"
	rj := &mockRawatJalanService{
		tglReg: now.Format("2006-01-02"),
		jamReg: now.Format("15:04:05"),
		stts:   "Batal",
		exists: true,
	}
	svc := NewService(&mockRepository{}, rj, &mockRawatInapService{}, 48, logger.New())

	_, err := svc.SimpanPenilaianMedisRalan(context.Background(), "DR001", noRawat, SimpanPenilaianMedisRalanRequest{
		NoRawat:                 noRawat,
		DataPenilaianMedisRalan: DataPenilaianMedisRalan{TanggalPenilaian: now.Add(5 * time.Minute).Format("2006-01-02 15:04:05"), KeluhanUtama: "Demam", Diagnosis: "Febris", TataLaksana: "PCT"},
	})
	var bizErr *apperror.BusinessError
	if !errors.As(err, &bizErr) {
		t.Fatalf("expected *apperror.BusinessError on Batal visit, got %T (%v)", err, err)
	}
}

func TestService_PenilaianMedis_Bug35_PutPreservesTimestampAndPostAutoClampsPostKRS(t *testing.T) {
	now := time.Now()
	oldReg := now.Add(-5 * 24 * time.Hour)
	checkout := now.Add(-12 * time.Hour)
	noRawat := "2026/11/20/000001"
	expectedClamped := checkout.Format("2006-01-02 15:04:05")

	rj := &mockRawatJalanService{
		tglReg: oldReg.Format("2006-01-02"),
		jamReg: oldReg.Format("15:04:05"),
		exists: true,
	}
	ri := &mockRawatInapService{
		cekStatusKamarInapFunc: func(ctx context.Context, _ string) (bool, bool, error) {
			return false, true, nil
		},
		getWaktuKeluarTerakhirFunc: func(ctx context.Context, _ string) (string, string, error) {
			return checkout.Format("2006-01-02"), checkout.Format("15:04:05"), nil
		},
	}

	t.Run("PUT tanpa tanggal_penilaian pada masa tenggang pasca-KRS berhasil dan meneruskan string kosong ke repository", func(t *testing.T) {
		histTime := checkout.Add(-2 * time.Hour).Format("2006-01-02 15:04:05")
		repo := &mockRepository{
			detailRanapData: &PenilaianMedisRanap{
				NoRawat:                 noRawat,
				KodeDokter:              "DR001",
				NamaDokter:              "dr. Budi",
				DataPenilaianMedisRanap: DataPenilaianMedisRanap{TanggalPenilaian: histTime},
			},
		}
		svc := NewService(repo, rj, ri, 48, logger.New())

		req := UpdatePenilaianMedisRanapRequest{
			DataPenilaianMedisRanap: DataPenilaianMedisRanap{
				KeluhanUtama: "Sesak berkurang",
				Diagnosis:    "Pneumonia perbaikan",
				TataLaksana:  "Terapi pulang",
			},
		}
		req.Sanitize()

		if _, err := svc.UpdatePenilaianMedisRanap(context.Background(), "DR001", noRawat, req); err != nil {
			t.Fatalf("expected UpdatePenilaianMedisRanap post-KRS without tanggal_penilaian to succeed, got %v", err)
		}
		if repo.updateRanapCalledReq.TanggalPenilaian != "" {
			t.Fatalf("expected empty TanggalPenilaian forwarded to repo, got %q", repo.updateRanapCalledReq.TanggalPenilaian)
		}
	})

	t.Run("POST tanpa tanggal_penilaian pada masa tenggang pasca-KRS otomatis clamp ke waktu keluar (Opsi B)", func(t *testing.T) {
		repo := &mockRepository{
			detailRanapData: &PenilaianMedisRanap{NoRawat: noRawat, KodeDokter: "DR001"},
		}
		svc := NewService(repo, rj, ri, 48, logger.New())

		req := SimpanPenilaianMedisRanapRequest{
			NoRawat: noRawat,
			DataPenilaianMedisRanap: DataPenilaianMedisRanap{
				KeluhanUtama: "Sesak",
				Diagnosis:    "Pneumonia",
				TataLaksana:  "Ceftriaxone",
			},
		}
		req.Sanitize()

		if _, err := svc.SimpanPenilaianMedisRanap(context.Background(), "DR001", noRawat, req); err != nil {
			t.Fatalf("expected SimpanPenilaianMedisRanap post-KRS with omitted tanggal_penilaian to auto-clamp, got %v", err)
		}
		if repo.simpanRanapCalledReq.TanggalPenilaian != expectedClamped {
			t.Fatalf("expected clamped TanggalPenilaian %q, got %q", expectedClamped, repo.simpanRanapCalledReq.TanggalPenilaian)
		}
	})
}

func TestService_PenilaianMedis_Bug29_Tanggal10KarakterClampRegistrasi(t *testing.T) {
	now := time.Now()
	regDate := now.AddDate(0, 0, -1).Format("2006-01-02")
	regJam := "23:59:59"
	expectedRegTimestamp := fmt.Sprintf("%s %s", regDate, regJam)
	noRawat := "2026/12/27/000001"

	rj := &mockRawatJalanService{
		tglReg: regDate,
		jamReg: regJam,
		exists: true,
	}

	t.Run("POST dengan tanggal 10 karakter pada hari registrasi di-clamp ke waktu registrasi saat jam auto lebih awal", func(t *testing.T) {
		repo := &mockRepository{
			detailData: &PenilaianMedisRalan{NoRawat: noRawat, KodeDokter: "DR001"},
		}
		svc := NewService(repo, rj, &mockRawatInapService{}, 48, logger.New())

		req := SimpanPenilaianMedisRalanRequest{
			NoRawat: noRawat,
			DataPenilaianMedisRalan: DataPenilaianMedisRalan{
				TanggalPenilaian: regDate,
				KeluhanUtama:     "Demam",
				Diagnosis:        "Febris",
				TataLaksana:      "Paracetamol",
			},
		}
		req.Sanitize()

		if _, err := svc.SimpanPenilaianMedisRalan(context.Background(), "DR001", noRawat, req); err != nil {
			t.Fatalf("expected POST with date-only on registration date to succeed, got %v", err)
		}
		if repo.simpanCalledReq.TanggalPenilaian != expectedRegTimestamp {
			t.Fatalf("expected clamped TanggalPenilaian %q, got %q", expectedRegTimestamp, repo.simpanCalledReq.TanggalPenilaian)
		}
	})

	t.Run("PUT dengan tanggal 10 karakter pada hari registrasi juga di-clamp ke waktu registrasi", func(t *testing.T) {
		repo := &mockRepository{
			detailData: &PenilaianMedisRalan{NoRawat: noRawat, KodeDokter: "DR001", NamaDokter: "dr. Budi"},
		}
		svc := NewService(repo, rj, &mockRawatInapService{}, 48, logger.New())

		req := UpdatePenilaianMedisRalanRequest{
			DataPenilaianMedisRalan: DataPenilaianMedisRalan{
				TanggalPenilaian: regDate,
				KeluhanUtama:     "Demam",
				Diagnosis:        "Febris",
				TataLaksana:      "Paracetamol",
			},
		}
		req.Sanitize()

		if _, err := svc.UpdatePenilaianMedisRalan(context.Background(), "DR001", noRawat, req); err != nil {
			t.Fatalf("expected PUT with date-only on registration date to succeed, got %v", err)
		}
		if repo.updateCalledReq.TanggalPenilaian != expectedRegTimestamp {
			t.Fatalf("expected clamped TanggalPenilaian %q, got %q", expectedRegTimestamp, repo.updateCalledReq.TanggalPenilaian)
		}
	})

	t.Run("Timestamp eksplisit sebelum registrasi dan tanggal sebelum hari registrasi tetap ditolak", func(t *testing.T) {
		svc := NewService(&mockRepository{}, rj, &mockRawatInapService{}, 48, logger.New())

		explicitBefore := SimpanPenilaianMedisRalanRequest{
			NoRawat: noRawat,
			DataPenilaianMedisRalan: DataPenilaianMedisRalan{
				TanggalPenilaian: regDate + " 10:00:00",
				KeluhanUtama:     "Demam",
				Diagnosis:        "Febris",
				TataLaksana:      "Paracetamol",
			},
		}
		explicitBefore.Sanitize()
		var valErr *apperror.ValidationError
		if _, err := svc.SimpanPenilaianMedisRalan(context.Background(), "DR001", noRawat, explicitBefore); !errors.As(err, &valErr) || valErr.Fields["tanggal_penilaian"] == "" {
			t.Fatalf("expected explicit timestamp before registration to be rejected, got %v", err)
		}

		dayBefore := SimpanPenilaianMedisRalanRequest{
			NoRawat: noRawat,
			DataPenilaianMedisRalan: DataPenilaianMedisRalan{
				TanggalPenilaian: now.AddDate(0, 0, -2).Format("2006-01-02"),
				KeluhanUtama:     "Demam",
				Diagnosis:        "Febris",
				TataLaksana:      "Paracetamol",
			},
		}
		dayBefore.Sanitize()
		valErr = nil
		if _, err := svc.SimpanPenilaianMedisRalan(context.Background(), "DR001", noRawat, dayBefore); !errors.As(err, &valErr) || valErr.Fields["tanggal_penilaian"] == "" {
			t.Fatalf("expected date-only strictly before registration day to be rejected, got %v", err)
		}
	})
}

func TestPenilaianMedis_MaxEditRalan24JamDanOtorisasi3UnitRalan(t *testing.T) {
	now := time.Now()

	t.Run("Ralan/IGD/Ralan-Kandungan > 24 jam (26 jam) ditolak 403 default dan bisa diubah via SetMaxEditRalanJam", func(t *testing.T) {
		reg26h := now.Add(-26 * time.Hour)
		rj := &mockRawatJalanService{
			tglReg: reg26h.Format("2006-01-02"),
			jamReg: reg26h.Format("15:04:05"),
			exists: true,
		}
		repo := &mockRepository{
			detailData:               &PenilaianMedisRalan{NoRawat: "2026/04/22/000010"},
			detailIGDData:            &PenilaianMedisIGD{NoRawat: "2026/04/22/000010"},
			detailRalanKandunganData: &PenilaianMedisRalanKandungan{NoRawat: "2026/04/22/000010"},
		}
		svc := NewService(repo, rj, &mockRawatInapService{}, 48, logger.New())
		ts := now.Add(-1 * time.Hour).Format("2006-01-02 15:04:05")

		var fErr *apperror.ForbiddenError
		if _, err := svc.SimpanPenilaianMedisRalan(context.Background(), "DR001", "2026/04/22/000010", SimpanPenilaianMedisRalanRequest{
			NoRawat: "2026/04/22/000010",
			DataPenilaianMedisRalan: DataPenilaianMedisRalan{TanggalPenilaian: ts, KeluhanUtama: "Demam", Diagnosis: "Febris", TataLaksana: "PCT"},
		}); !errors.As(err, &fErr) {
			t.Fatalf("expected ForbiddenError for Ralan > 24h, got %v", err)
		}

		fErr = nil
		if _, err := svc.SimpanPenilaianMedisIGD(context.Background(), "DR001", "2026/04/22/000010", SimpanPenilaianMedisIGDRequest{
			NoRawat: "2026/04/22/000010",
			DataPenilaianMedisIGD: DataPenilaianMedisIGD{TanggalPenilaian: ts, KeluhanUtama: "Sesak", Diagnosis: "Asma", TataLaksana: "O2"},
		}); !errors.As(err, &fErr) {
			t.Fatalf("expected ForbiddenError for IGD > 24h, got %v", err)
		}

		fErr = nil
		if _, err := svc.SimpanPenilaianMedisRalanKandungan(context.Background(), "DR001", "2026/04/22/000010", SimpanPenilaianMedisRalanKandunganRequest{
			NoRawat: "2026/04/22/000010",
			DataPenilaianMedisRalanKandungan: DataPenilaianMedisRalanKandungan{TanggalPenilaian: ts, KeluhanUtama: "Mules", Diagnosis: "G1P0A0", TataLaksana: "Obs"},
		}); !errors.As(err, &fErr) {
			t.Fatalf("expected ForbiddenError for Ralan Kandungan > 24h, got %v", err)
		}

		svc.SetMaxEditRalanJam(30)
		if _, err := svc.SimpanPenilaianMedisRalan(context.Background(), "DR001", "2026/04/22/000010", SimpanPenilaianMedisRalanRequest{
			NoRawat: "2026/04/22/000010",
			DataPenilaianMedisRalan: DataPenilaianMedisRalan{TanggalPenilaian: ts, KeluhanUtama: "Demam", Diagnosis: "Febris", TataLaksana: "PCT"},
		}); err != nil {
			t.Fatalf("expected allowed after SetMaxEditRalanJam(30), got %v", err)
		}
	})

	t.Run("Ranap & Ranap Kandungan pasca-keluar 30 jam tetap diizinkan dalam batas 48 jam", func(t *testing.T) {
		reg := now.Add(-72 * time.Hour)
		checkout := now.Add(-30 * time.Hour)
		rj := &mockRawatJalanService{tglReg: reg.Format("2006-01-02"), jamReg: reg.Format("15:04:05"), exists: true}
		ri := &mockRawatInapService{
			cekStatusKamarInapFunc: func(ctx context.Context, noRawat string) (bool, bool, error) {
				return false, true, nil
			},
			getWaktuKeluarTerakhirFunc: func(ctx context.Context, noRawat string) (string, string, error) {
				return checkout.Format("2006-01-02"), checkout.Format("15:04:05"), nil
			},
		}
		repo := &mockRepository{
			detailRanapData:          &PenilaianMedisRanap{NoRawat: "2026/04/22/000011"},
			detailRanapKandunganData: &PenilaianMedisRanapKandungan{NoRawat: "2026/04/22/000011"},
		}
		svc := NewService(repo, rj, ri, 48, logger.New())
		ts := checkout.Add(-1 * time.Hour).Format("2006-01-02 15:04:05")

		if _, err := svc.SimpanPenilaianMedisRanap(context.Background(), "DR001", "2026/04/22/000011", SimpanPenilaianMedisRanapRequest{
			NoRawat: "2026/04/22/000011",
			DataPenilaianMedisRanap: DataPenilaianMedisRanap{TanggalPenilaian: ts, KeluhanUtama: "Sesak", Diagnosis: "Pneumonia", TataLaksana: "AB"},
		}); err != nil {
			t.Fatalf("expected Ranap 30h post-checkout allowed within 48h, got %v", err)
		}
		if _, err := svc.SimpanPenilaianMedisRanapKandungan(context.Background(), "DR001", "2026/04/22/000011", SimpanPenilaianMedisRanapKandunganRequest{
			NoRawat: "2026/04/22/000011",
			DataPenilaianMedisRanapKandungan: DataPenilaianMedisRanapKandungan{TanggalPenilaian: ts, KeluhanUtama: "Mules", Diagnosis: "G2P1A0", TataLaksana: "Obs"},
		}); err != nil {
			t.Fatalf("expected Ranap Kandungan 30h post-checkout allowed within 48h, got %v", err)
		}
	})

	t.Run("Simpan 3 unit Ralan menolak 403 bila bukan DPJP/konsulen", func(t *testing.T) {
		reg := now.Add(-1 * time.Hour)
		rj := &mockRawatJalanService{
			tglReg:     reg.Format("2006-01-02"),
			jamReg:     reg.Format("15:04:05"),
			kodeDokter: "DR_DPJP",
			exists:     true,
			cekAksesFn: func(ctx context.Context, noRawat, kodeDokter string) (bool, bool, error) {
				return true, false, nil
			},
		}
		svc := NewService(&mockRepository{}, rj, &mockRawatInapService{}, 48, logger.New())
		ts := now.Format("2006-01-02 15:04:05")

		var fErr *apperror.ForbiddenError
		if _, err := svc.SimpanPenilaianMedisRalan(context.Background(), "DR_LAIN", "2026/04/22/000012", SimpanPenilaianMedisRalanRequest{
			NoRawat: "2026/04/22/000012",
			DataPenilaianMedisRalan: DataPenilaianMedisRalan{TanggalPenilaian: ts, KeluhanUtama: "Demam", Diagnosis: "Febris", TataLaksana: "PCT"},
		}); !errors.As(err, &fErr) {
			t.Fatalf("expected 403 Forbidden for unauthorized Ralan doctor, got %v", err)
		}

		fErr = nil
		if _, err := svc.SimpanPenilaianMedisIGD(context.Background(), "DR_LAIN", "2026/04/22/000012", SimpanPenilaianMedisIGDRequest{
			NoRawat: "2026/04/22/000012",
			DataPenilaianMedisIGD: DataPenilaianMedisIGD{TanggalPenilaian: ts, KeluhanUtama: "Sesak", Diagnosis: "Asma", TataLaksana: "O2"},
		}); !errors.As(err, &fErr) {
			t.Fatalf("expected 403 Forbidden for unauthorized IGD doctor, got %v", err)
		}

		fErr = nil
		if _, err := svc.SimpanPenilaianMedisRalanKandungan(context.Background(), "DR_LAIN", "2026/04/22/000012", SimpanPenilaianMedisRalanKandunganRequest{
			NoRawat: "2026/04/22/000012",
			DataPenilaianMedisRalanKandungan: DataPenilaianMedisRalanKandungan{TanggalPenilaian: ts, KeluhanUtama: "Mules", Diagnosis: "G1P0A0", TataLaksana: "Obs"},
		}); !errors.As(err, &fErr) {
			t.Fatalf("expected 403 Forbidden for unauthorized Ralan Kandungan doctor, got %v", err)
		}
	})
}

func TestPenilaianMedis_Round1C_OtorisasiRanap(t *testing.T) {
	now := time.Now()
	reg := now.Add(-2 * time.Hour)
	ts := now.Format("2006-01-02 15:04:05")
	noRawat := "2026/04/22/000099"

	rj := &mockRawatJalanService{
		tglReg:     reg.Format("2006-01-02"),
		jamReg:     reg.Format("15:04:05"),
		kodeDokter: "DR_REG",
		exists:     true,
	}
	ri := &mockRawatInapService{
		cekStatusKamarInapFunc: func(ctx context.Context, nr string) (bool, bool, error) {
			return true, true, nil
		},
		cekAksesKunjunganRanapFunc: func(ctx context.Context, nr, kd string) (bool, error) {
			return kd == "DR_DPJP", nil
		},
	}

	t.Run("PenilaianMedisRanap menolak 403 bila bukan DPJP/registrasi dan mengizinkan DPJP serta dokter registrasi", func(t *testing.T) {
		repo := &mockRepository{
			detailRanapData: &PenilaianMedisRanap{NoRawat: noRawat, KodeDokter: "DR_LAIN"},
		}
		svc := NewService(repo, rj, ri, 48, logger.New())

		simpanReq := SimpanPenilaianMedisRanapRequest{
			NoRawat:                 noRawat,
			DataPenilaianMedisRanap: DataPenilaianMedisRanap{TanggalPenilaian: ts, KeluhanUtama: "Sesak", Diagnosis: "Pneumonia", TataLaksana: "AB"},
		}
		updateReq := UpdatePenilaianMedisRanapRequest{
			DataPenilaianMedisRanap: simpanReq.DataPenilaianMedisRanap,
		}

		var fErr *apperror.ForbiddenError
		if _, err := svc.SimpanPenilaianMedisRanap(context.Background(), "DR_LAIN", noRawat, simpanReq); !errors.As(err, &fErr) {
			t.Fatalf("expected 403 Forbidden on SimpanPenilaianMedisRanap for unauthorized doctor, got %T (%v)", err, err)
		}
		fErr = nil
		if _, err := svc.UpdatePenilaianMedisRanap(context.Background(), "DR_LAIN", noRawat, updateReq); !errors.As(err, &fErr) {
			t.Fatalf("expected 403 Forbidden on UpdatePenilaianMedisRanap for unauthorized doctor, got %T (%v)", err, err)
		}
		fErr = nil
		if err := svc.HapusPenilaianMedisRanap(context.Background(), "DR_LAIN", noRawat); !errors.As(err, &fErr) {
			t.Fatalf("expected 403 Forbidden on HapusPenilaianMedisRanap for unauthorized doctor, got %T (%v)", err, err)
		}

		// DPJP Ranap diizinkan
		repo.detailRanapData = &PenilaianMedisRanap{NoRawat: noRawat, KodeDokter: "DR_DPJP"}
		if _, err := svc.SimpanPenilaianMedisRanap(context.Background(), "DR_DPJP", noRawat, simpanReq); err != nil {
			t.Fatalf("expected DPJP Ranap allowed on SimpanPenilaianMedisRanap, got %v", err)
		}
		if _, err := svc.UpdatePenilaianMedisRanap(context.Background(), "DR_DPJP", noRawat, updateReq); err != nil {
			t.Fatalf("expected DPJP Ranap allowed on UpdatePenilaianMedisRanap, got %v", err)
		}
		if err := svc.HapusPenilaianMedisRanap(context.Background(), "DR_DPJP", noRawat); err != nil {
			t.Fatalf("expected DPJP Ranap allowed on HapusPenilaianMedisRanap, got %v", err)
		}

		// Dokter registrasi diizinkan
		repo.detailRanapData = &PenilaianMedisRanap{NoRawat: noRawat, KodeDokter: "DR_REG"}
		if _, err := svc.SimpanPenilaianMedisRanap(context.Background(), "DR_REG", noRawat, simpanReq); err != nil {
			t.Fatalf("expected registration doctor allowed on SimpanPenilaianMedisRanap, got %v", err)
		}
	})

	t.Run("PenilaianMedisRanapKandungan menolak 403 bila bukan DPJP/registrasi dan mengizinkan DPJP serta dokter registrasi", func(t *testing.T) {
		repo := &mockRepository{
			detailRanapKandunganData: &PenilaianMedisRanapKandungan{NoRawat: noRawat, KodeDokter: "DR_LAIN"},
		}
		svc := NewService(repo, rj, ri, 48, logger.New())

		simpanReq := SimpanPenilaianMedisRanapKandunganRequest{
			NoRawat:                          noRawat,
			DataPenilaianMedisRanapKandungan: DataPenilaianMedisRanapKandungan{TanggalPenilaian: ts, KeluhanUtama: "Mules", Diagnosis: "G2P1A0", TataLaksana: "Obs"},
		}
		updateReq := UpdatePenilaianMedisRanapKandunganRequest{
			DataPenilaianMedisRanapKandungan: simpanReq.DataPenilaianMedisRanapKandungan,
		}

		var fErr *apperror.ForbiddenError
		if _, err := svc.SimpanPenilaianMedisRanapKandungan(context.Background(), "DR_LAIN", noRawat, simpanReq); !errors.As(err, &fErr) {
			t.Fatalf("expected 403 Forbidden on SimpanPenilaianMedisRanapKandungan for unauthorized doctor, got %T (%v)", err, err)
		}
		fErr = nil
		if _, err := svc.UpdatePenilaianMedisRanapKandungan(context.Background(), "DR_LAIN", noRawat, updateReq); !errors.As(err, &fErr) {
			t.Fatalf("expected 403 Forbidden on UpdatePenilaianMedisRanapKandungan for unauthorized doctor, got %T (%v)", err, err)
		}
		fErr = nil
		if err := svc.HapusPenilaianMedisRanapKandungan(context.Background(), "DR_LAIN", noRawat); !errors.As(err, &fErr) {
			t.Fatalf("expected 403 Forbidden on HapusPenilaianMedisRanapKandungan for unauthorized doctor, got %T (%v)", err, err)
		}

		// DPJP Ranap diizinkan
		repo.detailRanapKandunganData = &PenilaianMedisRanapKandungan{NoRawat: noRawat, KodeDokter: "DR_DPJP"}
		if _, err := svc.SimpanPenilaianMedisRanapKandungan(context.Background(), "DR_DPJP", noRawat, simpanReq); err != nil {
			t.Fatalf("expected DPJP Ranap allowed on SimpanPenilaianMedisRanapKandungan, got %v", err)
		}
		if _, err := svc.UpdatePenilaianMedisRanapKandungan(context.Background(), "DR_DPJP", noRawat, updateReq); err != nil {
			t.Fatalf("expected DPJP Ranap allowed on UpdatePenilaianMedisRanapKandungan, got %v", err)
		}
		if err := svc.HapusPenilaianMedisRanapKandungan(context.Background(), "DR_DPJP", noRawat); err != nil {
			t.Fatalf("expected DPJP Ranap allowed on HapusPenilaianMedisRanapKandungan, got %v", err)
		}

		// Dokter registrasi diizinkan
		repo.detailRanapKandunganData = &PenilaianMedisRanapKandungan{NoRawat: noRawat, KodeDokter: "DR_REG"}
		if _, err := svc.SimpanPenilaianMedisRanapKandungan(context.Background(), "DR_REG", noRawat, simpanReq); err != nil {
			t.Fatalf("expected registration doctor allowed on SimpanPenilaianMedisRanapKandungan, got %v", err)
		}
	})
}

func TestPenilaianMedis_WaktuAcuanRalan24Jam(t *testing.T) {
	now := time.Now()
	noRawat := "2026/04/22/000150"
	ts := now.Add(-1 * time.Hour).Format("2006-01-02 15:04:05")
	makeReq := func() SimpanPenilaianMedisRalanRequest {
		return SimpanPenilaianMedisRalanRequest{
			NoRawat: noRawat,
			DataPenilaianMedisRalan: DataPenilaianMedisRalan{
				TanggalPenilaian: ts,
				KeluhanUtama:     "Demam",
				Diagnosis:        "Febris",
				TataLaksana:      "PCT",
			},
		}
	}

	t.Run("Diizinkan bila >24j dari registrasi tetapi <=24j dari pemberian_obat", func(t *testing.T) {
		reg30h := now.Add(-30 * time.Hour)
		acuan10h := now.Add(-10 * time.Hour)
		called := false
		rj := &mockRawatJalanService{
			tglReg: reg30h.Format("2006-01-02"),
			jamReg: reg30h.Format("15:04:05"),
			exists: true,
			getWaktuAcuanRalanFn: func(ctx context.Context, nr string, waktuRegistrasi time.Time) (time.Time, string, error) {
				called = true
				return acuan10h, "pemberian_obat", nil
			},
		}
		repo := &mockRepository{detailData: &PenilaianMedisRalan{NoRawat: noRawat}}
		svc := NewService(repo, rj, &mockRawatInapService{}, 48, logger.New())
		if _, err := svc.SimpanPenilaianMedisRalan(context.Background(), "DR001", noRawat, makeReq()); err != nil {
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
			tglReg: reg30h.Format("2006-01-02"),
			jamReg: reg30h.Format("15:04:05"),
			exists: true,
			getWaktuAcuanRalanFn: func(ctx context.Context, nr string, waktuRegistrasi time.Time) (time.Time, string, error) {
				return acuan12h, "pemeriksaan_ralan", nil
			},
		}
		repo := &mockRepository{detailData: &PenilaianMedisRalan{NoRawat: noRawat}}
		svc := NewService(repo, rj, &mockRawatInapService{}, 48, logger.New())
		if _, err := svc.SimpanPenilaianMedisRalan(context.Background(), "DR001", noRawat, makeReq()); err != nil {
			t.Fatalf("expected allowed within 24h from pemeriksaan_ralan, got %v", err)
		}
	})

	t.Run("Ditolak 403 bila >24j dari pemeriksaan_ralan dan log detail memuat sumber serta waktu acuan", func(t *testing.T) {
		reg40h := now.Add(-40 * time.Hour)
		acuan26h := now.Add(-26 * time.Hour)
		rj := &mockRawatJalanService{
			tglReg: reg40h.Format("2006-01-02"),
			jamReg: reg40h.Format("15:04:05"),
			exists: true,
			getWaktuAcuanRalanFn: func(ctx context.Context, nr string, waktuRegistrasi time.Time) (time.Time, string, error) {
				return acuan26h, "pemeriksaan_ralan", nil
			},
		}
		repo := &mockRepository{detailData: &PenilaianMedisRalan{NoRawat: noRawat}}
		svc := NewService(repo, rj, &mockRawatInapService{}, 48, logger.New())
		_, err := svc.SimpanPenilaianMedisRalan(context.Background(), "DR001", noRawat, makeReq())
		var fErr *apperror.ForbiddenError
		if !errors.As(err, &fErr) {
			t.Fatalf("expected ForbiddenError, got %T (%v)", err, err)
		}
		if !strings.Contains(fErr.LogDetail, "pemeriksaan_ralan") || !strings.Contains(fErr.LogDetail, acuan26h.Format("2006-01-02 15:04:05")) {
			t.Fatalf("expected LogDetail to contain sumberAcuan and waktuAcuan, got %q", fErr.LogDetail)
		}
	})

	t.Run("Error dari GetWaktuAcuanRalan dipropagasi", func(t *testing.T) {
		reg30h := now.Add(-30 * time.Hour)
		expectedErr := errors.New("db waktu acuan down")
		rj := &mockRawatJalanService{
			tglReg: reg30h.Format("2006-01-02"),
			jamReg: reg30h.Format("15:04:05"),
			exists: true,
			getWaktuAcuanRalanFn: func(ctx context.Context, nr string, waktuRegistrasi time.Time) (time.Time, string, error) {
				return time.Time{}, "", expectedErr
			},
		}
		repo := &mockRepository{detailData: &PenilaianMedisRalan{NoRawat: noRawat}}
		svc := NewService(repo, rj, &mockRawatInapService{}, 48, logger.New())
		_, err := svc.SimpanPenilaianMedisRalan(context.Background(), "DR001", noRawat, makeReq())
		if !errors.Is(err, expectedErr) {
			t.Fatalf("expected error %v, got %v", expectedErr, err)
		}
	})

	t.Run("Langsung lolos tanpa memanggil GetWaktuAcuanRalan bila <=24j dari registrasi", func(t *testing.T) {
		reg2h := now.Add(-2 * time.Hour)
		called := false
		rj := &mockRawatJalanService{
			tglReg: reg2h.Format("2006-01-02"),
			jamReg: reg2h.Format("15:04:05"),
			exists: true,
			getWaktuAcuanRalanFn: func(ctx context.Context, nr string, waktuRegistrasi time.Time) (time.Time, string, error) {
				called = true
				return time.Time{}, "", errors.New("should not be called")
			},
		}
		repo := &mockRepository{detailData: &PenilaianMedisRalan{NoRawat: noRawat}}
		svc := NewService(repo, rj, &mockRawatInapService{}, 48, logger.New())
		if _, err := svc.SimpanPenilaianMedisRalan(context.Background(), "DR001", noRawat, makeReq()); err != nil {
			t.Fatalf("expected allowed within 24h from registration, got %v", err)
		}
		if called {
			t.Fatal("expected GetWaktuAcuanRalan NOT to be called when registration <= 24h")
		}
	})
}
