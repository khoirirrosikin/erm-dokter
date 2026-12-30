package resep

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"erm-dokter/internal/obat"
	"erm-dokter/internal/pkg/database"
	"erm-dokter/internal/pkg/logger"
	"erm-dokter/internal/rawatinap"
	"erm-dokter/internal/rawatjalan"
	"erm-dokter/internal/shared"
	"erm-dokter/internal/shared/apperror"
)

type Service interface {
	DaftarResep(ctx context.Context, noRawat string, statusLanjut shared.StatusLanjut, filter FilterDaftarResep) ([]Resep, shared.PaginationMeta, error)
	DaftarResepByRM(ctx context.Context, noRM string, statusLanjut shared.StatusLanjut, filter FilterDaftarResep) ([]Resep, shared.PaginationMeta, error)
	DetailResep(ctx context.Context, noResep string) (*Resep, error)
	SimpanResep(ctx context.Context, kodeDokter string, statusLanjut shared.StatusLanjut, req SimpanResepRequest) (*Resep, error)
	HapusResep(ctx context.Context, kodeDokter, noRawat, noResep string, statusLanjut shared.StatusLanjut) error
	UpdateResep(ctx context.Context, kodeDokter, noRawat, noResep string, statusLanjut shared.StatusLanjut, req SimpanResepRequest) (*Resep, error)
	DaftarAturanPakai(ctx context.Context, keyword string) ([]AturanPakai, error)
	DaftarMetodeRacik(ctx context.Context) ([]MetodeRacik, error)
	SetMaxEditRalanJam(jam int)
}

type service struct {
	repo                   Repository
	rawatJalanService      rawatjalan.Service
	rawatInapService       rawatinap.Service
	obatService            obat.Service
	maxEditJam             int
	maxEditRalanJam        int
	kodePenjaminKunciBayar []string
	log                    *logger.Logger
}

func NewService(repo Repository, rawatJalanService rawatjalan.Service, rawatInapService rawatinap.Service, obatService obat.Service, maxEditJam int, log *logger.Logger, kodePenjaminKunciBayar ...string) Service {
	if maxEditJam <= 0 {
		maxEditJam = 48
	}
	return &service{
		repo:                   repo,
		rawatJalanService:      rawatJalanService,
		rawatInapService:       rawatInapService,
		obatService:            obatService,
		maxEditJam:             maxEditJam,
		maxEditRalanJam:        24,
		kodePenjaminKunciBayar: shared.NormalizeKodePenjaminKunciBayar(kodePenjaminKunciBayar),
		log:                    log,
	}
}

func (s *service) SetMaxEditRalanJam(jam int) {
	if jam <= 0 {
		jam = 24
	}
	s.maxEditRalanJam = jam
}

func (s *service) DaftarResep(ctx context.Context, noRawat string, statusLanjut shared.StatusLanjut, filter FilterDaftarResep) ([]Resep, shared.PaginationMeta, error) {
	infoRegistrasi, err := s.rawatJalanService.GetInfoRegistrasi(ctx, noRawat)
	if err != nil {
		var notFound *apperror.NotFoundError
		if errors.As(err, &notFound) {
			return nil, shared.PaginationMeta{}, apperror.NewNotFoundError("Data registrasi kunjungan pasien tidak ditemukan")
		}
		s.log.Error("Gagal memeriksa registrasi kunjungan no_rawat %s: %v", noRawat, err)
		return nil, shared.PaginationMeta{}, err
	}
	if infoRegistrasi == nil {
		return nil, shared.PaginationMeta{}, apperror.NewNotFoundError("Data registrasi kunjungan pasien tidak ditemukan")
	}

	data, total, err := s.repo.DaftarResep(ctx, noRawat, statusLanjut, filter)
	if err != nil {
		s.log.Error("Gagal mengambil daftar resep untuk no_rawat %s: %v", noRawat, err)
		return nil, shared.PaginationMeta{}, err
	}

	return data, shared.NewPaginationMeta(total, filter.Page, filter.Limit), nil
}

