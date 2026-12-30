package diagnosa

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode"

	"erm-dokter/internal/master"
	"erm-dokter/internal/pkg/database"
	"erm-dokter/internal/pkg/eklaim"
	"erm-dokter/internal/pkg/logger"
	"erm-dokter/internal/rawatinap"
	"erm-dokter/internal/rawatjalan"
	"erm-dokter/internal/shared"
	"erm-dokter/internal/shared/apperror"
)

type Service interface {
	DaftarDiagnosaProsedur(ctx context.Context, noRawat string, status shared.StatusLanjut) (*DaftarDiagnosaProsedurResponse, error)
	RiwayatPasien(ctx context.Context, noRekamMedis string, status shared.StatusLanjut) (*RiwayatPasienResponse, error)
	TambahDiagnosa(ctx context.Context, kodeDokter, noRawat string, status shared.StatusLanjut, req TambahDiagnosaRequest) (*DiagnosaPasien, error)
	UpdateDiagnosa(ctx context.Context, kodeDokter string, id IdDiagnosa, req UpdateDiagnosaRequest) error
	HapusDiagnosa(ctx context.Context, kodeDokter string, id IdDiagnosa) error
	ReorderDiagnosa(ctx context.Context, kodeDokter, noRawat string, status shared.StatusLanjut, req ReorderRequest) error
	TambahProsedur(ctx context.Context, kodeDokter, noRawat string, status shared.StatusLanjut, req TambahProsedurRequest) (*ProsedurPasien, error)
	UpdateProsedur(ctx context.Context, kodeDokter string, id IdProsedur, req UpdateProsedurRequest) error
	HapusProsedur(ctx context.Context, kodeDokter string, id IdProsedur) error
	ReorderProsedur(ctx context.Context, kodeDokter, noRawat string, status shared.StatusLanjut, req ReorderRequest) error
	SimulasiEklaim(ctx context.Context, kodeDokter, noRawat string, statusLanjut shared.StatusLanjut, req SimulasiEklaimRequest) (*SimulasiEklaimResponse, error)
	SetMaxEditRalanJam(jam int)
}

type keyedLockEntry struct {
	mu   sync.Mutex
	refs int
}

type keyedMutex struct {
	mu      sync.Mutex
	entries map[string]*keyedLockEntry
}

func newKeyedMutex() *keyedMutex {
	return &keyedMutex{entries: make(map[string]*keyedLockEntry)}
}

func (km *keyedMutex) lock(key string) func() {
	km.mu.Lock()
	entry, ok := km.entries[key]
	if !ok {
		entry = &keyedLockEntry{}
		km.entries[key] = entry
	}
	entry.refs++
	km.mu.Unlock()

	entry.mu.Lock()
	return func() {
		entry.mu.Unlock()
		km.mu.Lock()
		entry.refs--
		if entry.refs == 0 {
			delete(km.entries, key)
		}
		km.mu.Unlock()
	}
}

func visitLockKey(noRawat string, status shared.StatusLanjut) string {
	return fmt.Sprintf("%s|%s", strings.TrimSpace(noRawat), strings.ToLower(strings.TrimSpace(string(status))))
}

type service struct {
	repo              Repository
	rawatJalanService rawatjalan.Service
	rawatInapService  rawatinap.Service
	masterService     master.Service
	eklaimClient      eklaim.Client
	maxEditJam        int
	maxEditRalanJam   int
	visitLocks        *keyedMutex
	log               *logger.Logger
}

func NewService(
	repo Repository,
	rawatJalanService rawatjalan.Service,
	rawatInapService rawatinap.Service,
	masterService master.Service,
	eklaimClient eklaim.Client,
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
		masterService:     masterService,
		eklaimClient:      eklaimClient,
		maxEditJam:        maxEditJam,
		maxEditRalanJam:   24,
		visitLocks:        newKeyedMutex(),
		log:               log,
	}
}

func (s *service) SetMaxEditRalanJam(jam int) {
	if jam <= 0 {
		jam = 24
	}
	s.maxEditRalanJam = jam
}

