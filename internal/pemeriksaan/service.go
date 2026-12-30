package pemeriksaan

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"erm-dokter/internal/pkg/database"
	"erm-dokter/internal/pkg/logger"
	"erm-dokter/internal/rawatinap"
	"erm-dokter/internal/rawatjalan"
	"erm-dokter/internal/shared"
	"erm-dokter/internal/shared/apperror"
)

type Service interface {
	DaftarPemeriksaan(ctx context.Context, noRawat string, statusLanjut shared.StatusLanjut, filter FilterDaftarPemeriksaan) ([]Pemeriksaan, shared.PaginationMeta, error)
	DaftarPemeriksaanByRM(ctx context.Context, noRM string, statusLanjut shared.StatusLanjut, filter FilterDaftarPemeriksaan) ([]Pemeriksaan, shared.PaginationMeta, error)
	DetailPemeriksaan(ctx context.Context, id IdPemeriksaan, statusLanjut shared.StatusLanjut) (*Pemeriksaan, error)
	DaftarKesadaran(ctx context.Context) []OpsiReferensi
	DaftarKesadaranByStatus(ctx context.Context, statusLanjut shared.StatusLanjut) []OpsiReferensi
	SimpanPemeriksaan(ctx context.Context, kodeDokter string, statusLanjut shared.StatusLanjut, req SimpanPemeriksaanRequest) (*Pemeriksaan, error)
	UpdatePemeriksaan(ctx context.Context, kodeDokter string, id IdPemeriksaan, statusLanjut shared.StatusLanjut, req UpdatePemeriksaanRequest) (*Pemeriksaan, error)
	HapusPemeriksaan(ctx context.Context, kodeDokter string, id IdPemeriksaan, statusLanjut shared.StatusLanjut) error
	SetMaxEditRalanJam(jam int)
}

type service struct {
	repo              Repository
	rawatJalanService rawatjalan.Service
	rawatInapService  rawatinap.Service
	maxEditJam        int
	maxEditRalanJam   int
	log               *logger.Logger
}

func NewService(repo Repository, rawatJalanService rawatjalan.Service, rawatInapService rawatinap.Service, maxEditJam int, log *logger.Logger) Service {
	if maxEditJam <= 0 {
		maxEditJam = 48
	}
	return &service{
		repo:              repo,
		rawatJalanService: rawatJalanService,
		rawatInapService:  rawatInapService,
		maxEditJam:        maxEditJam,
		maxEditRalanJam:   24,
		log:               log,
	}
}

func (s *service) SetMaxEditRalanJam(jam int) {
	if jam <= 0 {
		jam = 24
	}
	s.maxEditRalanJam = jam
}

func deduplicateNoRawat(items []string) []string {
	seen := make(map[string]struct{}, len(items))
	out := make([]string, 0, len(items))
	for _, item := range items {
		trimmed := strings.TrimSpace(item)
		if trimmed == "" {
			continue
		}
		if _, dup := seen[trimmed]; dup {
			continue
		}
		seen[trimmed] = struct{}{}
		out = append(out, trimmed)
	}
	return out
}

func (s *service) DaftarPemeriksaan(ctx context.Context, noRawat string, statusLanjut shared.StatusLanjut, filter FilterDaftarPemeriksaan) ([]Pemeriksaan, shared.PaginationMeta, error) {
	listNoRawat := deduplicateNoRawat(strings.Split(noRawat, ","))

	daftarPemeriksaan, totalData, err := s.repo.DaftarPemeriksaan(ctx, listNoRawat, statusLanjut, filter)
	if err != nil {
		s.log.Error("Gagal query daftar pemeriksaan %s: %v", noRawat, err)
		return nil, shared.PaginationMeta{}, err
	}

	return daftarPemeriksaan, shared.NewPaginationMeta(totalData, filter.Page, filter.Limit), nil
}

