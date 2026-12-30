package laboratorium_test

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"erm-dokter/internal/berkasdigital"
	"erm-dokter/internal/laboratorium"
	"erm-dokter/internal/pkg/logger"
	"erm-dokter/internal/rawatinap"
	"erm-dokter/internal/rawatjalan"
	"erm-dokter/internal/shared"
	"erm-dokter/internal/shared/apperror"
	"erm-dokter/internal/tindakan"
)

type mockRepository struct {
	daftarHasilLabPKFn     func(ctx context.Context, noRawat string, statusLanjut shared.StatusLanjut, filter laboratorium.FilterRiwayatLab) ([]laboratorium.HasilLaboratorium, int, error)
	daftarHasilLabPKByRMFn func(ctx context.Context, noRM string, statusLanjut shared.StatusLanjut, filter laboratorium.FilterRiwayatLab) ([]laboratorium.HasilLaboratorium, int, error)
	detailHasilLabPKFn     func(ctx context.Context, noRawat string, statusLanjut shared.StatusLanjut, kodeTindakan string, tanggalPeriksa string, jamPeriksa string) (*laboratorium.HasilLaboratorium, error)

	daftarHasilLabPAFn     func(ctx context.Context, noRawat string, statusLanjut shared.StatusLanjut, filter laboratorium.FilterRiwayatLab) ([]laboratorium.HasilLaboratorium, int, error)
	daftarHasilLabPAByRMFn func(ctx context.Context, noRM string, statusLanjut shared.StatusLanjut, filter laboratorium.FilterRiwayatLab) ([]laboratorium.HasilLaboratorium, int, error)
	detailHasilLabPAFn     func(ctx context.Context, noRawat string, statusLanjut shared.StatusLanjut, kodeTindakan string, tanggalPeriksa string, jamPeriksa string) (*laboratorium.HasilLaboratorium, error)

	daftarHasilLabMBFn     func(ctx context.Context, noRawat string, statusLanjut shared.StatusLanjut, filter laboratorium.FilterRiwayatLab) ([]laboratorium.HasilLaboratorium, int, error)
	daftarHasilLabMBByRMFn func(ctx context.Context, noRM string, statusLanjut shared.StatusLanjut, filter laboratorium.FilterRiwayatLab) ([]laboratorium.HasilLaboratorium, int, error)
	detailHasilLabMBFn     func(ctx context.Context, noRawat string, statusLanjut shared.StatusLanjut, kodeTindakan string, tanggalPeriksa string, jamPeriksa string) (*laboratorium.HasilLaboratorium, error)

	getTemplateIDsByTindakanFn func(ctx context.Context, listKodeTindakan []string) (map[string][]int, error)

	simpanPermintaanLabPKFn     func(ctx context.Context, noRawat string, kodeDokter string, statusLanjut shared.StatusLanjut, req laboratorium.SimpanPermintaanLabPKRequest, kodeTindakanList []string, templateMap map[string][]int) (string, error)
	daftarPermintaanLabPKFn     func(ctx context.Context, noRawat string, statusLanjut shared.StatusLanjut) ([]laboratorium.PermintaanLabPK, error)
	daftarPermintaanLabPKByRMFn func(ctx context.Context, noRkmMedis string, statusLanjut shared.StatusLanjut, filter laboratorium.FilterRiwayatLab) ([]laboratorium.PermintaanLabPK, int, error)
	detailPermintaanLabPKFn     func(ctx context.Context, noPermintaan string) (*laboratorium.DetailPermintaanLabPK, error)
	updatePermintaanLabPKFn     func(ctx context.Context, noPermintaan string, req laboratorium.SimpanPermintaanLabPKRequest, kodeTindakanList []string, templateMap map[string][]int) error
	hapusPermintaanLabPKFn      func(ctx context.Context, noPermintaan string) error

	simpanPermintaanLabPAFn     func(ctx context.Context, noRawat string, kodeDokter string, statusLanjut shared.StatusLanjut, req laboratorium.SimpanPermintaanLabPARequest, kodeTindakanList []string) (string, error)
	daftarPermintaanLabPAFn     func(ctx context.Context, noRawat string, statusLanjut shared.StatusLanjut) ([]laboratorium.PermintaanLabPA, error)
	daftarPermintaanLabPAByRMFn func(ctx context.Context, noRkmMedis string, statusLanjut shared.StatusLanjut, filter laboratorium.FilterRiwayatLab) ([]laboratorium.PermintaanLabPA, int, error)
	detailPermintaanLabPAFn     func(ctx context.Context, noPermintaan string) (*laboratorium.DetailPermintaanLabPA, error)
	updatePermintaanLabPAFn     func(ctx context.Context, noPermintaan string, req laboratorium.SimpanPermintaanLabPARequest, kodeTindakanList []string) error
	hapusPermintaanLabPAFn      func(ctx context.Context, noPermintaan string) error

	simpanPermintaanLabMBFn     func(ctx context.Context, noRawat string, kodeDokter string, statusLanjut shared.StatusLanjut, req laboratorium.SimpanPermintaanLabMBRequest, kodeTindakanList []string, templateMap map[string][]int) (string, error)
	daftarPermintaanLabMBFn     func(ctx context.Context, noRawat string, statusLanjut shared.StatusLanjut) ([]laboratorium.PermintaanLabMB, error)
	daftarPermintaanLabMBByRMFn func(ctx context.Context, noRkmMedis string, statusLanjut shared.StatusLanjut, filter laboratorium.FilterRiwayatLab) ([]laboratorium.PermintaanLabMB, int, error)
	detailPermintaanLabMBFn     func(ctx context.Context, noPermintaan string) (*laboratorium.DetailPermintaanLabMB, error)
	updatePermintaanLabMBFn     func(ctx context.Context, noPermintaan string, req laboratorium.SimpanPermintaanLabMBRequest, kodeTindakanList []string, templateMap map[string][]int) error
	hapusPermintaanLabMBFn      func(ctx context.Context, noPermintaan string) error
}

func (m *mockRepository) DaftarHasilLabPK(ctx context.Context, noRawat string, statusLanjut shared.StatusLanjut, filter laboratorium.FilterRiwayatLab) ([]laboratorium.HasilLaboratorium, int, error) {
	if m.daftarHasilLabPKFn != nil {
		return m.daftarHasilLabPKFn(ctx, noRawat, statusLanjut, filter)
	}
	return nil, 0, nil
}

func (m *mockRepository) DaftarHasilLabPKByRM(ctx context.Context, noRM string, statusLanjut shared.StatusLanjut, filter laboratorium.FilterRiwayatLab) ([]laboratorium.HasilLaboratorium, int, error) {
	if m.daftarHasilLabPKByRMFn != nil {
		return m.daftarHasilLabPKByRMFn(ctx, noRM, statusLanjut, filter)
	}
	return nil, 0, nil
}

func (m *mockRepository) DetailHasilLabPK(ctx context.Context, noRawat string, statusLanjut shared.StatusLanjut, kodeTindakan string, tanggalPeriksa string, jamPeriksa string) (*laboratorium.HasilLaboratorium, error) {
	if m.detailHasilLabPKFn != nil {
		return m.detailHasilLabPKFn(ctx, noRawat, statusLanjut, kodeTindakan, tanggalPeriksa, jamPeriksa)
	}
	return nil, nil
}

func (m *mockRepository) DaftarHasilLabPA(ctx context.Context, noRawat string, statusLanjut shared.StatusLanjut, filter laboratorium.FilterRiwayatLab) ([]laboratorium.HasilLaboratorium, int, error) {
	if m.daftarHasilLabPAFn != nil {
		return m.daftarHasilLabPAFn(ctx, noRawat, statusLanjut, filter)
	}
	return nil, 0, nil
}

func (m *mockRepository) DaftarHasilLabPAByRM(ctx context.Context, noRM string, statusLanjut shared.StatusLanjut, filter laboratorium.FilterRiwayatLab) ([]laboratorium.HasilLaboratorium, int, error) {
	if m.daftarHasilLabPAByRMFn != nil {
		return m.daftarHasilLabPAByRMFn(ctx, noRM, statusLanjut, filter)
	}
	return nil, 0, nil
}

func (m *mockRepository) DetailHasilLabPA(ctx context.Context, noRawat string, statusLanjut shared.StatusLanjut, kodeTindakan string, tanggalPeriksa string, jamPeriksa string) (*laboratorium.HasilLaboratorium, error) {
	if m.detailHasilLabPAFn != nil {
		return m.detailHasilLabPAFn(ctx, noRawat, statusLanjut, kodeTindakan, tanggalPeriksa, jamPeriksa)
	}
	return nil, nil
}

func (m *mockRepository) DaftarHasilLabMB(ctx context.Context, noRawat string, statusLanjut shared.StatusLanjut, filter laboratorium.FilterRiwayatLab) ([]laboratorium.HasilLaboratorium, int, error) {
	if m.daftarHasilLabMBFn != nil {
		return m.daftarHasilLabMBFn(ctx, noRawat, statusLanjut, filter)
	}
	return nil, 0, nil
}

func (m *mockRepository) DaftarHasilLabMBByRM(ctx context.Context, noRM string, statusLanjut shared.StatusLanjut, filter laboratorium.FilterRiwayatLab) ([]laboratorium.HasilLaboratorium, int, error) {
	if m.daftarHasilLabMBByRMFn != nil {
		return m.daftarHasilLabMBByRMFn(ctx, noRM, statusLanjut, filter)
	}
	return nil, 0, nil
}

func (m *mockRepository) DetailHasilLabMB(ctx context.Context, noRawat string, statusLanjut shared.StatusLanjut, kodeTindakan string, tanggalPeriksa string, jamPeriksa string) (*laboratorium.HasilLaboratorium, error) {
	if m.detailHasilLabMBFn != nil {
		return m.detailHasilLabMBFn(ctx, noRawat, statusLanjut, kodeTindakan, tanggalPeriksa, jamPeriksa)
	}
	return nil, nil
}

func (m *mockRepository) GetTemplateIDsByTindakan(ctx context.Context, listKodeTindakan []string) (map[string][]int, error) {
	if m.getTemplateIDsByTindakanFn != nil {
		return m.getTemplateIDsByTindakanFn(ctx, listKodeTindakan)
	}
	return map[string][]int{}, nil
}

func (m *mockRepository) SimpanPermintaanLabPK(ctx context.Context, noRawat string, kodeDokter string, statusLanjut shared.StatusLanjut, req laboratorium.SimpanPermintaanLabPKRequest, kodeTindakanList []string, templateMap map[string][]int) (string, error) {
	if m.simpanPermintaanLabPKFn != nil {
		return m.simpanPermintaanLabPKFn(ctx, noRawat, kodeDokter, statusLanjut, req, kodeTindakanList, templateMap)
	}
	return "", nil
}

func (m *mockRepository) DaftarPermintaanLabPK(ctx context.Context, noRawat string, statusLanjut shared.StatusLanjut) ([]laboratorium.PermintaanLabPK, error) {
	if m.daftarPermintaanLabPKFn != nil {
		return m.daftarPermintaanLabPKFn(ctx, noRawat, statusLanjut)
	}
	return nil, nil
}

func (m *mockRepository) DaftarPermintaanLabPKByRM(ctx context.Context, noRkmMedis string, statusLanjut shared.StatusLanjut, filter laboratorium.FilterRiwayatLab) ([]laboratorium.PermintaanLabPK, int, error) {
	if m.daftarPermintaanLabPKByRMFn != nil {
		return m.daftarPermintaanLabPKByRMFn(ctx, noRkmMedis, statusLanjut, filter)
	}
	return nil, 0, nil
}

func (m *mockRepository) DetailPermintaanLabPK(ctx context.Context, noPermintaan string) (*laboratorium.DetailPermintaanLabPK, error) {
	if m.detailPermintaanLabPKFn != nil {
		return m.detailPermintaanLabPKFn(ctx, noPermintaan)
	}
	return nil, nil
}

func (m *mockRepository) HapusPermintaanLabPK(ctx context.Context, noPermintaan string) error {
	if m.hapusPermintaanLabPKFn != nil {
		return m.hapusPermintaanLabPKFn(ctx, noPermintaan)
	}
	return nil
}

func (m *mockRepository) SimpanPermintaanLabPA(ctx context.Context, noRawat string, kodeDokter string, statusLanjut shared.StatusLanjut, req laboratorium.SimpanPermintaanLabPARequest, kodeTindakanList []string) (string, error) {
	if m.simpanPermintaanLabPAFn != nil {
		return m.simpanPermintaanLabPAFn(ctx, noRawat, kodeDokter, statusLanjut, req, kodeTindakanList)
	}
	return "", nil
}

func (m *mockRepository) DaftarPermintaanLabPA(ctx context.Context, noRawat string, statusLanjut shared.StatusLanjut) ([]laboratorium.PermintaanLabPA, error) {
	if m.daftarPermintaanLabPAFn != nil {
		return m.daftarPermintaanLabPAFn(ctx, noRawat, statusLanjut)
	}
	return nil, nil
}

func (m *mockRepository) DaftarPermintaanLabPAByRM(ctx context.Context, noRkmMedis string, statusLanjut shared.StatusLanjut, filter laboratorium.FilterRiwayatLab) ([]laboratorium.PermintaanLabPA, int, error) {
	if m.daftarPermintaanLabPAByRMFn != nil {
		return m.daftarPermintaanLabPAByRMFn(ctx, noRkmMedis, statusLanjut, filter)
	}
	return nil, 0, nil
}

func (m *mockRepository) DetailPermintaanLabPA(ctx context.Context, noPermintaan string) (*laboratorium.DetailPermintaanLabPA, error) {
	if m.detailPermintaanLabPAFn != nil {
		return m.detailPermintaanLabPAFn(ctx, noPermintaan)
	}
	return nil, nil
}

func (m *mockRepository) HapusPermintaanLabPA(ctx context.Context, noPermintaan string) error {
	if m.hapusPermintaanLabPAFn != nil {
		return m.hapusPermintaanLabPAFn(ctx, noPermintaan)
	}
	return nil
}

func (m *mockRepository) SimpanPermintaanLabMB(ctx context.Context, noRawat string, kodeDokter string, statusLanjut shared.StatusLanjut, req laboratorium.SimpanPermintaanLabMBRequest, kodeTindakanList []string, templateMap map[string][]int) (string, error) {
	if m.simpanPermintaanLabMBFn != nil {
		return m.simpanPermintaanLabMBFn(ctx, noRawat, kodeDokter, statusLanjut, req, kodeTindakanList, templateMap)
	}
	return "", nil
}

func (m *mockRepository) DaftarPermintaanLabMB(ctx context.Context, noRawat string, statusLanjut shared.StatusLanjut) ([]laboratorium.PermintaanLabMB, error) {
	if m.daftarPermintaanLabMBFn != nil {
		return m.daftarPermintaanLabMBFn(ctx, noRawat, statusLanjut)
	}
	return nil, nil
}

func (m *mockRepository) DaftarPermintaanLabMBByRM(ctx context.Context, noRkmMedis string, statusLanjut shared.StatusLanjut, filter laboratorium.FilterRiwayatLab) ([]laboratorium.PermintaanLabMB, int, error) {
	if m.daftarPermintaanLabMBByRMFn != nil {
		return m.daftarPermintaanLabMBByRMFn(ctx, noRkmMedis, statusLanjut, filter)
	}
	return nil, 0, nil
}

func (m *mockRepository) DetailPermintaanLabMB(ctx context.Context, noPermintaan string) (*laboratorium.DetailPermintaanLabMB, error) {
	if m.detailPermintaanLabMBFn != nil {
		return m.detailPermintaanLabMBFn(ctx, noPermintaan)
	}
	return nil, nil
}

func (m *mockRepository) HapusPermintaanLabMB(ctx context.Context, noPermintaan string) error {
	if m.hapusPermintaanLabMBFn != nil {
		return m.hapusPermintaanLabMBFn(ctx, noPermintaan)
	}
	return nil
}

func (m *mockRepository) UpdatePermintaanLabPK(ctx context.Context, noPermintaan string, req laboratorium.SimpanPermintaanLabPKRequest, kodeTindakanList []string, templateMap map[string][]int) error {
	if m.updatePermintaanLabPKFn != nil {
		return m.updatePermintaanLabPKFn(ctx, noPermintaan, req, kodeTindakanList, templateMap)
	}
	return nil
}

func (m *mockRepository) UpdatePermintaanLabPA(ctx context.Context, noPermintaan string, req laboratorium.SimpanPermintaanLabPARequest, kodeTindakanList []string) error {
	if m.updatePermintaanLabPAFn != nil {
		return m.updatePermintaanLabPAFn(ctx, noPermintaan, req, kodeTindakanList)
	}
	return nil
}

func (m *mockRepository) UpdatePermintaanLabMB(ctx context.Context, noPermintaan string, req laboratorium.SimpanPermintaanLabMBRequest, kodeTindakanList []string, templateMap map[string][]int) error {
	if m.updatePermintaanLabMBFn != nil {
		return m.updatePermintaanLabMBFn(ctx, noPermintaan, req, kodeTindakanList, templateMap)
	}
	return nil
}

type mockBerkasService struct {
	getBerkasByNoRawatFn func(ctx context.Context, noRawat string, kodeList []string) ([]berkasdigital.BerkasDigitalPerawatan, error)
	buildFullURLFn       func(lokasiFile string) string
}

func (m *mockBerkasService) GetMasterBerkas(ctx context.Context) ([]berkasdigital.MasterBerkasDigital, error) {
	return nil, nil
}

func (m *mockBerkasService) GetBerkasByNoRawat(ctx context.Context, noRawat string, kodeList []string) ([]berkasdigital.BerkasDigitalPerawatan, error) {
	if m.getBerkasByNoRawatFn != nil {
		return m.getBerkasByNoRawatFn(ctx, noRawat, kodeList)
	}
	return nil, nil
}

func (m *mockBerkasService) GetBerkasStream(ctx context.Context, targetURL string) (*berkasdigital.BerkasStream, error) {
	return nil, nil
}

func (m *mockBerkasService) BuildFullURL(lokasiFile string) string {
	if m.buildFullURLFn != nil {
		return m.buildFullURLFn(lokasiFile)
	}
	return testURLBerkas + lokasiFile
}

type mockRawatJalanService struct {
	rawatjalan.Service
	getWaktuRegistrasiFn func(ctx context.Context, noRawat string) (tanggal string, jam string, exists bool, err error)
	getWaktuAcuanRalanFn func(ctx context.Context, noRawat string, waktuRegistrasi time.Time) (time.Time, string, error)
	getInfoRegistrasiFn  func(ctx context.Context, noRawat string) (*rawatjalan.InfoRegistrasiPasien, error)
	cekAksesKunjunganFn  func(ctx context.Context, noRawat string, kodeDokter string) (bool, bool, error)
}

func (m *mockRawatJalanService) GetWaktuAcuanRalan(ctx context.Context, noRawat string, waktuRegistrasi time.Time) (time.Time, string, error) {
	if m.getWaktuAcuanRalanFn != nil {
		return m.getWaktuAcuanRalanFn(ctx, noRawat, waktuRegistrasi)
	}
	return waktuRegistrasi, "registrasi", nil
}

