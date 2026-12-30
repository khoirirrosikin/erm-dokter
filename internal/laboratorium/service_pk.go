package laboratorium

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"erm-dokter/internal/pkg/database"
	"erm-dokter/internal/shared"
	"erm-dokter/internal/shared/apperror"
)

func (s *service) SimpanPermintaanLabPK(ctx context.Context, kodeDokterLogin string, statusLanjut shared.StatusLanjut, req SimpanPermintaanLabPKRequest) (*DetailPermintaanLabPK, error) {
	noRawat := req.NoRawat

	if err := s.validasiRegistrasiDanStatus(ctx, kodeDokterLogin, true, noRawat, req.TanggalPermintaan, req.JamPermintaan, statusLanjut, "dibuat"); err != nil {
		return nil, err
	}

	kodeTindakanList, templateMap, err := s.validasiTindakanDanTemplateLabPK(ctx, noRawat, req)
	if err != nil {
		return nil, err
	}

	noPermintaan, err := s.repo.SimpanPermintaanLabPK(ctx, noRawat, kodeDokterLogin, statusLanjut, req, kodeTindakanList, templateMap)
	if err != nil {
		s.log.Error("Gagal menyimpan permintaan laboratorium PK %s: %v", noRawat, err)
		return nil, err
	}

	detail, err := s.GetDetailPermintaanLabPK(ctx, noPermintaan)
	if err != nil {
		return nil, err
	}

	s.log.Info("Berhasil membuat permintaan laboratorium PK %s untuk no_rawat %s (%s %s, %s) oleh dokter %s", noPermintaan, noRawat, req.TanggalPermintaan, req.JamPermintaan, statusLanjut, kodeDokterLogin)
	return detail, nil
}

func (s *service) UpdatePermintaanLabPK(ctx context.Context, kodeDokterLogin, noRawat, noPermintaan string, statusLanjut shared.StatusLanjut, req SimpanPermintaanLabPKRequest) (*DetailPermintaanLabPK, error) {
	detail, err := s.GetDetailPermintaanLabPK(ctx, noPermintaan)
	if err != nil {
		return nil, err
	}

	if err := s.validasiAksesDanStatusPermintaanLab(detail.PermintaanLabHeader, noRawat, kodeDokterLogin, statusLanjut, "diubah"); err != nil {
		return nil, err
	}

	if err := s.validasiStatusBayarPK(detail.NoPermintaan, "diubah", detail.Pemeriksaan); err != nil {
		return nil, err
	}

	if err := s.validasiRegistrasiDanStatus(ctx, kodeDokterLogin, true, noRawat, req.TanggalPermintaan, req.JamPermintaan, statusLanjut, "diubah"); err != nil {
		return nil, err
	}

	kodeTindakanList, templateMap, err := s.validasiTindakanDanTemplateLabPK(ctx, noRawat, req)
	if err != nil {
		return nil, err
	}

	if err := s.repo.UpdatePermintaanLabPK(ctx, noPermintaan, req, kodeTindakanList, templateMap); err != nil {
		if handledErr, ok := s.resolveMutasiPermintaanLabPKError(ctx, noRawat, kodeDokterLogin, noPermintaan, statusLanjut, "diubah", err); ok {
			return nil, handledErr
		}
		s.log.Error("Gagal memperbarui permintaan lab PK %s: %v", noPermintaan, err)
		return nil, err
	}

	updatedDetail, err := s.GetDetailPermintaanLabPK(ctx, noPermintaan)
	if err != nil {
		return nil, err
	}

	s.log.Info("Berhasil memperbarui permintaan lab PK %s untuk no_rawat %s (%s %s, %s) oleh dokter %s", noPermintaan, noRawat, req.TanggalPermintaan, req.JamPermintaan, statusLanjut, kodeDokterLogin)
	return updatedDetail, nil
}