func (s *service) DaftarDiagnosaProsedur(ctx context.Context, noRawat string, status shared.StatusLanjut) (*DaftarDiagnosaProsedurResponse, error) {
	diagnosaList, err := s.repo.GetDiagnosaByNoRawat(ctx, noRawat, status)
	if err != nil {
		s.log.Error("Gagal mengambil daftar diagnosa no_rawat '%s': %v", noRawat, err)
		return nil, err
	}

	prosedurList, err := s.repo.GetProsedurByNoRawat(ctx, noRawat, status)
	if err != nil {
		s.log.Error("Gagal mengambil daftar prosedur no_rawat '%s': %v", noRawat, err)
		return nil, err
	}

	return &DaftarDiagnosaProsedurResponse{
		Diagnosa: diagnosaList,
		Prosedur: prosedurList,
	}, nil
}

func (s *service) RiwayatPasien(ctx context.Context, noRekamMedis string, status shared.StatusLanjut) (*RiwayatPasienResponse, error) {
	riwayatKunjungan, err := s.rawatJalanService.RiwayatKunjunganPasien(ctx, noRekamMedis)
	if err != nil {
		s.log.Error("Gagal mengambil riwayat kunjungan RM '%s': %v", noRekamMedis, err)
		return nil, err
	}

	if len(riwayatKunjungan) == 0 {
		return &RiwayatPasienResponse{
			Diagnosa: make([]DiagnosaPasien, 0),
			Prosedur: make([]ProsedurPasien, 0),
		}, nil
	}

	seen := make(map[string]struct{}, len(riwayatKunjungan))
	listNoRawat := make([]string, 0, len(riwayatKunjungan))
	for _, k := range riwayatKunjungan {
		nr := strings.TrimSpace(k.NoRawat)
		if nr == "" {
			continue
		}
		if _, dup := seen[nr]; dup {
			continue
		}
		seen[nr] = struct{}{}
		listNoRawat = append(listNoRawat, nr)
	}
	if len(listNoRawat) == 0 {
		return &RiwayatPasienResponse{
			Diagnosa: make([]DiagnosaPasien, 0),
			Prosedur: make([]ProsedurPasien, 0),
		}, nil
	}

	diagnosaList, err := s.repo.GetRiwayatDiagnosaByListNoRawat(ctx, listNoRawat, status)
	if err != nil {
		s.log.Error("Gagal mengambil riwayat diagnosa RM '%s': %v", noRekamMedis, err)
		return nil, err
	}

	prosedurList, err := s.repo.GetRiwayatProsedurByListNoRawat(ctx, listNoRawat, status)
	if err != nil {
		s.log.Error("Gagal mengambil riwayat prosedur RM '%s': %v", noRekamMedis, err)
		return nil, err
	}

	return &RiwayatPasienResponse{
		Diagnosa: diagnosaList,
		Prosedur: prosedurList,
	}, nil
}