func (m *mockRawatJalanService) CekAksesKunjungan(ctx context.Context, noRawat string, kodeDokter string) (bool, bool, error) {
	if m.cekAksesKunjunganFn != nil {
		return m.cekAksesKunjunganFn(ctx, noRawat, kodeDokter)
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

func (m *mockRawatJalanService) GetWaktuRegistrasi(ctx context.Context, noRawat string) (tanggal string, jam string, exists bool, err error) {
	if m.getWaktuRegistrasiFn != nil {
		return m.getWaktuRegistrasiFn(ctx, noRawat)
	}
	now := time.Now().Add(-2 * time.Hour)
	return now.Format("2006-01-02"), now.Format("15:04:05"), true, nil
}

func (m *mockRawatJalanService) GetInfoRegistrasi(ctx context.Context, noRawat string) (*rawatjalan.InfoRegistrasiPasien, error) {
	if m.getInfoRegistrasiFn != nil {
		return m.getInfoRegistrasiFn(ctx, noRawat)
	}
	now := time.Now().Add(-2 * time.Hour)
	tgl := now.Format("2006-01-02")
	jam := now.Format("15:04:05")
	if m.getWaktuRegistrasiFn != nil {
		t, j, exists, err := m.getWaktuRegistrasiFn(ctx, noRawat)
		if err != nil {
			return nil, err
		}
		if !exists {
			return nil, apperror.NewNotFoundError("Data kunjungan pasien tidak ditemukan")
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
	cekStatusKamarInapFn     func(ctx context.Context, noRawat string) (bool, bool, error)
	getWaktuKeluarTerakhirFn func(ctx context.Context, noRawat string) (string, string, error)
}

func (m *mockRawatInapService) CekStatusKamarInap(ctx context.Context, noRawat string) (bool, bool, error) {
	if m.cekStatusKamarInapFn != nil {
		return m.cekStatusKamarInapFn(ctx, noRawat)
	}
	return false, false, nil
}

func (m *mockRawatInapService) GetWaktuKeluarTerakhir(ctx context.Context, noRawat string) (string, string, error) {
	if m.getWaktuKeluarTerakhirFn != nil {
		return m.getWaktuKeluarTerakhirFn(ctx, noRawat)
	}
	return "", "", nil
}

type mockTindakanService struct {
	tindakan.Service
	cekKeberadaanTindakanLabFn func(ctx context.Context, kategori shared.KategoriLab, listKodeTindakan []string) (map[string]bool, error)
	cekKeberadaanTemplateLabFn func(ctx context.Context, listKodeTindakan []string, templateMap map[string][]int) (map[string]map[int]bool, error)
}

func (m *mockTindakanService) CekKeberadaanTindakanLab(ctx context.Context, kategori shared.KategoriLab, listKodeTindakan []string) (map[string]bool, error) {
	if m.cekKeberadaanTindakanLabFn != nil {
		return m.cekKeberadaanTindakanLabFn(ctx, kategori, listKodeTindakan)
	}
	res := make(map[string]bool)
	for _, k := range listKodeTindakan {
		res[k] = true
	}
	return res, nil
}

func (m *mockTindakanService) CekKeberadaanTemplateLab(ctx context.Context, listKodeTindakan []string, templateMap map[string][]int) (map[string]map[int]bool, error) {
	if m.cekKeberadaanTemplateLabFn != nil {
		return m.cekKeberadaanTemplateLabFn(ctx, listKodeTindakan, templateMap)
	}
	res := make(map[string]map[int]bool)
	for _, k := range listKodeTindakan {
		res[k] = make(map[int]bool)
		for _, id := range templateMap[k] {
			res[k][id] = true
		}
	}
	return res, nil
}

const testURLBerkas = "http://berkasrawat.example.com/webapps/berkasrawat/"

func TestService_GetRiwayatLabKunjungan_PK_Success(t *testing.T) {
	log := logger.New()
	mockRepo := &mockRepository{
		daftarHasilLabPKFn: func(ctx context.Context, noRawat string, statusLanjut shared.StatusLanjut, filter laboratorium.FilterRiwayatLab) ([]laboratorium.HasilLaboratorium, int, error) {
			if noRawat != "2026/04/22/000001" {
				t.Errorf("Expected noRawat 2026/04/22/000001, got %s", noRawat)
			}
			return []laboratorium.HasilLaboratorium{
				{
					NoRawat:        "2026/04/22/000001",
					KodeTindakan:   "LAB001",
					NamaTindakan:   "DARAH LENGKAP",
					Kategori:       "PK",
					Status:         "Ralan",
					TanggalPeriksa: "2026-04-22",
					JamPeriksa:     "10:00:00",
					DokterPerujuk: laboratorium.DokterInfo{
						KodeDokter: "DR001",
						NamaDokter: "dr. Budi",
					},
					DokterPJ: laboratorium.DokterInfo{
						KodeDokter: "DR002",
						NamaDokter: "dr. Budi, Sp.PK",
					},
					Petugas: laboratorium.PetugasInfo{
						Nip:  "P001",
						Nama: "Siti Analis",
					},
					DetailPK: []laboratorium.ItemHasilLabPK{
						{
							IdTemplate:      "101",
							NamaPemeriksaan: "Hemoglobin",
							Nilai:           "14.2",
							Satuan:          "g/dL",
							NilaiRujukan:    "13.5 - 17.5",
							Keterangan:      "Normal",
						},
					},
				},
			}, 1, nil
		},
	}
	mockBerkas := &mockBerkasService{
		getBerkasByNoRawatFn: func(ctx context.Context, noRawat string, kodeList []string) ([]berkasdigital.BerkasDigitalPerawatan, error) {
			return []berkasdigital.BerkasDigitalPerawatan{}, nil
		},
	}
	mockRawatJalan := &mockRawatJalanService{}
	mockRawatInap := &mockRawatInapService{}
	mockTindakan := &mockTindakanService{}

	svc := laboratorium.NewService(mockRepo, mockBerkas, mockRawatJalan, mockRawatInap, mockTindakan, 48, testURLBerkas, []string{"005"}, []string{"015"}, []string{"010"}, log)

	res, meta, err := svc.GetRiwayatLabKunjungan(context.Background(), shared.KategoriLabPK, "2026/04/22/000001", shared.StatusLanjut("Semua"), laboratorium.FilterRiwayatLab{Page: 1, Limit: 5})
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if len(res.HasilPemeriksaan) != 1 {
		t.Fatalf("Expected 1 result, got %d", len(res.HasilPemeriksaan))
	}

	if meta.TotalRecords != 1 {
		t.Errorf("Expected total records 1, got %d", meta.TotalRecords)
	}

	item := res.HasilPemeriksaan[0]
	if item.NamaTindakan != "DARAH LENGKAP" || len(item.DetailPK) != 1 {
		t.Errorf("Unexpected mapped item: %+v", item)
	}
	if item.DetailPK[0].NamaPemeriksaan != "Hemoglobin" || item.DetailPK[0].Nilai != "14.2" {
		t.Errorf("Unexpected detail PK: %+v", item.DetailPK[0])
	}
}

func TestService_GetRiwayatLabKunjungan_PA_Success_WithBerkas(t *testing.T) {
	log := logger.New()
	mockRepo := &mockRepository{
		daftarHasilLabPAFn: func(ctx context.Context, noRawat string, statusLanjut shared.StatusLanjut, filter laboratorium.FilterRiwayatLab) ([]laboratorium.HasilLaboratorium, int, error) {
			return []laboratorium.HasilLaboratorium{
				{
					NoRawat:        "2026/04/22/000002",
					KodeTindakan:   "PA001",
					NamaTindakan:   "BIOPSI JARINGAN",
					Kategori:       "PA",
					Status:         "Ranap",
					TanggalPeriksa: "2026-04-22",
					JamPeriksa:     "11:00:00",
					DokterPerujuk: laboratorium.DokterInfo{
						KodeDokter: "DR001",
						NamaDokter: "dr. Budi",
					},
					DokterPJ: laboratorium.DokterInfo{
						KodeDokter: "DR003",
						NamaDokter: "dr. Ratna, Sp.PA",
					},
					Petugas: laboratorium.PetugasInfo{
						Nip:  "P002",
						Nama: "Agus Analis",
					},
					DetailPA: &laboratorium.HasilLabPA{
						DiagnosaKlinik: "Tumor Coli",
						Makroskopis:    "Jaringan kenyal...",
						Mikroskopis:    "Tampak sel atipik...",
						Kesimpulan:     "Adenocarcinoma",
						Kesan:          "Maligna",
					},
				},
			}, 1, nil
		},
	}
	mockBerkas := &mockBerkasService{
		getBerkasByNoRawatFn: func(ctx context.Context, noRawat string, kodeList []string) ([]berkasdigital.BerkasDigitalPerawatan, error) {
			return []berkasdigital.BerkasDigitalPerawatan{
				{
					Kode:       "015",
					NamaBerkas: "Hasil PA FNAB",
					LokasiFile: "pages/upload/fnab_hasil.pdf",
				},
			}, nil
		},
	}
	mockRawatJalan := &mockRawatJalanService{}
	mockRawatInap := &mockRawatInapService{}
	mockTindakan := &mockTindakanService{}

	svc := laboratorium.NewService(mockRepo, mockBerkas, mockRawatJalan, mockRawatInap, mockTindakan, 48, testURLBerkas, []string{"005"}, []string{"015"}, []string{"010"}, log)

	res, _, err := svc.GetRiwayatLabKunjungan(context.Background(), shared.KategoriLabPA, "2026/04/22/000002", shared.StatusLanjutRawatInap, laboratorium.FilterRiwayatLab{Page: 1, Limit: 5})
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if len(res.HasilPemeriksaan) != 1 || res.HasilPemeriksaan[0].DetailPA == nil {
		t.Fatalf("Expected 1 PA result with DetailPA, got %+v", res)
	}

	if res.HasilPemeriksaan[0].DetailPA.Kesimpulan != "Adenocarcinoma" {
		t.Errorf("Expected Kesimpulan 'Adenocarcinoma', got %s", res.HasilPemeriksaan[0].DetailPA.Kesimpulan)
	}

	if len(res.BerkasDigital) != 1 {
		t.Fatalf("Expected 1 berkas digital, got %d", len(res.BerkasDigital))
	}
}

func TestService_GetDetailHasilLab_Success(t *testing.T) {
	log := logger.New()
	mockRepo := &mockRepository{
		detailHasilLabPKFn: func(ctx context.Context, noRawat string, statusLanjut shared.StatusLanjut, kodeTindakan, tanggalPeriksa, jamPeriksa string) (*laboratorium.HasilLaboratorium, error) {
			return &laboratorium.HasilLaboratorium{
				NoRawat:        noRawat,
				KodeTindakan:   kodeTindakan,
				NamaTindakan:   "DARAH LENGKAP",
				Kategori:       "PK",
				Status:         string(statusLanjut),
				TanggalPeriksa: tanggalPeriksa,
				JamPeriksa:     jamPeriksa,
			}, nil
		},
	}
	mockBerkas := &mockBerkasService{}
	mockRawatJalan := &mockRawatJalanService{}
	mockRawatInap := &mockRawatInapService{}
	mockTindakan := &mockTindakanService{}

	svc := laboratorium.NewService(mockRepo, mockBerkas, mockRawatJalan, mockRawatInap, mockTindakan, 48, testURLBerkas, []string{"005"}, []string{"015"}, []string{"010"}, log)
	detail, err := svc.GetDetailHasilLab(context.Background(), shared.KategoriLabPK, "2026/04/22/000001", shared.StatusLanjutRawatJalan, "LAB001", "2026-04-22", "10:00:00")
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if detail.NamaTindakan != "DARAH LENGKAP" {
		t.Errorf("Expected NamaTindakan 'DARAH LENGKAP', got %s", detail.NamaTindakan)
	}
}

func TestService_GetDetailHasilLab_NotFound(t *testing.T) {
	log := logger.New()
	mockRepo := &mockRepository{
		detailHasilLabPKFn: func(ctx context.Context, noRawat string, statusLanjut shared.StatusLanjut, kodeTindakan, tanggalPeriksa, jamPeriksa string) (*laboratorium.HasilLaboratorium, error) {
			return nil, sql.ErrNoRows
		},
	}
	mockBerkas := &mockBerkasService{}
	mockRawatJalan := &mockRawatJalanService{}
	mockRawatInap := &mockRawatInapService{}
	mockTindakan := &mockTindakanService{}

	svc := laboratorium.NewService(mockRepo, mockBerkas, mockRawatJalan, mockRawatInap, mockTindakan, 48, testURLBerkas, []string{"005"}, []string{"015"}, []string{"010"}, log)
	_, err := svc.GetDetailHasilLab(context.Background(), shared.KategoriLabPK, "2026/04/22/000001", shared.StatusLanjutRawatJalan, "LAB001", "2026-04-22", "10:00:00")
	if err == nil {
		t.Fatalf("Expected error, got nil")
	}

	var notFound *apperror.NotFoundError
	if !errors.As(err, &notFound) {
		t.Errorf("Expected NotFoundError, got %T: %v", err, err)
	}
}

func TestService_PermintaanLabPK_BusinessScenarios(t *testing.T) {
	log := logger.New()
	mockBerkas := &mockBerkasService{}
	mockRawatInapDefault := &mockRawatInapService{}

	nowStr := time.Now().Format("2006-01-02")
	jamNowStr := time.Now().Format("15:04:05")
	tglKemarinStr := time.Now().Add(-2 * time.Hour).Format("2006-01-02")
	jamKemarinStr := time.Now().Add(-2 * time.Hour).Format("15:04:05")

	t.Run("Sukses Simpan Permintaan Lab PK Ralan dengan Template", func(t *testing.T) {
		mockRepo := &mockRepository{
			simpanPermintaanLabPKFn: func(ctx context.Context, noRawat, kodeDokter string, statusLanjut shared.StatusLanjut, req laboratorium.SimpanPermintaanLabPKRequest, kodeTindakanList []string, templateMap map[string][]int) (string, error) {
				return "PK202609030001", nil
			},
			detailPermintaanLabPKFn: func(ctx context.Context, noPermintaan string) (*laboratorium.DetailPermintaanLabPK, error) {
				return &laboratorium.DetailPermintaanLabPK{
					PermintaanLabPK: laboratorium.PermintaanLabPK{
						PermintaanLabHeader: laboratorium.PermintaanLabHeader{
							NoPermintaan:      noPermintaan,
							NoRawat:           "2026/09/03/000001",
							TanggalPermintaan: nowStr,
							JamPermintaan:     jamNowStr,
							KodeDokterPerujuk: "DR01",
							NamaDokterPerujuk: "dr. Sp.PK",
							Status:            "ralan",
							InformasiTambahan: "-",
							DiagnosaKlinis:    "Febris H-3",
						},
					},
					Pemeriksaan: []laboratorium.PemeriksaanLabPKItem{
						{
							KodeTindakan: "TND001",
							NamaTindakan: "Darah Lengkap",
							StatusBayar:  "Belum",
							DetailTemplate: []laboratorium.DetailTemplateLabPKItem{
								{
									IdTemplate:      "101",
									NamaPemeriksaan: "Hemoglobin",
									Satuan:          "g/dL",
									NilaiRujukan:    "12-16",
								},
							},
						},
					},
				}, nil
			},
		}
		mockRawatJalan := &mockRawatJalanService{
			getWaktuRegistrasiFn: func(ctx context.Context, noRawat string) (string, string, bool, error) {
				return tglKemarinStr, jamKemarinStr, true, nil
			},
		}
		mockTindakan := &mockTindakanService{
			cekKeberadaanTindakanLabFn: func(ctx context.Context, kategori shared.KategoriLab, listKodeTindakan []string) (map[string]bool, error) {
				return map[string]bool{"TND001": true}, nil
			},
			cekKeberadaanTemplateLabFn: func(ctx context.Context, listKodeTindakan []string, templateMap map[string][]int) (map[string]map[int]bool, error) {
				return map[string]map[int]bool{"TND001": {101: true}}, nil
			},
		}

		svc := laboratorium.NewService(mockRepo, mockBerkas, mockRawatJalan, mockRawatInapDefault, mockTindakan, 48, testURLBerkas, nil, nil, nil, log)
		res, err := svc.SimpanPermintaanLabPK(context.Background(), "DR01", shared.StatusLanjutRawatJalan, laboratorium.SimpanPermintaanLabPKRequest{
			PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
				NoRawat:           "2026/09/03/000001",
				TanggalPermintaan: nowStr,
				JamPermintaan:     jamNowStr,
				DiagnosaKlinis:    "Febris H-3",
			},
			Pemeriksaan: []laboratorium.ItemPemeriksaanLabPKRequest{
				{
					KodeTindakan: "TND001",
					KodeTemplate: []int{101},
				},
			},
		})

		if err != nil {
			t.Fatalf("Expected success, got error: %v", err)
		}
		if res.NoPermintaan != "PK202609030001" {
			t.Errorf("Expected NoPermintaan PK202609030001, got %s", res.NoPermintaan)
		}
		if len(res.Pemeriksaan) != 1 || len(res.Pemeriksaan[0].DetailTemplate) != 1 {
			t.Errorf("Expected 1 pemeriksaan with 1 template, got %v", res.Pemeriksaan)
		}
	})

	t.Run("Gagal Simpan jika Tindakan Tidak Ditemukan di Master DB", func(t *testing.T) {
		mockRepo := &mockRepository{}
		mockRawatJalan := &mockRawatJalanService{
			getWaktuRegistrasiFn: func(ctx context.Context, noRawat string) (string, string, bool, error) {
				return tglKemarinStr, jamKemarinStr, true, nil
			},
		}
		mockTindakan := &mockTindakanService{
			cekKeberadaanTindakanLabFn: func(ctx context.Context, kategori shared.KategoriLab, listKodeTindakan []string) (map[string]bool, error) {
				return map[string]bool{"TND001": false}, nil
			},
		}

		svc := laboratorium.NewService(mockRepo, mockBerkas, mockRawatJalan, mockRawatInapDefault, mockTindakan, 48, testURLBerkas, nil, nil, nil, log)
		_, err := svc.SimpanPermintaanLabPK(context.Background(), "DR01", shared.StatusLanjutRawatJalan, laboratorium.SimpanPermintaanLabPKRequest{
			PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
				NoRawat:           "2026/09/03/000001",
				TanggalPermintaan: nowStr,
				JamPermintaan:     jamNowStr,
				DiagnosaKlinis:    "Febris H-3",
			},
			Pemeriksaan: []laboratorium.ItemPemeriksaanLabPKRequest{
				{KodeTindakan: "TND001"},
			},
		})

		if err == nil {
			t.Fatal("Expected validation error for non-existent tindakan, got nil")
		}
		var valErr *apperror.ValidationError
		if !errors.As(err, &valErr) {
			t.Errorf("Expected ValidationError, got %T: %v", err, err)
		}
	})

	t.Run("Gagal Simpan jika Template Tidak Cocok dengan Tindakan", func(t *testing.T) {
		mockRepo := &mockRepository{}
		mockRawatJalan := &mockRawatJalanService{
			getWaktuRegistrasiFn: func(ctx context.Context, noRawat string) (string, string, bool, error) {
				return tglKemarinStr, jamKemarinStr, true, nil
			},
		}
		mockTindakan := &mockTindakanService{
			cekKeberadaanTindakanLabFn: func(ctx context.Context, kategori shared.KategoriLab, listKodeTindakan []string) (map[string]bool, error) {
				return map[string]bool{"TND001": true}, nil
			},
			cekKeberadaanTemplateLabFn: func(ctx context.Context, listKodeTindakan []string, templateMap map[string][]int) (map[string]map[int]bool, error) {
				return map[string]map[int]bool{"TND001": {999: false}}, nil
			},
		}

		svc := laboratorium.NewService(mockRepo, mockBerkas, mockRawatJalan, mockRawatInapDefault, mockTindakan, 48, testURLBerkas, nil, nil, nil, log)
		_, err := svc.SimpanPermintaanLabPK(context.Background(), "DR01", shared.StatusLanjutRawatJalan, laboratorium.SimpanPermintaanLabPKRequest{
			PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
				NoRawat:           "2026/09/03/000001",
				TanggalPermintaan: nowStr,
				JamPermintaan:     jamNowStr,
				DiagnosaKlinis:    "Febris H-3",
			},
			Pemeriksaan: []laboratorium.ItemPemeriksaanLabPKRequest{
				{
					KodeTindakan: "TND001",
					KodeTemplate: []int{999},
				},
			},
		})

		if err == nil {
			t.Fatal("Expected validation error for template mismatch, got nil")
		}
		var valErr *apperror.ValidationError
		if !errors.As(err, &valErr) {
			t.Errorf("Expected ValidationError, got %T: %v", err, err)
		}
	})

	t.Run("Gagal Simpan jika Pasien BPJS Sudah Bayar", func(t *testing.T) {
		mockRepo := &mockRepository{}
		mockRawatJalan := &mockRawatJalanService{
			getInfoRegistrasiFn: func(ctx context.Context, noRawat string) (*rawatjalan.InfoRegistrasiPasien, error) {
				return &rawatjalan.InfoRegistrasiPasien{
					TanggalRegistrasi: nowStr,
					JamRegistrasi:     jamKemarinStr,
					KodePenjamin:      "BPJ",
					StatusBayar:       "Sudah Bayar",
				}, nil
			},
		}
		mockTindakan := &mockTindakanService{}

		svc := laboratorium.NewService(mockRepo, mockBerkas, mockRawatJalan, mockRawatInapDefault, mockTindakan, 48, testURLBerkas, nil, nil, nil, log)
		_, err := svc.SimpanPermintaanLabPK(context.Background(), "DR01", shared.StatusLanjutRawatJalan, laboratorium.SimpanPermintaanLabPKRequest{
			PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
				NoRawat:           "2026/09/03/000001",
				TanggalPermintaan: nowStr,
				JamPermintaan:     jamNowStr,
				DiagnosaKlinis:    "Febris H-3",
			},
			Pemeriksaan: []laboratorium.ItemPemeriksaanLabPKRequest{
				{KodeTindakan: "TND001"},
			},
		})

		if err == nil {
			t.Fatal("Expected error for paid BPJS patient, got nil")
		}
	})

	t.Run("Gagal Simpan jika Melewati 48 Jam Ralan", func(t *testing.T) {
		tgl3HariLaluStr := time.Now().Add(-72 * time.Hour).Format("2006-01-02")
		mockRepo := &mockRepository{}
		mockRawatJalan := &mockRawatJalanService{
			getWaktuRegistrasiFn: func(ctx context.Context, noRawat string) (string, string, bool, error) {
				return tgl3HariLaluStr, "08:00:00", true, nil
			},
		}
		mockTindakan := &mockTindakanService{}

		svc := laboratorium.NewService(mockRepo, mockBerkas, mockRawatJalan, mockRawatInapDefault, mockTindakan, 48, testURLBerkas, nil, nil, nil, log)
		_, err := svc.SimpanPermintaanLabPK(context.Background(), "DR01", shared.StatusLanjutRawatJalan, laboratorium.SimpanPermintaanLabPKRequest{
			PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
				NoRawat:           "2026/09/03/000001",
				TanggalPermintaan: nowStr,
				JamPermintaan:     jamNowStr,
				DiagnosaKlinis:    "Febris H-3",
			},
			Pemeriksaan: []laboratorium.ItemPemeriksaanLabPKRequest{
				{KodeTindakan: "TND001"},
			},
		})

		if err == nil {
			t.Fatal("Expected error for 48h expiration, got nil")
		}
	})

	t.Run("Gagal Simpan jika Pasien Ranap Sudah Checkout", func(t *testing.T) {
		mockRepo := &mockRepository{}
		mockRawatInap := &mockRawatInapService{
			cekStatusKamarInapFn: func(ctx context.Context, noRawat string) (bool, bool, error) {
				return false, true, nil
			},
		}
		mockRawatJalan := &mockRawatJalanService{
			getWaktuRegistrasiFn: func(ctx context.Context, noRawat string) (string, string, bool, error) {
				return nowStr, jamKemarinStr, true, nil
			},
		}
		mockTindakan := &mockTindakanService{}

		svc := laboratorium.NewService(mockRepo, mockBerkas, mockRawatJalan, mockRawatInap, mockTindakan, 48, testURLBerkas, nil, nil, nil, log)
		_, err := svc.SimpanPermintaanLabPK(context.Background(), "DR01", shared.StatusLanjutRawatInap, laboratorium.SimpanPermintaanLabPKRequest{
			PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
				NoRawat:           "2026/09/03/000001",
				TanggalPermintaan: nowStr,
				JamPermintaan:     jamNowStr,
				DiagnosaKlinis:    "Febris H-3",
			},
			Pemeriksaan: []laboratorium.ItemPemeriksaanLabPKRequest{
				{KodeTindakan: "TND001"},
			},
		})

		if err == nil {
			t.Fatal("Expected error for checked out inpatient, got nil")
		}
	})

	t.Run("Hapus Permintaan Lab PK Sukses dan Gagal", func(t *testing.T) {
		mockRepo := &mockRepository{
			detailPermintaanLabPKFn: func(ctx context.Context, noPermintaan string) (*laboratorium.DetailPermintaanLabPK, error) {
				if noPermintaan == "PK-SAMPEL" {
					return &laboratorium.DetailPermintaanLabPK{
						PermintaanLabPK: laboratorium.PermintaanLabPK{
							PermintaanLabHeader: laboratorium.PermintaanLabHeader{
								NoPermintaan:      noPermintaan,
								NoRawat:           "2026/09/03/000001",
								Status:            "ralan",
								KodeDokterPerujuk: "DR01",
								TanggalSampel:     "2026-09-03",
							},
						},
					}, nil
				}
				if noPermintaan == "PK-OTHER-DOC" {
					return &laboratorium.DetailPermintaanLabPK{
						PermintaanLabPK: laboratorium.PermintaanLabPK{
							PermintaanLabHeader: laboratorium.PermintaanLabHeader{
								NoPermintaan:      noPermintaan,
								NoRawat:           "2026/09/03/000001",
								Status:            "ralan",
								KodeDokterPerujuk: "DR99",
							},
						},
					}, nil
				}
				return &laboratorium.DetailPermintaanLabPK{
					PermintaanLabPK: laboratorium.PermintaanLabPK{
						PermintaanLabHeader: laboratorium.PermintaanLabHeader{
							NoPermintaan:      noPermintaan,
							NoRawat:           "2026/09/03/000001",
							Status:            "ralan",
							KodeDokterPerujuk: "DR01",
							TanggalSampel:     "0000-00-00",
							TanggalHasil:      "0000-00-00",
						},
					},
				}, nil
			},
			hapusPermintaanLabPKFn: func(ctx context.Context, noPermintaan string) error {
				return nil
			},
		}
		mockRawatJalan := &mockRawatJalanService{}
		mockTindakan := &mockTindakanService{}

		svc := laboratorium.NewService(mockRepo, mockBerkas, mockRawatJalan, mockRawatInapDefault, mockTindakan, 48, testURLBerkas, nil, nil, nil, log)

		err := svc.HapusPermintaanLabPK(context.Background(), "2026/09/03/000001", "PK-VALID", shared.StatusLanjutRawatJalan, "DR01")
		if err != nil {
			t.Errorf("Expected success, got %v", err)
		}

		errDoc := svc.HapusPermintaanLabPK(context.Background(), "2026/09/03/000001", "PK-OTHER-DOC", shared.StatusLanjutRawatJalan, "DR01")
		if errDoc == nil {
			t.Error("Expected ForbiddenError for other doctor")
		}

		errSampel := svc.HapusPermintaanLabPK(context.Background(), "2026/09/03/000001", "PK-SAMPEL", shared.StatusLanjutRawatJalan, "DR01")
		if errSampel == nil {
			t.Error("Expected BusinessError when sample is already taken")
		}
	})

	t.Run("Sukses Simpan Permintaan Lab PK Ralan Saat Pasien Sedang Ranap Aktif", func(t *testing.T) {
		mockRepo := &mockRepository{
			simpanPermintaanLabPKFn: func(ctx context.Context, noRawat, kodeDokter string, statusLanjut shared.StatusLanjut, req laboratorium.SimpanPermintaanLabPKRequest, kodeTindakanList []string, templateMap map[string][]int) (string, error) {
				return "PK202609030099", nil
			},
			detailPermintaanLabPKFn: func(ctx context.Context, noPermintaan string) (*laboratorium.DetailPermintaanLabPK, error) {
				return &laboratorium.DetailPermintaanLabPK{
					PermintaanLabPK: laboratorium.PermintaanLabPK{
						PermintaanLabHeader: laboratorium.PermintaanLabHeader{
							NoPermintaan:      noPermintaan,
							NoRawat:           "2026/09/03/000001",
							TanggalPermintaan: nowStr,
							JamPermintaan:     jamNowStr,
							KodeDokterPerujuk: "DR01",
							Status:            "ralan",
						},
					},
					Pemeriksaan: []laboratorium.PemeriksaanLabPKItem{
						{KodeTindakan: "TND001"},
					},
				}, nil
			},
		}
		mockRawatInap := &mockRawatInapService{
			cekStatusKamarInapFn: func(ctx context.Context, noRawat string) (bool, bool, error) {
				return true, true, nil
			},
		}
		mockRawatJalan := &mockRawatJalanService{
			getWaktuRegistrasiFn: func(ctx context.Context, noRawat string) (string, string, bool, error) {
				return tglKemarinStr, jamKemarinStr, true, nil
			},
		}
		mockTindakan := &mockTindakanService{
			cekKeberadaanTindakanLabFn: func(ctx context.Context, kategori shared.KategoriLab, listKodeTindakan []string) (map[string]bool, error) {
				return map[string]bool{"TND001": true}, nil
			},
			cekKeberadaanTemplateLabFn: func(ctx context.Context, listKodeTindakan []string, templateMap map[string][]int) (map[string]map[int]bool, error) {
				return map[string]map[int]bool{}, nil
			},
		}

		svc := laboratorium.NewService(mockRepo, mockBerkas, mockRawatJalan, mockRawatInap, mockTindakan, 48, testURLBerkas, nil, nil, nil, log)
		res, err := svc.SimpanPermintaanLabPK(context.Background(), "DR01", shared.StatusLanjutRawatJalan, laboratorium.SimpanPermintaanLabPKRequest{
			PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
				NoRawat:           "2026/09/03/000001",
				TanggalPermintaan: nowStr,
				JamPermintaan:     jamNowStr,
				DiagnosaKlinis:    "Observasi Febris",
			},
			Pemeriksaan: []laboratorium.ItemPemeriksaanLabPKRequest{
				{KodeTindakan: "TND001"},
			},
		})

		if err != nil {
			t.Fatalf("Expected success for ralan order when patient is active in ranap, got: %v", err)
		}
		if res.NoPermintaan != "PK202609030099" {
			t.Errorf("Expected NoPermintaan PK202609030099, got %s", res.NoPermintaan)
		}
	})

	t.Run("Gagal Hapus Permintaan Lab PK jika Pasien Ranap Sudah Checkout", func(t *testing.T) {
		mockRepo := &mockRepository{
			detailPermintaanLabPKFn: func(ctx context.Context, noPermintaan string) (*laboratorium.DetailPermintaanLabPK, error) {
				return &laboratorium.DetailPermintaanLabPK{
					PermintaanLabPK: laboratorium.PermintaanLabPK{
						PermintaanLabHeader: laboratorium.PermintaanLabHeader{
							NoPermintaan:      noPermintaan,
							NoRawat:           "2026/09/03/000001",
							Status:            "ranap",
							KodeDokterPerujuk: "DR01",
							TanggalSampel:     "0000-00-00",
							TanggalHasil:      "0000-00-00",
						},
					},
				}, nil
			},
		}
		mockRawatInap := &mockRawatInapService{
			cekStatusKamarInapFn: func(ctx context.Context, noRawat string) (bool, bool, error) {
				return false, true, nil
			},
		}
		mockRawatJalan := &mockRawatJalanService{}
		mockTindakan := &mockTindakanService{}

		svc := laboratorium.NewService(mockRepo, mockBerkas, mockRawatJalan, mockRawatInap, mockTindakan, 48, testURLBerkas, nil, nil, nil, log)
		err := svc.HapusPermintaanLabPK(context.Background(), "2026/09/03/000001", "PK-RANAP-CHECKOUT", shared.StatusLanjutRawatInap, "DR01")
		if err == nil {
			t.Fatal("Expected BusinessError when inpatient already checked out, got nil")
		}
		if !strings.Contains(err.Error(), "sudah keluar") {
			t.Errorf("Expected error to mention sudah keluar, got: %v", err)
		}
	})

	t.Run("Gagal Hapus Permintaan Lab PK jika Melewati 48 Jam Ralan", func(t *testing.T) {
		mockRepo := &mockRepository{
			detailPermintaanLabPKFn: func(ctx context.Context, noPermintaan string) (*laboratorium.DetailPermintaanLabPK, error) {
				return &laboratorium.DetailPermintaanLabPK{
					PermintaanLabPK: laboratorium.PermintaanLabPK{
						PermintaanLabHeader: laboratorium.PermintaanLabHeader{
							NoPermintaan:      noPermintaan,
							NoRawat:           "2026/09/03/000001",
							Status:            "ralan",
							KodeDokterPerujuk: "DR01",
							TanggalSampel:     "0000-00-00",
							TanggalHasil:      "0000-00-00",
						},
					},
				}, nil
			},
		}
		mockRawatInap := &mockRawatInapService{
			cekStatusKamarInapFn: func(ctx context.Context, noRawat string) (bool, bool, error) {
				return false, false, nil
			},
		}
		mockRawatJalan := &mockRawatJalanService{
			getWaktuRegistrasiFn: func(ctx context.Context, noRawat string) (string, string, bool, error) {
				reg := time.Now().Add(-50 * time.Hour)
				return reg.Format("2006-01-02"), reg.Format("15:04:05"), true, nil
			},
		}
		mockTindakan := &mockTindakanService{}

		svc := laboratorium.NewService(mockRepo, mockBerkas, mockRawatJalan, mockRawatInap, mockTindakan, 48, testURLBerkas, nil, nil, nil, log)
		err := svc.HapusPermintaanLabPK(context.Background(), "2026/09/03/000001", "PK-EXPIRED", shared.StatusLanjutRawatJalan, "DR01")
		if err == nil {
			t.Fatal("Expected ForbiddenError when ralan > 24h, got nil")
		}
		if !strings.Contains(err.Error(), "24 jam") {
			t.Errorf("Expected error to mention 24 jam, got: %v", err)
		}
	})

	t.Run("Gagal Hapus Permintaan Lab PK jika Pasien BPJS Sudah Bayar", func(t *testing.T) {
		mockRepo := &mockRepository{
			detailPermintaanLabPKFn: func(ctx context.Context, noPermintaan string) (*laboratorium.DetailPermintaanLabPK, error) {
				return &laboratorium.DetailPermintaanLabPK{
					PermintaanLabPK: laboratorium.PermintaanLabPK{
						PermintaanLabHeader: laboratorium.PermintaanLabHeader{
							NoPermintaan:      noPermintaan,
							NoRawat:           "2026/09/03/000001",
							Status:            "ralan",
							KodeDokterPerujuk: "DR01",
							TanggalSampel:     "0000-00-00",
							TanggalHasil:      "0000-00-00",
						},
					},
				}, nil
			},
		}
		mockRawatInap := &mockRawatInapService{}
		mockRawatJalan := &mockRawatJalanService{
			getInfoRegistrasiFn: func(ctx context.Context, noRawat string) (*rawatjalan.InfoRegistrasiPasien, error) {
				now := time.Now().Add(-2 * time.Hour)
				return &rawatjalan.InfoRegistrasiPasien{
					TanggalRegistrasi: now.Format("2006-01-02"),
					JamRegistrasi:     now.Format("15:04:05"),
					KodePenjamin:      "BPJ",
					StatusBayar:       "Sudah Bayar",
				}, nil
			},
		}
		mockTindakan := &mockTindakanService{}

		svc := laboratorium.NewService(mockRepo, mockBerkas, mockRawatJalan, mockRawatInap, mockTindakan, 48, testURLBerkas, nil, nil, nil, log)
		err := svc.HapusPermintaanLabPK(context.Background(), "2026/09/03/000001", "PK-BPJS-PAID", shared.StatusLanjutRawatJalan, "DR01")
		if err == nil {
			t.Fatal("Expected BusinessError when BPJS patient already paid, got nil")
		}
		if !strings.Contains(err.Error(), "Pasien BPJS") {
			t.Errorf("Expected error to mention Pasien BPJS, got: %v", err)
		}
	})
}