func (s *service) DaftarResepByRM(ctx context.Context, noRM string, statusLanjut shared.StatusLanjut, filter FilterDaftarResep) ([]Resep, shared.PaginationMeta, error) {
	data, total, err := s.repo.DaftarResepByRM(ctx, noRM, statusLanjut, filter)
	if err != nil {
		s.log.Error("Gagal mengambil riwayat resep untuk no_rm %s: %v", noRM, err)
		return nil, shared.PaginationMeta{}, err
	}

	return data, shared.NewPaginationMeta(total, filter.Page, filter.Limit), nil
}

func (s *service) DetailResep(ctx context.Context, noResep string) (*Resep, error) {
	resep, err := s.repo.DetailResep(ctx, noResep)
	if err != nil {
		s.log.Error("Gagal mengambil detail resep %s: %v", noResep, err)
		return nil, err
	}
	if resep == nil {
		return nil, apperror.NewNotFoundError(
			"Resep obat tidak ditemukan",
			fmt.Sprintf("Data resep no_resep '%s' tidak ditemukan", noResep),
		)
	}

	return resep, nil
}

func (s *service) SimpanResep(ctx context.Context, kodeDokter string, statusLanjut shared.StatusLanjut, req SimpanResepRequest) (*Resep, error) {
	if err := s.validasiRegistrasiDanStatus(ctx, kodeDokter, true, req.NoRawat, &req.TanggalPeresepan, &req.JamPeresepan, req.tanggalDefaultOtomatis, req.jamDefaultOtomatis, statusLanjut, "disimpan"); err != nil {
		return nil, err
	}

	if err := s.validasiKeberadaanObat(ctx, req); err != nil {
		return nil, err
	}

	if err := s.validasiMetodeRacik(ctx, req); err != nil {
		return nil, err
	}

	resep, err := s.repo.SimpanResep(ctx, kodeDokter, statusLanjut, req)
	if err != nil {
		s.log.Error("Gagal menyimpan resep obat no_rawat '%s' (%s) oleh dokter '%s': %v", req.NoRawat, statusLanjut, kodeDokter, err)
		return nil, err
	}
	if resep == nil {
		return nil, fmt.Errorf("data resep gagal dimuat setelah penyimpanan untuk no_rawat '%s'", req.NoRawat)
	}

	s.log.Info("Berhasil menyimpan resep obat no_resep '%s' untuk no_rawat '%s' (%s %s, %s) oleh dokter '%s'", resep.NoResep, req.NoRawat, req.TanggalPeresepan, req.JamPeresepan, statusLanjut, kodeDokter)
	return resep, nil
}

func (s *service) HapusResep(ctx context.Context, kodeDokter, noRawat, noResep string, statusLanjut shared.StatusLanjut) error {
	resep, err := s.DetailResep(ctx, noResep)
	if err != nil {
		return err
	}

	if err := s.validasiAksesDanStatusResep(resep, noRawat, kodeDokter, statusLanjut, "dihapus"); err != nil {
		return err
	}

	isBridged, err := s.repo.CekBridgingApotekBPJS(ctx, noResep)
	if err != nil {
		s.log.Error("Gagal memeriksa status bridging Apotek BPJS untuk no_resep '%s': %v", noResep, err)
		return err
	}
	if isBridged {
		s.log.Warn("Percobaan hapus resep no_resep %s ditolak: telah terhubung bridging Apotek BPJS", noResep)
		return apperror.NewForbiddenError("Resep obat telah terhubung bridging Apotek BPJS, tidak dapat dihapus")
	}

	orderStatus := statusLanjut
	if orderStatus == "" {
		if strings.EqualFold(resep.Status, string(shared.StatusLanjutRawatInap)) {
			orderStatus = shared.StatusLanjutRawatInap
		} else {
			orderStatus = shared.StatusLanjutRawatJalan
		}
	}

	if err := s.validasiRegistrasiDanStatus(ctx, kodeDokter, true, noRawat, nil, nil, false, false, orderStatus, "dihapus"); err != nil {
		return err
	}

	if err := s.repo.HapusResep(ctx, noResep); err != nil {
		if handledErr, ok := s.resolveMutasiResepError(ctx, noRawat, kodeDokter, noResep, statusLanjut, "dihapus", err); ok {
			return handledErr
		}
		s.log.Error("Gagal menghapus resep obat no_resep '%s' untuk no_rawat '%s' oleh dokter '%s': %v", noResep, noRawat, kodeDokter, err)
		return err
	}

	s.log.Info("Berhasil menghapus resep obat no_resep '%s' untuk no_rawat '%s' (%s) oleh dokter '%s'", noResep, noRawat, orderStatus, kodeDokter)
	return nil
}

