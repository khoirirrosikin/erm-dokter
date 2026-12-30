package resumepasien

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"erm-dokter/internal/pkg/logger"
	"erm-dokter/internal/rawatinap"
	"erm-dokter/internal/rawatjalan"
	"erm-dokter/internal/shared"
	"erm-dokter/internal/shared/apperror"
)

type Service interface {
	DetailResumePasienRalan(ctx context.Context, noRawat string) (*ResumePasienRalan, error)
	RiwayatResumePasienRalanByNoRM(ctx context.Context, noRM string) ([]ResumePasienRalan, error)
	SimpanResumePasienRalan(ctx context.Context, noRawat, kodeDokter string, req SimpanResumePasienRalanRequest) (*ResumePasienRalan, error)
	UpdateResumePasienRalan(ctx context.Context, kodeDokterLogin, noRawat string, req UpdateResumePasienRalanRequest) (*ResumePasienRalan, error)
	HapusResumePasienRalan(ctx context.Context, kodeDokterLogin, noRawat string) error

	DetailResumePasienRanap(ctx context.Context, noRawat string) (*ResumePasienRanap, error)
	RiwayatResumePasienRanapByNoRM(ctx context.Context, noRM string) ([]ResumePasienRanap, error)
	SimpanResumePasienRanap(ctx context.Context, noRawat, kodeDokter string, req SimpanResumePasienRanapRequest) (*ResumePasienRanap, error)
	UpdateResumePasienRanap(ctx context.Context, kodeDokterLogin, noRawat string, req UpdateResumePasienRanapRequest) (*ResumePasienRanap, error)
	HapusResumePasienRanap(ctx context.Context, kodeDokterLogin, noRawat string) error

	ReferensiRanap(ctx context.Context) ReferensiResumeRanap
	ReferensiRalan(ctx context.Context) ReferensiResumeRalan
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

func NewService(
	repo Repository,
	rawatJalanService rawatjalan.Service,
	rawatInapService rawatinap.Service,
	maxEditJam int,
	log *logger.Logger,
) Service {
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

func (s *service) validasiKepemilikanDokter(kodeDokterPembuat, namaDokterPembuat, kodeDokterLogin, noRawat, aksi string) error {
	if kodeDokterPembuat != kodeDokterLogin {
		s.log.Warn("Percobaan %s resume pasien no_rawat %s ditolak: dibuat oleh dokter %s (%s), dicoba oleh %s",
			aksi, noRawat, kodeDokterPembuat, namaDokterPembuat, kodeDokterLogin)
		return apperror.NewForbiddenError(fmt.Sprintf("Resume pasien dokter lain tidak dapat %s", aksi))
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

func (s *service) validasiAksesDokterRanap(ctx context.Context, noRawat, kodeDokter, kodeDokterUtama, deskripsiAksi string) error {
	kodeDokter = strings.TrimSpace(kodeDokter)
	if kodeDokter == "" {
		return apperror.NewForbiddenError("Identitas dokter wajib tersedia")
	}
	if strings.TrimSpace(kodeDokterUtama) != "" && strings.TrimSpace(kodeDokterUtama) == kodeDokter {
		return nil
	}
	allowed, err := s.rawatInapService.CekAksesKunjunganRanap(ctx, noRawat, kodeDokter)
	if err != nil {
		s.log.Error("Gagal memeriksa akses kunjungan rawat inap no_rawat '%s' untuk dokter '%s': %v", noRawat, kodeDokter, err)
		return err
	}
	if !allowed {
		return apperror.NewForbiddenError(
			fmt.Sprintf("Anda tidak memiliki akses untuk %s pada kunjungan rawat inap pasien ini", deskripsiAksi),
		)
	}
	return nil
}

func (s *service) validasiRegistrasiDanStatus(ctx context.Context, kodeDokter string, cekAkses bool, noRawat string, statusLanjut shared.StatusLanjut, aksi string) error {
	infoRegistrasi, err := s.rawatJalanService.GetInfoRegistrasi(ctx, noRawat)
	if err != nil {
		var notFound *apperror.NotFoundError
		if errors.As(err, &notFound) {
			return err
		}
		s.log.Error("Gagal mengambil waktu registrasi no_rawat %s: %v", noRawat, err)
		return err
	}
	if infoRegistrasi == nil {
		return apperror.NewNotFoundError("Data kunjungan pasien tidak ditemukan")
	}
	if strings.EqualFold(strings.TrimSpace(infoRegistrasi.StatusPemeriksaan), "Batal") {
		return apperror.NewBusinessError(fmt.Sprintf("Kunjungan pasien berstatus batal, resume pasien tidak dapat %s", aksi))
	}

	if cekAkses {
		aksiAktif := "mengelola"
		switch aksi {
		case "disimpan":
			aksiAktif = "menyimpan"
		case "diubah":
			aksiAktif = "mengubah"
		case "dihapus":
			aksiAktif = "menghapus"
		}
		if strings.EqualFold(string(statusLanjut), string(shared.StatusLanjutRawatJalan)) {
			if err := s.validasiAksesDokterRalan(ctx, noRawat, kodeDokter, infoRegistrasi.KodeDokter, fmt.Sprintf("%s resume pasien rawat jalan", aksiAktif)); err != nil {
				return err
			}
		} else if strings.EqualFold(string(statusLanjut), string(shared.StatusLanjutRawatInap)) {
			if err := s.validasiAksesDokterRanap(ctx, noRawat, kodeDokter, infoRegistrasi.KodeDokter, fmt.Sprintf("%s resume pasien rawat inap", aksiAktif)); err != nil {
				return err
			}
		}
	}

	tanggalRegistrasiStr := infoRegistrasi.TanggalRegistrasi
	jamRegistrasiStr := infoRegistrasi.JamRegistrasi

	isAktifRanap, hasRecordKamar, err := s.rawatInapService.CekStatusKamarInap(ctx, noRawat)
	if err != nil {
		s.log.Error("Gagal cek status kamar inap untuk no_rawat %s: %v", noRawat, err)
		return err
	}

	if strings.EqualFold(string(statusLanjut), string(shared.StatusLanjutRawatJalan)) {
		if hasRecordKamar {
			return apperror.NewBusinessError("Pasien sudah terdaftar di rawat inap. Resume medis rawat jalan hanya untuk kunjungan rawat jalan.")
		}

		waktuRegistrasi, err := shared.ParseWaktu(tanggalRegistrasiStr, jamRegistrasiStr)
		if err != nil {
			s.log.Error("Gagal parse waktu registrasi no_rawat %s (%s %s): %v", noRawat, tanggalRegistrasiStr, jamRegistrasiStr, err)
			return err
		}

		now := time.Now()
		batasWaktu := waktuRegistrasi.Add(time.Duration(s.maxEditRalanJam) * time.Hour)
		if now.After(batasWaktu) {
			waktuAcuan, sumberAcuan, err := s.rawatJalanService.GetWaktuAcuanRalan(ctx, noRawat, waktuRegistrasi)
			if err != nil {
				s.log.Error("Gagal mengambil waktu acuan rawat jalan no_rawat '%s': %v", noRawat, err)
				return err
			}
			if strings.TrimSpace(sumberAcuan) == "" {
				sumberAcuan = "registrasi"
			}
			batasWaktu = waktuAcuan.Add(time.Duration(s.maxEditRalanJam) * time.Hour)
			if now.After(batasWaktu) {
				return apperror.NewForbiddenError(
					fmt.Sprintf("Resume pasien rawat jalan tidak dapat %s, melewati batas %d jam", aksi, s.maxEditRalanJam),
					fmt.Sprintf("Resume pasien no_rawat '%s' ditolak untuk %s karena melewati batas %d jam dari %s (%s)", noRawat, aksi, s.maxEditRalanJam, sumberAcuan, waktuAcuan.Format("2006-01-02 15:04:05")),
				)
			}
		}
		return nil
	}

	if strings.EqualFold(string(statusLanjut), string(shared.StatusLanjutRawatInap)) {
		if !hasRecordKamar {
			return apperror.NewBusinessError("Pasien belum/tidak terdaftar di rawat inap. Resume medis rawat inap hanya untuk pasien rawat inap.")
		}
		if isAktifRanap {
			return nil
		}

		tglKeluar, jamKeluar, err := s.rawatInapService.GetWaktuKeluarTerakhir(ctx, noRawat)
		if err != nil {
			s.log.Error("Gagal mengambil waktu keluar kamar inap untuk no_rawat %s: %v", noRawat, err)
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
			s.log.Error("Gagal parse waktu keluar kamar inap no_rawat %s (%s %s): %v", noRawat, tglKeluar, jamKeluarNorm, err)
			return err
		}

		batasWaktu := waktuKeluar.Add(time.Duration(s.maxEditJam) * time.Hour)
		if time.Now().After(batasWaktu) {
			return apperror.NewForbiddenError(
				fmt.Sprintf("Resume pasien rawat inap tidak dapat %s, melewati batas %d jam setelah pasien pulang", aksi, s.maxEditJam),
				fmt.Sprintf("Resume pasien rawat inap no_rawat '%s' ditolak untuk %s karena melewati batas %d jam dari waktu pulang (%s)", noRawat, aksi, s.maxEditJam, waktuKeluar.Format("2006-01-02 15:04:05")),
			)
		}
		return nil
	}

	return nil
}