func TestService_PermintaanLabPA(t *testing.T) {
	log := logger.New()
	now := time.Now()
	nowDate := now.Format("2006-01-02")
	nowTime := now.Format("15:04:05")

	mockBerkas := &mockBerkasService{}
	mockRawatInap := &mockRawatInapService{}
	mockRawatJalan := &mockRawatJalanService{
		getWaktuRegistrasiFn: func(ctx context.Context, noRawat string) (string, string, bool, error) {
			if noRawat == "2026/09/04/000001" {
				return nowDate, "00:00:01", true, nil
			}
			return "", "", false, nil
		},
	}
	mockTindakan := &mockTindakanService{
		cekKeberadaanTindakanLabFn: func(ctx context.Context, kategori shared.KategoriLab, listKodeTindakan []string) (map[string]bool, error) {
			res := make(map[string]bool)
			for _, kd := range listKodeTindakan {
				if kd == "PA00001" {
					res[kd] = true
				}
			}
			return res, nil
		},
	}

	t.Run("SimpanPermintaanLabPA_Success", func(t *testing.T) {
		mockRepo := &mockRepository{
			simpanPermintaanLabPAFn: func(ctx context.Context, noRawat, kodeDokter string, statusLanjut shared.StatusLanjut, req laboratorium.SimpanPermintaanLabPARequest, kodeTindakanList []string) (string, error) {
				return "PA202609040001", nil
			},
			detailPermintaanLabPAFn: func(ctx context.Context, noPermintaan string) (*laboratorium.DetailPermintaanLabPA, error) {
				return &laboratorium.DetailPermintaanLabPA{
					PermintaanLabPA: laboratorium.PermintaanLabPA{
						PermintaanLabHeader: laboratorium.PermintaanLabHeader{
							NoPermintaan:      noPermintaan,
							NoRawat:           "2026/09/04/000001",
							TanggalPermintaan: nowDate,
							JamPermintaan:     nowTime,
							Status:            "ralan",
						},
					},
					Pemeriksaan: []laboratorium.PemeriksaanLabPAItem{
						{KodeTindakan: "PA00001", NamaTindakan: "Pemeriksaan PA Sediaan Kecil"},
					},
				}, nil
			},
		}

		svc := laboratorium.NewService(mockRepo, mockBerkas, mockRawatJalan, mockRawatInap, mockTindakan, 48, testURLBerkas, nil, nil, nil, log)
		req := laboratorium.SimpanPermintaanLabPARequest{
			PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
				NoRawat:           "2026/09/04/000001",
				TanggalPermintaan: nowDate,
				JamPermintaan:     nowTime,
				DiagnosaKlinis:    "Tumor Mammae",
			},
			Pemeriksaan: []laboratorium.ItemPemeriksaanLabPARequest{
				{KodeTindakan: "PA00001"},
			},
		}

		detail, err := svc.SimpanPermintaanLabPA(context.Background(), "DR01", shared.StatusLanjutRawatJalan, req)
		if err != nil {
			t.Fatalf("Expected success, got %v", err)
		}
		if detail.NoPermintaan != "PA202609040001" {
			t.Errorf("Expected NoPermintaan PA202609040001, got %s", detail.NoPermintaan)
		}
	})

	t.Run("SimpanPermintaanLabPA_BPJSSudahBayar", func(t *testing.T) {
		mockRepo := &mockRepository{}
		mockRawatJalanBPJS := &mockRawatJalanService{
			getInfoRegistrasiFn: func(ctx context.Context, noRawat string) (*rawatjalan.InfoRegistrasiPasien, error) {
				return &rawatjalan.InfoRegistrasiPasien{
					TanggalRegistrasi: nowDate,
					JamRegistrasi:     nowTime,
					KodePenjamin:      "BPJ",
					StatusBayar:       "Sudah Bayar",
				}, nil
			},
		}

		svc := laboratorium.NewService(mockRepo, mockBerkas, mockRawatJalanBPJS, mockRawatInap, mockTindakan, 48, testURLBerkas, nil, nil, nil, log)
		req := laboratorium.SimpanPermintaanLabPARequest{
			PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
				NoRawat:           "2026/09/04/000001",
				TanggalPermintaan: nowDate,
				JamPermintaan:     nowTime,
				DiagnosaKlinis:    "Tumor Mammae",
			},
			Pemeriksaan: []laboratorium.ItemPemeriksaanLabPARequest{
				{KodeTindakan: "PA00001"},
			},
		}

		_, err := svc.SimpanPermintaanLabPA(context.Background(), "DR01", shared.StatusLanjutRawatJalan, req)
		if err == nil {
			t.Fatal("Expected error for BPJS already paid, got nil")
		}
	})

	t.Run("SimpanPermintaanLabPA_TindakanNotFound", func(t *testing.T) {
		mockRepo := &mockRepository{}

		svc := laboratorium.NewService(mockRepo, mockBerkas, mockRawatJalan, mockRawatInap, mockTindakan, 48, testURLBerkas, nil, nil, nil, log)
		req := laboratorium.SimpanPermintaanLabPARequest{
			PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
				NoRawat:           "2026/09/04/000001",
				TanggalPermintaan: nowDate,
				JamPermintaan:     nowTime,
				DiagnosaKlinis:    "Tumor Mammae",
			},
			Pemeriksaan: []laboratorium.ItemPemeriksaanLabPARequest{
				{KodeTindakan: "PA-TIDAK-ADA"},
			},
		}

		_, err := svc.SimpanPermintaanLabPA(context.Background(), "DR01", shared.StatusLanjutRawatJalan, req)
		if err == nil {
			t.Fatal("Expected error for invalid tindakan, got nil")
		}
	})

	t.Run("GetDaftarPermintaanLabPA_Success", func(t *testing.T) {
		mockRepo := &mockRepository{
			daftarPermintaanLabPAFn: func(ctx context.Context, noRawat string, statusLanjut shared.StatusLanjut) ([]laboratorium.PermintaanLabPA, error) {
				return []laboratorium.PermintaanLabPA{
					{
						PermintaanLabHeader: laboratorium.PermintaanLabHeader{
							NoPermintaan: "PA001",
							NoRawat:      noRawat,
							TanggalHasil: "2026-09-04",
							JamHasil:     "10:00:00",
						},
					},
				}, nil
			},
		}
		svc := laboratorium.NewService(mockRepo, mockBerkas, mockRawatJalan, mockRawatInap, mockTindakan, 48, testURLBerkas, nil, nil, nil, log)
		list, err := svc.GetDaftarPermintaanLabPA(context.Background(), "2026/09/04/000001", shared.StatusLanjutRawatJalan)
		if err != nil {
			t.Fatalf("Expected success, got %v", err)
		}
		if len(list) != 1 || list[0].StatusProses != "Selesai" {
			t.Errorf("Expected 1 item with StatusProses Selesai, got %+v", list)
		}
	})

	t.Run("HapusPermintaanLabPA_SuccessAndGuards", func(t *testing.T) {
		mockRepo := &mockRepository{
			detailPermintaanLabPAFn: func(ctx context.Context, noPermintaan string) (*laboratorium.DetailPermintaanLabPA, error) {
				if noPermintaan == "PA-VALID" {
					return &laboratorium.DetailPermintaanLabPA{
						PermintaanLabPA: laboratorium.PermintaanLabPA{
							PermintaanLabHeader: laboratorium.PermintaanLabHeader{
								NoPermintaan:      noPermintaan,
								NoRawat:           "2026/09/04/000001",
								KodeDokterPerujuk: "DR01",
								TanggalSampel:     "0000-00-00",
								TanggalHasil:      "0000-00-00",
								Status:            "ralan",
							},
						},
					}, nil
				}
				if noPermintaan == "PA-OTHER-DOC" {
					return &laboratorium.DetailPermintaanLabPA{
						PermintaanLabPA: laboratorium.PermintaanLabPA{
							PermintaanLabHeader: laboratorium.PermintaanLabHeader{
								NoPermintaan:      noPermintaan,
								NoRawat:           "2026/09/04/000001",
								KodeDokterPerujuk: "DR02",
								Status:            "ralan",
							},
						},
					}, nil
				}
				if noPermintaan == "PA-SAMPEL" {
					return &laboratorium.DetailPermintaanLabPA{
						PermintaanLabPA: laboratorium.PermintaanLabPA{
							PermintaanLabHeader: laboratorium.PermintaanLabHeader{
								NoPermintaan:      noPermintaan,
								NoRawat:           "2026/09/04/000001",
								KodeDokterPerujuk: "DR01",
								TanggalSampel:     "2026-09-04",
								Status:            "ralan",
							},
						},
					}, nil
				}
				return nil, sql.ErrNoRows
			},
			hapusPermintaanLabPAFn: func(ctx context.Context, noPermintaan string) error {
				return nil
			},
		}

		svc := laboratorium.NewService(mockRepo, mockBerkas, mockRawatJalan, mockRawatInap, mockTindakan, 48, testURLBerkas, nil, nil, nil, log)

		err := svc.HapusPermintaanLabPA(context.Background(), "2026/09/04/000001", "PA-VALID", shared.StatusLanjutRawatJalan, "DR01")
		if err != nil {
			t.Errorf("Expected success, got %v", err)
		}

		errDoc := svc.HapusPermintaanLabPA(context.Background(), "2026/09/04/000001", "PA-OTHER-DOC", shared.StatusLanjutRawatJalan, "DR01")
		if errDoc == nil {
			t.Error("Expected ForbiddenError for other doctor")
		}

		errSampel := svc.HapusPermintaanLabPA(context.Background(), "2026/09/04/000001", "PA-SAMPEL", shared.StatusLanjutRawatJalan, "DR01")
		if errSampel == nil {
			t.Error("Expected BusinessError when sample is already taken")
		}
	})
}