func (s *service) DaftarPemeriksaanByRM(ctx context.Context, noRekamMedis string, statusLanjut shared.StatusLanjut, filter FilterDaftarPemeriksaan) ([]Pemeriksaan, shared.PaginationMeta, error) {
	riwayatKunjungan, err := s.rawatJalanService.RiwayatKunjunganPasien(ctx, noRekamMedis)
	if err != nil {
		s.log.Error("Gagal mengambil riwayat kunjungan untuk RM %s: %v", noRekamMedis, err)
		return nil, shared.PaginationMeta{}, err
	}

	if len(riwayatKunjungan) == 0 {
		return make([]Pemeriksaan, 0), shared.NewPaginationMeta(0, filter.Page, filter.Limit), nil
	}

	rawNoRawat := make([]string, len(riwayatKunjungan))
	for i, k := range riwayatKunjungan {
		rawNoRawat[i] = k.NoRawat
	}
	listNoRawat := deduplicateNoRawat(rawNoRawat)
	if len(listNoRawat) == 0 {
		return make([]Pemeriksaan, 0), shared.NewPaginationMeta(0, filter.Page, filter.Limit), nil
	}

	daftarPemeriksaan, totalData, err := s.repo.DaftarPemeriksaan(ctx, listNoRawat, statusLanjut, filter)
	if err != nil {
		s.log.Error("Gagal query daftar pemeriksaan by RM %s: %v", noRekamMedis, err)
		return nil, shared.PaginationMeta{}, err
	}

	return daftarPemeriksaan, shared.NewPaginationMeta(totalData, filter.Page, filter.Limit), nil
}

func (s *service) DetailPemeriksaan(ctx context.Context, id IdPemeriksaan, statusLanjut shared.StatusLanjut) (*Pemeriksaan, error) {
	pemeriksaan, err := s.repo.DetailPemeriksaan(ctx, id, statusLanjut)
	if err != nil {
		s.log.Error("Gagal query detail pemeriksaan %+v (%s): %v", id, statusLanjut, err)
		return nil, err
	}
	if pemeriksaan == nil {
		return nil, apperror.NewNotFoundError(
			"Data pemeriksaan tidak ditemukan",
			fmt.Sprintf("Data pemeriksaan tidak ditemukan untuk no_rawat '%s' tanggal '%s' jam '%s' (%s)", id.NoRawat, id.TanggalPemeriksaan, id.JamPemeriksaan, statusLanjut),
		)
	}

	return pemeriksaan, nil
}

func (s *service) DaftarKesadaran(ctx context.Context) []OpsiReferensi {
	return s.DaftarKesadaranByStatus(ctx, shared.StatusLanjutRawatJalan)
}

func (s *service) DaftarKesadaranByStatus(ctx context.Context, statusLanjut shared.StatusLanjut) []OpsiReferensi {
	sumber := ListKesadaran
	if statusLanjut == shared.StatusLanjutRawatInap {
		sumber = ListKesadaranRanap
	}
	opsi := make([]OpsiReferensi, len(sumber))
	for i, k := range sumber {
		opsi[i] = OpsiReferensi{
			Value: string(k),
			Label: string(k),
		}
	}
	return opsi
}

func (s *service) SimpanPemeriksaan(ctx context.Context, kodeDokter string, statusLanjut shared.StatusLanjut, req SimpanPemeriksaanRequest) (*Pemeriksaan, error) {
	if err := s.validasiRegistrasiDanStatus(ctx, kodeDokter, true, req.NoRawat, &req.TanggalPemeriksaan, &req.JamPemeriksaan, req.tanggalDefaultOtomatis, req.jamDefaultOtomatis, statusLanjut, "disimpan", nil); err != nil {
		return nil, err
	}

	if err := s.repo.SimpanPemeriksaan(ctx, kodeDokter, statusLanjut, req); err != nil {
		if database.IsDuplicateEntry(err) {
			return nil, apperror.NewValidationError(map[string]string{
				"jam_pemeriksaan": fmt.Sprintf("Pemeriksaan pada %s %s sudah ada", req.TanggalPemeriksaan, req.JamPemeriksaan),
			})
		}
		s.log.Error("Gagal menyimpan data pemeriksaan no_rawat '%s' (%s) oleh dokter '%s': %v", req.NoRawat, statusLanjut, kodeDokter, err)
		return nil, err
	}

	idPemeriksaan := IdPemeriksaan{
		NoRawat:            req.NoRawat,
		TanggalPemeriksaan: req.TanggalPemeriksaan,
		JamPemeriksaan:     req.JamPemeriksaan,
	}

	detail, err := s.DetailPemeriksaan(ctx, idPemeriksaan, statusLanjut)
	if err != nil {
		return nil, err
	}

	s.log.Info("Berhasil menyimpan data pemeriksaan no_rawat '%s' (%s %s, %s) oleh dokter '%s'", req.NoRawat, req.TanggalPemeriksaan, req.JamPemeriksaan, statusLanjut, kodeDokter)
	return detail, nil
}

