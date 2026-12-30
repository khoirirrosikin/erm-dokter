package rawatjalan

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"erm-dokter/internal/pkg/logger"
	"erm-dokter/internal/shared"
	"erm-dokter/internal/shared/apperror"
)

type Service interface {
	DaftarAntreanDokter(ctx context.Context, kodeDokter string, filter FilterAntreanDokter) ([]KunjunganRawatJalan, shared.PaginationMeta, error)
	DetailKunjungan(ctx context.Context, noRawat string, kodeDokter string) (*KunjunganRawatJalan, error)
	RiwayatKunjunganPasien(ctx context.Context, noRM string) ([]KunjunganRawatJalan, error)
	GetWaktuRegistrasi(ctx context.Context, noRawat string) (tanggal string, jam string, exists bool, err error)
	GetWaktuAcuanRalan(ctx context.Context, noRawat string, waktuRegistrasi time.Time) (time.Time, string, error)
	GetInfoRegistrasi(ctx context.Context, noRawat string) (*InfoRegistrasiPasien, error)
	CekAksesKunjungan(ctx context.Context, noRawat string, kodeDokter string) (exists bool, authorized bool, err error)
	PanggilAntrean(ctx context.Context, noRawat string, kdPoli string, kodeDokter string) (*HasilPanggilAntrean, error)
	UpdateStatusPasien(ctx context.Context, noRawat string, kodeDokter string, req UpdateStatusPasienRequest) (*HasilUpdateStatusPasien, error)

	DaftarStatusPemeriksaan(ctx context.Context) []OpsiReferensi
	DaftarStatusLanjut(ctx context.Context) []OpsiReferensi
	DaftarStatusBayar(ctx context.Context) []OpsiReferensi
	DaftarJenisAntrean(ctx context.Context) []OpsiReferensi
}

type service struct {
	repo                   Repository
	log                    *logger.Logger
	maxEditJam             int
	kodePenjaminKunciBayar []string
	urlAntreanPoli         string
	httpClient             *http.Client
}

func NewService(repo Repository, log *logger.Logger, urlAntreanPoli ...string) Service {
	return NewServiceWithMaxEditJam(repo, log, 24, urlAntreanPoli...)
}

func NewServiceWithMaxEditJam(repo Repository, log *logger.Logger, maxEditJam int, urlAntreanPoli ...string) Service {
	var antreanURL string
	if len(urlAntreanPoli) > 0 {
		antreanURL = strings.TrimSpace(urlAntreanPoli[0])
	}
	return NewServiceWithConfig(repo, log, maxEditJam, antreanURL)
}