func TestService_PermintaanLabMB(t *testing.T) {
	log := logger.New()
	now := time.Now()
	nowDate := now.Format("2006-01-02")
	nowTime := now.Format("15:04:05")

	mockBerkas := &mockBerkasService{}
	mockRawatInapDefault := &mockRawatInapService{}
	mockRawatJalan := &mockRawatJalanService{
		getWaktuRegistrasiFn: func(ctx context.Context, noRawat string) (string, string, bool, error) {
			if noRawat == "2026/09/04/000001" {
				return nowDate, "00:00:01", true, nil
			}
			return "", "", false, nil
		},
	}
	mockTindakan := &mockTindakanService{
		cekKeberadaanTindakanLabFn: func(ctx context.Context, kategori shared.KategoriLab, listKodeTindakan []string) (map[string]bool, error) {
			res := make(map[string]bool)
			for _, kd := range listKodeTindakan {
				if kd == "MB0001" {
					res[kd] = true
				}
			}
			return res, nil
		},
		cekKeberadaanTemplateLabFn: func(ctx context.Context, listKodeTindakan []string, templateMap map[string][]int) (map[string]map[int]bool, error) {
			res := make(map[string]map[int]bool)
			for _, kd := range listKodeTindakan {
				res[kd] = make(map[int]bool)
				for _, id := range templateMap[kd] {
					if kd == "MB0001" && id == 101 {
						res[kd][id] = true
					}
				}
			}
			return res, nil
		},
	}

	t.Run("SimpanPermintaanLabMB_Success", func(t *testing.T) {
		mockRepo := &mockRepository{
			simpanPermintaanLabMBFn: func(ctx context.Context, noRawat, kodeDokter string, statusLanjut shared.StatusLanjut, req laboratorium.SimpanPermintaanLabMBRequest, kodeTindakanList []string, templateMap map[string][]int) (string, error) {
				return "MB202609040001", nil
			},
			detailPermintaanLabMBFn: func(ctx context.Context, noPermintaan string) (*laboratorium.DetailPermintaanLabMB, error) {
				return &laboratorium.DetailPermintaanLabMB{
					PermintaanLabMB: laboratorium.PermintaanLabMB{
						PermintaanLabHeader: laboratorium.PermintaanLabHeader{
							NoPermintaan:      noPermintaan,
							NoRawat:           "2026/09/04/000001",
							TanggalPermintaan: nowDate,
							JamPermintaan:     nowTime,
							Status:            "ralan",
						},
					},
					Pemeriksaan: []laboratorium.PemeriksaanLabMBItem{
						{
							KodeTindakan: "MB0001",
							NamaTindakan: "Kultur dan Resistensi Mikroorganisme",
							DetailTemplate: []laboratorium.DetailTemplateLabMBItem{
								{
									IdTemplate:      "101",
									NamaPemeriksaan: "Bakteri Batang Gram Negatif",
								},
							},
						},
					},
				}, nil
			},
		}

		svc := laboratorium.NewService(mockRepo, mockBerkas, mockRawatJalan, mockRawatInapDefault, mockTindakan, 48, testURLBerkas, nil, nil, nil, log)
		req := laboratorium.SimpanPermintaanLabMBRequest{
			PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
				NoRawat:           "2026/09/04/000001",
				TanggalPermintaan: nowDate,
				JamPermintaan:     nowTime,
				DiagnosaKlinis:    "Sepsis Curiga Bakteremia",
			},
			Pemeriksaan: []laboratorium.ItemPemeriksaanLabMBRequest{
				{
					KodeTindakan: "MB0001",
					KodeTemplate: []int{101},
				},
			},
		}

		detail, err := svc.SimpanPermintaanLabMB(context.Background(), "DR01", shared.StatusLanjutRawatJalan, req)
		if err != nil {
			t.Fatalf("Expected success, got %v", err)
		}
		if detail.NoPermintaan != "MB202609040001" {
			t.Errorf("Expected NoPermintaan MB202609040001, got %s", detail.NoPermintaan)
		}
		if len(detail.Pemeriksaan) != 1 || len(detail.Pemeriksaan[0].DetailTemplate) != 1 {
			t.Errorf("Expected 1 pemeriksaan with 1 template, got %+v", detail.Pemeriksaan)
		}
	})

	t.Run("SimpanPermintaanLabMB_TindakanNotFound", func(t *testing.T) {
		mockRepo := &mockRepository{}
		svc := laboratorium.NewService(mockRepo, mockBerkas, mockRawatJalan, mockRawatInapDefault, mockTindakan, 48, testURLBerkas, nil, nil, nil, log)
		req := laboratorium.SimpanPermintaanLabMBRequest{
			PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
				NoRawat:           "2026/09/04/000001",
				TanggalPermintaan: nowDate,
				JamPermintaan:     nowTime,
			},
			Pemeriksaan: []laboratorium.ItemPemeriksaanLabMBRequest{
				{KodeTindakan: "MB-UNKNOWN"},
			},
		}

		_, err := svc.SimpanPermintaanLabMB(context.Background(), "DR01", shared.StatusLanjutRawatJalan, req)
		if err == nil {
			t.Fatal("Expected ValidationError for unknown action, got nil")
		}
	})

	t.Run("SimpanPermintaanLabMB_TemplateMismatch", func(t *testing.T) {
		mockRepo := &mockRepository{}
		svc := laboratorium.NewService(mockRepo, mockBerkas, mockRawatJalan, mockRawatInapDefault, mockTindakan, 48, testURLBerkas, nil, nil, nil, log)
		req := laboratorium.SimpanPermintaanLabMBRequest{
			PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
				NoRawat:           "2026/09/04/000001",
				TanggalPermintaan: nowDate,
				JamPermintaan:     nowTime,
			},
			Pemeriksaan: []laboratorium.ItemPemeriksaanLabMBRequest{
				{
					KodeTindakan: "MB0001",
					KodeTemplate: []int{999},
				},
			},
		}

		_, err := svc.SimpanPermintaanLabMB(context.Background(), "DR01", shared.StatusLanjutRawatJalan, req)
		if err == nil {
			t.Fatal("Expected ValidationError for template mismatch, got nil")
		}
	})

	t.Run("SimpanPermintaanLabMB_BPJSSudahBayar", func(t *testing.T) {
		mockRepo := &mockRepository{}
		mockRJ := &mockRawatJalanService{
			getInfoRegistrasiFn: func(ctx context.Context, noRawat string) (*rawatjalan.InfoRegistrasiPasien, error) {
				return &rawatjalan.InfoRegistrasiPasien{
					TanggalRegistrasi: nowDate,
					JamRegistrasi:     "07:00:00",
					KodePenjamin:      "BPJ",
					StatusBayar:       "Sudah Bayar",
				}, nil
			},
		}
		svc := laboratorium.NewService(mockRepo, mockBerkas, mockRJ, mockRawatInapDefault, mockTindakan, 48, testURLBerkas, nil, nil, nil, log)
		req := laboratorium.SimpanPermintaanLabMBRequest{
			PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
				NoRawat:           "2026/09/04/000001",
				TanggalPermintaan: nowDate,
				JamPermintaan:     nowTime,
			},
			Pemeriksaan: []laboratorium.ItemPemeriksaanLabMBRequest{
				{KodeTindakan: "MB0001"},
			},
		}

		_, err := svc.SimpanPermintaanLabMB(context.Background(), "DR01", shared.StatusLanjutRawatJalan, req)
		if err == nil {
			t.Fatal("Expected BusinessError for paid BPJS patient, got nil")
		}
	})

	t.Run("SimpanPermintaanLabMB_Melewati48Jam", func(t *testing.T) {
		mockRepo := &mockRepository{}
		mockRJ := &mockRawatJalanService{
			getInfoRegistrasiFn: func(ctx context.Context, noRawat string) (*rawatjalan.InfoRegistrasiPasien, error) {
				tglLalu := time.Now().Add(-72 * time.Hour).Format("2006-01-02")
				return &rawatjalan.InfoRegistrasiPasien{
					TanggalRegistrasi: tglLalu,
					JamRegistrasi:     "07:00:00",
					KodePenjamin:      "UMU",
					StatusBayar:       "Belum Bayar",
				}, nil
			},
		}
		svc := laboratorium.NewService(mockRepo, mockBerkas, mockRJ, mockRawatInapDefault, mockTindakan, 48, testURLBerkas, nil, nil, nil, log)
		req := laboratorium.SimpanPermintaanLabMBRequest{
			PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
				NoRawat:           "2026/09/04/000001",
				TanggalPermintaan: nowDate,
				JamPermintaan:     nowTime,
			},
			Pemeriksaan: []laboratorium.ItemPemeriksaanLabMBRequest{
				{KodeTindakan: "MB0001"},
			},
		}

		_, err := svc.SimpanPermintaanLabMB(context.Background(), "DR01", shared.StatusLanjutRawatJalan, req)
		if err == nil {
			t.Fatal("Expected BusinessError for expired 48h ralan, got nil")
		}
	})

	t.Run("SimpanPermintaanLabMB_RanapCheckout", func(t *testing.T) {
		mockRepo := &mockRepository{}
		mockRawatInap := &mockRawatInapService{
			cekStatusKamarInapFn: func(ctx context.Context, noRawat string) (bool, bool, error) {
				return false, true, nil
			},
		}
		svc := laboratorium.NewService(mockRepo, mockBerkas, mockRawatJalan, mockRawatInap, mockTindakan, 48, testURLBerkas, nil, nil, nil, log)
		req := laboratorium.SimpanPermintaanLabMBRequest{
			PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
				NoRawat:           "2026/09/04/000001",
				TanggalPermintaan: nowDate,
				JamPermintaan:     nowTime,
			},
			Pemeriksaan: []laboratorium.ItemPemeriksaanLabMBRequest{
				{KodeTindakan: "MB0001"},
			},
		}

		_, err := svc.SimpanPermintaanLabMB(context.Background(), "DR01", shared.StatusLanjutRawatInap, req)
		if err == nil {
			t.Fatal("Expected BusinessError for checked-out inpatient, got nil")
		}
	})

	t.Run("GetDaftarPermintaanLabMB_Success", func(t *testing.T) {
		mockRepo := &mockRepository{
			daftarPermintaanLabMBFn: func(ctx context.Context, noRawat string, statusLanjut shared.StatusLanjut) ([]laboratorium.PermintaanLabMB, error) {
				return []laboratorium.PermintaanLabMB{
					{
						PermintaanLabHeader: laboratorium.PermintaanLabHeader{
							NoPermintaan:  "MB202609040001",
							TanggalSampel: "2026-09-04",
							TanggalHasil:  "2026-09-04",
						},
					},
				}, nil
			},
		}
		svc := laboratorium.NewService(mockRepo, mockBerkas, mockRawatJalan, mockRawatInapDefault, mockTindakan, 48, testURLBerkas, nil, nil, nil, log)
		list, err := svc.GetDaftarPermintaanLabMB(context.Background(), "2026/09/04/000001", shared.StatusLanjutRawatJalan)
		if err != nil {
			t.Fatalf("Expected success, got %v", err)
		}
		if len(list) != 1 || list[0].StatusProses != "Selesai" {
			t.Errorf("Expected 1 item with StatusProses Selesai, got %+v", list)
		}
	})

	t.Run("HapusPermintaanLabMB_SuccessAndGuards", func(t *testing.T) {
		mockRepo := &mockRepository{
			detailPermintaanLabMBFn: func(ctx context.Context, noPermintaan string) (*laboratorium.DetailPermintaanLabMB, error) {
				if noPermintaan == "MB-VALID" {
					return &laboratorium.DetailPermintaanLabMB{
						PermintaanLabMB: laboratorium.PermintaanLabMB{
							PermintaanLabHeader: laboratorium.PermintaanLabHeader{
								NoPermintaan:      noPermintaan,
								NoRawat:           "2026/09/04/000001",
								KodeDokterPerujuk: "DR01",
								TanggalSampel:     "0000-00-00",
								TanggalHasil:      "0000-00-00",
								Status:            "ralan",
							},
						},
					}, nil
				}
				if noPermintaan == "MB-OTHER-DOC" {
					return &laboratorium.DetailPermintaanLabMB{
						PermintaanLabMB: laboratorium.PermintaanLabMB{
							PermintaanLabHeader: laboratorium.PermintaanLabHeader{
								NoPermintaan:      noPermintaan,
								NoRawat:           "2026/09/04/000001",
								KodeDokterPerujuk: "DR02",
								Status:            "ralan",
							},
						},
					}, nil
				}
				if noPermintaan == "MB-SAMPEL" {
					return &laboratorium.DetailPermintaanLabMB{
						PermintaanLabMB: laboratorium.PermintaanLabMB{
							PermintaanLabHeader: laboratorium.PermintaanLabHeader{
								NoPermintaan:      noPermintaan,
								NoRawat:           "2026/09/04/000001",
								KodeDokterPerujuk: "DR01",
								TanggalSampel:     "2026-09-04",
								Status:            "ralan",
							},
						},
					}, nil
				}
				return nil, sql.ErrNoRows
			},
			hapusPermintaanLabMBFn: func(ctx context.Context, noPermintaan string) error {
				return nil
			},
		}

		svc := laboratorium.NewService(mockRepo, mockBerkas, mockRawatJalan, mockRawatInapDefault, mockTindakan, 48, testURLBerkas, nil, nil, nil, log)

		err := svc.HapusPermintaanLabMB(context.Background(), "2026/09/04/000001", "MB-VALID", shared.StatusLanjutRawatJalan, "DR01")
		if err != nil {
			t.Errorf("Expected success, got %v", err)
		}

		errDoc := svc.HapusPermintaanLabMB(context.Background(), "2026/09/04/000001", "MB-OTHER-DOC", shared.StatusLanjutRawatJalan, "DR01")
		if errDoc == nil {
			t.Error("Expected ForbiddenError for other doctor")
		}

		errSampel := svc.HapusPermintaanLabMB(context.Background(), "2026/09/04/000001", "MB-SAMPEL", shared.StatusLanjutRawatJalan, "DR01")
		if errSampel == nil {
			t.Error("Expected BusinessError when sample is already taken")
		}
	})
}