func (s *service) UpdatePemeriksaan(ctx context.Context, kodeDokter string, id IdPemeriksaan, statusLanjut shared.StatusLanjut, req UpdatePemeriksaanRequest) (*Pemeriksaan, error) {
	pemeriksaan, err := s.DetailPemeriksaan(ctx, id, statusLanjut)
	if err != nil {
		return nil, err
	}

	if err := s.validasiKepemilikanDokter(pemeriksaan, kodeDokter, "mengubah"); err != nil {
		return nil, err
	}

	effTgl := req.TanggalPemeriksaan
	if effTgl == "" {
		effTgl = id.TanggalPemeriksaan
	}
	effJam := req.JamPemeriksaan
	if effJam == "" {
		effJam = id.JamPemeriksaan
	}

	var ptrTgl, ptrJam *string
	if req.TanggalPemeriksaan != "" || req.JamPemeriksaan != "" {
		if effWaktu, errWaktu := shared.ParseWaktu(effTgl, effJam); errWaktu == nil {
			if effWaktu.After(time.Now().Add(5 * time.Minute)) {
				return nil, apperror.NewValidationError(map[string]string{
					"tanggal_pemeriksaan": "Waktu pemeriksaan tidak boleh melebihi waktu saat ini",
				})
			}
		}
		ptrTgl = &effTgl
		ptrJam = &effJam
	}

	if err := s.validasiRegistrasiDanStatus(ctx, kodeDokter, false, id.NoRawat, ptrTgl, ptrJam, false, false, statusLanjut, "diubah", &id); err != nil {
		return nil, err
	}

	if err := s.repo.UpdatePemeriksaan(ctx, id, statusLanjut, req); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperror.NewNotFoundError(
				"Data pemeriksaan tidak ditemukan",
				fmt.Sprintf("Data pemeriksaan tidak ditemukan untuk no_rawat '%s' tanggal '%s' jam '%s' (%s)", id.NoRawat, id.TanggalPemeriksaan, id.JamPemeriksaan, statusLanjut),
			)
		}
		if database.IsDuplicateEntry(err) {
			return nil, apperror.NewValidationError(map[string]string{
				"jam_pemeriksaan": fmt.Sprintf("Pemeriksaan pada %s %s sudah ada", effTgl, effJam),
			})
		}
		s.log.Error("Gagal memperbarui data pemeriksaan no_rawat '%s' (%s) oleh dokter '%s': %v", id.NoRawat, statusLanjut, kodeDokter, err)
		return nil, err
	}

	updatedId := IdPemeriksaan{
		NoRawat:            id.NoRawat,
		TanggalPemeriksaan: effTgl,
		JamPemeriksaan:     effJam,
	}

	detail, err := s.DetailPemeriksaan(ctx, updatedId, statusLanjut)
	if err != nil {
		return nil, err
	}

	s.log.Info("Berhasil memperbarui data pemeriksaan no_rawat '%s' (%s %s -> %s %s) oleh dokter '%s'", id.NoRawat, id.TanggalPemeriksaan, id.JamPemeriksaan, effTgl, effJam, kodeDokter)
	return detail, nil
}

func (s *service) HapusPemeriksaan(ctx context.Context, kodeDokter string, id IdPemeriksaan, statusLanjut shared.StatusLanjut) error {
	pemeriksaan, err := s.DetailPemeriksaan(ctx, id, statusLanjut)
	if err != nil {
		return err
	}

	if err := s.validasiKepemilikanDokter(pemeriksaan, kodeDokter, "menghapus"); err != nil {
		return err
	}

	if err := s.validasiRegistrasiDanStatus(ctx, kodeDokter, false, id.NoRawat, nil, nil, false, false, statusLanjut, "dihapus", &id); err != nil {
		return err
	}

	if err := s.repo.HapusPemeriksaan(ctx, id, statusLanjut); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return apperror.NewNotFoundError(
				"Data pemeriksaan tidak ditemukan",
				fmt.Sprintf("Data pemeriksaan tidak ditemukan untuk no_rawat '%s' tanggal '%s' jam '%s' (%s)", id.NoRawat, id.TanggalPemeriksaan, id.JamPemeriksaan, statusLanjut),
			)
		}
		s.log.Error("Gagal menghapus data pemeriksaan no_rawat '%s' (%s) oleh dokter '%s': %v", id.NoRawat, statusLanjut, kodeDokter, err)
		return err
	}

	s.log.Info("Berhasil menghapus data pemeriksaan no_rawat '%s' (%s %s) oleh dokter '%s'", id.NoRawat, id.TanggalPemeriksaan, id.JamPemeriksaan, kodeDokter)
	return nil
}