func (s *service) UpdateResep(ctx context.Context, kodeDokter, noRawat, noResep string, statusLanjut shared.StatusLanjut, req SimpanResepRequest) (*Resep, error) {
	resep, err := s.DetailResep(ctx, noResep)
	if err != nil {
		return nil, err
	}

	if err := s.validasiAksesDanStatusResep(resep, noRawat, kodeDokter, statusLanjut, "diubah"); err != nil {
		return nil, err
	}

	isBridged, err := s.repo.CekBridgingApotekBPJS(ctx, noResep)
	if err != nil {
		s.log.Error("Gagal memeriksa status bridging Apotek BPJS untuk no_resep '%s': %v", noResep, err)
		return nil, err
	}
	if isBridged {
		s.log.Warn("Percobaan ubah resep no_resep %s ditolak: telah terhubung bridging Apotek BPJS", noResep)
		return nil, apperror.NewForbiddenError("Resep obat telah terhubung bridging Apotek BPJS, tidak dapat diubah")
	}

	orderStatus := statusLanjut
	if orderStatus == "" {
		if strings.EqualFold(resep.Status, string(shared.StatusLanjutRawatInap)) {
			orderStatus = shared.StatusLanjutRawatInap
		} else {
			orderStatus = shared.StatusLanjutRawatJalan
		}
	}

	var ptrTgl, ptrJam *string
	if req.TanggalPeresepan != "" || req.JamPeresepan != "" {
		effTgl := req.TanggalPeresepan
		if effTgl == "" {
			effTgl = resep.TanggalPeresepan
		}
		effJam := req.JamPeresepan
		if effJam == "" {
			effJam = resep.JamPeresepan
		}
		if effWaktu, errWaktu := shared.ParseWaktu(effTgl, effJam); errWaktu == nil {
			if effWaktu.After(time.Now().Add(5 * time.Minute)) {
				return nil, apperror.NewValidationError(map[string]string{
					"tanggal_peresepan": "Waktu peresepan tidak boleh melebihi waktu saat ini",
				})
			}
		}
		ptrTgl = &effTgl
		ptrJam = &effJam
	}

	if err := s.validasiRegistrasiDanStatus(ctx, kodeDokter, true, noRawat, ptrTgl, ptrJam, false, false, orderStatus, "diubah"); err != nil {
		return nil, err
	}

	if err := s.validasiKeberadaanObat(ctx, req); err != nil {
		return nil, err
	}

	if err := s.validasiMetodeRacik(ctx, req); err != nil {
		return nil, err
	}

	updatedResep, err := s.repo.UpdateResep(ctx, noResep, req)
	if err != nil {
		if handledErr, ok := s.resolveMutasiResepError(ctx, noRawat, kodeDokter, noResep, statusLanjut, "diubah", err); ok {
			return nil, handledErr
		}
		s.log.Error("Gagal memperbarui resep obat no_resep '%s' untuk no_rawat '%s' (%s) oleh dokter '%s': %v", noResep, noRawat, orderStatus, kodeDokter, err)
		return nil, err
	}
	if updatedResep == nil {
		return nil, apperror.NewNotFoundError(
			"Resep obat tidak ditemukan",
			fmt.Sprintf("Data resep no_resep '%s' tidak ditemukan", noResep),
		)
	}

	s.log.Info("Berhasil memperbarui resep obat no_resep '%s' untuk no_rawat '%s' (%s %s, %s) oleh dokter '%s'", updatedResep.NoResep, noRawat, updatedResep.TanggalPeresepan, updatedResep.JamPeresepan, orderStatus, kodeDokter)
	return updatedResep, nil
}