func TestService_UpdatePermintaanLabPK(t *testing.T) {
	log := logger.New()
	mockBerkas := &mockBerkasService{}
	mockRawatInapDefault := &mockRawatInapService{}
	mockRawatJalan := &mockRawatJalanService{}
	mockTindakan := &mockTindakanService{}

	nowStr := time.Now().Format("2006-01-02")
	jamNowStr := time.Now().Format("15:04:05")

	t.Run("UpdatePermintaanLabPK_Success", func(t *testing.T) {
		mockRepo := &mockRepository{
			detailPermintaanLabPKFn: func(ctx context.Context, noPermintaan string) (*laboratorium.DetailPermintaanLabPK, error) {
				return &laboratorium.DetailPermintaanLabPK{
					PermintaanLabPK: laboratorium.PermintaanLabPK{
						PermintaanLabHeader: laboratorium.PermintaanLabHeader{
							NoPermintaan:      noPermintaan,
							NoRawat:           "2026/09/04/000001",
							KodeDokterPerujuk: "DR01",
							TanggalSampel:     "0000-00-00",
							TanggalHasil:      "0000-00-00",
							Status:            "ralan",
						},
					},
				}, nil
			},
			updatePermintaanLabPKFn: func(ctx context.Context, noPermintaan string, req laboratorium.SimpanPermintaanLabPKRequest, kodeTindakanList []string, templateMap map[string][]int) error {
				return nil
			},
		}
		svc := laboratorium.NewService(mockRepo, mockBerkas, mockRawatJalan, mockRawatInapDefault, mockTindakan, 48, testURLBerkas, nil, nil, nil, log)

		res, err := svc.UpdatePermintaanLabPK(context.Background(), "DR01", "2026/09/04/000001", "PK001", shared.StatusLanjutRawatJalan, laboratorium.SimpanPermintaanLabPKRequest{
			PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
				NoRawat:           "2026/09/04/000001",
				TanggalPermintaan: nowStr,
				JamPermintaan:     jamNowStr,
				DiagnosaKlinis:    "Febris H-4 Update",
			},
			Pemeriksaan: []laboratorium.ItemPemeriksaanLabPKRequest{
				{KodeTindakan: "TND001"},
			},
		})
		if err != nil {
			t.Fatalf("Expected success, got %v", err)
		}
		if res == nil || res.NoPermintaan != "PK001" {
			t.Errorf("Expected result with NoPermintaan PK001, got %+v", res)
		}
	})

	t.Run("UpdatePermintaanLabPK_ForbiddenOtherDoctor", func(t *testing.T) {
		mockRepo := &mockRepository{
			detailPermintaanLabPKFn: func(ctx context.Context, noPermintaan string) (*laboratorium.DetailPermintaanLabPK, error) {
				return &laboratorium.DetailPermintaanLabPK{
					PermintaanLabPK: laboratorium.PermintaanLabPK{
						PermintaanLabHeader: laboratorium.PermintaanLabHeader{
							NoPermintaan:      noPermintaan,
							NoRawat:           "2026/09/04/000001",
							KodeDokterPerujuk: "DR02",
							TanggalSampel:     "0000-00-00",
							TanggalHasil:      "0000-00-00",
							Status:            "ralan",
						},
					},
				}, nil
			},
		}
		svc := laboratorium.NewService(mockRepo, mockBerkas, mockRawatJalan, mockRawatInapDefault, mockTindakan, 48, testURLBerkas, nil, nil, nil, log)
		_, err := svc.UpdatePermintaanLabPK(context.Background(), "DR01", "2026/09/04/000001", "PK001", shared.StatusLanjutRawatJalan, laboratorium.SimpanPermintaanLabPKRequest{
			PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
				NoRawat:           "2026/09/04/000001",
				TanggalPermintaan: nowStr,
				JamPermintaan:     jamNowStr,
			},
		})
		if err == nil {
			t.Fatal("Expected ForbiddenError for doctor mismatch")
		}
	})

	t.Run("UpdatePermintaanLabPK_LockedWhenSampleTaken", func(t *testing.T) {
		mockRepo := &mockRepository{
			detailPermintaanLabPKFn: func(ctx context.Context, noPermintaan string) (*laboratorium.DetailPermintaanLabPK, error) {
				return &laboratorium.DetailPermintaanLabPK{
					PermintaanLabPK: laboratorium.PermintaanLabPK{
						PermintaanLabHeader: laboratorium.PermintaanLabHeader{
							NoPermintaan:      noPermintaan,
							NoRawat:           "2026/09/04/000001",
							KodeDokterPerujuk: "DR01",
							TanggalSampel:     "2026-09-04",
							TanggalHasil:      "0000-00-00",
							Status:            "ralan",
						},
					},
				}, nil
			},
		}
		svc := laboratorium.NewService(mockRepo, mockBerkas, mockRawatJalan, mockRawatInapDefault, mockTindakan, 48, testURLBerkas, nil, nil, nil, log)
		_, err := svc.UpdatePermintaanLabPK(context.Background(), "DR01", "2026/09/04/000001", "PK001", shared.StatusLanjutRawatJalan, laboratorium.SimpanPermintaanLabPKRequest{
			PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
				NoRawat:           "2026/09/04/000001",
				TanggalPermintaan: nowStr,
				JamPermintaan:     jamNowStr,
			},
		})
		if err == nil {
			t.Fatal("Expected BusinessError when sample already taken")
		}
	})
}

func TestService_UpdatePermintaanLabPA_Success(t *testing.T) {
	log := logger.New()
	mockBerkas := &mockBerkasService{}
	mockRawatJalan := &mockRawatJalanService{}
	mockRawatInap := &mockRawatInapService{}
	mockTindakan := &mockTindakanService{}

	nowStr := time.Now().Format("2006-01-02")
	jamNowStr := time.Now().Format("15:04:05")

	mockRepo := &mockRepository{
		detailPermintaanLabPAFn: func(ctx context.Context, noPermintaan string) (*laboratorium.DetailPermintaanLabPA, error) {
			return &laboratorium.DetailPermintaanLabPA{
				PermintaanLabPA: laboratorium.PermintaanLabPA{
					PermintaanLabHeader: laboratorium.PermintaanLabHeader{
						NoPermintaan:      noPermintaan,
						NoRawat:           "2026/09/04/000001",
						KodeDokterPerujuk: "DR01",
						TanggalSampel:     "0000-00-00",
						TanggalHasil:      "0000-00-00",
						Status:            "ralan",
					},
				},
			}, nil
		},
		updatePermintaanLabPAFn: func(ctx context.Context, noPermintaan string, req laboratorium.SimpanPermintaanLabPARequest, kodeTindakanList []string) error {
			return nil
		},
	}
	svc := laboratorium.NewService(mockRepo, mockBerkas, mockRawatJalan, mockRawatInap, mockTindakan, 48, testURLBerkas, nil, nil, nil, log)

	res, err := svc.UpdatePermintaanLabPA(context.Background(), "DR01", "2026/09/04/000001", "PA001", shared.StatusLanjutRawatJalan, laboratorium.SimpanPermintaanLabPARequest{
		PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
			NoRawat:           "2026/09/04/000001",
			TanggalPermintaan: nowStr,
			JamPermintaan:     jamNowStr,
			DiagnosaKlinis:    "Tumor Mammae Update",
		},
		Pemeriksaan: []laboratorium.ItemPemeriksaanLabPARequest{
			{KodeTindakan: "PA001"},
		},
	})
	if err != nil {
		t.Fatalf("Expected success, got %v", err)
	}
	if res == nil || res.NoPermintaan != "PA001" {
		t.Errorf("Expected result with NoPermintaan PA001, got %+v", res)
	}
}

func TestService_UpdatePermintaanLabMB_Success(t *testing.T) {
	log := logger.New()
	mockBerkas := &mockBerkasService{}
	mockRawatJalan := &mockRawatJalanService{}
	mockRawatInap := &mockRawatInapService{}
	mockTindakan := &mockTindakanService{}

	nowStr := time.Now().Format("2006-01-02")
	jamNowStr := time.Now().Format("15:04:05")

	mockRepo := &mockRepository{
		detailPermintaanLabMBFn: func(ctx context.Context, noPermintaan string) (*laboratorium.DetailPermintaanLabMB, error) {
			return &laboratorium.DetailPermintaanLabMB{
				PermintaanLabMB: laboratorium.PermintaanLabMB{
					PermintaanLabHeader: laboratorium.PermintaanLabHeader{
						NoPermintaan:      noPermintaan,
						NoRawat:           "2026/09/04/000001",
						KodeDokterPerujuk: "DR01",
						TanggalSampel:     "0000-00-00",
						TanggalHasil:      "0000-00-00",
						Status:            "ralan",
					},
				},
			}, nil
		},
		updatePermintaanLabMBFn: func(ctx context.Context, noPermintaan string, req laboratorium.SimpanPermintaanLabMBRequest, kodeTindakanList []string, templateMap map[string][]int) error {
			return nil
		},
	}
	svc := laboratorium.NewService(mockRepo, mockBerkas, mockRawatJalan, mockRawatInap, mockTindakan, 48, testURLBerkas, nil, nil, nil, log)

	res, err := svc.UpdatePermintaanLabMB(context.Background(), "DR01", "2026/09/04/000001", "MB001", shared.StatusLanjutRawatJalan, laboratorium.SimpanPermintaanLabMBRequest{
		PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
			NoRawat:           "2026/09/04/000001",
			TanggalPermintaan: nowStr,
			JamPermintaan:     jamNowStr,
			DiagnosaKlinis:    "Sepsis Update",
		},
		Pemeriksaan: []laboratorium.ItemPemeriksaanLabMBRequest{
			{KodeTindakan: "MB001"},
		},
	})
	if err != nil {
		t.Fatalf("Expected success, got %v", err)
	}
	if res == nil || res.NoPermintaan != "MB001" {
		t.Errorf("Expected result with NoPermintaan MB001, got %+v", res)
	}
}

func TestService_UpdateAndHapusPermintaanLab_ErrNoRowsMapsToNotFound(t *testing.T) {
	log := logger.New()
	mockBerkas := &mockBerkasService{}
	mockRawatJalan := &mockRawatJalanService{}
	mockRawatInap := &mockRawatInapService{}
	mockTindakan := &mockTindakanService{}

	nowStr := time.Now().Format("2006-01-02")
	jamNowStr := time.Now().Format("15:04:05")
	noRawat := "2026/09/04/000001"

	baseHeader := func(noPermintaan string) laboratorium.PermintaanLabHeader {
		return laboratorium.PermintaanLabHeader{
			NoPermintaan:      noPermintaan,
			NoRawat:           noRawat,
			KodeDokterPerujuk: "DR01",
			TanggalSampel:     "0000-00-00",
			TanggalHasil:      "0000-00-00",
			Status:            "ralan",
		}
	}

	t.Run("PK Update & Hapus map sql.ErrNoRows to NotFoundError", func(t *testing.T) {
		mockRepo := &mockRepository{
			detailPermintaanLabPKFn: func(ctx context.Context, noPermintaan string) (*laboratorium.DetailPermintaanLabPK, error) {
				return &laboratorium.DetailPermintaanLabPK{
					PermintaanLabPK: laboratorium.PermintaanLabPK{PermintaanLabHeader: baseHeader(noPermintaan)},
				}, nil
			},
			updatePermintaanLabPKFn: func(ctx context.Context, noPermintaan string, req laboratorium.SimpanPermintaanLabPKRequest, kodeTindakanList []string, templateMap map[string][]int) error {
				return sql.ErrNoRows
			},
			hapusPermintaanLabPKFn: func(ctx context.Context, noPermintaan string) error {
				return sql.ErrNoRows
			},
		}
		svc := laboratorium.NewService(mockRepo, mockBerkas, mockRawatJalan, mockRawatInap, mockTindakan, 48, testURLBerkas, nil, nil, nil, log)

		_, err := svc.UpdatePermintaanLabPK(context.Background(), "DR01", noRawat, "PK001", shared.StatusLanjutRawatJalan, laboratorium.SimpanPermintaanLabPKRequest{
			PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
				NoRawat:           noRawat,
				TanggalPermintaan: nowStr,
				JamPermintaan:     jamNowStr,
				DiagnosaKlinis:    "Febris",
			},
			Pemeriksaan: []laboratorium.ItemPemeriksaanLabPKRequest{{KodeTindakan: "PK001"}},
		})
		var notFound *apperror.NotFoundError
		if !errors.As(err, &notFound) {
			t.Fatalf("expected *apperror.NotFoundError on UpdatePermintaanLabPK, got %T (%v)", err, err)
		}

		notFound = nil
		err = svc.HapusPermintaanLabPK(context.Background(), noRawat, "PK001", shared.StatusLanjutRawatJalan, "DR01")
		if !errors.As(err, &notFound) {
			t.Fatalf("expected *apperror.NotFoundError on HapusPermintaanLabPK, got %T (%v)", err, err)
		}
	})

	t.Run("PA Update & Hapus map sql.ErrNoRows to NotFoundError", func(t *testing.T) {
		mockRepo := &mockRepository{
			detailPermintaanLabPAFn: func(ctx context.Context, noPermintaan string) (*laboratorium.DetailPermintaanLabPA, error) {
				return &laboratorium.DetailPermintaanLabPA{
					PermintaanLabPA: laboratorium.PermintaanLabPA{PermintaanLabHeader: baseHeader(noPermintaan)},
				}, nil
			},
			updatePermintaanLabPAFn: func(ctx context.Context, noPermintaan string, req laboratorium.SimpanPermintaanLabPARequest, kodeTindakanList []string) error {
				return sql.ErrNoRows
			},
			hapusPermintaanLabPAFn: func(ctx context.Context, noPermintaan string) error {
				return sql.ErrNoRows
			},
		}
		svc := laboratorium.NewService(mockRepo, mockBerkas, mockRawatJalan, mockRawatInap, mockTindakan, 48, testURLBerkas, nil, nil, nil, log)

		_, err := svc.UpdatePermintaanLabPA(context.Background(), "DR01", noRawat, "PA001", shared.StatusLanjutRawatJalan, laboratorium.SimpanPermintaanLabPARequest{
			PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
				NoRawat:           noRawat,
				TanggalPermintaan: nowStr,
				JamPermintaan:     jamNowStr,
				DiagnosaKlinis:    "Tumor Mammae",
			},
			Pemeriksaan: []laboratorium.ItemPemeriksaanLabPARequest{{KodeTindakan: "PA001"}},
		})
		var notFound *apperror.NotFoundError
		if !errors.As(err, &notFound) {
			t.Fatalf("expected *apperror.NotFoundError on UpdatePermintaanLabPA, got %T (%v)", err, err)
		}

		notFound = nil
		err = svc.HapusPermintaanLabPA(context.Background(), noRawat, "PA001", shared.StatusLanjutRawatJalan, "DR01")
		if !errors.As(err, &notFound) {
			t.Fatalf("expected *apperror.NotFoundError on HapusPermintaanLabPA, got %T (%v)", err, err)
		}
	})

	t.Run("MB Update & Hapus map sql.ErrNoRows to NotFoundError", func(t *testing.T) {
		mockRepo := &mockRepository{
			detailPermintaanLabMBFn: func(ctx context.Context, noPermintaan string) (*laboratorium.DetailPermintaanLabMB, error) {
				return &laboratorium.DetailPermintaanLabMB{
					PermintaanLabMB: laboratorium.PermintaanLabMB{PermintaanLabHeader: baseHeader(noPermintaan)},
				}, nil
			},
			updatePermintaanLabMBFn: func(ctx context.Context, noPermintaan string, req laboratorium.SimpanPermintaanLabMBRequest, kodeTindakanList []string, templateMap map[string][]int) error {
				return sql.ErrNoRows
			},
			hapusPermintaanLabMBFn: func(ctx context.Context, noPermintaan string) error {
				return sql.ErrNoRows
			},
		}
		svc := laboratorium.NewService(mockRepo, mockBerkas, mockRawatJalan, mockRawatInap, mockTindakan, 48, testURLBerkas, nil, nil, nil, log)

		_, err := svc.UpdatePermintaanLabMB(context.Background(), "DR01", noRawat, "MB001", shared.StatusLanjutRawatJalan, laboratorium.SimpanPermintaanLabMBRequest{
			PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
				NoRawat:           noRawat,
				TanggalPermintaan: nowStr,
				JamPermintaan:     jamNowStr,
				DiagnosaKlinis:    "Sepsis",
			},
			Pemeriksaan: []laboratorium.ItemPemeriksaanLabMBRequest{{KodeTindakan: "MB001"}},
		})
		var notFound *apperror.NotFoundError
		if !errors.As(err, &notFound) {
			t.Fatalf("expected *apperror.NotFoundError on UpdatePermintaanLabMB, got %T (%v)", err, err)
		}

		notFound = nil
		err = svc.HapusPermintaanLabMB(context.Background(), noRawat, "MB001", shared.StatusLanjutRawatJalan, "DR01")
		if !errors.As(err, &notFound) {
			t.Fatalf("expected *apperror.NotFoundError on HapusPermintaanLabMB, got %T (%v)", err, err)
		}
	})
}