func (s *service) validasiKepemilikanDokter(pemeriksaan *Pemeriksaan, kodeDokter, aksi string) error {
	if pemeriksaan.KodeDokterPetugas != kodeDokter {
		return apperror.NewForbiddenError(
			fmt.Sprintf("Data pemeriksaan ini diinput oleh dokter/petugas lain (%s)", pemeriksaan.NamaDokterPetugas),
			fmt.Sprintf("Dokter '%s' mencoba %s data pemeriksaan no_rawat '%s' (%s %s) milik '%s' (%s)",
				kodeDokter, aksi, pemeriksaan.NoRawat, pemeriksaan.TanggalPemeriksaan, pemeriksaan.JamPemeriksaan,
				pemeriksaan.KodeDokterPetugas, pemeriksaan.NamaDokterPetugas),
		)
	}
	return nil
}

func (s *service) validasiAksesDokterRalan(ctx context.Context, noRawat, kodeDokter, kodeDokterUtama, deskripsiAksi string) error {
	kodeDokter = strings.TrimSpace(kodeDokter)
	if kodeDokter == "" {
		return apperror.NewForbiddenError("Identitas dokter wajib tersedia")
	}
	if strings.TrimSpace(kodeDokterUtama) != "" && strings.TrimSpace(kodeDokterUtama) == kodeDokter {
		return nil
	}
	exists, authorized, err := s.rawatJalanService.CekAksesKunjungan(ctx, noRawat, kodeDokter)
	if err != nil {
		s.log.Error("Gagal memeriksa akses kunjungan no_rawat '%s' untuk dokter '%s': %v", noRawat, kodeDokter, err)
		return err
	}
	if !exists {
		return apperror.NewNotFoundError("Data registrasi kunjungan pasien tidak ditemukan")
	}
	if !authorized {
		return apperror.NewForbiddenError(
			fmt.Sprintf("Anda tidak memiliki akses untuk %s pada kunjungan pasien ini", deskripsiAksi),
		)
	}
	return nil
}