func (s *service) resolveMutasiResepError(ctx context.Context, noRawat, kodeDokter, noResep string, statusLanjut shared.StatusLanjut, action string, err error) (error, bool) {
	if database.IsForeignKeyConstraint(err) {
		s.log.Warn("Percobaan %s resep no_resep %s oleh dokter %s ditolak oleh constraint FK: %v", action, noResep, kodeDokter, err)
		return apperror.NewForbiddenError(fmt.Sprintf("Resep obat telah diproses farmasi, tidak dapat %s", action)), true
	}
	if errors.Is(err, sql.ErrNoRows) {
		resepTerbaru, detailErr := s.DetailResep(ctx, noResep)
		if detailErr != nil {
			var notFound *apperror.NotFoundError
			if errors.As(detailErr, &notFound) {
				return detailErr, true
			}
			return apperror.NewNotFoundError(
				"Resep obat tidak ditemukan",
				fmt.Sprintf("Data resep no_resep '%s' tidak ditemukan", noResep),
			), true
		}
		if valErr := s.validasiAksesDanStatusResep(resepTerbaru, noRawat, kodeDokter, statusLanjut, action); valErr != nil {
			return valErr, true
		}
		if isBridged, bridgeErr := s.repo.CekBridgingApotekBPJS(ctx, noResep); bridgeErr == nil && isBridged {
			s.log.Warn("Percobaan %s resep no_resep %s ditolak saat mutasi: telah terhubung bridging Apotek BPJS", action, noResep)
			return apperror.NewForbiddenError(fmt.Sprintf("Resep obat telah terhubung bridging Apotek BPJS, tidak dapat %s", action)), true
		}
		return apperror.NewNotFoundError(
			"Resep obat tidak ditemukan",
			fmt.Sprintf("Data resep no_resep '%s' tidak ditemukan", noResep),
		), true
	}
	return nil, false
}

func (s *service) validasiAksesDanStatusResep(resep *Resep, noRawat, kodeDokter string, statusLanjut shared.StatusLanjut, action string) error {
	if resep.NoRawat != noRawat {
		return apperror.NewNotFoundError(
			"Resep obat tidak ditemukan",
			fmt.Sprintf("Data resep no_resep '%s' tidak ditemukan untuk no_rawat '%s'", resep.NoResep, noRawat),
		)
	}

	if statusLanjut != "" && statusLanjut != shared.StatusLanjutSemua && !strings.EqualFold(strings.TrimSpace(resep.Status), string(statusLanjut)) {
		return apperror.NewNotFoundError(
			"Resep obat tidak ditemukan",
			fmt.Sprintf("Data resep no_resep '%s' berstatus '%s', tidak sesuai dengan status '%s'", resep.NoResep, resep.Status, statusLanjut),
		)
	}

	if resep.KodeDokter != kodeDokter {
		s.log.Warn("Percobaan %s resep no_resep %s oleh dokter %s ditolak: diresepkan oleh %s (%s)", action, resep.NoResep, kodeDokter, resep.KodeDokter, resep.NamaDokter)
		return apperror.NewForbiddenError(fmt.Sprintf("Resep obat dokter lain tidak dapat %s", action))
	}

	if shared.IsNonZeroDate(resep.TanggalPerawatan) || shared.IsNonZeroTime(resep.JamPerawatan) {
		s.log.Warn("Percobaan %s resep no_resep %s ditolak: telah divalidasi farmasi pada %s %s", action, resep.NoResep, resep.TanggalPerawatan, resep.JamPerawatan)
		return apperror.NewForbiddenError(fmt.Sprintf("Resep obat telah divalidasi farmasi, tidak dapat %s", action))
	}

	if shared.IsNonZeroDate(resep.TanggalPenyerahan) || shared.IsNonZeroTime(resep.JamPenyerahan) {
		s.log.Warn("Percobaan %s resep no_resep %s ditolak: telah diserahkan ke pasien pada %s %s", action, resep.NoResep, resep.TanggalPenyerahan, resep.JamPenyerahan)
		return apperror.NewForbiddenError(fmt.Sprintf("Resep obat telah diserahkan ke pasien, tidak dapat %s", action))
	}

	return nil
}