func (s *service) TambahDiagnosa(ctx context.Context, kodeDokter, noRawat string, status shared.StatusLanjut, req TambahDiagnosaRequest) (*DiagnosaPasien, error) {
	if err := s.validasiRegistrasiDanStatus(ctx, kodeDokter, noRawat, status, "menambah diagnosa"); err != nil {
		return nil, err
	}

	existsMap, err := s.masterService.CekKeberadaanICD10(ctx, []string{req.Kode})
	if err != nil {
		s.log.Error("Gagal cek keberadaan master ICD-10 '%s': %v", req.Kode, err)
		return nil, err
	}
	if !existsMap[req.Kode] {
		return nil, apperror.NewNotFoundError(fmt.Sprintf("Kode ICD-10 '%s' tidak ditemukan", req.Kode))
	}

	statusPenyakit := req.StatusPenyakit
	if statusPenyakit == "" {
		statusPenyakit = s.tentukanStatusPenyakit(ctx, noRawat, req.Kode)
	}

	unlock := s.visitLocks.lock(visitLockKey(noRawat, status))
	defer unlock()

	isDup, err := s.repo.CekDuplikasiDiagnosa(ctx, noRawat, req.Kode, status)
	if err != nil {
		s.log.Error("Gagal cek duplikasi diagnosa no_rawat '%s', kode '%s': %v", noRawat, req.Kode, err)
		return nil, err
	}
	if isDup {
		return nil, apperror.NewBusinessError(fmt.Sprintf("Diagnosa dengan kode '%s' sudah diinput", req.Kode))
	}

	countAktif, err := s.repo.CountDiagnosa(ctx, noRawat, status)
	if err != nil {
		s.log.Error("Gagal menghitung jumlah diagnosa aktif: %v", err)
		return nil, err
	}
	if countAktif >= 127 {
		return nil, apperror.NewBusinessError("Jumlah urutan prioritas diagnosa telah mencapai batas maksimal (127)")
	}

	prioritas := countAktif + 1
	if req.Prioritas != nil {
		prioritas = *req.Prioritas
	}

	diagnosa := DiagnosaPasien{
		NoRawat:        noRawat,
		Kode:           req.Kode,
		Status:         status,
		Prioritas:      prioritas,
		StatusPenyakit: statusPenyakit,
	}

	if err := s.repo.TambahDiagnosa(ctx, diagnosa); err != nil {
		if database.IsDuplicateEntry(err) || errors.Is(err, ErrDuplikasiKode) {
			return nil, apperror.NewBusinessError(fmt.Sprintf("Diagnosa dengan kode '%s' sudah diinput", req.Kode))
		}
		if errors.Is(err, ErrBatasPrioritasMaksimal) {
			return nil, apperror.NewBusinessError("Jumlah urutan prioritas diagnosa telah mencapai batas maksimal (127)")
		}
		s.log.Error("Gagal menambah diagnosa no_rawat '%s', kode '%s': %v", noRawat, req.Kode, err)
		return nil, err
	}

	listDiagnosa, err := s.repo.GetDiagnosaByNoRawat(ctx, noRawat, status)
	if err != nil {
		return &diagnosa, nil
	}
	for _, item := range listDiagnosa {
		if strings.EqualFold(item.Kode, req.Kode) {
			return &item, nil
		}
	}

	return &diagnosa, nil
}

func (s *service) UpdateDiagnosa(ctx context.Context, kodeDokter string, id IdDiagnosa, req UpdateDiagnosaRequest) error {
	if err := s.validasiRegistrasiDanStatus(ctx, kodeDokter, id.NoRawat, id.Status, "mengubah diagnosa"); err != nil {
		return err
	}

	unlock := s.visitLocks.lock(visitLockKey(id.NoRawat, id.Status))
	defer unlock()

	err := s.repo.UpdateDiagnosa(ctx, id.NoRawat, id.Kode, id.Status, req.Prioritas, req.StatusPenyakit)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return apperror.NewNotFoundError("Data diagnosa tidak ditemukan")
		}
		s.log.Error("Gagal update diagnosa no_rawat '%s', kode '%s': %v", id.NoRawat, id.Kode, err)
		return err
	}
	return nil
}

func (s *service) HapusDiagnosa(ctx context.Context, kodeDokter string, id IdDiagnosa) error {
	if err := s.validasiRegistrasiDanStatus(ctx, kodeDokter, id.NoRawat, id.Status, "menghapus diagnosa"); err != nil {
		return err
	}

	unlock := s.visitLocks.lock(visitLockKey(id.NoRawat, id.Status))
	defer unlock()

	err := s.repo.HapusDiagnosa(ctx, id.NoRawat, id.Kode, id.Status)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return apperror.NewNotFoundError("Data diagnosa tidak ditemukan")
		}
		s.log.Error("Gagal menghapus diagnosa no_rawat '%s', kode '%s': %v", id.NoRawat, id.Kode, err)
		return err
	}
	return nil
}

func (s *service) ReorderDiagnosa(ctx context.Context, kodeDokter, noRawat string, status shared.StatusLanjut, req ReorderRequest) error {
	if err := s.validasiRegistrasiDanStatus(ctx, kodeDokter, noRawat, status, "mengurutkan diagnosa"); err != nil {
		return err
	}

	unlock := s.visitLocks.lock(visitLockKey(noRawat, status))
	defer unlock()

	err := s.repo.ReorderDiagnosa(ctx, noRawat, status, req.Items)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return apperror.NewNotFoundError("Salah satu item diagnosa dalam urutan tidak ditemukan")
		}
		if errors.Is(err, ErrReorderTidakLengkap) {
			return apperror.NewValidationError(map[string]string{
				"items": "Urutan harus mencakup seluruh item diagnosa pada kunjungan ini",
			})
		}
		if errors.Is(err, ErrReorderBerubahParalel) {
			return apperror.NewBusinessError("Daftar diagnosa berubah secara bersamaan, silakan muat ulang dan ulangi pengurutan")
		}
		s.log.Error("Gagal reorder diagnosa no_rawat '%s': %v", noRawat, err)
		return err
	}
	return nil
}

