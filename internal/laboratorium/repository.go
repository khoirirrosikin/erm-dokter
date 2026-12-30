package laboratorium

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"erm-dokter/internal/shared"
)

const normalizedLabStatusSelect = `CASE WHEN LOWER(COALESCE(pl.status, '')) = 'ralan' THEN 'Ralan' WHEN LOWER(COALESCE(pl.status, '')) = 'ranap' THEN 'Ranap' ELSE COALESCE(pl.status, '') END AS status`

func statusPeriksaLabValue(statusLanjut shared.StatusLanjut) (string, bool) {
	switch statusLanjut {
	case shared.StatusLanjutRawatJalan:
		return "Ralan", true
	case shared.StatusLanjutRawatInap:
		return "Ranap", true
	default:
		return "", false
	}
}

type Repository interface {
	DaftarHasilLabPK(ctx context.Context, noRawat string, statusLanjut shared.StatusLanjut, filter FilterRiwayatLab) ([]HasilLaboratorium, int, error)
	DaftarHasilLabPKByRM(ctx context.Context, noRM string, statusLanjut shared.StatusLanjut, filter FilterRiwayatLab) ([]HasilLaboratorium, int, error)
	DetailHasilLabPK(ctx context.Context, noRawat string, statusLanjut shared.StatusLanjut, kodeTindakan string, tanggalPeriksa string, jamPeriksa string) (*HasilLaboratorium, error)

	DaftarHasilLabPA(ctx context.Context, noRawat string, statusLanjut shared.StatusLanjut, filter FilterRiwayatLab) ([]HasilLaboratorium, int, error)
	DaftarHasilLabPAByRM(ctx context.Context, noRM string, statusLanjut shared.StatusLanjut, filter FilterRiwayatLab) ([]HasilLaboratorium, int, error)
	DetailHasilLabPA(ctx context.Context, noRawat string, statusLanjut shared.StatusLanjut, kodeTindakan string, tanggalPeriksa string, jamPeriksa string) (*HasilLaboratorium, error)

	DaftarHasilLabMB(ctx context.Context, noRawat string, statusLanjut shared.StatusLanjut, filter FilterRiwayatLab) ([]HasilLaboratorium, int, error)
	DaftarHasilLabMBByRM(ctx context.Context, noRM string, statusLanjut shared.StatusLanjut, filter FilterRiwayatLab) ([]HasilLaboratorium, int, error)
	DetailHasilLabMB(ctx context.Context, noRawat string, statusLanjut shared.StatusLanjut, kodeTindakan string, tanggalPeriksa string, jamPeriksa string) (*HasilLaboratorium, error)

	GetTemplateIDsByTindakan(ctx context.Context, listKodeTindakan []string) (map[string][]int, error)

	SimpanPermintaanLabPK(ctx context.Context, noRawat string, kodeDokter string, statusLanjut shared.StatusLanjut, req SimpanPermintaanLabPKRequest, kodeTindakanList []string, templateMap map[string][]int) (string, error)
	DaftarPermintaanLabPK(ctx context.Context, noRawat string, statusLanjut shared.StatusLanjut) ([]PermintaanLabPK, error)
	DaftarPermintaanLabPKByRM(ctx context.Context, noRkmMedis string, statusLanjut shared.StatusLanjut, filter FilterRiwayatLab) ([]PermintaanLabPK, int, error)
	DetailPermintaanLabPK(ctx context.Context, noPermintaan string) (*DetailPermintaanLabPK, error)
	UpdatePermintaanLabPK(ctx context.Context, noPermintaan string, req SimpanPermintaanLabPKRequest, kodeTindakanList []string, templateMap map[string][]int) error
	HapusPermintaanLabPK(ctx context.Context, noPermintaan string) error

	SimpanPermintaanLabPA(ctx context.Context, noRawat string, kodeDokter string, statusLanjut shared.StatusLanjut, req SimpanPermintaanLabPARequest, kodeTindakanList []string) (string, error)
	DaftarPermintaanLabPA(ctx context.Context, noRawat string, statusLanjut shared.StatusLanjut) ([]PermintaanLabPA, error)
	DaftarPermintaanLabPAByRM(ctx context.Context, noRkmMedis string, statusLanjut shared.StatusLanjut, filter FilterRiwayatLab) ([]PermintaanLabPA, int, error)
	DetailPermintaanLabPA(ctx context.Context, noPermintaan string) (*DetailPermintaanLabPA, error)
	UpdatePermintaanLabPA(ctx context.Context, noPermintaan string, req SimpanPermintaanLabPARequest, kodeTindakanList []string) error
	HapusPermintaanLabPA(ctx context.Context, noPermintaan string) error

	SimpanPermintaanLabMB(ctx context.Context, noRawat string, kodeDokter string, statusLanjut shared.StatusLanjut, req SimpanPermintaanLabMBRequest, kodeTindakanList []string, templateMap map[string][]int) (string, error)
	DaftarPermintaanLabMB(ctx context.Context, noRawat string, statusLanjut shared.StatusLanjut) ([]PermintaanLabMB, error)
	DaftarPermintaanLabMBByRM(ctx context.Context, noRkmMedis string, statusLanjut shared.StatusLanjut, filter FilterRiwayatLab) ([]PermintaanLabMB, int, error)
	DetailPermintaanLabMB(ctx context.Context, noPermintaan string) (*DetailPermintaanLabMB, error)
	UpdatePermintaanLabMB(ctx context.Context, noPermintaan string, req SimpanPermintaanLabMBRequest, kodeTindakanList []string, templateMap map[string][]int) error
	HapusPermintaanLabMB(ctx context.Context, noPermintaan string) error
}

type repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &repository{
		db: db,
	}
}

func (r *repository) GetTemplateIDsByTindakan(ctx context.Context, listKodeTindakan []string) (map[string][]int, error) {
	result := make(map[string][]int)
	uniqueCodes := make([]string, 0, len(listKodeTindakan))
	seen := make(map[string]bool, len(listKodeTindakan))
	for _, kode := range listKodeTindakan {
		trimmed := strings.TrimSpace(kode)
		if trimmed != "" && !seen[trimmed] {
			seen[trimmed] = true
			uniqueCodes = append(uniqueCodes, trimmed)
		}
	}
	if len(uniqueCodes) == 0 {
		return result, nil
	}

	placeholders := shared.CreateInPlaceholders(len(uniqueCodes))
	args := make([]any, len(uniqueCodes))
	for i, kode := range uniqueCodes {
		args[i] = kode
	}

	query := fmt.Sprintf(`
		SELECT kd_jenis_prw, id_template
		FROM template_laboratorium
		WHERE kd_jenis_prw IN (%s)
		ORDER BY kd_jenis_prw ASC, urut ASC, id_template ASC
	`, placeholders)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var kdJenisPrw string
		var idTemplate int
		if err := rows.Scan(&kdJenisPrw, &idTemplate); err != nil {
			return nil, err
		}
		result[kdJenisPrw] = append(result[kdJenisPrw], idTemplate)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}

func pilihNilaiRujukan(jk, tglLahir, tglAcuan string, umurDaftar int, sttsUmur, ld, la, pd, pa string) string {
	isAnak := isPasienAnak(tglLahir, tglAcuan, umurDaftar, sttsUmur)
	gender := strings.ToUpper(strings.TrimSpace(jk))

	var order []string
	switch {
	case gender == "P" && isAnak:
		order = []string{pa, pd, la, ld}
	case gender == "P":
		order = []string{pd, ld}
	case isAnak:
		order = []string{la, ld}
	default:
		order = []string{ld, pd, la, pa}
	}

	for _, val := range order {
		if trimmed := strings.TrimSpace(val); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func isPasienAnak(tglLahir, tglAcuan string, umurDaftar int, sttsUmur string) bool {
	tglLahir = strings.TrimSpace(tglLahir)
	if tglLahir != "" && tglLahir != "0000-00-00" {
		if lahir, err := time.ParseInLocation("2006-01-02", tglLahir, time.Local); err == nil {
			acuan := time.Now()
			if tglAcuan = strings.TrimSpace(tglAcuan); tglAcuan != "" && tglAcuan != "0000-00-00" {
				if parsed, errAcuan := time.ParseInLocation("2006-01-02", tglAcuan, time.Local); errAcuan == nil {
					acuan = parsed
				}
			}
			usia := acuan.Year() - lahir.Year()
			if acuan.Month() < lahir.Month() || (acuan.Month() == lahir.Month() && acuan.Day() < lahir.Day()) {
				usia--
			}
			return usia < 14
		}
	}

	switch strings.ToLower(strings.TrimSpace(sttsUmur)) {
	case "hr", "bl":
		return true
	case "th":
		return umurDaftar >= 0 && umurDaftar < 14
	default:
		return false
	}
}