func TestService_UpdateAndHapusPermintaanLab_LockedWhenPaid(t *testing.T) {
	log := logger.New()
	mockBerkas := &mockBerkasService{}
	mockRawatJalan := &mockRawatJalanService{}
	mockRawatInap := &mockRawatInapService{}
	mockTindakan := &mockTindakanService{}

	nowStr := time.Now().Format("2006-01-02")
	jamNowStr := time.Now().Format("15:04:05")
	noRawat := "2026/09/04/000001"

	baseHeader := func(noPermintaan string) laboratorium.PermintaanLabHeader {
		return laboratorium.PermintaanLabHeader{
			NoPermintaan:      noPermintaan,
			NoRawat:           noRawat,
			KodeDokterPerujuk: "DR01",
			TanggalSampel:     "0000-00-00",
			TanggalHasil:      "0000-00-00",
			Status:            "ralan",
		}
	}

	assertForbidden := func(t *testing.T, label string, err error) {
		t.Helper()
		var forbidden *apperror.ForbiddenError
		if !errors.As(err, &forbidden) {
			t.Fatalf("%s: expected *apperror.ForbiddenError, got %T (%v)", label, err, err)
		}
	}

	t.Run("PK locked when Pemeriksaan.StatusBayar is Sudah", func(t *testing.T) {
		repoMutated := false
		mockRepo := &mockRepository{
			detailPermintaanLabPKFn: func(ctx context.Context, noPermintaan string) (*laboratorium.DetailPermintaanLabPK, error) {
				return &laboratorium.DetailPermintaanLabPK{
					PermintaanLabPK: laboratorium.PermintaanLabPK{PermintaanLabHeader: baseHeader(noPermintaan)},
					Pemeriksaan: []laboratorium.PemeriksaanLabPKItem{
						{KodeTindakan: "PK01", NamaTindakan: "Darah Lengkap", StatusBayar: "Sudah"},
					},
				}, nil
			},
			updatePermintaanLabPKFn: func(ctx context.Context, noPermintaan string, req laboratorium.SimpanPermintaanLabPKRequest, kodeTindakanList []string, templateMap map[string][]int) error {
				repoMutated = true
				return nil
			},
			hapusPermintaanLabPKFn: func(ctx context.Context, noPermintaan string) error {
				repoMutated = true
				return nil
			},
		}
		svc := laboratorium.NewService(mockRepo, mockBerkas, mockRawatJalan, mockRawatInap, mockTindakan, 48, testURLBerkas, nil, nil, nil, log)

		_, err := svc.UpdatePermintaanLabPK(context.Background(), "DR01", noRawat, "PK001", shared.StatusLanjutRawatJalan, laboratorium.SimpanPermintaanLabPKRequest{
			PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{NoRawat: noRawat, TanggalPermintaan: nowStr, JamPermintaan: jamNowStr, DiagnosaKlinis: "Febris"},
			Pemeriksaan:                []laboratorium.ItemPemeriksaanLabPKRequest{{KodeTindakan: "PK01"}},
		})
		assertForbidden(t, "UpdatePermintaanLabPK", err)

		err = svc.HapusPermintaanLabPK(context.Background(), noRawat, "PK001", shared.StatusLanjutRawatJalan, "DR01")
		assertForbidden(t, "HapusPermintaanLabPK", err)

		if repoMutated {
			t.Fatal("repository Update/Hapus should not be called when order is already paid")
		}
	})

	t.Run("PK locked when DetailTemplate.StatusBayar is Sudah", func(t *testing.T) {
		repoMutated := false
		mockRepo := &mockRepository{
			detailPermintaanLabPKFn: func(ctx context.Context, noPermintaan string) (*laboratorium.DetailPermintaanLabPK, error) {
				return &laboratorium.DetailPermintaanLabPK{
					PermintaanLabPK: laboratorium.PermintaanLabPK{PermintaanLabHeader: baseHeader(noPermintaan)},
					Pemeriksaan: []laboratorium.PemeriksaanLabPKItem{
						{
							KodeTindakan: "PK01",
							NamaTindakan: "Darah Lengkap",
							StatusBayar:  "Belum",
							DetailTemplate: []laboratorium.DetailTemplateLabPKItem{
								{IdTemplate: "10", NamaPemeriksaan: "Hemoglobin", StatusBayar: "Sudah"},
							},
						},
					},
				}, nil
			},
			updatePermintaanLabPKFn: func(ctx context.Context, noPermintaan string, req laboratorium.SimpanPermintaanLabPKRequest, kodeTindakanList []string, templateMap map[string][]int) error {
				repoMutated = true
				return nil
			},
			hapusPermintaanLabPKFn: func(ctx context.Context, noPermintaan string) error {
				repoMutated = true
				return nil
			},
		}
		svc := laboratorium.NewService(mockRepo, mockBerkas, mockRawatJalan, mockRawatInap, mockTindakan, 48, testURLBerkas, nil, nil, nil, log)

		_, err := svc.UpdatePermintaanLabPK(context.Background(), "DR01", noRawat, "PK001", shared.StatusLanjutRawatJalan, laboratorium.SimpanPermintaanLabPKRequest{
			PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{NoRawat: noRawat, TanggalPermintaan: nowStr, JamPermintaan: jamNowStr, DiagnosaKlinis: "Febris"},
			Pemeriksaan:                []laboratorium.ItemPemeriksaanLabPKRequest{{KodeTindakan: "PK01"}},
		})
		assertForbidden(t, "UpdatePermintaanLabPK template paid", err)

		err = svc.HapusPermintaanLabPK(context.Background(), noRawat, "PK001", shared.StatusLanjutRawatJalan, "DR01")
		assertForbidden(t, "HapusPermintaanLabPK template paid", err)

		if repoMutated {
			t.Fatal("repository Update/Hapus should not be called when template is already paid")
		}
	})

	t.Run("PA locked when Pemeriksaan.StatusBayar is Sudah", func(t *testing.T) {
		repoMutated := false
		mockRepo := &mockRepository{
			detailPermintaanLabPAFn: func(ctx context.Context, noPermintaan string) (*laboratorium.DetailPermintaanLabPA, error) {
				return &laboratorium.DetailPermintaanLabPA{
					PermintaanLabPA: laboratorium.PermintaanLabPA{PermintaanLabHeader: baseHeader(noPermintaan)},
					Pemeriksaan: []laboratorium.PemeriksaanLabPAItem{
						{KodeTindakan: "PA01", NamaTindakan: "Biopsi Jaringan", StatusBayar: "Sudah"},
					},
				}, nil
			},
			updatePermintaanLabPAFn: func(ctx context.Context, noPermintaan string, req laboratorium.SimpanPermintaanLabPARequest, kodeTindakanList []string) error {
				repoMutated = true
				return nil
			},
			hapusPermintaanLabPAFn: func(ctx context.Context, noPermintaan string) error {
				repoMutated = true
				return nil
			},
		}
		svc := laboratorium.NewService(mockRepo, mockBerkas, mockRawatJalan, mockRawatInap, mockTindakan, 48, testURLBerkas, nil, nil, nil, log)

		_, err := svc.UpdatePermintaanLabPA(context.Background(), "DR01", noRawat, "PA001", shared.StatusLanjutRawatJalan, laboratorium.SimpanPermintaanLabPARequest{
			PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{NoRawat: noRawat, TanggalPermintaan: nowStr, JamPermintaan: jamNowStr, DiagnosaKlinis: "Tumor Mammae"},
			Pemeriksaan:                []laboratorium.ItemPemeriksaanLabPARequest{{KodeTindakan: "PA01"}},
		})
		assertForbidden(t, "UpdatePermintaanLabPA", err)

		err = svc.HapusPermintaanLabPA(context.Background(), noRawat, "PA001", shared.StatusLanjutRawatJalan, "DR01")
		assertForbidden(t, "HapusPermintaanLabPA", err)

		if repoMutated {
			t.Fatal("repository Update/Hapus should not be called when PA order is already paid")
		}
	})

	t.Run("MB locked when Pemeriksaan or DetailTemplate StatusBayar is Sudah", func(t *testing.T) {
		for _, tc := range []struct {
			name  string
			items []laboratorium.PemeriksaanLabMBItem
		}{
			{
				name: "pemeriksaan paid",
				items: []laboratorium.PemeriksaanLabMBItem{
					{KodeTindakan: "MB01", NamaTindakan: "Kultur Darah", StatusBayar: "Sudah"},
				},
			},
			{
				name: "detail template paid",
				items: []laboratorium.PemeriksaanLabMBItem{
					{
						KodeTindakan: "MB01",
						NamaTindakan: "Kultur Darah",
						StatusBayar:  "Belum",
						DetailTemplate: []laboratorium.DetailTemplateLabMBItem{
							{IdTemplate: "20", NamaPemeriksaan: "Sensitivitas", StatusBayar: "Sudah"},
						},
					},
				},
			},
		} {
			t.Run(tc.name, func(t *testing.T) {
				repoMutated := false
				mockRepo := &mockRepository{
					detailPermintaanLabMBFn: func(ctx context.Context, noPermintaan string) (*laboratorium.DetailPermintaanLabMB, error) {
						return &laboratorium.DetailPermintaanLabMB{
							PermintaanLabMB: laboratorium.PermintaanLabMB{PermintaanLabHeader: baseHeader(noPermintaan)},
							Pemeriksaan:     tc.items,
						}, nil
					},
					updatePermintaanLabMBFn: func(ctx context.Context, noPermintaan string, req laboratorium.SimpanPermintaanLabMBRequest, kodeTindakanList []string, templateMap map[string][]int) error {
						repoMutated = true
						return nil
					},
					hapusPermintaanLabMBFn: func(ctx context.Context, noPermintaan string) error {
						repoMutated = true
						return nil
					},
				}
				svc := laboratorium.NewService(mockRepo, mockBerkas, mockRawatJalan, mockRawatInap, mockTindakan, 48, testURLBerkas, nil, nil, nil, log)

				_, err := svc.UpdatePermintaanLabMB(context.Background(), "DR01", noRawat, "MB001", shared.StatusLanjutRawatJalan, laboratorium.SimpanPermintaanLabMBRequest{
					PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{NoRawat: noRawat, TanggalPermintaan: nowStr, JamPermintaan: jamNowStr, DiagnosaKlinis: "Sepsis"},
					Pemeriksaan:                []laboratorium.ItemPemeriksaanLabMBRequest{{KodeTindakan: "MB01"}},
				})
				assertForbidden(t, "UpdatePermintaanLabMB", err)

				err = svc.HapusPermintaanLabMB(context.Background(), noRawat, "MB001", shared.StatusLanjutRawatJalan, "DR01")
				assertForbidden(t, "HapusPermintaanLabMB", err)

				if repoMutated {
					t.Fatal("repository Update/Hapus should not be called when MB order is already paid")
				}
			})
		}
	})
}

func TestNewService_MaxEditJamDefaultFallback(t *testing.T) {
	log := logger.New()
	noRawat := "2026/09/03/000099"
	now := time.Now()

	mockRepo := &mockRepository{
		simpanPermintaanLabPKFn: func(ctx context.Context, noRawat string, kodeDokter string, statusLanjut shared.StatusLanjut, req laboratorium.SimpanPermintaanLabPKRequest, kodeTindakanList []string, templateMap map[string][]int) (string, error) {
			return "PK202609030001", nil
		},
		detailPermintaanLabPKFn: func(ctx context.Context, noPermintaan string) (*laboratorium.DetailPermintaanLabPK, error) {
			return &laboratorium.DetailPermintaanLabPK{
				PermintaanLabPK: laboratorium.PermintaanLabPK{
					PermintaanLabHeader: laboratorium.PermintaanLabHeader{
						NoPermintaan: noPermintaan,
						NoRawat:      noRawat,
						Status:       "ralan",
					},
				},
			}, nil
		},
	}
	mockBerkas := &mockBerkasService{}
	mockRawatInap := &mockRawatInapService{
		cekStatusKamarInapFn: func(ctx context.Context, nr string) (bool, bool, error) {
			return false, false, nil
		},
	}
	mockTindakan := &mockTindakanService{}

	reg2hAgo := now.Add(-2 * time.Hour)
	svc := laboratorium.NewService(mockRepo, mockBerkas, &mockRawatJalanService{
		getInfoRegistrasiFn: func(ctx context.Context, nr string) (*rawatjalan.InfoRegistrasiPasien, error) {
			return &rawatjalan.InfoRegistrasiPasien{
				TanggalRegistrasi: reg2hAgo.Format("2006-01-02"),
				JamRegistrasi:     reg2hAgo.Format("15:04:05"),
				KodePenjamin:      "UMU",
				StatusBayar:       "Belum Bayar",
			}, nil
		},
	}, mockRawatInap, mockTindakan, 0, testURLBerkas, nil, nil, nil, log)

	_, err := svc.SimpanPermintaanLabPK(context.Background(), "DR01", shared.StatusLanjutRawatJalan, laboratorium.SimpanPermintaanLabPKRequest{
		PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
			NoRawat:           noRawat,
			TanggalPermintaan: now.Format("2006-01-02"),
			JamPermintaan:     now.Format("15:04:05"),
			DiagnosaKlinis:    "Observasi Febris",
		},
		Pemeriksaan: []laboratorium.ItemPemeriksaanLabPKRequest{{KodeTindakan: "LAB01"}},
	})
	if err != nil {
		t.Fatalf("expected maxEditJam=0 to fallback to 48h and allow 2h-old visit, got error: %v", err)
	}

	reg72hAgo := now.Add(-72 * time.Hour)
	svcExpired := laboratorium.NewService(mockRepo, mockBerkas, &mockRawatJalanService{
		getInfoRegistrasiFn: func(ctx context.Context, nr string) (*rawatjalan.InfoRegistrasiPasien, error) {
			return &rawatjalan.InfoRegistrasiPasien{
				TanggalRegistrasi: reg72hAgo.Format("2006-01-02"),
				JamRegistrasi:     reg72hAgo.Format("15:04:05"),
				KodePenjamin:      "UMU",
				StatusBayar:       "Belum Bayar",
			}, nil
		},
	}, mockRawatInap, mockTindakan, -5, testURLBerkas, nil, nil, nil, log)

	_, err = svcExpired.SimpanPermintaanLabPK(context.Background(), "DR01", shared.StatusLanjutRawatJalan, laboratorium.SimpanPermintaanLabPKRequest{
		PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
			NoRawat:           noRawat,
			TanggalPermintaan: now.Format("2006-01-02"),
			JamPermintaan:     now.Format("15:04:05"),
			DiagnosaKlinis:    "Observasi Febris",
		},
		Pemeriksaan: []laboratorium.ItemPemeriksaanLabPKRequest{{KodeTindakan: "LAB01"}},
	})
	if err == nil {
		t.Fatal("expected maxEditJam=-5 to fallback to 48h and reject 72h-old visit, got nil")
	}
}

func TestService_Laboratorium_Bug14WindowAndMultiPenjamin(t *testing.T) {
	now := time.Now()
	oldReg := now.Add(-50 * time.Hour)
	checkout := now.Add(-12 * time.Hour)
	noRawat := "2026/09/05/000001"
	log := logger.New()

	t.Run("Ralan ditolak ForbiddenError jika > 48 jam dari registrasi meskipun aktif di kamar inap", func(t *testing.T) {
		svc := laboratorium.NewService(&mockRepository{}, &mockBerkasService{}, &mockRawatJalanService{
			getInfoRegistrasiFn: func(ctx context.Context, nr string) (*rawatjalan.InfoRegistrasiPasien, error) {
				return &rawatjalan.InfoRegistrasiPasien{
					TanggalRegistrasi: oldReg.Format("2006-01-02"),
					JamRegistrasi:     oldReg.Format("15:04:05"),
					KodePenjamin:      "UMU",
					StatusBayar:       "Belum Bayar",
				}, nil
			},
		}, &mockRawatInapService{
			cekStatusKamarInapFn: func(ctx context.Context, nr string) (bool, bool, error) {
				return true, true, nil
			},
		}, &mockTindakanService{}, 48, testURLBerkas, nil, nil, nil, log)

		_, err := svc.SimpanPermintaanLabPK(context.Background(), "DR01", shared.StatusLanjutRawatJalan, laboratorium.SimpanPermintaanLabPKRequest{
			PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
				NoRawat:           noRawat,
				TanggalPermintaan: now.Format("2006-01-02"),
				JamPermintaan:     now.Format("15:04:05"),
				DiagnosaKlinis:    "Febris",
			},
			Pemeriksaan: []laboratorium.ItemPemeriksaanLabPKRequest{{KodeTindakan: "LAB01"}},
		})
		var fErr *apperror.ForbiddenError
		if !errors.As(err, &fErr) {
			t.Fatalf("expected ForbiddenError for ralan > 48h even when active in ranap, got %v", err)
		}
	})

	t.Run("Ranap checkout <= 48 jam diizinkan jika waktu_permintaan <= waktu_keluar, dan ditolak jika > waktu_keluar", func(t *testing.T) {
		validInput := checkout.Add(-1 * time.Hour)
		mockRepo := &mockRepository{
			simpanPermintaanLabPKFn: func(ctx context.Context, nr, kd string, st shared.StatusLanjut, req laboratorium.SimpanPermintaanLabPKRequest, kt []string, tm map[string][]int) (string, error) {
				return "PK202609050099", nil
			},
			detailPermintaanLabPKFn: func(ctx context.Context, noPermintaan string) (*laboratorium.DetailPermintaanLabPK, error) {
				return &laboratorium.DetailPermintaanLabPK{
					PermintaanLabPK: laboratorium.PermintaanLabPK{
						PermintaanLabHeader: laboratorium.PermintaanLabHeader{NoPermintaan: noPermintaan, Status: "ranap"},
					},
				}, nil
			},
		}
		svc := laboratorium.NewService(mockRepo, &mockBerkasService{}, &mockRawatJalanService{
			getInfoRegistrasiFn: func(ctx context.Context, nr string) (*rawatjalan.InfoRegistrasiPasien, error) {
				return &rawatjalan.InfoRegistrasiPasien{
					TanggalRegistrasi: oldReg.Format("2006-01-02"),
					JamRegistrasi:     oldReg.Format("15:04:05"),
					KodePenjamin:      "UMU",
					StatusBayar:       "Belum Bayar",
				}, nil
			},
		}, &mockRawatInapService{
			cekStatusKamarInapFn: func(ctx context.Context, nr string) (bool, bool, error) {
				return false, true, nil
			},
			getWaktuKeluarTerakhirFn: func(ctx context.Context, nr string) (string, string, error) {
				return checkout.Format("2006-01-02"), checkout.Format("15:04:05"), nil
			},
		}, &mockTindakanService{}, 48, testURLBerkas, nil, nil, nil, log)

		if _, err := svc.SimpanPermintaanLabPK(context.Background(), "DR01", shared.StatusLanjutRawatInap, laboratorium.SimpanPermintaanLabPKRequest{
			PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
				NoRawat:           noRawat,
				TanggalPermintaan: validInput.Format("2006-01-02"),
				JamPermintaan:     validInput.Format("15:04:05"),
				DiagnosaKlinis:    "Febris",
			},
			Pemeriksaan: []laboratorium.ItemPemeriksaanLabPKRequest{{KodeTindakan: "LAB01"}},
		}); err != nil {
			t.Fatalf("expected allowed post-checkout <= 48h, got %v", err)
		}

		afterInput := checkout.Add(30 * time.Minute)
		_, err := svc.SimpanPermintaanLabPK(context.Background(), "DR01", shared.StatusLanjutRawatInap, laboratorium.SimpanPermintaanLabPKRequest{
			PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
				NoRawat:           noRawat,
				TanggalPermintaan: afterInput.Format("2006-01-02"),
				JamPermintaan:     afterInput.Format("15:04:05"),
				DiagnosaKlinis:    "Febris",
			},
			Pemeriksaan: []laboratorium.ItemPemeriksaanLabPKRequest{{KodeTindakan: "LAB01"}},
		})
		var valErr *apperror.ValidationError
		if !errors.As(err, &valErr) || valErr.Fields["tanggal_permintaan"] == "" {
			t.Fatalf("expected ValidationError on tanggal_permintaan when input > checkout, got %v", err)
		}
	})

	t.Run("Multi kode penjamin kunci bayar mengunci UMU saat Sudah Bayar", func(t *testing.T) {
		regRecent := now.Add(-1 * time.Hour)
		svc := laboratorium.NewService(&mockRepository{}, &mockBerkasService{}, &mockRawatJalanService{
			getInfoRegistrasiFn: func(ctx context.Context, nr string) (*rawatjalan.InfoRegistrasiPasien, error) {
				return &rawatjalan.InfoRegistrasiPasien{
					TanggalRegistrasi: regRecent.Format("2006-01-02"),
					JamRegistrasi:     regRecent.Format("15:04:05"),
					KodePenjamin:      "UMU",
					StatusBayar:       "Sudah Bayar",
				}, nil
			},
		}, &mockRawatInapService{}, &mockTindakanService{}, 48, testURLBerkas, nil, nil, nil, log, "BPJ", "UMU")

		_, err := svc.SimpanPermintaanLabPK(context.Background(), "DR01", shared.StatusLanjutRawatJalan, laboratorium.SimpanPermintaanLabPKRequest{
			PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
				NoRawat:           noRawat,
				TanggalPermintaan: now.Format("2006-01-02"),
				JamPermintaan:     now.Format("15:04:05"),
				DiagnosaKlinis:    "Febris",
			},
			Pemeriksaan: []laboratorium.ItemPemeriksaanLabPKRequest{{KodeTindakan: "LAB01"}},
		})
		var bizErr *apperror.BusinessError
		if !errors.As(err, &bizErr) {
			t.Fatalf("expected BusinessError when UMU configured in KODE_PENJAMIN_KUNCI_BAYAR, got %v", err)
		}
	})

	t.Run("JamSampel non-zero tetap mengunci penghapusan permintaan lab meskipun TanggalSampel 0000-00-00", func(t *testing.T) {
		regRecent := now.Add(-1 * time.Hour)
		mockRepo := &mockRepository{
			detailPermintaanLabPKFn: func(ctx context.Context, noPermintaan string) (*laboratorium.DetailPermintaanLabPK, error) {
				return &laboratorium.DetailPermintaanLabPK{
					PermintaanLabPK: laboratorium.PermintaanLabPK{
						PermintaanLabHeader: laboratorium.PermintaanLabHeader{
							NoPermintaan:      noPermintaan,
							NoRawat:           noRawat,
							KodeDokterPerujuk: "DR01",
							Status:            "ralan",
							TanggalSampel:     "0000-00-00",
							JamSampel:         "00:10:00",
							TanggalHasil:      "0000-00-00",
							JamHasil:          "00:00:00",
						},
					},
				}, nil
			},
		}
		svc := laboratorium.NewService(mockRepo, &mockBerkasService{}, &mockRawatJalanService{
			getInfoRegistrasiFn: func(ctx context.Context, nr string) (*rawatjalan.InfoRegistrasiPasien, error) {
				return &rawatjalan.InfoRegistrasiPasien{
					TanggalRegistrasi: regRecent.Format("2006-01-02"),
					JamRegistrasi:     regRecent.Format("15:04:05"),
					KodePenjamin:      "UMU",
					StatusBayar:       "Belum Bayar",
				}, nil
			},
		}, &mockRawatInapService{}, &mockTindakanService{}, 48, testURLBerkas, nil, nil, nil, log)

		err := svc.HapusPermintaanLabPK(context.Background(), noRawat, "PK202609050001", shared.StatusLanjutRawatJalan, "DR01")
		var fErr *apperror.ForbiddenError
		if !errors.As(err, &fErr) {
			t.Fatalf("expected ForbiddenError when JamSampel is non-zero, got %v", err)
		}
	})
}