func (s *service) TambahProsedur(ctx context.Context, kodeDokter, noRawat string, status shared.StatusLanjut, req TambahProsedurRequest) (*ProsedurPasien, error) {
	if err := s.validasiRegistrasiDanStatus(ctx, kodeDokter, noRawat, status, "menambah prosedur"); err != nil {
		return nil, err
	}

	existsMap, err := s.masterService.CekKeberadaanICD9(ctx, []string{req.Kode})
	if err != nil {
		s.log.Error("Gagal cek keberadaan master ICD-9 '%s': %v", req.Kode, err)
		return nil, err
	}
	if !existsMap[req.Kode] {
		return nil, apperror.NewNotFoundError(fmt.Sprintf("Kode ICD-9 '%s' tidak ditemukan", req.Kode))
	}

	unlock := s.visitLocks.lock(visitLockKey(noRawat, status))
	defer unlock()

	isDup, err := s.repo.CekDuplikasiProsedur(ctx, noRawat, req.Kode, status)
	if err != nil {
		s.log.Error("Gagal cek duplikasi prosedur no_rawat '%s', kode '%s': %v", noRawat, req.Kode, err)
		return nil, err
	}
	if isDup {
		return nil, apperror.NewBusinessError(fmt.Sprintf("Prosedur dengan kode '%s' sudah diinput", req.Kode))
	}

	countAktif, err := s.repo.CountProsedur(ctx, noRawat, status)
	if err != nil {
		s.log.Error("Gagal menghitung jumlah prosedur aktif: %v", err)
		return nil, err
	}
	if countAktif >= 127 {
		return nil, apperror.NewBusinessError("Jumlah urutan prioritas prosedur telah mencapai batas maksimal (127)")
	}

	prioritas := countAktif + 1
	if req.Prioritas != nil {
		prioritas = *req.Prioritas
	}

	prosedur := ProsedurPasien{
		NoRawat:   noRawat,
		Kode:      req.Kode,
		Status:    status,
		Prioritas: prioritas,
	}

	if err := s.repo.TambahProsedur(ctx, prosedur); err != nil {
		if database.IsDuplicateEntry(err) || errors.Is(err, ErrDuplikasiKode) {
			return nil, apperror.NewBusinessError(fmt.Sprintf("Prosedur dengan kode '%s' sudah diinput", req.Kode))
		}
		if errors.Is(err, ErrBatasPrioritasMaksimal) {
			return nil, apperror.NewBusinessError("Jumlah urutan prioritas prosedur telah mencapai batas maksimal (127)")
		}
		s.log.Error("Gagal menambah prosedur no_rawat '%s', kode '%s': %v", noRawat, req.Kode, err)
		return nil, err
	}

	listProsedur, err := s.repo.GetProsedurByNoRawat(ctx, noRawat, status)
	if err != nil {
		return &prosedur, nil
	}
	for _, item := range listProsedur {
		if strings.EqualFold(item.Kode, req.Kode) {
			return &item, nil
		}
	}

	return &prosedur, nil
}

func (s *service) UpdateProsedur(ctx context.Context, kodeDokter string, id IdProsedur, req UpdateProsedurRequest) error {
	if req.Prioritas == nil {
		return apperror.NewValidationError(map[string]string{
			"prioritas": "Prioritas wajib diisi",
		})
	}

	if err := s.validasiRegistrasiDanStatus(ctx, kodeDokter, id.NoRawat, id.Status, "mengubah prosedur"); err != nil {
		return err
	}

	unlock := s.visitLocks.lock(visitLockKey(id.NoRawat, id.Status))
	defer unlock()

	err := s.repo.UpdateProsedur(ctx, id.NoRawat, id.Kode, id.Status, *req.Prioritas)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return apperror.NewNotFoundError("Data prosedur tidak ditemukan")
		}
		s.log.Error("Gagal update prosedur no_rawat '%s', kode '%s': %v", id.NoRawat, id.Kode, err)
		return err
	}
	return nil
}