func NewServiceWithConfig(repo Repository, log *logger.Logger, maxEditJam int, urlAntreanPoli string, kodePenjaminKunciBayar ...string) Service {
	if maxEditJam <= 0 {
		maxEditJam = 24
	}
	return &service{
		repo:                   repo,
		log:                    log,
		maxEditJam:             maxEditJam,
		kodePenjaminKunciBayar: shared.NormalizeKodePenjaminKunciBayar(kodePenjaminKunciBayar),
		urlAntreanPoli:         strings.TrimSpace(urlAntreanPoli),
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (s *service) DaftarAntreanDokter(ctx context.Context, kodeDokter string, filter FilterAntreanDokter) ([]KunjunganRawatJalan, shared.PaginationMeta, error) {
	daftarAntrean, totalData, err := s.repo.DaftarAntreanDokter(ctx, kodeDokter, filter)
	if err != nil {
		s.log.Error("Gagal query antrean dokter %s: %v", kodeDokter, err)
		return nil, shared.PaginationMeta{}, err
	}

	return daftarAntrean, shared.NewPaginationMeta(totalData, filter.Page, filter.Limit), nil
}

func (s *service) DetailKunjungan(ctx context.Context, noRawat string, kodeDokter string) (*KunjunganRawatJalan, error) {
	if noRawat == "" {
		return nil, apperror.NewBusinessError("Nomor rawat wajib diisi")
	}

	kunjungan, err := s.repo.DetailKunjungan(ctx, noRawat, kodeDokter)
	if err != nil {
		s.log.Error("Gagal query detail kunjungan %s oleh dokter %s: %v", noRawat, kodeDokter, err)
		return nil, err
	}

	return kunjungan, nil
}

func (s *service) RiwayatKunjunganPasien(ctx context.Context, noRM string) ([]KunjunganRawatJalan, error) {
	if noRM == "" {
		return nil, apperror.NewBusinessError("Nomor rekam medis wajib diisi")
	}
	listKunjungan, err := s.repo.RiwayatKunjunganPasien(ctx, noRM)
	if err != nil {
		s.log.Error("Gagal query riwayat kunjungan pasien %s: %v", noRM, err)
		return nil, err
	}
	return listKunjungan, nil
}

func (s *service) GetWaktuRegistrasi(ctx context.Context, noRawat string) (string, string, bool, error) {
	if noRawat == "" {
		return "", "", false, apperror.NewBusinessError("Nomor rawat wajib diisi")
	}
	tanggalRegistrasi, jamRegistrasi, exists, err := s.repo.GetWaktuRegistrasi(ctx, noRawat)
	if err != nil {
		s.log.Error("Gagal query waktu registrasi %s: %v", noRawat, err)
		return "", "", false, err
	}
	return tanggalRegistrasi, jamRegistrasi, exists, nil
}

func (s *service) GetWaktuAcuanRalan(ctx context.Context, noRawat string, waktuRegistrasi time.Time) (time.Time, string, error) {
	noRawat = strings.TrimSpace(noRawat)
	if noRawat == "" {
		return waktuRegistrasi, "registrasi", nil
	}

	tglReg := ""
	if !waktuRegistrasi.IsZero() {
		tglReg = waktuRegistrasi.Format("2006-01-02")
	}

	tgl, jam, sumber, err := s.repo.GetWaktuSelesaiLayananRalan(ctx, noRawat, tglReg)
	if err != nil {
		s.log.Error("Gagal query waktu selesai layanan ralan %s: %v", noRawat, err)
		return time.Time{}, "", err
	}

	if !shared.IsNonZeroDate(tgl) {
		return waktuRegistrasi, "registrasi", nil
	}

	waktuLayanan, errParse := shared.ParseWaktu(tgl, jam)
	if errParse != nil {
		s.log.Warn("Waktu selesai layanan ralan tidak valid untuk no_rawat %s (%s %s, sumber=%s): %v; fallback ke registrasi", noRawat, tgl, jam, sumber, errParse)
		return waktuRegistrasi, "registrasi", nil
	}

	if (!waktuRegistrasi.IsZero() && waktuLayanan.Before(waktuRegistrasi)) || waktuLayanan.After(time.Now().Add(5*time.Minute)) {
		s.log.Warn("Waktu selesai layanan ralan di luar batas wajar untuk no_rawat %s (%s %s, sumber=%s); fallback ke registrasi", noRawat, tgl, jam, sumber)
		return waktuRegistrasi, "registrasi", nil
	}

	sumber = strings.TrimSpace(sumber)
	if sumber == "pemeriksaan_ralan" && !waktuRegistrasi.IsZero() && waktuLayanan.After(waktuRegistrasi.Add(24*time.Hour)) {
		s.log.Warn("Waktu pemeriksaan_ralan melebihi batas 24 jam sejak registrasi untuk no_rawat %s (%s %s); fallback ke registrasi", noRawat, tgl, jam)
		return waktuRegistrasi, "registrasi", nil
	}

	if sumber == "" {
		sumber = "registrasi"
	}

	return waktuLayanan, sumber, nil
}

func labelSumberWaktuAcuanRalan(sumber string) string {
	switch sumber {
	case "pemberian_obat":
		return "pemberian obat"
	case "pemeriksaan_ralan":
		return "pemeriksaan rawat jalan"
	default:
		return "registrasi"
	}
}

func (s *service) GetInfoRegistrasi(ctx context.Context, noRawat string) (*InfoRegistrasiPasien, error) {
	if noRawat == "" {
		return nil, apperror.NewBusinessError("Nomor rawat wajib diisi")
	}
	infoReg, err := s.repo.GetInfoRegistrasi(ctx, noRawat)
	if err != nil {
		s.log.Error("Gagal query info registrasi %s: %v", noRawat, err)
		return nil, err
	}
	if infoReg == nil {
		return nil, apperror.NewNotFoundError("Data kunjungan pasien tidak ditemukan")
	}
	return infoReg, nil
}

func (s *service) CekAksesKunjungan(ctx context.Context, noRawat string, kodeDokter string) (bool, bool, error) {
	noRawat = strings.TrimSpace(noRawat)
	if noRawat == "" {
		return false, false, apperror.NewBusinessError("Nomor rawat wajib diisi")
	}
	cleanDokter := strings.TrimSpace(kodeDokter)
	exists, authorized, err := s.repo.CekAksesKunjungan(ctx, noRawat, cleanDokter)
	if err != nil {
		return false, false, err
	}
	if cleanDokter == "" {
		return exists, false, nil
	}
	return exists, authorized, nil
}

func (s *service) DaftarStatusPemeriksaan(ctx context.Context) []OpsiReferensi {
	opsi := make([]OpsiReferensi, len(ListStatusPemeriksaan))
	for i, item := range ListStatusPemeriksaan {
		opsi[i] = OpsiReferensi{
			Value: string(item.Value),
			Label: item.Label,
		}
	}
	return opsi
}

func (s *service) DaftarStatusLanjut(ctx context.Context) []OpsiReferensi {
	return []OpsiReferensi{
		{Value: string(shared.StatusLanjutRawatJalan), Label: "Rawat Jalan"},
		{Value: string(shared.StatusLanjutRawatInap), Label: "Rawat Inap"},
	}
}

func (s *service) DaftarStatusBayar(ctx context.Context) []OpsiReferensi {
	opsi := make([]OpsiReferensi, len(ListStatusBayar))
	for i, item := range ListStatusBayar {
		opsi[i] = OpsiReferensi{
			Value: string(item.Value),
			Label: item.Label,
		}
	}
	return opsi
}

func (s *service) DaftarJenisAntrean(ctx context.Context) []OpsiReferensi {
	opsi := make([]OpsiReferensi, len(ListJenisAntrean))
	for i, item := range ListJenisAntrean {
		opsi[i] = OpsiReferensi{
			Value: string(item.Value),
			Label: item.Label,
		}
	}
	return opsi
}

func (s *service) PanggilAntrean(ctx context.Context, noRawat string, kdPoli string, kodeDokter string) (*HasilPanggilAntrean, error) {
	noRawat = strings.TrimSpace(noRawat)
	if noRawat == "" {
		return nil, apperror.NewBusinessError("Nomor rawat wajib diisi")
	}

	kodeDokter = strings.TrimSpace(kodeDokter)
	if kodeDokter == "" {
		return nil, apperror.NewForbiddenError("Identitas dokter wajib tersedia untuk memanggil antrean")
	}

	info, err := s.repo.GetInfoPanggilAntrean(ctx, noRawat, kodeDokter)
	if err != nil {
		s.log.Error("Gagal mengambil info panggil antrean untuk no_rawat %s: %v", noRawat, err)
		return nil, err
	}
	if info == nil {
		return nil, apperror.NewNotFoundError("Data kunjungan pasien tidak ditemukan")
	}

	isAsal := strings.TrimSpace(info.KodeDokterAsal) == kodeDokter
	isRujukan := strings.TrimSpace(info.KodeDokterRujukan) == kodeDokter
	if !isAsal && !isRujukan {
		return nil, apperror.NewForbiddenError("Anda tidak memiliki akses untuk memanggil antrean pasien ini")
	}

	if strings.EqualFold(strings.TrimSpace(info.StatusPemeriksaan), string(StatusBatal)) {
		return nil, apperror.NewBusinessError("Kunjungan pasien berstatus batal, antrean tidak dapat dipanggil")
	}

	now := time.Now()
	todayStr := now.Format("2006-01-02")
	tglReg := strings.TrimSpace(info.TanggalRegistrasi)
	if tglReg != "" {
		if tglReg > todayStr {
			return nil, apperror.NewBusinessError("Kunjungan untuk jadwal tanggal mendatang belum dapat dipanggil")
		}
		jamReg := strings.TrimSpace(info.JamRegistrasi)
		if jamReg == "" {
			jamReg = "00:00:00"
		}
		waktuRegistrasi, errParse := shared.ParseWaktu(tglReg, jamReg)
		if errParse != nil {
			s.log.Error("Gagal parse waktu registrasi no_rawat %s (%s %s): %v", noRawat, tglReg, jamReg, errParse)
			return nil, errParse
		}
		batasWaktu := waktuRegistrasi.Add(time.Duration(s.maxEditJam) * time.Hour)
		if now.After(batasWaktu) {
			waktuAcuan, sumberAcuan, errAcuan := s.GetWaktuAcuanRalan(ctx, noRawat, waktuRegistrasi)
			if errAcuan != nil {
				return nil, errAcuan
			}
			batasWaktu = waktuAcuan.Add(time.Duration(s.maxEditJam) * time.Hour)
			if now.After(batasWaktu) {
				return nil, apperror.NewForbiddenError(
					fmt.Sprintf("Antrean kunjungan tidak dapat dipanggil, melewati batas %d jam sejak %s", s.maxEditJam, labelSumberWaktuAcuanRalan(sumberAcuan)),
				)
			}
		}
	}

	poliAsal := strings.TrimSpace(info.KodePoliAsal)
	poliRujukan := strings.TrimSpace(info.KodePoliRujukan)
	reqPoli := strings.TrimSpace(kdPoli)

	var resolvedPoli string
	switch {
	case isAsal && isRujukan:
		if reqPoli != "" && strings.EqualFold(reqPoli, poliRujukan) {
			resolvedPoli = poliRujukan
		} else if reqPoli != "" && strings.EqualFold(reqPoli, poliAsal) {
			resolvedPoli = poliAsal
		} else if poliRujukan != "" {
			resolvedPoli = poliRujukan
		} else {
			resolvedPoli = poliAsal
		}
	case isRujukan:
		resolvedPoli = poliRujukan
	default:
		resolvedPoli = poliAsal
	}

	if resolvedPoli == "" {
		return nil, apperror.NewNotFoundError("Kode poli tidak ditemukan untuk nomor rawat ini")
	}

	targetURL := strings.TrimSpace(s.urlAntreanPoli)
	if targetURL == "" {
		s.log.Error("URL display antrean belum disetel di environment variable URL_ANTREAN_POLI")
		return nil, errors.New("URL display antrean poli belum dikonfigurasi pada sistem")
	}

	formData := url.Values{}
	formData.Set("no_rawat", noRawat)
	formData.Set("kd_poli", resolvedPoli)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, targetURL, strings.NewReader(formData.Encode()))
	if err != nil {
		s.log.Error("Gagal membuat HTTP request antrean: %v", err)
		return nil, err
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		s.log.Error("Gagal mengirim request panggil antrean ke display (%s): %v", targetURL, err)
		return nil, fmt.Errorf("gagal menghubungi server display antrean: %w", err)
	}
	defer func() {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		_ = resp.Body.Close()
	}()

	if resp.StatusCode >= 400 {
		s.log.Error("Display antrean merespon error status %d", resp.StatusCode)
		return nil, fmt.Errorf("server display antrean merespon status error %d", resp.StatusCode)
	}

	s.log.Info("Berhasil panggil antrean display untuk no_rawat: %s, kd_poli: %s", noRawat, resolvedPoli)

	return &HasilPanggilAntrean{
		NoRawat:  noRawat,
		KodePoli: resolvedPoli,
	}, nil
}

func validasiTransaksiAktifUntukBatal(ringkasan *RingkasanTransaksiKunjungan) error {
	if ringkasan == nil {
		return nil
	}
	switch {
	case ringkasan.HasRujukanInternal:
		return apperror.NewBusinessError("Kunjungan sudah memiliki rujukan internal aktif, status pemeriksaan tidak dapat dibatalkan")
	case ringkasan.HasResep:
		return apperror.NewBusinessError("Kunjungan sudah memiliki resep obat, status pemeriksaan tidak dapat dibatalkan")
	case ringkasan.HasRadiologi:
		return apperror.NewBusinessError("Kunjungan sudah memiliki permintaan atau pemeriksaan radiologi, status pemeriksaan tidak dapat dibatalkan")
	case ringkasan.HasLab:
		return apperror.NewBusinessError("Kunjungan sudah memiliki permintaan atau pemeriksaan laboratorium, status pemeriksaan tidak dapat dibatalkan")
	default:
		return nil
	}
}

func (s *service) resolveGagalBatalKunjungan(ctx context.Context, noRawat, kodeDokter string) error {
	infoTerbaru, errInfo := s.repo.GetInfoUpdateStatusKunjungan(ctx, noRawat, kodeDokter)
	if errInfo == nil {
		if infoTerbaru == nil {
			return apperror.NewNotFoundError("Data kunjungan pasien tidak ditemukan")
		}
		if shared.IsPenjaminTerkunciSudahBayar(infoTerbaru.StatusBayar, infoTerbaru.KodePenjamin, s.kodePenjaminKunciBayar) {
			return apperror.NewForbiddenError(shared.PesanTerkunciSudahBayar(infoTerbaru.KodePenjamin, "status pemeriksaan", "diubah"))
		}
		if strings.EqualFold(strings.TrimSpace(infoTerbaru.StatusBayar), string(StatusBayarSudah)) {
			return apperror.NewForbiddenError("Tagihan kunjungan sudah dibayar, status pemeriksaan tidak dapat dibatalkan")
		}
		if strings.EqualFold(strings.TrimSpace(infoTerbaru.StatusLanjut), string(shared.StatusLanjutRawatInap)) || infoTerbaru.HasKamarInap {
			return apperror.NewBusinessError("Pasien sudah masuk rawat inap, status pemeriksaan kunjungan tidak dapat dibatalkan")
		}
	}

	ringkasanTerbaru, errTx := s.repo.CekTransaksiAktifKunjungan(ctx, noRawat)
	if errTx == nil {
		if errBatal := validasiTransaksiAktifUntukBatal(ringkasanTerbaru); errBatal != nil {
			return errBatal
		}
	}

	return apperror.NewBusinessError("Status pemeriksaan kunjungan tidak dapat dibatalkan karena kunjungan sudah memiliki transaksi aktif atau perubahan status paralel")
}

func (s *service) UpdateStatusPasien(ctx context.Context, noRawat string, kodeDokter string, req UpdateStatusPasienRequest) (*HasilUpdateStatusPasien, error) {
	noRawat = strings.TrimSpace(noRawat)
	if noRawat == "" {
		return nil, apperror.NewBusinessError("Nomor rawat wajib diisi")
	}

	kodeDokter = strings.TrimSpace(kodeDokter)
	if kodeDokter == "" {
		return nil, apperror.NewForbiddenError("Identitas dokter wajib tersedia untuk mengubah status pemeriksaan")
	}

	info, err := s.repo.GetInfoUpdateStatusKunjungan(ctx, noRawat, kodeDokter)
	if err != nil {
		s.log.Error("Gagal memeriksa info kunjungan %s: %v", noRawat, err)
		return nil, err
	}
	if info == nil {
		return nil, apperror.NewNotFoundError("Data kunjungan pasien tidak ditemukan")
	}

	isDokterUtama := strings.TrimSpace(info.KodeDokterAsal) != "" && strings.TrimSpace(info.KodeDokterAsal) == kodeDokter
	isDokterRujukan := info.IsDokterRujukan
	if !isDokterUtama && !isDokterRujukan {
		return nil, apperror.NewForbiddenError("Anda tidak memiliki akses untuk mengubah status pemeriksaan pasien ini")
	}

	targetBatal := req.StatusPemeriksaan == StatusBatal
	currentBatal := strings.EqualFold(strings.TrimSpace(info.StatusPemeriksaan), string(StatusBatal))
	if targetBatal && !isDokterUtama {
		return nil, apperror.NewForbiddenError("Hanya dokter utama kunjungan yang berwenang membatalkan status pemeriksaan pasien")
	}
	if currentBatal && !isDokterUtama {
		return nil, apperror.NewForbiddenError("Kunjungan berstatus batal hanya dapat dipulihkan oleh dokter utama kunjungan")
	}

	now := time.Now()
	todayStr := now.Format("2006-01-02")
	tglReg := strings.TrimSpace(info.TanggalRegistrasi)
	if tglReg != "" {
		if tglReg > todayStr {
			return nil, apperror.NewBusinessError("Status pemeriksaan untuk jadwal kunjungan tanggal mendatang belum dapat diubah")
		}
		jamReg := strings.TrimSpace(info.JamRegistrasi)
		if jamReg == "" {
			jamReg = "00:00:00"
		}
		waktuRegistrasi, errParse := shared.ParseWaktu(tglReg, jamReg)
		if errParse != nil {
			s.log.Error("Gagal parse waktu registrasi no_rawat %s (%s %s): %v", noRawat, tglReg, jamReg, errParse)
			return nil, errParse
		}
		batasWaktu := waktuRegistrasi.Add(time.Duration(s.maxEditJam) * time.Hour)
		if now.After(batasWaktu) {
			waktuAcuan, sumberAcuan, errAcuan := s.GetWaktuAcuanRalan(ctx, noRawat, waktuRegistrasi)
			if errAcuan != nil {
				return nil, errAcuan
			}
			batasWaktu = waktuAcuan.Add(time.Duration(s.maxEditJam) * time.Hour)
			if now.After(batasWaktu) {
				return nil, apperror.NewForbiddenError(
					fmt.Sprintf("Status pemeriksaan kunjungan tidak dapat diubah, melewati batas %d jam sejak %s", s.maxEditJam, labelSumberWaktuAcuanRalan(sumberAcuan)),
				)
			}
		}
	}

	if shared.IsPenjaminTerkunciSudahBayar(info.StatusBayar, info.KodePenjamin, s.kodePenjaminKunciBayar) {
		return nil, apperror.NewForbiddenError(shared.PesanTerkunciSudahBayar(info.KodePenjamin, "status pemeriksaan", "diubah"))
	}
	if targetBatal && strings.EqualFold(strings.TrimSpace(info.StatusBayar), string(StatusBayarSudah)) {
		return nil, apperror.NewForbiddenError("Tagihan kunjungan sudah dibayar, status pemeriksaan tidak dapat dibatalkan")
	}

	if targetBatal {
		if strings.EqualFold(strings.TrimSpace(info.StatusLanjut), string(shared.StatusLanjutRawatInap)) || info.HasKamarInap {
			return nil, apperror.NewBusinessError("Pasien sudah masuk rawat inap, status pemeriksaan kunjungan tidak dapat dibatalkan")
		}
		ringkasan, errTx := s.repo.CekTransaksiAktifKunjungan(ctx, noRawat)
		if errTx != nil {
			s.log.Error("Gagal memeriksa transaksi aktif kunjungan %s sebelum batal: %v", noRawat, errTx)
			return nil, errTx
		}
		if errBatal := validasiTransaksiAktifUntukBatal(ringkasan); errBatal != nil {
			return nil, errBatal
		}
	}

	if err := s.repo.UpdateStatusPemeriksaan(ctx, noRawat, req.StatusPemeriksaan); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			if targetBatal {
				return nil, s.resolveGagalBatalKunjungan(ctx, noRawat, kodeDokter)
			}
			return nil, apperror.NewNotFoundError("Data kunjungan pasien tidak ditemukan")
		}
		s.log.Error("Gagal update status pemeriksaan kunjungan %s ke %s: %v", noRawat, req.StatusPemeriksaan, err)
		return nil, err
	}

	s.log.Info("Berhasil mengubah status pemeriksaan no_rawat: %s menjadi %s oleh dokter %s", noRawat, req.StatusPemeriksaan, kodeDokter)

	return &HasilUpdateStatusPasien{
		NoRawat:           noRawat,
		StatusPemeriksaan: req.StatusPemeriksaan,
	}, nil
}