func TestService_SimpanPermintaanLab_DuplicateKodeValidation(t *testing.T) {
	past := time.Now().Add(-5 * time.Minute)
	tgl := past.Format("2006-01-02")
	jam := past.Format("15:04:05")
	noRawat := "2026/09/05/000001"
	svc := laboratorium.NewService(&mockRepository{}, &mockBerkasService{}, &mockRawatJalanService{}, &mockRawatInapService{}, &mockTindakanService{}, 48, testURLBerkas, nil, nil, nil, logger.New())

	t.Run("PK menolak duplikat KodeTindakan dan KodeTemplate", func(t *testing.T) {
		_, err := svc.SimpanPermintaanLabPK(context.Background(), "DR01", shared.StatusLanjutRawatJalan, laboratorium.SimpanPermintaanLabPKRequest{
			PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
				NoRawat:           noRawat,
				TanggalPermintaan: tgl,
				JamPermintaan:     jam,
				DiagnosaKlinis:    "Febris",
			},
			Pemeriksaan: []laboratorium.ItemPemeriksaanLabPKRequest{
				{KodeTindakan: "LAB01", KodeTemplate: []int{101, 101}},
				{KodeTindakan: "LAB01"},
			},
		})
		var valErr *apperror.ValidationError
		if !errors.As(err, &valErr) || valErr.Fields["pemeriksaan[0].id_template[1]"] == "" || valErr.Fields["pemeriksaan[1].id_tindakan"] == "" {
			t.Fatalf("expected ValidationError on duplicate template and tindakan, got %v", err)
		}
	})

	t.Run("PA menolak duplikat KodeTindakan", func(t *testing.T) {
		_, err := svc.SimpanPermintaanLabPA(context.Background(), "DR01", shared.StatusLanjutRawatJalan, laboratorium.SimpanPermintaanLabPARequest{
			PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
				NoRawat:           noRawat,
				TanggalPermintaan: tgl,
				JamPermintaan:     jam,
				DiagnosaKlinis:    "Tumor",
			},
			Pemeriksaan: []laboratorium.ItemPemeriksaanLabPARequest{
				{KodeTindakan: "PA01"},
				{KodeTindakan: "PA01"},
			},
		})
		var valErr *apperror.ValidationError
		if !errors.As(err, &valErr) || valErr.Fields["pemeriksaan[1].id_tindakan"] == "" {
			t.Fatalf("expected ValidationError on duplicate PA tindakan, got %v", err)
		}
	})

	t.Run("MB menolak duplikat KodeTindakan dan KodeTemplate", func(t *testing.T) {
		_, err := svc.SimpanPermintaanLabMB(context.Background(), "DR01", shared.StatusLanjutRawatJalan, laboratorium.SimpanPermintaanLabMBRequest{
			PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
				NoRawat:           noRawat,
				TanggalPermintaan: tgl,
				JamPermintaan:     jam,
				DiagnosaKlinis:    "Sepsis",
			},
			Pemeriksaan: []laboratorium.ItemPemeriksaanLabMBRequest{
				{KodeTindakan: "MB01", KodeTemplate: []int{201, 201}},
				{KodeTindakan: "MB01"},
			},
		})
		var valErr *apperror.ValidationError
		if !errors.As(err, &valErr) || valErr.Fields["pemeriksaan[0].id_template[1]"] == "" || valErr.Fields["pemeriksaan[1].id_tindakan"] == "" {
			t.Fatalf("expected ValidationError on duplicate MB template and tindakan, got %v", err)
		}
	})
}

func TestSimpanPermintaanLab_RejectsBatalVisit(t *testing.T) {
	now := time.Now().Add(-10 * time.Minute)
	noRawat := "2026/11/16/000001"
	svc := laboratorium.NewService(&mockRepository{}, &mockBerkasService{}, &mockRawatJalanService{
		getInfoRegistrasiFn: func(ctx context.Context, nr string) (*rawatjalan.InfoRegistrasiPasien, error) {
			return &rawatjalan.InfoRegistrasiPasien{
				TanggalRegistrasi: now.Format("2006-01-02"),
				JamRegistrasi:     now.Format("15:04:05"),
				KodePenjamin:      "UMU",
				StatusBayar:       "Belum Bayar",
				StatusPemeriksaan: "Batal",
			}, nil
		},
	}, &mockRawatInapService{}, &mockTindakanService{}, 48, testURLBerkas, nil, nil, nil, logger.New(), "BPJ")

	_, err := svc.SimpanPermintaanLabPK(context.Background(), "DR01", shared.StatusLanjutRawatJalan, laboratorium.SimpanPermintaanLabPKRequest{
		PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
			NoRawat:           noRawat,
			TanggalPermintaan: now.Format("2006-01-02"),
			JamPermintaan:     now.Add(2 * time.Minute).Format("15:04:05"),
			DiagnosaKlinis:    "Febris",
		},
		Pemeriksaan: []laboratorium.ItemPemeriksaanLabPKRequest{{KodeTindakan: "LAB01"}},
	})
	var bizErr *apperror.BusinessError
	if !errors.As(err, &bizErr) {
		t.Fatalf("expected *apperror.BusinessError on Batal visit, got %T (%v)", err, err)
	}
}

func TestUpdateAndHapusPermintaanLab_ConcurrentCashierAndSampleRaceReturnsForbidden(t *testing.T) {
	now := time.Now().Add(-10 * time.Minute)
	noRawat := "2026/11/16/000001"
	rj := &mockRawatJalanService{
		getInfoRegistrasiFn: func(ctx context.Context, _ string) (*rawatjalan.InfoRegistrasiPasien, error) {
			return &rawatjalan.InfoRegistrasiPasien{
				TanggalRegistrasi: now.Format("2006-01-02"),
				JamRegistrasi:     now.Format("15:04:05"),
				KodePenjamin:      "UMU",
				StatusBayar:       "Belum Bayar",
				StatusPemeriksaan: "Belum",
			}, nil
		},
	}
	tindakanSvc := &mockTindakanService{
		cekKeberadaanTindakanLabFn: func(ctx context.Context, _ shared.KategoriLab, _ []string) (map[string]bool, error) {
			return map[string]bool{"LAB01": true}, nil
		},
	}

	pkDetailCalls := 0
	repo := &mockRepository{
		detailPermintaanLabPKFn: func(ctx context.Context, noPermintaan string) (*laboratorium.DetailPermintaanLabPK, error) {
			pkDetailCalls++
			bayar := "Belum"
			if pkDetailCalls > 1 {
				bayar = "Sudah"
			}
			return &laboratorium.DetailPermintaanLabPK{
				PermintaanLabPK: laboratorium.PermintaanLabPK{
					PermintaanLabHeader: laboratorium.PermintaanLabHeader{
						NoPermintaan:      noPermintaan,
						NoRawat:           noRawat,
						KodeDokterPerujuk: "DR01",
						Status:            "ralan",
						TanggalSampel:     "0000-00-00",
						JamSampel:         "00:00:00",
						TanggalHasil:      "0000-00-00",
						JamHasil:          "00:00:00",
					},
				},
				Pemeriksaan: []laboratorium.PemeriksaanLabPKItem{
					{KodeTindakan: "LAB01", NamaTindakan: "Darah Lengkap", StatusBayar: bayar},
				},
			}, nil
		},
		updatePermintaanLabPKFn: func(ctx context.Context, _ string, _ laboratorium.SimpanPermintaanLabPKRequest, _ []string, _ map[string][]int) error {
			return sql.ErrNoRows
		},
	}

	svc := laboratorium.NewService(repo, &mockBerkasService{}, rj, &mockRawatInapService{}, tindakanSvc, 48, testURLBerkas, nil, nil, nil, logger.New(), "BPJ")
	_, err := svc.UpdatePermintaanLabPK(context.Background(), "DR01", noRawat, "PK202611160001", shared.StatusLanjutRawatJalan, laboratorium.SimpanPermintaanLabPKRequest{
		PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
			NoRawat:           noRawat,
			TanggalPermintaan: now.Format("2006-01-02"),
			JamPermintaan:     now.Add(2 * time.Minute).Format("15:04:05"),
			DiagnosaKlinis:    "Febris",
		},
		Pemeriksaan: []laboratorium.ItemPemeriksaanLabPKRequest{{KodeTindakan: "LAB01"}},
	})
	var fErr *apperror.ForbiddenError
	if !errors.As(err, &fErr) {
		t.Fatalf("expected *apperror.ForbiddenError when cashier paid concurrently on Lab PK, got %T (%v)", err, err)
	}
}

func TestService_Laboratorium_Batch4PolicyAuthAndAutoFill(t *testing.T) {
	noRawat := "2026/09/05/000001"

	t.Run("Ralan 24 jam default, SetMaxEditRalanJam override, dan Ranap 48 jam pasca-keluar", func(t *testing.T) {
		reg25h := time.Now().Add(-25 * time.Hour)
		rj := &mockRawatJalanService{
			getInfoRegistrasiFn: func(ctx context.Context, nr string) (*rawatjalan.InfoRegistrasiPasien, error) {
				return &rawatjalan.InfoRegistrasiPasien{
					TanggalRegistrasi: reg25h.Format("2006-01-02"),
					JamRegistrasi:     reg25h.Format("15:04:05"),
					KodeDokter:        "DR01",
					KodePenjamin:      "UMU",
					StatusBayar:       "Belum Bayar",
				}, nil
			},
		}
		repo := &mockRepository{
			simpanPermintaanLabPAFn: func(ctx context.Context, nr, kd string, st shared.StatusLanjut, req laboratorium.SimpanPermintaanLabPARequest, list []string) (string, error) {
				return "PA202609050001", nil
			},
			detailPermintaanLabPAFn: func(ctx context.Context, noPerm string) (*laboratorium.DetailPermintaanLabPA, error) {
				return &laboratorium.DetailPermintaanLabPA{
					PermintaanLabPA: laboratorium.PermintaanLabPA{
						PermintaanLabHeader: laboratorium.PermintaanLabHeader{NoPermintaan: noPerm, NoRawat: noRawat, Status: "Ralan"},
					},
				}, nil
			},
		}
		svc := laboratorium.NewService(repo, &mockBerkasService{}, rj, &mockRawatInapService{}, &mockTindakanService{}, 48, testURLBerkas, nil, nil, nil, logger.New())
		req := laboratorium.SimpanPermintaanLabPARequest{
			PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
				NoRawat:           noRawat,
				TanggalPermintaan: time.Now().Add(-1 * time.Hour).Format("2006-01-02"),
				JamPermintaan:     time.Now().Add(-1 * time.Hour).Format("15:04:05"),
				DiagnosaKlinis:    "Tumor",
			},
			Pemeriksaan: []laboratorium.ItemPemeriksaanLabPARequest{{KodeTindakan: "PA01"}},
		}

		_, err := svc.SimpanPermintaanLabPA(context.Background(), "DR01", shared.StatusLanjutRawatJalan, req)
		var forbidden *apperror.ForbiddenError
		if !errors.As(err, &forbidden) || !strings.Contains(err.Error(), "24 jam") {
			t.Fatalf("expected ForbiddenError mentioning 24 jam, got %v", err)
		}

		svc.SetMaxEditRalanJam(30)
		if _, err := svc.SimpanPermintaanLabPA(context.Background(), "DR01", shared.StatusLanjutRawatJalan, req); err != nil {
			t.Fatalf("expected success after SetMaxEditRalanJam(30), got %v", err)
		}
	})

	t.Run("SimpanPermintaanLab PK/PA/MB status Ralan menolak 403 jika bukan DPJP/konsulen", func(t *testing.T) {
		now := time.Now().Add(-1 * time.Hour)
		rj := &mockRawatJalanService{
			getInfoRegistrasiFn: func(ctx context.Context, nr string) (*rawatjalan.InfoRegistrasiPasien, error) {
				return &rawatjalan.InfoRegistrasiPasien{
					TanggalRegistrasi: now.Format("2006-01-02"),
					JamRegistrasi:     now.Format("15:04:05"),
					KodeDokter:        "DR_DPJP",
					KodePenjamin:      "UMU",
					StatusBayar:       "Belum Bayar",
				}, nil
			},
			cekAksesKunjunganFn: func(ctx context.Context, nr, kd string) (bool, bool, error) {
				return true, false, nil
			},
		}
		svc := laboratorium.NewService(&mockRepository{}, &mockBerkasService{}, rj, &mockRawatInapService{}, &mockTindakanService{}, 48, testURLBerkas, nil, nil, nil, logger.New())
		hdr := laboratorium.PermintaanLabHeaderRequest{
			NoRawat:           noRawat,
			TanggalPermintaan: time.Now().Format("2006-01-02"),
			JamPermintaan:     time.Now().Format("15:04:05"),
			DiagnosaKlinis:    "Febris",
		}

		var forbidden *apperror.ForbiddenError
		if _, err := svc.SimpanPermintaanLabPK(context.Background(), "DR_OTHER", shared.StatusLanjutRawatJalan, laboratorium.SimpanPermintaanLabPKRequest{
			PermintaanLabHeaderRequest: hdr,
			Pemeriksaan:                []laboratorium.ItemPemeriksaanLabPKRequest{{KodeTindakan: "PK01"}},
		}); !errors.As(err, &forbidden) {
			t.Fatalf("PK expected 403 ForbiddenError, got %v", err)
		}
		if _, err := svc.SimpanPermintaanLabPA(context.Background(), "DR_OTHER", shared.StatusLanjutRawatJalan, laboratorium.SimpanPermintaanLabPARequest{
			PermintaanLabHeaderRequest: hdr,
			Pemeriksaan:                []laboratorium.ItemPemeriksaanLabPARequest{{KodeTindakan: "PA01"}},
		}); !errors.As(err, &forbidden) {
			t.Fatalf("PA expected 403 ForbiddenError, got %v", err)
		}
		if _, err := svc.SimpanPermintaanLabMB(context.Background(), "DR_OTHER", shared.StatusLanjutRawatJalan, laboratorium.SimpanPermintaanLabMBRequest{
			PermintaanLabHeaderRequest: hdr,
			Pemeriksaan:                []laboratorium.ItemPemeriksaanLabMBRequest{{KodeTindakan: "MB01"}},
		}); !errors.As(err, &forbidden) {
			t.Fatalf("MB expected 403 ForbiddenError, got %v", err)
		}
	})

	t.Run("Auto-fill sub-template PK saat KodeTemplate kosong dan MB tetap izinkan 0 template", func(t *testing.T) {
		var capturedPKTemplates map[string][]int
		var capturedMBTemplates map[string][]int
		repo := &mockRepository{
			getTemplateIDsByTindakanFn: func(ctx context.Context, listKode []string) (map[string][]int, error) {
				res := make(map[string][]int)
				for _, k := range listKode {
					if k == "PK01" {
						res[k] = []int{10, 20, 30}
					}
					// MB01 intentionally has 0 rows in template_laboratorium
				}
				return res, nil
			},
			simpanPermintaanLabPKFn: func(ctx context.Context, nr, kd string, st shared.StatusLanjut, req laboratorium.SimpanPermintaanLabPKRequest, list []string, tmplMap map[string][]int) (string, error) {
				capturedPKTemplates = tmplMap
				return "PK202609050001", nil
			},
			detailPermintaanLabPKFn: func(ctx context.Context, noPerm string) (*laboratorium.DetailPermintaanLabPK, error) {
				return &laboratorium.DetailPermintaanLabPK{
					PermintaanLabPK: laboratorium.PermintaanLabPK{
						PermintaanLabHeader: laboratorium.PermintaanLabHeader{NoPermintaan: noPerm, NoRawat: noRawat, Status: "Ralan"},
					},
				}, nil
			},
			simpanPermintaanLabMBFn: func(ctx context.Context, nr, kd string, st shared.StatusLanjut, req laboratorium.SimpanPermintaanLabMBRequest, list []string, tmplMap map[string][]int) (string, error) {
				capturedMBTemplates = tmplMap
				return "MB202609050001", nil
			},
			detailPermintaanLabMBFn: func(ctx context.Context, noPerm string) (*laboratorium.DetailPermintaanLabMB, error) {
				return &laboratorium.DetailPermintaanLabMB{
					PermintaanLabMB: laboratorium.PermintaanLabMB{
						PermintaanLabHeader: laboratorium.PermintaanLabHeader{NoPermintaan: noPerm, NoRawat: noRawat, Status: "Ralan"},
					},
				}, nil
			},
		}
		svc := laboratorium.NewService(repo, &mockBerkasService{}, &mockRawatJalanService{}, &mockRawatInapService{}, &mockTindakanService{}, 48, testURLBerkas, nil, nil, nil, logger.New())
		hdr := laboratorium.PermintaanLabHeaderRequest{
			NoRawat:           noRawat,
			TanggalPermintaan: time.Now().Format("2006-01-02"),
			JamPermintaan:     time.Now().Format("15:04:05"),
			DiagnosaKlinis:    "Febris",
		}

		if _, err := svc.SimpanPermintaanLabPK(context.Background(), "DR01", shared.StatusLanjutRawatJalan, laboratorium.SimpanPermintaanLabPKRequest{
			PermintaanLabHeaderRequest: hdr,
			Pemeriksaan:                []laboratorium.ItemPemeriksaanLabPKRequest{{KodeTindakan: "PK01"}},
		}); err != nil {
			t.Fatalf("PK auto-fill unexpected error: %v", err)
		}
		if len(capturedPKTemplates["PK01"]) != 3 || capturedPKTemplates["PK01"][0] != 10 || capturedPKTemplates["PK01"][2] != 30 {
			t.Fatalf("expected auto-filled PK templates [10 20 30], got %v", capturedPKTemplates)
		}

		if _, err := svc.SimpanPermintaanLabMB(context.Background(), "DR01", shared.StatusLanjutRawatJalan, laboratorium.SimpanPermintaanLabMBRequest{
			PermintaanLabHeaderRequest: hdr,
			Pemeriksaan:                []laboratorium.ItemPemeriksaanLabMBRequest{{KodeTindakan: "MB01"}},
		}); err != nil {
			t.Fatalf("MB 0-template unexpected error: %v", err)
		}
		if len(capturedMBTemplates["MB01"]) != 0 {
			t.Fatalf("expected 0 templates for MB01, got %v", capturedMBTemplates)
		}
	})
}