func (s *service) HapusProsedur(ctx context.Context, kodeDokter string, id IdProsedur) error {
	if err := s.validasiRegistrasiDanStatus(ctx, kodeDokter, id.NoRawat, id.Status, "menghapus prosedur"); err != nil {
		return err
	}

	unlock := s.visitLocks.lock(visitLockKey(id.NoRawat, id.Status))
	defer unlock()

	err := s.repo.HapusProsedur(ctx, id.NoRawat, id.Kode, id.Status)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return apperror.NewNotFoundError("Data prosedur tidak ditemukan")
		}
		s.log.Error("Gagal menghapus prosedur no_rawat '%s', kode '%s': %v", id.NoRawat, id.Kode, err)
		return err
	}
	return nil
}

func (s *service) ReorderProsedur(ctx context.Context, kodeDokter, noRawat string, status shared.StatusLanjut, req ReorderRequest) error {
	if err := s.validasiRegistrasiDanStatus(ctx, kodeDokter, noRawat, status, "mengurutkan prosedur"); err != nil {
		return err
	}

	unlock := s.visitLocks.lock(visitLockKey(noRawat, status))
	defer unlock()

	err := s.repo.ReorderProsedur(ctx, noRawat, status, req.Items)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return apperror.NewNotFoundError("Salah satu item prosedur dalam urutan tidak ditemukan")
		}
		if errors.Is(err, ErrReorderTidakLengkap) {
			return apperror.NewValidationError(map[string]string{
				"items": "Urutan harus mencakup seluruh item prosedur pada kunjungan ini",
			})
		}
		if errors.Is(err, ErrReorderBerubahParalel) {
			return apperror.NewBusinessError("Daftar prosedur berubah secara bersamaan, silakan muat ulang dan ulangi pengurutan")
		}
		s.log.Error("Gagal reorder prosedur no_rawat '%s': %v", noRawat, err)
		return err
	}
	return nil
}

func (s *service) tentukanStatusPenyakit(ctx context.Context, noRawat, kode string) string {
	kunjungan, err := s.rawatJalanService.DetailKunjungan(ctx, noRawat, "")
	if err != nil || kunjungan == nil || kunjungan.NoRekamMedis == "" {
		return "Baru"
	}

	riwayat, err := s.rawatJalanService.RiwayatKunjunganPasien(ctx, kunjungan.NoRekamMedis)
	if err != nil || len(riwayat) == 0 {
		return "Baru"
	}

	waktuKunjungan, errCur := shared.ParseWaktu(kunjungan.TanggalRegistrasi, kunjungan.JamRegistrasi)
	seen := make(map[string]struct{}, len(riwayat))
	var listPastNoRawat []string
	for _, r := range riwayat {
		if r.NoRawat == "" || r.NoRawat == noRawat {
			continue
		}
		if _, dup := seen[r.NoRawat]; dup {
			continue
		}
		if errCur == nil && r.TanggalRegistrasi != "" {
			if waktuR, errR := shared.ParseWaktu(r.TanggalRegistrasi, r.JamRegistrasi); errR == nil {
				if waktuR.After(waktuKunjungan) || (waktuR.Equal(waktuKunjungan) && r.NoRawat >= noRawat) {
					continue
				}
			}
		}
		seen[r.NoRawat] = struct{}{}
		listPastNoRawat = append(listPastNoRawat, r.NoRawat)
	}

	if len(listPastNoRawat) == 0 {
		return "Baru"
	}

	exists, err := s.repo.CekRiwayatPenyakit(ctx, listPastNoRawat, kode)
	if err != nil || !exists {
		return "Baru"
	}
	return "Lama"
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

func (s *service) validasiRegistrasiDanStatus(ctx context.Context, kodeDokter, noRawat string, statusLanjut shared.StatusLanjut, aksi string) error {
	kodeDokter = strings.TrimSpace(kodeDokter)
	if kodeDokter == "" {
		return apperror.NewForbiddenError("Identitas dokter wajib tersedia")
	}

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
		return apperror.NewBusinessError(fmt.Sprintf("Kunjungan pasien berstatus batal, diagnosa/prosedur tidak dapat %s", aksi))
	}

	if strings.EqualFold(string(statusLanjut), string(shared.StatusLanjutRawatInap)) {
		if err := s.validasiAksesDokterRanap(ctx, noRawat, kodeDokter, infoRegistrasi.KodeDokter, aksi); err != nil {
			return err
		}
	} else {
		if err := s.validasiAksesDokterRalan(ctx, noRawat, kodeDokter, infoRegistrasi.KodeDokter, aksi); err != nil {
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

	isAktifRanap, hasRecordKamar, err := s.rawatInapService.CekStatusKamarInap(ctx, noRawat)
	if err != nil {
		s.log.Error("Gagal cek status kamar inap untuk no_rawat '%s': %v", noRawat, err)
		return err
	}

	if hasRecordKamar {
		if isAktifRanap {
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
				fmt.Sprintf("Data diagnosa/prosedur tidak dapat %s, melewati batas %d jam setelah pasien keluar kamar inap", aksi, s.maxEditJam),
				fmt.Sprintf("Kunjungan no_rawat '%s' ditolak untuk %s karena melewati batas %d jam dari waktu keluar kamar inap (%s)", noRawat, aksi, s.maxEditJam, waktuKeluar.Format("2006-01-02 15:04:05")),
			)
		}

		return nil
	}

	if strings.EqualFold(string(statusLanjut), string(shared.StatusLanjutRawatInap)) {
		return apperror.NewBusinessError("Pasien belum terdaftar di kamar inap, gunakan status 'ralan'")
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
				fmt.Sprintf("Data diagnosa/prosedur tidak dapat %s, melebihi batas %d jam", aksi, s.maxEditRalanJam),
				fmt.Sprintf("Kunjungan no_rawat '%s' ditolak untuk %s karena melewati batas %d jam dari %s (%s)", noRawat, aksi, s.maxEditRalanJam, sumberAcuan, waktuAcuan.Format("2006-01-02 15:04:05")),
			)
		}
	}

	return nil
}