func (s *service) validasiTindakanDanTemplateLabPK(ctx context.Context, noRawat string, req SimpanPermintaanLabPKRequest) ([]string, map[string][]int, error) {
	dupErrs := make(map[string]string)
	var kodeTindakanList []string
	var autoFillKodeList []string
	templateMap := make(map[string][]int)
	seenTindakan := make(map[string]bool, len(req.Pemeriksaan))

	for i, item := range req.Pemeriksaan {
		prefix := fmt.Sprintf("pemeriksaan[%d]", i)
		if item.KodeTindakan != "" {
			if seenTindakan[item.KodeTindakan] {
				dupErrs[prefix+".id_tindakan"] = fmt.Sprintf("Pemeriksaan ke-%d: Tindakan laboratorium tidak boleh duplikat", i+1)
				continue
			}
			seenTindakan[item.KodeTindakan] = true
			kodeTindakanList = append(kodeTindakanList, item.KodeTindakan)
		}
		if len(item.KodeTemplate) > 0 {
			seenTemplate := make(map[int]bool, len(item.KodeTemplate))
			for j, idTmpl := range item.KodeTemplate {
				if seenTemplate[idTmpl] {
					dupErrs[fmt.Sprintf("%s.id_template[%d]", prefix, j)] = fmt.Sprintf("Pemeriksaan ke-%d parameter ke-%d: Template pengujian tidak boleh duplikat", i+1, j+1)
					continue
				}
				seenTemplate[idTmpl] = true
				templateMap[item.KodeTindakan] = append(templateMap[item.KodeTindakan], idTmpl)
			}
		} else if item.KodeTindakan != "" {
			autoFillKodeList = append(autoFillKodeList, item.KodeTindakan)
		}
	}
	if len(dupErrs) > 0 {
		return nil, nil, apperror.NewValidationError(dupErrs)
	}

	foundTindakan, err := s.tindakanService.CekKeberadaanTindakanLab(ctx, shared.KategoriLabPK, kodeTindakanList)
	if err != nil {
		s.log.Error("Gagal memeriksa keberadaan tindakan lab: %v", err)
		return nil, nil, err
	}

	valErrs := make(map[string]string)
	for i, item := range req.Pemeriksaan {
		if !foundTindakan[item.KodeTindakan] {
			valErrs[fmt.Sprintf("pemeriksaan[%d].id_tindakan", i)] = fmt.Sprintf("Pemeriksaan ke-%d: Data master tindakan laboratorium tidak ditemukan", i+1)
		}
	}
	if len(valErrs) > 0 {
		s.log.Warn("Validasi keberadaan tindakan lab gagal untuk no_rawat %s: %+v", noRawat, valErrs)
		return nil, nil, apperror.NewValidationError(valErrs)
	}

	if len(templateMap) > 0 {
		foundTemplates, err := s.tindakanService.CekKeberadaanTemplateLab(ctx, kodeTindakanList, templateMap)
		if err != nil {
			s.log.Error("Gagal memeriksa keberadaan template lab: %v", err)
			return nil, nil, err
		}

		for i, item := range req.Pemeriksaan {
			prefix := fmt.Sprintf("pemeriksaan[%d]", i)
			tmplMapForTindakan := foundTemplates[item.KodeTindakan]
			for j, idTmpl := range item.KodeTemplate {
				if tmplMapForTindakan == nil || !tmplMapForTindakan[idTmpl] {
					valErrs[fmt.Sprintf("%s.id_template[%d]", prefix, j)] = fmt.Sprintf("Pemeriksaan ke-%d parameter ke-%d: Template pengujian tidak terdaftar pada tindakan ini", i+1, j+1)
				}
			}
		}
		if len(valErrs) > 0 {
			s.log.Warn("Validasi template lab gagal untuk no_rawat %s: %+v", noRawat, valErrs)
			return nil, nil, apperror.NewValidationError(valErrs)
		}
	}

	if len(autoFillKodeList) > 0 {
		autoTemplates, err := s.repo.GetTemplateIDsByTindakan(ctx, autoFillKodeList)
		if err != nil {
			s.log.Error("Gagal mengambil template default tindakan lab PK: %v", err)
			return nil, nil, err
		}
		for _, kode := range autoFillKodeList {
			if ids := autoTemplates[kode]; len(ids) > 0 {
				templateMap[kode] = ids
			}
		}
	}

	return kodeTindakanList, templateMap, nil
}

func (s *service) GetDaftarPermintaanLabPK(ctx context.Context, noRawat string, statusLanjut shared.StatusLanjut) ([]PermintaanLabPK, error) {
	items, err := s.repo.DaftarPermintaanLabPK(ctx, noRawat, statusLanjut)
	if err != nil {
		s.log.Error("Gagal mengambil riwayat permintaan lab PK %s: %v", noRawat, err)
		return nil, err
	}

	result := make([]PermintaanLabPK, 0, len(items))
	for _, item := range items {
		result = append(result, s.formatPermintaanLabPK(item))
	}

	return result, nil
}