func TestService_Laboratorium_RevokedKonsulenRalanBlockedOnUpdateAndDelete(t *testing.T) {
	now := time.Now().Add(-1 * time.Hour)
	noRawat := "2026/09/05/000001"
	hdr := laboratorium.PermintaanLabHeaderRequest{
		NoRawat:           noRawat,
		TanggalPermintaan: time.Now().Format("2006-01-02"),
		JamPermintaan:     time.Now().Format("15:04:05"),
		DiagnosaKlinis:    "Febris",
	}

	makeRJRevoked := func() *mockRawatJalanService {
		return &mockRawatJalanService{
			getInfoRegistrasiFn: func(ctx context.Context, nr string) (*rawatjalan.InfoRegistrasiPasien, error) {
				return &rawatjalan.InfoRegistrasiPasien{
					TanggalRegistrasi: now.Format("2006-01-02"),
					JamRegistrasi:     now.Format("15:04:05"),
					KodeDokter:        "DR_DPJP",
					KodePenjamin:      "UMU",
					StatusBayar:       "Belum Bayar",
				}, nil
			},
			cekAksesKunjunganFn: func(ctx context.Context, nr, kd string) (bool, bool, error) {
				return true, false, nil
			},
		}
	}

	mutated := false
	repo := &mockRepository{
		detailPermintaanLabPKFn: func(ctx context.Context, noPerm string) (*laboratorium.DetailPermintaanLabPK, error) {
			return &laboratorium.DetailPermintaanLabPK{
				PermintaanLabPK: laboratorium.PermintaanLabPK{
					PermintaanLabHeader: laboratorium.PermintaanLabHeader{
						NoPermintaan:      noPerm,
						NoRawat:           noRawat,
						KodeDokterPerujuk: "DR_KONSULEN",
						Status:            "ralan",
						TanggalSampel:     "0000-00-00",
						JamSampel:         "00:00:00",
						TanggalHasil:      "0000-00-00",
						JamHasil:          "00:00:00",
					},
				},
			}, nil
		},
		detailPermintaanLabPAFn: func(ctx context.Context, noPerm string) (*laboratorium.DetailPermintaanLabPA, error) {
			return &laboratorium.DetailPermintaanLabPA{
				PermintaanLabPA: laboratorium.PermintaanLabPA{
					PermintaanLabHeader: laboratorium.PermintaanLabHeader{
						NoPermintaan:      noPerm,
						NoRawat:           noRawat,
						KodeDokterPerujuk: "DR_KONSULEN",
						Status:            "ralan",
						TanggalSampel:     "0000-00-00",
						JamSampel:         "00:00:00",
						TanggalHasil:      "0000-00-00",
						JamHasil:          "00:00:00",
					},
				},
			}, nil
		},
		detailPermintaanLabMBFn: func(ctx context.Context, noPerm string) (*laboratorium.DetailPermintaanLabMB, error) {
			return &laboratorium.DetailPermintaanLabMB{
				PermintaanLabMB: laboratorium.PermintaanLabMB{
					PermintaanLabHeader: laboratorium.PermintaanLabHeader{
						NoPermintaan:      noPerm,
						NoRawat:           noRawat,
						KodeDokterPerujuk: "DR_KONSULEN",
						Status:            "ralan",
						TanggalSampel:     "0000-00-00",
						JamSampel:         "00:00:00",
						TanggalHasil:      "0000-00-00",
						JamHasil:          "00:00:00",
					},
				},
			}, nil
		},
		updatePermintaanLabPKFn: func(ctx context.Context, _ string, _ laboratorium.SimpanPermintaanLabPKRequest, _ []string, _ map[string][]int) error {
			mutated = true
			return nil
		},
		hapusPermintaanLabPKFn: func(ctx context.Context, _ string) error {
			mutated = true
			return nil
		},
		updatePermintaanLabPAFn: func(ctx context.Context, _ string, _ laboratorium.SimpanPermintaanLabPARequest, _ []string) error {
			mutated = true
			return nil
		},
		hapusPermintaanLabPAFn: func(ctx context.Context, _ string) error {
			mutated = true
			return nil
		},
		updatePermintaanLabMBFn: func(ctx context.Context, _ string, _ laboratorium.SimpanPermintaanLabMBRequest, _ []string, _ map[string][]int) error {
			mutated = true
			return nil
		},
		hapusPermintaanLabMBFn: func(ctx context.Context, _ string) error {
			mutated = true
			return nil
		},
	}

	svc := laboratorium.NewService(repo, &mockBerkasService{}, makeRJRevoked(), &mockRawatInapService{}, &mockTindakanService{}, 48, testURLBerkas, nil, nil, nil, logger.New())

	var forbidden *apperror.ForbiddenError

	if _, err := svc.UpdatePermintaanLabPK(context.Background(), "DR_KONSULEN", noRawat, "PK001", shared.StatusLanjutRawatJalan, laboratorium.SimpanPermintaanLabPKRequest{
		PermintaanLabHeaderRequest: hdr,
		Pemeriksaan:                []laboratorium.ItemPemeriksaanLabPKRequest{{KodeTindakan: "PK01"}},
	}); !errors.As(err, &forbidden) {
		t.Fatalf("UpdatePermintaanLabPK expected 403 ForbiddenError for revoked konsulen, got %T (%v)", err, err)
	}
	if err := svc.HapusPermintaanLabPK(context.Background(), noRawat, "PK001", shared.StatusLanjutRawatJalan, "DR_KONSULEN"); !errors.As(err, &forbidden) {
		t.Fatalf("HapusPermintaanLabPK expected 403 ForbiddenError for revoked konsulen, got %T (%v)", err, err)
	}

	if _, err := svc.UpdatePermintaanLabPA(context.Background(), "DR_KONSULEN", noRawat, "PA001", shared.StatusLanjutRawatJalan, laboratorium.SimpanPermintaanLabPARequest{
		PermintaanLabHeaderRequest: hdr,
		Pemeriksaan:                []laboratorium.ItemPemeriksaanLabPARequest{{KodeTindakan: "PA01"}},
	}); !errors.As(err, &forbidden) {
		t.Fatalf("UpdatePermintaanLabPA expected 403 ForbiddenError for revoked konsulen, got %T (%v)", err, err)
	}
	if err := svc.HapusPermintaanLabPA(context.Background(), noRawat, "PA001", shared.StatusLanjutRawatJalan, "DR_KONSULEN"); !errors.As(err, &forbidden) {
		t.Fatalf("HapusPermintaanLabPA expected 403 ForbiddenError for revoked konsulen, got %T (%v)", err, err)
	}

	if _, err := svc.UpdatePermintaanLabMB(context.Background(), "DR_KONSULEN", noRawat, "MB001", shared.StatusLanjutRawatJalan, laboratorium.SimpanPermintaanLabMBRequest{
		PermintaanLabHeaderRequest: hdr,
		Pemeriksaan:                []laboratorium.ItemPemeriksaanLabMBRequest{{KodeTindakan: "MB01"}},
	}); !errors.As(err, &forbidden) {
		t.Fatalf("UpdatePermintaanLabMB expected 403 ForbiddenError for revoked konsulen, got %T (%v)", err, err)
	}
	if err := svc.HapusPermintaanLabMB(context.Background(), noRawat, "MB001", shared.StatusLanjutRawatJalan, "DR_KONSULEN"); !errors.As(err, &forbidden) {
		t.Fatalf("HapusPermintaanLabMB expected 403 ForbiddenError for revoked konsulen, got %T (%v)", err, err)
	}

	if mutated {
		t.Fatal("expected no repository mutation to occur when konsulen Ralan access is revoked")
	}
}

func TestUpdatePermintaanLab_UsesNoRawatParamForRegistrationValidation(t *testing.T) {
	now := time.Now().Add(-1 * time.Hour)
	tgl := now.Format("2006-01-02")
	jam := now.Format("15:04:05")
	paramNoRawat := "2026/09/05/000001"
	otherNoRawat := "2026/09/05/999999"

	var aksesNoRawats []string
	var infoNoRawats []string

	rj := &mockRawatJalanService{
		cekAksesKunjunganFn: func(ctx context.Context, nr, kd string) (bool, bool, error) {
			aksesNoRawats = append(aksesNoRawats, nr)
			return true, true, nil
		},
		getInfoRegistrasiFn: func(ctx context.Context, nr string) (*rawatjalan.InfoRegistrasiPasien, error) {
			infoNoRawats = append(infoNoRawats, nr)
			return &rawatjalan.InfoRegistrasiPasien{
				TanggalRegistrasi: tgl,
				JamRegistrasi:     jam,
				KodeDokter:        "DR_DPJP",
				KodePenjamin:      "UMU",
				StatusBayar:       "Belum Bayar",
			}, nil
		},
	}

	makeHeader := func(noPerm string) laboratorium.PermintaanLabHeader {
		return laboratorium.PermintaanLabHeader{
			NoPermintaan:      noPerm,
			NoRawat:           paramNoRawat,
			TanggalPermintaan: tgl,
			JamPermintaan:     jam,
			KodeDokterPerujuk: "DR01",
			Status:            "ralan",
			TanggalSampel:     "0000-00-00",
			JamSampel:         "00:00:00",
			TanggalHasil:      "0000-00-00",
			JamHasil:          "00:00:00",
		}
	}

	repo := &mockRepository{
		detailPermintaanLabPKFn: func(ctx context.Context, noPerm string) (*laboratorium.DetailPermintaanLabPK, error) {
			return &laboratorium.DetailPermintaanLabPK{
				PermintaanLabPK: laboratorium.PermintaanLabPK{PermintaanLabHeader: makeHeader(noPerm)},
			}, nil
		},
		detailPermintaanLabPAFn: func(ctx context.Context, noPerm string) (*laboratorium.DetailPermintaanLabPA, error) {
			return &laboratorium.DetailPermintaanLabPA{
				PermintaanLabPA: laboratorium.PermintaanLabPA{PermintaanLabHeader: makeHeader(noPerm)},
			}, nil
		},
		detailPermintaanLabMBFn: func(ctx context.Context, noPerm string) (*laboratorium.DetailPermintaanLabMB, error) {
			return &laboratorium.DetailPermintaanLabMB{
				PermintaanLabMB: laboratorium.PermintaanLabMB{PermintaanLabHeader: makeHeader(noPerm)},
			}, nil
		},
	}

	svc := laboratorium.NewService(repo, &mockBerkasService{}, rj, &mockRawatInapService{}, &mockTindakanService{}, 48, testURLBerkas, nil, nil, nil, logger.New())
	hdr := laboratorium.PermintaanLabHeaderRequest{
		NoRawat:           otherNoRawat,
		TanggalPermintaan: tgl,
		JamPermintaan:     jam,
		DiagnosaKlinis:    "Febris",
	}

	if _, err := svc.UpdatePermintaanLabPK(context.Background(), "DR01", paramNoRawat, "PK001", shared.StatusLanjutRawatJalan, laboratorium.SimpanPermintaanLabPKRequest{
		PermintaanLabHeaderRequest: hdr,
		Pemeriksaan:                []laboratorium.ItemPemeriksaanLabPKRequest{{KodeTindakan: "PK01", KodeTemplate: []int{1}}},
	}); err != nil {
		t.Fatalf("UpdatePermintaanLabPK unexpected error: %v", err)
	}
	if _, err := svc.UpdatePermintaanLabPA(context.Background(), "DR01", paramNoRawat, "PA001", shared.StatusLanjutRawatJalan, laboratorium.SimpanPermintaanLabPARequest{
		PermintaanLabHeaderRequest: hdr,
		Pemeriksaan:                []laboratorium.ItemPemeriksaanLabPARequest{{KodeTindakan: "PA01"}},
	}); err != nil {
		t.Fatalf("UpdatePermintaanLabPA unexpected error: %v", err)
	}
	if _, err := svc.UpdatePermintaanLabMB(context.Background(), "DR01", paramNoRawat, "MB001", shared.StatusLanjutRawatJalan, laboratorium.SimpanPermintaanLabMBRequest{
		PermintaanLabHeaderRequest: hdr,
		Pemeriksaan:                []laboratorium.ItemPemeriksaanLabMBRequest{{KodeTindakan: "MB01", KodeTemplate: []int{1}}},
	}); err != nil {
		t.Fatalf("UpdatePermintaanLabMB unexpected error: %v", err)
	}

	if len(aksesNoRawats) != 3 || len(infoNoRawats) != 3 {
		t.Fatalf("expected 3 calls each to CekAksesKunjungan and GetInfoRegistrasi, got %d and %d", len(aksesNoRawats), len(infoNoRawats))
	}
	for i, nr := range aksesNoRawats {
		if nr != paramNoRawat {
			t.Errorf("CekAksesKunjungan[%d] expected %q, got %q", i, paramNoRawat, nr)
		}
	}
	for i, nr := range infoNoRawats {
		if nr != paramNoRawat {
			t.Errorf("GetInfoRegistrasi[%d] expected %q, got %q", i, paramNoRawat, nr)
		}
	}
}

func TestLaboratoriumRalan_Batas24JamWaktuAcuanRalan(t *testing.T) {
	noRawat := "2026/09/05/000077"
	reg30h := time.Now().Add(-30 * time.Hour)
	now := time.Now().Add(-1 * time.Hour)

	makeReq := func() laboratorium.SimpanPermintaanLabPARequest {
		return laboratorium.SimpanPermintaanLabPARequest{
			PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
				NoRawat:           noRawat,
				TanggalPermintaan: now.Format("2006-01-02"),
				JamPermintaan:     now.Format("15:04:05"),
				DiagnosaKlinis:    "Tumor",
			},
			Pemeriksaan: []laboratorium.ItemPemeriksaanLabPARequest{{KodeTindakan: "PA01"}},
		}
	}

	makeRepo := func() *mockRepository {
		return &mockRepository{
			simpanPermintaanLabPAFn: func(ctx context.Context, nr, kd string, st shared.StatusLanjut, req laboratorium.SimpanPermintaanLabPARequest, list []string) (string, error) {
				return "PA202609050077", nil
			},
			detailPermintaanLabPAFn: func(ctx context.Context, noPerm string) (*laboratorium.DetailPermintaanLabPA, error) {
				return &laboratorium.DetailPermintaanLabPA{
					PermintaanLabPA: laboratorium.PermintaanLabPA{
						PermintaanLabHeader: laboratorium.PermintaanLabHeader{NoPermintaan: noPerm, NoRawat: noRawat, Status: "Ralan"},
					},
				}, nil
			},
		}
	}

	t.Run("<=24j dari registrasi langsung lolos tanpa memanggil GetWaktuAcuanRalan", func(t *testing.T) {
		reg2h := time.Now().Add(-2 * time.Hour)
		acuanCalled := false
		rj := &mockRawatJalanService{
			getInfoRegistrasiFn: func(ctx context.Context, nr string) (*rawatjalan.InfoRegistrasiPasien, error) {
				return &rawatjalan.InfoRegistrasiPasien{
					TanggalRegistrasi: reg2h.Format("2006-01-02"),
					JamRegistrasi:     reg2h.Format("15:04:05"),
					KodeDokter:        "DR01",
					KodePenjamin:      "UMU",
					StatusBayar:       "Belum Bayar",
				}, nil
			},
			getWaktuAcuanRalanFn: func(ctx context.Context, nr string, wr time.Time) (time.Time, string, error) {
				acuanCalled = true
				return wr, "registrasi", nil
			},
		}

		svc := laboratorium.NewService(makeRepo(), &mockBerkasService{}, rj, &mockRawatInapService{}, &mockTindakanService{}, 48, testURLBerkas, nil, nil, nil, logger.New())
		if _, err := svc.SimpanPermintaanLabPA(context.Background(), "DR01", shared.StatusLanjutRawatJalan, makeReq()); err != nil {
			t.Fatalf("expected success within 24h of registrasi, got %v", err)
		}
		if acuanCalled {
			t.Fatal("expected GetWaktuAcuanRalan NOT to be called when within 24h of registrasi")
		}
	})

	t.Run(">24j dari registrasi tetapi <=24j dari pemeriksaan_ralan diizinkan", func(t *testing.T) {
		acuan9h := time.Now().Add(-9 * time.Hour)
		acuanCalled := false
		rj := &mockRawatJalanService{
			getInfoRegistrasiFn: func(ctx context.Context, nr string) (*rawatjalan.InfoRegistrasiPasien, error) {
				return &rawatjalan.InfoRegistrasiPasien{
					TanggalRegistrasi: reg30h.Format("2006-01-02"),
					JamRegistrasi:     reg30h.Format("15:04:05"),
					KodeDokter:        "DR01",
					KodePenjamin:      "UMU",
					StatusBayar:       "Belum Bayar",
				}, nil
			},
			getWaktuAcuanRalanFn: func(ctx context.Context, nr string, wr time.Time) (time.Time, string, error) {
				acuanCalled = true
				return acuan9h, "pemeriksaan_ralan", nil
			},
		}

		svc := laboratorium.NewService(makeRepo(), &mockBerkasService{}, rj, &mockRawatInapService{}, &mockTindakanService{}, 48, testURLBerkas, nil, nil, nil, logger.New())
		if _, err := svc.SimpanPermintaanLabPA(context.Background(), "DR01", shared.StatusLanjutRawatJalan, makeReq()); err != nil {
			t.Fatalf("expected allowed when <=24h from pemeriksaan_ralan, got %v", err)
		}
		if !acuanCalled {
			t.Fatal("expected GetWaktuAcuanRalan to be called")
		}
	})

	t.Run(">24j dari pemberian_obat ditolak 403 dengan detail log sumber dan waktu acuan", func(t *testing.T) {
		acuan25h := time.Now().Add(-25 * time.Hour)
		rj := &mockRawatJalanService{
			getInfoRegistrasiFn: func(ctx context.Context, nr string) (*rawatjalan.InfoRegistrasiPasien, error) {
				return &rawatjalan.InfoRegistrasiPasien{
					TanggalRegistrasi: reg30h.Format("2006-01-02"),
					JamRegistrasi:     reg30h.Format("15:04:05"),
					KodeDokter:        "DR01",
					KodePenjamin:      "UMU",
					StatusBayar:       "Belum Bayar",
				}, nil
			},
			getWaktuAcuanRalanFn: func(ctx context.Context, nr string, wr time.Time) (time.Time, string, error) {
				return acuan25h, "pemberian_obat", nil
			},
		}

		svc := laboratorium.NewService(makeRepo(), &mockBerkasService{}, rj, &mockRawatInapService{}, &mockTindakanService{}, 48, testURLBerkas, nil, nil, nil, logger.New())
		_, err := svc.SimpanPermintaanLabPA(context.Background(), "DR01", shared.StatusLanjutRawatJalan, makeReq())
		var forbidden *apperror.ForbiddenError
		if !errors.As(err, &forbidden) {
			t.Fatalf("expected ForbiddenError, got %T (%v)", err, err)
		}
		wantMsg := "Permintaan laboratorium tidak dapat dibuat, melewati batas 24 jam"
		if forbidden.Message != wantMsg {
			t.Errorf("expected user message %q, got %q", wantMsg, forbidden.Message)
		}
		if !strings.Contains(forbidden.LogDetail, "pemberian_obat") || !strings.Contains(forbidden.LogDetail, acuan25h.Format("2006-01-02 15:04:05")) {
			t.Errorf("expected LogDetail to contain sumberAcuan and waktuAcuan, got %q", forbidden.LogDetail)
		}
	})

	t.Run("Error dari GetWaktuAcuanRalan dipropagasi", func(t *testing.T) {
		dbErr := errors.New("db error waktu acuan lab")
		rj := &mockRawatJalanService{
			getInfoRegistrasiFn: func(ctx context.Context, nr string) (*rawatjalan.InfoRegistrasiPasien, error) {
				return &rawatjalan.InfoRegistrasiPasien{
					TanggalRegistrasi: reg30h.Format("2006-01-02"),
					JamRegistrasi:     reg30h.Format("15:04:05"),
					KodeDokter:        "DR01",
					KodePenjamin:      "UMU",
					StatusBayar:       "Belum Bayar",
				}, nil
			},
			getWaktuAcuanRalanFn: func(ctx context.Context, nr string, wr time.Time) (time.Time, string, error) {
				return time.Time{}, "", dbErr
			},
		}

		svc := laboratorium.NewService(makeRepo(), &mockBerkasService{}, rj, &mockRawatInapService{}, &mockTindakanService{}, 48, testURLBerkas, nil, nil, nil, logger.New())
		_, err := svc.SimpanPermintaanLabPA(context.Background(), "DR01", shared.StatusLanjutRawatJalan, makeReq())
		if !errors.Is(err, dbErr) {
			t.Fatalf("expected propagated error %v, got %v", dbErr, err)
		}
	})
}