func (s *service) SimulasiEklaim(ctx context.Context, kodeDokter, noRawat string, statusLanjut shared.StatusLanjut, req SimulasiEklaimRequest) (*SimulasiEklaimResponse, error) {
	cleanNoRawat := strings.TrimSpace(noRawat)
	if cleanNoRawat == "" {
		return nil, apperror.NewBusinessError("Nomor rawat wajib diisi")
	}

	cleanDokter := strings.TrimSpace(kodeDokter)
	if cleanDokter == "" {
		return nil, apperror.NewForbiddenError("Identitas dokter wajib tersedia")
	}

	if s.eklaimClient == nil {
		s.log.Error("Layanan integrasi E-Klaim belum dikonfigurasi saat simulasi no_rawat '%s'", cleanNoRawat)
		return nil, errors.New("layanan integrasi E-Klaim tidak tersedia")
	}

	kunjungan, err := s.rawatJalanService.DetailKunjungan(ctx, cleanNoRawat, "")
	if err != nil {
		s.log.Error("Gagal mengambil detail kunjungan no_rawat '%s': %v", cleanNoRawat, err)
		return nil, err
	}
	if kunjungan == nil {
		return nil, apperror.NewNotFoundError("Data kunjungan pasien tidak ditemukan")
	}
	if strings.EqualFold(strings.TrimSpace(string(kunjungan.StatusPemeriksaan)), string(rawatjalan.StatusBatal)) {
		return nil, apperror.NewBusinessError("Kunjungan pasien berstatus batal, simulasi E-Klaim tidak dapat dijalankan")
	}

	if statusLanjut == "" {
		statusLanjut = kunjungan.StatusLanjut
	}
	isRanap := strings.EqualFold(string(statusLanjut), string(shared.StatusLanjutRawatInap))
	isAktifRanap := true
	if isRanap {
		if err := s.validasiAksesDokterRanap(ctx, cleanNoRawat, cleanDokter, kunjungan.KodeDokterAsal, "menjalankan simulasi E-Klaim"); err != nil {
			return nil, err
		}
		aktif, hasRecordKamar, err := s.rawatInapService.CekStatusKamarInap(ctx, cleanNoRawat)
		if err != nil {
			s.log.Error("Gagal cek status kamar inap untuk simulasi E-Klaim no_rawat '%s': %v", cleanNoRawat, err)
			return nil, err
		}
		if !strings.EqualFold(string(kunjungan.StatusLanjut), string(shared.StatusLanjutRawatInap)) && !hasRecordKamar {
			return nil, apperror.NewBusinessError("Pasien belum terdaftar di kamar inap, gunakan status 'ralan'")
		}
		isAktifRanap = aktif
	} else {
		if err := s.validasiAksesDokterRalan(ctx, cleanNoRawat, cleanDokter, kunjungan.KodeDokterAsal, "menjalankan simulasi E-Klaim"); err != nil {
			return nil, err
		}
	}

	diagnosaList := req.Diagnosa
	if len(diagnosaList) == 0 {
		savedDiagnosa, err := s.repo.GetDiagnosaByNoRawat(ctx, cleanNoRawat, statusLanjut)
		if err != nil {
			s.log.Error("Gagal mengambil diagnosa tersimpan no_rawat '%s': %v", cleanNoRawat, err)
			return nil, err
		}
		for _, d := range savedDiagnosa {
			diagnosaList = append(diagnosaList, d.Kode)
		}
	}

	if len(diagnosaList) == 0 {
		return nil, apperror.NewBusinessError("Minimal satu diagnosa (ICD-10) wajib diisi untuk simulasi E-Klaim")
	}

	prosedurList := req.Prosedur
	if len(prosedurList) == 0 {
		savedProsedur, err := s.repo.GetProsedurByNoRawat(ctx, cleanNoRawat, statusLanjut)
		if err != nil {
			s.log.Error("Gagal mengambil prosedur tersimpan no_rawat '%s': %v", cleanNoRawat, err)
			return nil, err
		}
		for _, p := range savedProsedur {
			prosedurList = append(prosedurList, p.Kode)
		}
	}

	gender := "1"
	if strings.EqualFold(kunjungan.JenisKelamin, "P") || strings.EqualFold(kunjungan.JenisKelamin, "Perempuan") {
		gender = "2"
	}

	jenisRawatStr := "2"
	kelasRawatStr := "3"
	if isRanap {
		jenisRawatStr = "1"
		kelasKamar, err := s.rawatInapService.GetKelasRawat(ctx, cleanNoRawat)
		if err == nil && kelasKamar != "" {
			switch strings.TrimSpace(kelasKamar) {
			case "Kelas 1", "kelas 1", "1":
				kelasRawatStr = "1"
			case "Kelas 2", "kelas 2", "2":
				kelasRawatStr = "2"
			default:
				kelasRawatStr = "3"
			}
		}
	}

	nomorSEP := generateSimulasiSEP(cleanNoRawat)

	today := time.Now().Format("2006-01-02")
	tglMasuk := kunjungan.TanggalRegistrasi
	if tglMasuk == "" {
		tglMasuk = today
	}
	tglPulang := tglMasuk
	if isRanap {
		tglPulang = today
		if !isAktifRanap {
			if tglKeluar, _, err := s.rawatInapService.GetWaktuKeluarTerakhir(ctx, cleanNoRawat); err == nil {
				tglKeluar = strings.TrimSpace(tglKeluar)
				if tglKeluar != "" && tglKeluar != "0000-00-00" {
					tglPulang = tglKeluar
				}
			}
		}
		if tglPulang < tglMasuk {
			tglPulang = tglMasuk
		}
	}

	param := eklaim.ParameterSimulasi{
		NomorSEP:      nomorSEP,
		NomorKartu:    kunjungan.NoPeserta,
		NomorRM:       kunjungan.NoRekamMedis,
		NamaPasien:    kunjungan.NamaPasien,
		TanggalLahir:  kunjungan.TanggalLahir,
		Gender:        gender,
		JenisRawat:    jenisRawatStr,
		KelasRawat:    kelasRawatStr,
		TanggalMasuk:  tglMasuk,
		TanggalPulang: tglPulang,
		CaraPulang:    "1",
		Diagnosa:      diagnosaList,
		Prosedur:      prosedurList,
		NamaDokter:    kunjungan.NamaDokterAsal,
	}

	simulasiCtx, simulasiCancel := context.WithTimeout(ctx, 60*time.Second)
	defer simulasiCancel()

	hasil, err := s.eklaimClient.SimulasiGrouper(simulasiCtx, param)
	if err != nil {
		s.log.Error("Gagal menjalankan simulasi grouper E-Klaim no_rawat '%s': %v", cleanNoRawat, err)
		var upstreamErr *eklaim.UpstreamError
		if errors.As(err, &upstreamErr) {
			if msg := sanitizeEklaimUpstreamMessage(upstreamErr.Message); msg != "" {
				return nil, apperror.NewBusinessError(fmt.Sprintf("Simulasi E-Klaim ditolak: %s", msg))
			}
			return nil, apperror.NewBusinessError("Simulasi E-Klaim ditolak oleh layanan E-Klaim")
		}
		return nil, fmt.Errorf("gagal terhubung ke layanan E-Klaim: %w", err)
	}

	var specialCMGResp []SpecialCMGResponse
	for _, sc := range hasil.SpecialCMG {
		specialCMGResp = append(specialCMGResp, SpecialCMGResponse{
			Kode:      sc.Code,
			Deskripsi: sc.Description,
			Tarif:     sc.Tariff,
			Tipe:      sc.Type,
		})
	}

	return &SimulasiEklaimResponse{
		KodeCBG:       hasil.KodeCBG,
		DeskripsiCBG:  hasil.DeskripsiCBG,
		Tarif:         hasil.Tarif,
		BaseTarif:     hasil.BaseTarif,
		Kelas:         hasil.Kelas,
		JenisRawat:    hasil.JenisRawat,
		SeverityLevel: hasil.SeverityLevel,
		SpecialCMG:    specialCMGResp,
	}, nil
}

