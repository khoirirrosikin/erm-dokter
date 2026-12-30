package rawatjalan_test

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
	"time"

	"erm-dokter/internal/rawatjalan"
)

func TestFilterAntreanDokter_Validation(t *testing.T) {
	t.Run("Valid filter", func(t *testing.T) {
		f := rawatjalan.FilterAntreanDokter{
			Tanggal: "2026-09-03,2026-09-03",
			Page:    1,
			Limit:   20,
		}
		f.Sanitize()
		if errs := f.Validate(); errs != nil {
			t.Errorf("Expected valid filter, got: %+v", errs)
		}
	})

	t.Run("Sanitize defaults", func(t *testing.T) {
		var f rawatjalan.FilterAntreanDokter
		f.Sanitize()
		if f.Page != 1 {
			t.Errorf("Expected Page=1, got %d", f.Page)
		}
		if f.Limit != 20 {
			t.Errorf("Expected Limit=20, got %d", f.Limit)
		}
		if f.OrderBy != "waktu_registrasi" {
			t.Errorf("Expected OrderBy=waktu_registrasi, got %s", f.OrderBy)
		}
		if f.SortOrder != "ASC" {
			t.Errorf("Expected SortOrder=ASC, got %s", f.SortOrder)
		}
		if f.Tanggal == "" {
			t.Error("Expected non-empty default Tanggal")
		}
	})

	t.Run("Sanitize caps Page to MaxPageAntrean", func(t *testing.T) {
		f := rawatjalan.FilterAntreanDokter{
			Page:  999999,
			Limit: 20,
		}
		f.Sanitize()
		if f.Page != rawatjalan.MaxPageAntrean {
			t.Errorf("Expected Page capped to %d, got %d", rawatjalan.MaxPageAntrean, f.Page)
		}
	})

	t.Run("Sanitize allows limit up to 1000, trims fields, caps page by safe offset", func(t *testing.T) {
		f := rawatjalan.FilterAntreanDokter{
			Tanggal:           "  2026-09-03,2026-09-03  ",
			Penjamin:          "  BPJ  ",
			StatusPemeriksaan: "  Belum  ",
			StatusBayar:       "  Sudah Bayar  ",
			JenisAntrean:      "  Rujukan  ",
			StatusLanjut:      "  Ralan  ",
			Keyword:           "  Budi  ",
			OrderBy:           "  status_bayar  ",
			SortOrder:         "  desc  ",
			Page:              500,
			Limit:             1500,
		}
		f.Sanitize()
		if f.Limit != 1000 {
			t.Errorf("Expected Limit capped to 1000, got %d", f.Limit)
		}
		if f.Offset() > rawatjalan.MaxOffsetAntrean {
			t.Errorf("Expected Offset <= %d, got %d", rawatjalan.MaxOffsetAntrean, f.Offset())
		}
		if f.Tanggal != "2026-09-03,2026-09-03" || f.Penjamin != "BPJ" || f.StatusPemeriksaan != rawatjalan.StatusBelum ||
			f.StatusBayar != rawatjalan.StatusBayarSudah || f.JenisAntrean != rawatjalan.JenisAntreanRujukan ||
			f.StatusLanjut != "Ralan" || f.Keyword != "Budi" || f.OrderBy != "status_bayar" || f.SortOrder != "DESC" {
			t.Errorf("Expected all fields trimmed, got: %+v", f)
		}
		if errs := f.Validate(); errs != nil {
			t.Errorf("Expected valid sanitized filter, got: %+v", errs)
		}
	})

	t.Run("Invalid StatusBayar and multibyte UTF-8 keyword length", func(t *testing.T) {
		f := rawatjalan.FilterAntreanDokter{
			StatusBayar: "Gratis",
			Keyword:     "äö", // 4 bytes, only 2 runes
		}
		f.Sanitize()
		errs := f.Validate()
		if errs == nil {
			t.Fatal("Expected validation error")
		}
		if _, exists := errs.Fields["status_bayar"]; !exists {
			t.Error("Expected status_bayar error")
		}
		if _, exists := errs.Fields["keyword"]; !exists {
			t.Error("Expected keyword error for 2-rune multibyte string")
		}

		fValid := rawatjalan.FilterAntreanDokter{
			StatusBayar: rawatjalan.StatusBayarBelum,
			Keyword:     "äöü", // 3 runes
		}
		fValid.Sanitize()
		if errs := fValid.Validate(); errs != nil {
			t.Errorf("Expected valid 3-rune keyword and status_bayar, got: %+v", errs)
		}
	})

	t.Run("Offset prevents int64 overflow", func(t *testing.T) {
		f := rawatjalan.FilterAntreanDokter{
			Page:  math.MaxInt,
			Limit: 1000,
		}
		if got := f.Offset(); got != math.MaxInt {
			t.Errorf("Expected math.MaxInt on overflow, got %d", got)
		}
		fZero := rawatjalan.FilterAntreanDokter{Page: 0, Limit: 20}
		if got := fZero.Offset(); got != 0 {
			t.Errorf("Expected 0 for Page<=0, got %d", got)
		}
	})

	t.Run("Invalid OrderBy and SortOrder", func(t *testing.T) {
		f := rawatjalan.FilterAntreanDokter{
			OrderBy:   "malicious",
			SortOrder: "HACK",
		}
		errs := f.Validate()
		if errs == nil {
			t.Fatal("Expected validation error")
		}
		if _, exists := errs.Fields["order_by"]; !exists {
			t.Error("Expected order_by error")
		}
		if _, exists := errs.Fields["sort_order"]; !exists {
			t.Error("Expected sort_order error")
		}
	})
}