func (s *service) validasiKeberadaanObat(ctx context.Context, req SimpanResepRequest) error {
	dupErrs := make(map[string]string)
	listKode := make([]string, 0)

	seenDokter := make(map[string]bool, len(req.ResepDokter))
	for i, rd := range req.ResepDokter {
		if rd.KodeObat != "" {
			if seenDokter[rd.KodeObat] {
				dupErrs[fmt.Sprintf("resep_dokter[%d].id_obat", i)] = fmt.Sprintf("Obat ke-%d: Obat tidak boleh duplikat dalam daftar non-racikan", i+1)
				continue
			}
			seenDokter[rd.KodeObat] = true
			listKode = append(listKode, rd.KodeObat)
		}
	}
	for i, rr := range req.ResepRacikan {
		seenDetail := make(map[string]bool, len(rr.Detail))
		for j, d := range rr.Detail {
			if d.KodeObat != "" {
				if seenDetail[d.KodeObat] {
					dupErrs[fmt.Sprintf("resep_racikan[%d].detail[%d].id_obat", i, j)] = fmt.Sprintf("Racikan ke-%d bahan ke-%d: Bahan obat tidak boleh duplikat dalam satu racikan", i+1, j+1)
					continue
				}
				seenDetail[d.KodeObat] = true
				listKode = append(listKode, d.KodeObat)
			}
		}
	}
	if len(dupErrs) > 0 {
		return apperror.NewValidationError(dupErrs)
	}

	if len(listKode) == 0 {
		return nil
	}

	foundMap, err := s.obatService.CekKeberadaanObat(ctx, listKode)
	if err != nil {
		s.log.Error("Gagal memeriksa keberadaan obat: %v", err)
		return err
	}

	valErrs := make(map[string]string)
	for i, rd := range req.ResepDokter {
		if !foundMap[rd.KodeObat] {
			valErrs[fmt.Sprintf("resep_dokter[%d].id_obat", i)] = "Obat tidak ditemukan"
		}
	}

	for i, rr := range req.ResepRacikan {
		for j, d := range rr.Detail {
			if !foundMap[d.KodeObat] {
				valErrs[fmt.Sprintf("resep_racikan[%d].detail[%d].id_obat", i, j)] = fmt.Sprintf("Bahan racikan ke-%d: Obat tidak ditemukan", j+1)
			}
		}
	}

	if len(valErrs) > 0 {
		s.log.Warn("Validasi keberadaan obat gagal untuk no_rawat %s: %+v", req.NoRawat, valErrs)
		return apperror.NewValidationError(valErrs)
	}

	return nil
}