func generateSimulasiSEP(noRawat string) string {
	cleanNoRawatAlnum := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			return r
		}
		return '-'
	}, noRawat)
	var randBytes [3]byte
	if _, err := rand.Read(randBytes[:]); err != nil {
		return fmt.Sprintf("SIM-%s-%06x", cleanNoRawatAlnum, time.Now().UnixNano()&0xffffff)
	}
	return fmt.Sprintf("SIM-%s-%s", cleanNoRawatAlnum, hex.EncodeToString(randBytes[:]))
}

const maxEklaimUpstreamMessageRunes = 200

var (
	eklaimURLPattern      = regexp.MustCompile(`(?i)\b(?:https?|wss?|ftp|tcp|mysql)://\S*`)
	eklaimIPv4Pattern     = regexp.MustCompile(`\b\d{1,3}(?:\.\d{1,3}){3}\b`)
	eklaimHTMLTagPattern  = regexp.MustCompile(`<[/!]?[a-zA-Z][^>]*>`)
	eklaimFilePathPattern = regexp.MustCompile(`(?i)(?:/(?:var|usr|etc|home|opt|srv|tmp)/|[a-z]:\\|\.(?:php|go|java|py|rb|js|ts):\d+)`)
)

var eklaimTechnicalKeywords = []string{
	"stack trace",
	"traceback",
	"goroutine ",
	"fatal error",
	"parse error",
	"uncaught ",
	"exception",
	"sqlstate",
	"pdoexception",
	"mysqli",
	"syntax error",
	"dial tcp",
	"connection refused",
	"segmentation fault",
	"panic:",
	" on line ",
	"#0 ",
}

func sanitizeEklaimUpstreamMessage(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}

	cleaned := strings.Map(func(r rune) rune {
		if r == '\n' || r == '\r' || r == '\t' {
			return ' '
		}
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, trimmed)
	cleaned = strings.Join(strings.Fields(cleaned), " ")
	if cleaned == "" {
		return ""
	}

	lower := strings.ToLower(cleaned)
	for _, kw := range eklaimTechnicalKeywords {
		if strings.Contains(lower, kw) {
			return ""
		}
	}
	if eklaimURLPattern.MatchString(cleaned) ||
		eklaimIPv4Pattern.MatchString(cleaned) ||
		eklaimHTMLTagPattern.MatchString(cleaned) ||
		eklaimFilePathPattern.MatchString(cleaned) {
		return ""
	}

	runes := []rune(cleaned)
	if len(runes) > maxEklaimUpstreamMessageRunes {
		return strings.TrimSpace(string(runes[:maxEklaimUpstreamMessageRunes-3])) + "..."
	}
	return cleaned
}