func TestKunjunganRawatJalan_Formatters(t *testing.T) {
	birthDate := time.Now().AddDate(-40, -1, -5).Format("2006-01-02")
	k := rawatjalan.KunjunganRawatJalan{
		NoRawat:      "2026/09/03/000001",
		NoRekamMedis: "00998877",
		TanggalLahir: birthDate,
		JenisKelamin: "L",
	}

	if k.FormatNoRekamMedis() != "998877" {
		t.Errorf("Expected 998877, got %s", k.FormatNoRekamMedis())
	}

	if k.FormatJenisKelamin() != "Laki-Laki" {
		t.Errorf("Expected Laki-Laki, got %s", k.FormatJenisKelamin())
	}

	if k.FormatUmur() == "" {
		t.Error("Expected non-empty format umur")
	}
}

func TestUpdateStatusPasienRequest_Validation(t *testing.T) {
	t.Run("Valid status", func(t *testing.T) {
		req := rawatjalan.UpdateStatusPasienRequest{
			StatusPemeriksaan: rawatjalan.StatusSudah,
		}
		req.Sanitize()
		if errs := req.Validate(); errs != nil {
			t.Errorf("Expected valid request, got: %+v", errs)
		}
	})

	t.Run("Sanitize trims spaces", func(t *testing.T) {
		req := rawatjalan.UpdateStatusPasienRequest{
			StatusPemeriksaan: "  Sudah  ",
		}
		req.Sanitize()
		if req.StatusPemeriksaan != rawatjalan.StatusSudah {
			t.Errorf("Expected %s, got %s", rawatjalan.StatusSudah, req.StatusPemeriksaan)
		}
		if errs := req.Validate(); errs != nil {
			t.Errorf("Expected valid request, got: %+v", errs)
		}
	})

	t.Run("Empty status", func(t *testing.T) {
		req := rawatjalan.UpdateStatusPasienRequest{}
		req.Sanitize()
		errs := req.Validate()
		if errs == nil {
			t.Fatal("Expected error for empty status")
		}
		if _, exists := errs.Fields["status_pemeriksaan"]; !exists {
			t.Error("Expected status_pemeriksaan error key")
		}
	})

	t.Run("Invalid status value", func(t *testing.T) {
		req := rawatjalan.UpdateStatusPasienRequest{
			StatusPemeriksaan: "StatusNgawur",
		}
		req.Sanitize()
		errs := req.Validate()
		if errs == nil {
			t.Fatal("Expected error for invalid status")
		}
		if _, exists := errs.Fields["status_pemeriksaan"]; !exists {
			t.Error("Expected status_pemeriksaan error key")
		}
	})
}

func TestHasilUpdateStatusPasien_JSONIncludesEmptyNoRawat(t *testing.T) {
	h := rawatjalan.HasilUpdateStatusPasien{
		Id:                "enc-id",
		NoRawat:           "",
		StatusPemeriksaan: rawatjalan.StatusSudah,
	}
	b, err := json.Marshal(h)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}
	if !strings.Contains(string(b), `"no_rawat":""`) {
		t.Errorf("expected no_rawat field without omitempty, got %s", string(b))
	}
}
