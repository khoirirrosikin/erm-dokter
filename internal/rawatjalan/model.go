package rawatjalan

import (
	"math"
	"strings"
	"time"
	"unicode/utf8"

	"erm-dokter/internal/shared"
	"erm-dokter/internal/shared/apperror"
	"erm-dokter/internal/shared/formatter"
)

type KunjunganRawatJalan struct {
	Id                      string              `json:"id"`
	IdPasien                string              `json:"id_pasien"`
	NoRawat                 string              `json:"no_rawat"`
	NoRegistrasi            string              `json:"no_registrasi"`
	TanggalRegistrasi       string              `json:"tanggal_registrasi"`
	JamRegistrasi           string              `json:"jam_registrasi"`
	NoRekamMedis            string              `json:"no_rekam_medis"`
	NamaPasien              string              `json:"nama_pasien"`
	JenisKelamin            string              `json:"jenis_kelamin"`
	TanggalLahir            string              `json:"tanggal_lahir"`
	Umur                    string              `json:"umur"`
	Alamat                  string              `json:"alamat"`
	KodePoliAsal            string              `json:"kode_poli_asal"`
	NamaPoliAsal            string              `json:"nama_poli_asal"`
	KodeDokterAsal          string              `json:"kode_dokter_asal"`
	NamaDokterAsal          string              `json:"nama_dokter_asal"`
	KodePoliRujukan         string              `json:"kode_poli_rujukan,omitempty"`
	NamaPoliRujukan         string              `json:"nama_poli_rujukan,omitempty"`
	KodeDokterRujukan       string              `json:"kode_dokter_rujukan,omitempty"`
	NamaDokterRujukan       string              `json:"nama_dokter_rujukan,omitempty"`
	KodePenjamin            string              `json:"kode_penjamin"`
	NamaPenjamin            string              `json:"nama_penjamin"`
	StatusPemeriksaan       StatusPemeriksaan   `json:"status_pemeriksaan"`
	StatusLanjut            shared.StatusLanjut `json:"status_lanjut"`
	StatusBayar             StatusBayar         `json:"status_bayar"`
	JenisAntrean            JenisAntrean        `json:"jenis_antrean"`
	GolonganDarah           string              `json:"golongan_darah"`
	Agama                   string              `json:"agama"`
	NoTelepon               string              `json:"no_telepon"`
	NoPeserta               string              `json:"no_peserta"`
	NoKTP                   string              `json:"no_ktp"`
	PenanggungJawab         string              `json:"penanggung_jawab"`
	HubunganPenanggungJawab string              `json:"hubungan_penanggung_jawab"`
	AlamatPenanggungJawab   string              `json:"alamat_penanggung_jawab"`
}

func (k *KunjunganRawatJalan) FormatJenisKelamin() string {
	return formatter.FormatJenisKelamin(k.JenisKelamin)
}

func (k *KunjunganRawatJalan) FormatUmur() string {
	return formatter.FormatUmur(k.TanggalLahir)
}

func (k *KunjunganRawatJalan) FormatNoRekamMedis() string {
	return formatter.FormatNoRekamMedis(k.NoRekamMedis)
}

type InfoRegistrasiPasien struct {
	TanggalRegistrasi string
	JamRegistrasi     string
	KodePenjamin      string
	StatusBayar       string
	KodeDokter        string
	StatusPemeriksaan string
	StatusLanjut      string
}

type InfoPanggilAntrean struct {
	TanggalRegistrasi string
	JamRegistrasi     string
	StatusPemeriksaan string
	KodeDokterAsal    string
	KodePoliAsal      string
	KodeDokterRujukan string
	KodePoliRujukan   string
}

type InfoUpdateStatusKunjungan struct {
	TanggalRegistrasi string
	JamRegistrasi     string
	StatusPemeriksaan string
	StatusLanjut      string
	KodePenjamin      string
	StatusBayar       string
	KodeDokterAsal    string
	IsDokterRujukan   bool
	HasKamarInap      bool
}

type RingkasanTransaksiKunjungan struct {
	HasRujukanInternal bool
	HasResep           bool
	HasRadiologi       bool
	HasLab             bool
}

type OpsiReferensi struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

type FilterAntreanDokter struct {
	Tanggal           string              `json:"tanggal,omitempty"`
	Penjamin          string              `json:"penjamin,omitempty"`
	StatusPemeriksaan StatusPemeriksaan   `json:"status_pemeriksaan,omitempty"`
	StatusBayar       StatusBayar         `json:"status_bayar,omitempty"`
	JenisAntrean      JenisAntrean        `json:"jenis_antrean,omitempty"`
	StatusLanjut      shared.StatusLanjut `json:"status_lanjut,omitempty"`
	Keyword           string              `json:"keyword,omitempty"`
	OrderBy           string              `json:"order_by,omitempty"`
	SortOrder         string              `json:"sort_order,omitempty"`
	Page              int                 `json:"page,omitempty"`
	Limit             int                 `json:"limit,omitempty"`
}