func (s *service) validasiMetodeRacik(ctx context.Context, req SimpanResepRequest) error {
	listKodeRacik := make([]string, 0)
	for _, rr := range req.ResepRacikan {
		if rr.KodeRacik != "" {
			listKodeRacik = append(listKodeRacik, rr.KodeRacik)
		}
	}

	if len(listKodeRacik) == 0 {
		return nil
	}

	foundMap, err := s.repo.CekKeberadaanMetodeRacik(ctx, listKodeRacik)
	if err != nil {
		s.log.Error("Gagal memeriksa keberadaan metode racik: %v", err)
		return err
	}

	valErrs := make(map[string]string)
	for i, rr := range req.ResepRacikan {
		if !foundMap[rr.KodeRacik] {
			valErrs[fmt.Sprintf("resep_racikan[%d].kode_racik", i)] = "Metode racik tidak ditemukan"
		}
	}

	if len(valErrs) > 0 {
		s.log.Warn("Validasi metode racik gagal untuk no_rawat %s: %+v", req.NoRawat, valErrs)
		return apperror.NewValidationError(valErrs)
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

func (s *service) validasiRegistrasiDanStatus(ctx context.Context, kodeDokter string, cekAksesRalan bool, noRawat string, ptrTanggalPeresepan, ptrJamPeresepan *string, tanggalDefaultOtomatis, jamDefaultOtomatis bool, statusLanjut shared.StatusLanjut, aksi string) error {
	infoRegistrasi, err := s.rawatJalanService.GetInfoRegistrasi(ctx, noRawat)
	if err != nil {
		var notFound *apperror.NotFoundError
		if errors.As(err, &notFound) {
			return err
		}
		s.log.Error("Gagal mengambil data registrasi no_rawat '%s': %v", noRawat, err)
		return err
	}
	if infoRegistrasi == nil {
		return apperror.NewNotFoundError("Data kunjungan pasien tidak ditemukan")
	}

	if strings.EqualFold(strings.TrimSpace(infoRegistrasi.StatusPemeriksaan), "Batal") {
		return apperror.NewBusinessError(fmt.Sprintf("Kunjungan pasien berstatus batal, resep tidak dapat %s", aksi))
	}

	if cekAksesRalan && strings.EqualFold(string(statusLanjut), string(shared.StatusLanjutRawatJalan)) {
		deskripsiAksi := "mengakses resep"
		switch aksi {
		case "disimpan":
			deskripsiAksi = "menyimpan resep"
		case "diubah":
			deskripsiAksi = "mengubah resep"
		case "dihapus":
			deskripsiAksi = "menghapus resep"
		}
		if err := s.validasiAksesDokterRalan(ctx, noRawat, kodeDokter, infoRegistrasi.KodeDokter, deskripsiAksi); err != nil {
			return err
		}
	}

	if shared.IsPenjaminTerkunciSudahBayar(infoRegistrasi.StatusBayar, infoRegistrasi.KodePenjamin, s.kodePenjaminKunciBayar) {
		return apperror.NewBusinessError(shared.PesanTerkunciSudahBayar(infoRegistrasi.KodePenjamin, "resep", aksi))
	}

	tanggalRegistrasi := infoRegistrasi.TanggalRegistrasi
	jamRegistrasi := infoRegistrasi.JamRegistrasi

	waktuRegistrasi, err := shared.ParseWaktu(tanggalRegistrasi, jamRegistrasi)
	if err != nil {
		s.log.Error("Gagal parse waktu registrasi no_rawat '%s' (%s %s): %v", noRawat, tanggalRegistrasi, jamRegistrasi, err)
		return err
	}

	var (
		tanggalPeresepan string
		jamPeresepan     string
		waktuPeresepan   time.Time
		hasWaktuInput    bool
	)
	if ptrTanggalPeresepan != nil && ptrJamPeresepan != nil && *ptrTanggalPeresepan != "" && *ptrJamPeresepan != "" {
		tanggalPeresepan = *ptrTanggalPeresepan
		jamPeresepan = *ptrJamPeresepan
		hasWaktuInput = true
		waktuPeresepan, err = shared.ParseWaktu(tanggalPeresepan, jamPeresepan)
		if err != nil {
			return apperror.NewBusinessError(err.Error())
		}
	}

	if strings.EqualFold(string(statusLanjut), string(shared.StatusLanjutRawatInap)) {
		isAktifRanap, hasRecordKamar, err := s.rawatInapService.CekStatusKamarInap(ctx, noRawat)
		if err != nil {
			s.log.Error("Gagal cek status kamar inap untuk no_rawat '%s': %v", noRawat, err)
			return err
		}
		if !hasRecordKamar {
			return apperror.NewBusinessError("Pasien belum terdaftar di kamar inap, gunakan status 'ralan'")
		}
		if isAktifRanap {
			if hasWaktuInput && waktuPeresepan.Before(waktuRegistrasi) {
				return apperror.NewValidationError(map[string]string{
					"tanggal_peresepan": fmt.Sprintf("Waktu peresepan (%s %s) tidak boleh sebelum waktu registrasi (%s %s)", tanggalPeresepan, jamPeresepan, tanggalRegistrasi, jamRegistrasi),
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
				fmt.Sprintf("Resep obat tidak dapat %s, melewati batas %d jam setelah pasien keluar kamar inap", aksi, s.maxEditJam),
				fmt.Sprintf("Resep obat no_rawat '%s' ditolak untuk %s karena melewati batas %d jam dari waktu keluar kamar inap (%s)", noRawat, aksi, s.maxEditJam, waktuKeluar.Format("2006-01-02 15:04:05")),
			)
		}

		if hasWaktuInput && (tanggalDefaultOtomatis || jamDefaultOtomatis) && waktuPeresepan.After(waktuKeluar) {
			if tanggalDefaultOtomatis {
				tanggalPeresepan = tglKeluar
				*ptrTanggalPeresepan = tglKeluar
			}
			if jamDefaultOtomatis {
				jamPeresepan = jamKeluarNorm
				*ptrJamPeresepan = jamKeluarNorm
			}
			waktuPeresepan, err = shared.ParseWaktu(tanggalPeresepan, jamPeresepan)
			if err != nil {
				return apperror.NewBusinessError(err.Error())
			}
		}

		if hasWaktuInput && waktuPeresepan.Before(waktuRegistrasi) {
			return apperror.NewValidationError(map[string]string{
				"tanggal_peresepan": fmt.Sprintf("Waktu peresepan (%s %s) tidak boleh sebelum waktu registrasi (%s %s)", tanggalPeresepan, jamPeresepan, tanggalRegistrasi, jamRegistrasi),
			})
		}

		if hasWaktuInput && waktuPeresepan.After(waktuKeluar) {
			return apperror.NewValidationError(map[string]string{
				"tanggal_peresepan": fmt.Sprintf("Waktu peresepan (%s %s) tidak boleh melebihi waktu pulang kamar inap (%s %s)", tanggalPeresepan, jamPeresepan, tglKeluar, jamKeluarNorm),
			})
		}

		return nil
	}

	if hasWaktuInput && waktuPeresepan.Before(waktuRegistrasi) {
		return apperror.NewValidationError(map[string]string{
			"tanggal_peresepan": fmt.Sprintf("Waktu peresepan (%s %s) tidak boleh sebelum waktu registrasi (%s %s)", tanggalPeresepan, jamPeresepan, tanggalRegistrasi, jamRegistrasi),
		})
	}

	durasiBatas := time.Duration(s.maxEditRalanJam) * time.Hour
	if time.Now().After(waktuRegistrasi.Add(durasiBatas)) {
		waktuAcuan, sumberAcuan, err := s.rawatJalanService.GetWaktuAcuanRalan(ctx, noRawat, waktuRegistrasi)
		if err != nil {
			s.log.Error("Gagal mengambil waktu acuan ralan untuk no_rawat '%s': %v", noRawat, err)
			return err
		}
		if strings.TrimSpace(sumberAcuan) == "" {
			sumberAcuan = "registrasi"
		}
		batasWaktu := waktuAcuan.Add(durasiBatas)
		if time.Now().After(batasWaktu) {
			return apperror.NewForbiddenError(
				fmt.Sprintf("Resep obat tidak dapat %s, melewati batas %d jam", aksi, s.maxEditRalanJam),
				fmt.Sprintf("Resep obat no_rawat '%s' ditolak untuk %s karena melewati batas %d jam dari %s (%s)", noRawat, aksi, s.maxEditRalanJam, sumberAcuan, waktuAcuan.Format("2006-01-02 15:04:05")),
			)
		}
	}

	return nil
}

func (s *service) DaftarAturanPakai(ctx context.Context, keyword string) ([]AturanPakai, error) {
	data, err := s.repo.DaftarAturanPakai(ctx, keyword)
	if err != nil {
		s.log.Error("Gagal mengambil daftar aturan pakai: %v", err)
		return nil, err
	}

	return data, nil
}

func (s *service) DaftarMetodeRacik(ctx context.Context) ([]MetodeRacik, error) {
	data, err := s.repo.DaftarMetodeRacik(ctx)
	if err != nil {
		s.log.Error("Gagal mengambil daftar metode racik: %v", err)
		return nil, err
	}

	return data, nil
}