func (s *service) GetRiwayatPermintaanLabPKByRM(ctx context.Context, noRM string, statusLanjut shared.StatusLanjut, filter FilterRiwayatLab) ([]PermintaanLabPK, shared.PaginationMeta, error) {
	items, total, err := s.repo.DaftarPermintaanLabPKByRM(ctx, noRM, statusLanjut, filter)
	if err != nil {
		s.log.Error("Gagal mengambil riwayat permintaan lab PK by RM %s: %v", noRM, err)
		return nil, shared.PaginationMeta{}, err
	}

	result := make([]PermintaanLabPK, 0, len(items))
	for _, item := range items {
		result = append(result, s.formatPermintaanLabPK(item))
	}

	meta := shared.NewPaginationMeta(total, filter.Page, filter.Limit)
	return result, meta, nil
}

func (s *service) GetDetailPermintaanLabPK(ctx context.Context, noPermintaan string) (*DetailPermintaanLabPK, error) {
	detail, err := s.repo.DetailPermintaanLabPK(ctx, noPermintaan)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperror.NewNotFoundError("Data permintaan laboratorium tidak ditemukan")
		}
		s.log.Error("Gagal mengambil detail permintaan lab PK %s: %v", noPermintaan, err)
		return nil, err
	}

	detail.PermintaanLabPK = s.formatPermintaanLabPK(detail.PermintaanLabPK)
	return detail, nil
}

func (s *service) HapusPermintaanLabPK(ctx context.Context, noRawat, noPermintaan string, statusLanjut shared.StatusLanjut, kodeDokterLogin string) error {
	detail, err := s.GetDetailPermintaanLabPK(ctx, noPermintaan)
	if err != nil {
		return err
	}

	if err := s.validasiAksesDanStatusPermintaanLab(detail.PermintaanLabHeader, noRawat, kodeDokterLogin, statusLanjut, "dihapus"); err != nil {
		return err
	}

	if err := s.validasiStatusBayarPK(detail.NoPermintaan, "dihapus", detail.Pemeriksaan); err != nil {
		return err
	}

	orderStatus := statusLanjut
	if orderStatus == "" || orderStatus == "Semua" {
		if strings.EqualFold(detail.Status, string(shared.StatusLanjutRawatInap)) {
			orderStatus = shared.StatusLanjutRawatInap
		} else {
			orderStatus = shared.StatusLanjutRawatJalan
		}
	}

	if err := s.validasiRegistrasiDanStatus(ctx, kodeDokterLogin, true, noRawat, "", "", orderStatus, "dihapus"); err != nil {
		return err
	}

	if err := s.repo.HapusPermintaanLabPK(ctx, noPermintaan); err != nil {
		if handledErr, ok := s.resolveMutasiPermintaanLabPKError(ctx, noRawat, kodeDokterLogin, noPermintaan, statusLanjut, "dihapus", err); ok {
			return handledErr
		}
		s.log.Error("Gagal menghapus permintaan lab PK di repository %s: %v", noPermintaan, err)
		return err
	}

	s.log.Info("Berhasil menghapus permintaan lab PK %s untuk no_rawat %s (%s) oleh dokter %s", noPermintaan, noRawat, orderStatus, kodeDokterLogin)
	return nil
}

func (s *service) resolveMutasiPermintaanLabPKError(ctx context.Context, noRawat, kodeDokterLogin, noPermintaan string, statusLanjut shared.StatusLanjut, aksi string, err error) (error, bool) {
	if database.IsForeignKeyConstraint(err) {
		s.log.Warn("Percobaan %s permintaan laboratorium PK %s oleh dokter %s ditolak oleh constraint FK: %v", aksi, noPermintaan, kodeDokterLogin, err)
		return apperror.NewForbiddenError(fmt.Sprintf("Permintaan laboratorium sudah diproses oleh petugas, tidak dapat %s", aksi)), true
	}
	if errors.Is(err, sql.ErrNoRows) {
		terbaru, detailErr := s.GetDetailPermintaanLabPK(ctx, noPermintaan)
		if detailErr != nil {
			var notFound *apperror.NotFoundError
			if errors.As(detailErr, &notFound) {
				return detailErr, true
			}
			return apperror.NewNotFoundError("Data permintaan laboratorium tidak ditemukan"), true
		}
		if valErr := s.validasiAksesDanStatusPermintaanLab(terbaru.PermintaanLabHeader, noRawat, kodeDokterLogin, statusLanjut, aksi); valErr != nil {
			return valErr, true
		}
		if payErr := s.validasiStatusBayarPK(terbaru.NoPermintaan, aksi, terbaru.Pemeriksaan); payErr != nil {
			return payErr, true
		}
		return apperror.NewNotFoundError("Data permintaan laboratorium tidak ditemukan"), true
	}
	return nil, false
}

func (s *service) formatPermintaanLabPK(item PermintaanLabPK) PermintaanLabPK {
	item.FormatZeroDates()
	return item
}