const (
	MaxPageAntrean   = 500
	MaxLimitAntrean  = 1000
	MaxOffsetAntrean = 10000
)

func (f *FilterAntreanDokter) Sanitize() {
	f.Tanggal = strings.TrimSpace(f.Tanggal)
	f.Penjamin = strings.TrimSpace(f.Penjamin)
	f.StatusPemeriksaan = StatusPemeriksaan(strings.TrimSpace(string(f.StatusPemeriksaan)))
	f.StatusBayar = StatusBayar(strings.TrimSpace(string(f.StatusBayar)))
	f.JenisAntrean = JenisAntrean(strings.TrimSpace(string(f.JenisAntrean)))
	f.StatusLanjut = shared.StatusLanjut(strings.TrimSpace(string(f.StatusLanjut)))
	f.Keyword = strings.TrimSpace(f.Keyword)
	f.OrderBy = strings.TrimSpace(f.OrderBy)
	f.SortOrder = strings.TrimSpace(f.SortOrder)

	if f.Limit <= 0 {
		f.Limit = 20
	} else if f.Limit > MaxLimitAntrean {
		f.Limit = MaxLimitAntrean
	}
	if f.Page <= 0 {
		f.Page = 1
	} else if f.Page > MaxPageAntrean {
		f.Page = MaxPageAntrean
	}
	maxPageByOffset := MaxOffsetAntrean/f.Limit + 1
	if f.Page > maxPageByOffset {
		f.Page = maxPageByOffset
	}
	if f.OrderBy == "" {
		f.OrderBy = "waktu_registrasi"
	}
	if f.SortOrder == "" {
		f.SortOrder = "ASC"
	} else {
		f.SortOrder = strings.ToUpper(f.SortOrder)
	}
	if f.Tanggal == "" {
		today := time.Now().Format("2006-01-02")
		f.Tanggal = today + "," + today
	}
}

func (f FilterAntreanDokter) Offset() int {
	if f.Page <= 1 || f.Limit <= 0 {
		return 0
	}
	p := f.Page - 1
	if p > math.MaxInt/f.Limit {
		return math.MaxInt
	}
	return p * f.Limit
}

func (f FilterAntreanDokter) Validate() *apperror.ValidationError {
	errs := make(map[string]string)
	if !shared.SortOrder(f.SortOrder).IsValid() {
		errs["sort_order"] = "Jenis pengurutan tidak valid"
	}
	if !OrderBy(f.OrderBy).IsValid() {
		errs["order_by"] = "Jenis pengurutan tidak valid"
	}
	if f.JenisAntrean != "" && !JenisAntrean(f.JenisAntrean).IsValid() {
		errs["jenis_antrean"] = "Jenis antrean tidak valid"
	}
	if f.StatusPemeriksaan != "" && !StatusPemeriksaan(f.StatusPemeriksaan).IsValid() {
		errs["status_pemeriksaan"] = "Status pemeriksaan tidak valid"
	}
	if f.StatusBayar != "" && !StatusBayar(f.StatusBayar).IsValid() {
		errs["status_bayar"] = "Status bayar tidak valid"
	}
	if f.StatusLanjut != "" && !shared.StatusLanjut(f.StatusLanjut).IsValid() {
		errs["status_lanjut"] = "Status lanjut tidak valid"
	}
	if f.Tanggal != "" {
		shared.ValidasiRentangTanggal(f.Tanggal, errs)
	}
	keyword := strings.TrimSpace(f.Keyword)
	if keywordLen := utf8.RuneCountInString(keyword); keywordLen > 0 && keywordLen < 3 {
		errs["keyword"] = "Kata kunci pencarian minimal 3 karakter"
	}
	if len(errs) > 0 {
		return apperror.NewValidationError(errs)
	}
	return nil
}

type PanggilAntreanRequest struct {
	KodePoli string `json:"kd_poli,omitempty"`
}

type HasilPanggilAntrean struct {
	NoRawat  string `json:"no_rawat"`
	KodePoli string `json:"kd_poli"`
}

type UpdateStatusPasienRequest struct {
	StatusPemeriksaan StatusPemeriksaan `json:"status_pemeriksaan"`
}

func (u *UpdateStatusPasienRequest) Sanitize() {
	u.StatusPemeriksaan = StatusPemeriksaan(strings.TrimSpace(string(u.StatusPemeriksaan)))
}

func (u UpdateStatusPasienRequest) Validate() *apperror.ValidationError {
	errs := make(map[string]string)
	if u.StatusPemeriksaan == "" {
		errs["status_pemeriksaan"] = "Status pemeriksaan wajib diisi"
	} else if !u.StatusPemeriksaan.IsValid() {
		errs["status_pemeriksaan"] = "Status pemeriksaan tidak valid"
	}
	if len(errs) > 0 {
		return apperror.NewValidationError(errs)
	}
	return nil
}

type HasilUpdateStatusPasien struct {
	Id                string            `json:"id"`
	NoRawat           string            `json:"no_rawat"`
	StatusPemeriksaan StatusPemeriksaan `json:"status_pemeriksaan"`
}