func (s *service) validasiRegistrasiDanStatus(ctx context.Context, kodeDokter string, cekAksesRalan bool, noRawat string, ptrTanggalPemeriksaan, ptrJamPemeriksaan *string, tanggalDefaultOtomatis, jamDefaultOtomatis bool, statusLanjut shared.StatusLanjut, aksi string, idLama *IdPemeriksaan) error {
	infoRegistrasi, err := s.rawatJalanService.GetInfoRegistrasi(ctx, noRawat)
	if err != nil {
		var notFound *apperror.NotFoundError
		if errors.As(err, &notFound) {
			return apperror.NewNotFoundError("Data registrasi kunjungan pasien tidak ditemukan")
		}
		s.log.Error("Gagal mengambil data registrasi no_rawat '%s': %v", noRawat, err)
		return err
	}
	if infoRegistrasi == nil {
		return apperror.NewNotFoundError("Data registrasi kunjungan pasien tidak ditemukan")
	}
	if strings.EqualFold(strings.TrimSpace(infoRegistrasi.StatusPemeriksaan), "Batal") {
		return apperror.NewBusinessError(fmt.Sprintf("Kunjungan pasien berstatus batal, pemeriksaan tidak dapat %s", aksi))
	}

	if cekAksesRalan && strings.EqualFold(string(statusLanjut), string(shared.StatusLanjutRawatJalan)) {
		if err := s.validasiAksesDokterRalan(ctx, noRawat, kodeDokter, infoRegistrasi.KodeDokter, "menyimpan pemeriksaan"); err != nil {
			return err
		}
	}

	tanggalRegistrasi := infoRegistrasi.TanggalRegistrasi
	jamRegistrasi := infoRegistrasi.JamRegistrasi

	waktuRegistrasi, err := shared.ParseWaktu(tanggalRegistrasi, jamRegistrasi)
	if err != nil {
		s.log.Error("Gagal parse waktu registrasi no_rawat '%s' (%s %s): %v", noRawat, tanggalRegistrasi, jamRegistrasi, err)
		return err
	}

	var (
		tanggalPemeriksaan string
		jamPemeriksaan     string
		waktuPemeriksaan   time.Time
		hasWaktuInput      bool
	)
	if ptrTanggalPemeriksaan != nil && ptrJamPemeriksaan != nil && *ptrTanggalPemeriksaan != "" && *ptrJamPemeriksaan != "" {
		tanggalPemeriksaan = *ptrTanggalPemeriksaan
		jamPemeriksaan = *ptrJamPemeriksaan
		hasWaktuInput = true
		waktuPemeriksaan, err = shared.ParseWaktu(tanggalPemeriksaan, jamPemeriksaan)
		if err != nil {
			return apperror.NewBusinessError(err.Error())
		}
	}

	isAktifRanap, hasRecordKamar, err := s.rawatInapService.CekStatusKamarInap(ctx, noRawat)
	if err != nil {
		s.log.Error("Gagal cek status kamar inap untuk no_rawat '%s': %v", noRawat, err)
		return err
	}

	if hasRecordKamar {
		if isAktifRanap {
			if hasWaktuInput && waktuPemeriksaan.Before(waktuRegistrasi) {
				return apperror.NewValidationError(map[string]string{
					"tanggal_pemeriksaan": fmt.Sprintf("Waktu pemeriksaan tidak boleh sebelum registrasi (%s %s)", tanggalRegistrasi, jamRegistrasi),
				})
			}
			return nil
		}

		tglKeluar, jamKeluar, err := s.rawatInapService.GetWaktuKeluarTerakhir(ctx, noRawat)
		if err != nil {
			s.log.Error("Gagal mengambil waktu keluar kamar inap untuk no_rawat '%s': %v", noRawat, err)
			return err
		}
		if tglKeluar == "" {
			return apperror.NewBusinessError("Pasien sudah keluar dari kamar inap")
		}

		jamKeluarNorm := strings.TrimSpace(jamKeluar)
		if jamKeluarNorm == "" {
			jamKeluarNorm = "23:59:59"
		}
		waktuKeluar, err := shared.ParseWaktu(tglKeluar, jamKeluarNorm)
		if err != nil {
			s.log.Error("Gagal parse waktu keluar kamar inap no_rawat '%s' (%s %s): %v", noRawat, tglKeluar, jamKeluarNorm, err)
			return err
		}

		batasWaktu := waktuKeluar.Add(time.Duration(s.maxEditJam) * time.Hour)
		if time.Now().After(batasWaktu) {
			return apperror.NewForbiddenError(
				fmt.Sprintf("Pemeriksaan tidak dapat %s, melewati batas %d jam setelah pasien keluar kamar inap", aksi, s.maxEditJam),
				fmt.Sprintf("Pemeriksaan no_rawat '%s' ditolak untuk %s karena melewati batas %d jam dari waktu keluar kamar inap (%s)", noRawat, aksi, s.maxEditJam, waktuKeluar.Format("2006-01-02 15:04:05")),
			)
		}

		if hasWaktuInput && (tanggalDefaultOtomatis || jamDefaultOtomatis) && waktuPemeriksaan.After(waktuKeluar) {
			if tanggalDefaultOtomatis {
				tanggalPemeriksaan = tglKeluar
				*ptrTanggalPemeriksaan = tglKeluar
			}
			if jamDefaultOtomatis {
				jamPemeriksaan = jamKeluarNorm
				*ptrJamPemeriksaan = jamKeluarNorm
			}
			waktuPemeriksaan, err = shared.ParseWaktu(tanggalPemeriksaan, jamPemeriksaan)
			if err != nil {
				return apperror.NewBusinessError(err.Error())
			}
		}

		if hasWaktuInput && waktuPemeriksaan.Before(waktuRegistrasi) {
			return apperror.NewValidationError(map[string]string{
				"tanggal_pemeriksaan": fmt.Sprintf("Waktu pemeriksaan tidak boleh sebelum registrasi (%s %s)", tanggalRegistrasi, jamRegistrasi),
			})
		}

		if hasWaktuInput && waktuPemeriksaan.After(waktuKeluar) {
			return apperror.NewValidationError(map[string]string{
				"tanggal_pemeriksaan": fmt.Sprintf("Waktu pemeriksaan (%s %s) tidak boleh melebihi waktu pulang kamar inap (%s %s)", tanggalPemeriksaan, jamPemeriksaan, tglKeluar, jamKeluarNorm),
			})
		}

		return nil
	}

	if strings.EqualFold(string(statusLanjut), string(shared.StatusLanjutRawatInap)) {
		return apperror.NewBusinessError("Pasien belum terdaftar di kamar inap, gunakan status 'ralan'")
	}

	if hasWaktuInput && waktuPemeriksaan.Before(waktuRegistrasi) {
		return apperror.NewValidationError(map[string]string{
			"tanggal_pemeriksaan": fmt.Sprintf("Waktu pemeriksaan tidak boleh sebelum registrasi (%s %s)", tanggalRegistrasi, jamRegistrasi),
		})
	}

	now := time.Now()
	batasWaktu := waktuRegistrasi.Add(time.Duration(s.maxEditRalanJam) * time.Hour)
	if now.After(batasWaktu) {
		waktuAcuan, sumberAcuan, err := s.rawatJalanService.GetWaktuAcuanRalan(ctx, noRawat, waktuRegistrasi)
		if err != nil {
			s.log.Error("Gagal mengambil waktu acuan rawat jalan no_rawat '%s': %v", noRawat, err)
			return err
		}
		sumberAcuan = strings.TrimSpace(sumberAcuan)
		if sumberAcuan == "" {
			sumberAcuan = "registrasi"
		}
		batasWaktu = waktuAcuan.Add(time.Duration(s.maxEditRalanJam) * time.Hour)
		if now.After(batasWaktu) {
			return apperror.NewForbiddenError(
				fmt.Sprintf("Pemeriksaan tidak dapat %s, melebihi batas %d jam", aksi, s.maxEditRalanJam),
				fmt.Sprintf("Pemeriksaan no_rawat '%s' ditolak untuk %s karena melewati batas %d jam dari %s (%s)", noRawat, aksi, s.maxEditRalanJam, sumberAcuan, waktuAcuan.Format("2006-01-02 15:04:05")),
			)
		}

		if strings.EqualFold(string(statusLanjut), string(shared.StatusLanjutRawatJalan)) && sumberAcuan == "pemeriksaan_ralan" && idLama != nil {
			waktuLama, errLama := shared.ParseWaktu(idLama.TanggalPemeriksaan, idLama.JamPemeriksaan)
			if errLama != nil {
				s.log.Error("Gagal parse waktu pemeriksaan lama no_rawat '%s' (%s %s): %v", noRawat, idLama.TanggalPemeriksaan, idLama.JamPemeriksaan, errLama)
				return errLama
			}

			switch aksi {
			case "diubah":
				if hasWaktuInput && waktuPemeriksaan.After(waktuLama) {
					return apperror.NewForbiddenError(
						"Waktu pemeriksaan rawat jalan tidak boleh dimajukan setelah melewati batas waktu registrasi",
						fmt.Sprintf("Update pemeriksaan no_rawat '%s' ditolak: waktu baru (%s) lebih maju dari waktu lama (%s) saat sumber acuan=%s", noRawat, waktuPemeriksaan.Format("2006-01-02 15:04:05"), waktuLama.Format("2006-01-02 15:04:05"), sumberAcuan),
					)
				}
			case "dihapus":
				if waktuLama.Truncate(time.Second).Equal(waktuAcuan.Truncate(time.Second)) {
					return apperror.NewForbiddenError(
						"Pemeriksaan acuan batas waktu tidak dapat dihapus setelah melewati batas waktu registrasi",
						fmt.Sprintf("Hapus pemeriksaan no_rawat '%s' ditolak: baris target (%s) merupakan anchor sumber=%s", noRawat, waktuLama.Format("2006-01-02 15:04:05"), sumberAcuan),
					)
				}
			}
		}
	}

	return nil
}
