package laboratorium_test

import (
	"encoding/json"
	"fmt"
	"math"
	"testing"
	"time"

	"erm-dokter/internal/laboratorium"
)

func TestFilterRiwayatLab_Sanitize(t *testing.T) {
	filter := laboratorium.FilterRiwayatLab{
		Page:  -1,
		Limit: 0,
	}
	filter.Sanitize()

	if filter.Page != 1 {
		t.Errorf("Expected Page 1, got %d", filter.Page)
	}
	if filter.Limit != 5 {
		t.Errorf("Expected Limit 5, got %d", filter.Limit)
	}

	filterHigh := laboratorium.FilterRiwayatLab{
		Page:  2,
		Limit: 200,
	}
	filterHigh.Sanitize()
	if filterHigh.Limit != 100 {
		t.Errorf("Expected Limit 100, got %d", filterHigh.Limit)
	}
}

func TestFilterRiwayatLab_Offset(t *testing.T) {
	filter := laboratorium.FilterRiwayatLab{
		Page:  3,
		Limit: 10,
	}
	if filter.Offset() != 20 {
		t.Errorf("Expected Offset 20, got %d", filter.Offset())
	}
}

func TestFilterRiwayatLab_Validate(t *testing.T) {
	tests := []struct {
		name    string
		filter  laboratorium.FilterRiwayatLab
		wantErr bool
	}{
		{
			name: "Valid without date",
			filter: laboratorium.FilterRiwayatLab{
				Page:  1,
				Limit: 10,
			},
			wantErr: false,
		},
		{
			name: "Valid with same date range",
			filter: laboratorium.FilterRiwayatLab{
				Tanggal: "2026-04-22,2026-04-22",
				Page:    1,
				Limit:   10,
			},
			wantErr: false,
		},
		{
			name: "Valid with date range",
			filter: laboratorium.FilterRiwayatLab{
				Tanggal: "2026-04-01,2026-04-30",
				Page:    1,
				Limit:   10,
			},
			wantErr: false,
		},
		{
			name: "Invalid single date without comma",
			filter: laboratorium.FilterRiwayatLab{
				Tanggal: "2026-04-22",
				Page:    1,
				Limit:   10,
			},
			wantErr: true,
		},
		{
			name: "Invalid date format",
			filter: laboratorium.FilterRiwayatLab{
				Tanggal: "invalid-date",
				Page:    1,
				Limit:   10,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errs := tt.filter.Validate()
			if (errs != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", errs, tt.wantErr)
			}
		})
	}
}

func TestSimpanPermintaanLabPKRequest_ValidationAndSanitization(t *testing.T) {
	now := time.Now()
	nowStr := now.Format("2006-01-02")
	jamNowStr := now.Format("15:04:05")

	t.Run("Valid request with full fields", func(t *testing.T) {
		req := laboratorium.SimpanPermintaanLabPKRequest{
			PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
				NoRawat:           "2026/09/03/000001",
				TanggalPermintaan: nowStr,
				JamPermintaan:     jamNowStr,
				DiagnosaKlinis:    "Febris H-3",
				InformasiTambahan: "Cek rutin",
			},
			Pemeriksaan: []laboratorium.ItemPemeriksaanLabPKRequest{
				{
					IdTindakan: "enc-tindakan-1",
					IdTemplate: []string{"enc-tmpl-1", "enc-tmpl-2"},
				},
			},
		}

		errs := req.Validate()
		if errs != nil {
			t.Fatalf("Expected valid, got errors: %v", errs)
		}
		if req.InformasiTambahan != "Cek rutin" {
			t.Errorf("Expected informasi tambahan tetap, got %s", req.InformasiTambahan)
		}
	})

	t.Run("Valid request with HH:MM format and empty informasi tambahan defaults to hyphen", func(t *testing.T) {
		jamHHMM := now.Format("15:04")
		req := laboratorium.SimpanPermintaanLabPKRequest{
			PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
				NoRawat:           "2026/09/03/000001",
				TanggalPermintaan: nowStr,
				JamPermintaan:     jamHHMM,
				DiagnosaKlinis:    "Susp TBC",
				InformasiTambahan: "",
			},
			Pemeriksaan: []laboratorium.ItemPemeriksaanLabPKRequest{
				{
					IdTindakan: "enc-tindakan-2",
				},
			},
		}

		req.Sanitize()
		errs := req.Validate()
		if errs != nil {
			t.Fatalf("Expected valid, got errors: %v", errs)
		}
		if req.JamPermintaan != jamHHMM+":00" {
			t.Errorf("Expected jam %s, got %s", jamHHMM+":00", req.JamPermintaan)
		}
		if req.InformasiTambahan != "-" {
			t.Errorf("Expected default '-', got %s", req.InformasiTambahan)
		}
	})

	t.Run("Invalid empty required fields", func(t *testing.T) {
		req := laboratorium.SimpanPermintaanLabPKRequest{
			PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
				NoRawat:           "",
				TanggalPermintaan: "",
				JamPermintaan:     "",
				DiagnosaKlinis:    "",
			},
			Pemeriksaan: []laboratorium.ItemPemeriksaanLabPKRequest{},
		}

		errs := req.Validate()
		if errs == nil {
			t.Fatal("Expected validation errors, got nil")
		}
		if _, ok := errs.Fields["no_rawat"]; !ok {
			t.Error("Expected error on no_rawat")
		}
		if _, ok := errs.Fields["tanggal_permintaan"]; !ok {
			t.Error("Expected error on tanggal_permintaan")
		}
		if _, ok := errs.Fields["jam_permintaan"]; !ok {
			t.Error("Expected error on jam_permintaan")
		}
		if _, ok := errs.Fields["diagnosa_klinis"]; !ok {
			t.Error("Expected error on diagnosa_klinis")
		}
		if _, ok := errs.Fields["pemeriksaan"]; !ok {
			t.Error("Expected error on pemeriksaan")
		}
	})

	t.Run("Invalid date and time formats", func(t *testing.T) {
		req := laboratorium.SimpanPermintaanLabPKRequest{
			PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
				TanggalPermintaan: "03-09-2026",
				JamPermintaan:     "jam-10",
				DiagnosaKlinis:    "Anemia",
			},
			Pemeriksaan: []laboratorium.ItemPemeriksaanLabPKRequest{
				{
					IdTindakan: "",
				},
			},
		}

		errs := req.Validate()
		if errs == nil {
			t.Fatal("Expected validation errors, got nil")
		}
		if _, ok := errs.Fields["tanggal_permintaan"]; !ok {
			t.Error("Expected error on format tanggal_permintaan")
		}
		if _, ok := errs.Fields["jam_permintaan"]; !ok {
			t.Error("Expected error on format jam_permintaan")
		}
		if _, ok := errs.Fields["pemeriksaan[0].id_tindakan"]; !ok {
			t.Error("Expected error on empty id_tindakan")
		}
	})

	t.Run("Invalid future time", func(t *testing.T) {
		besok := time.Now().Add(24 * time.Hour).Format("2006-01-02")
		req := laboratorium.SimpanPermintaanLabPKRequest{
			PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
				TanggalPermintaan: besok,
				JamPermintaan:     "10:00:00",
				DiagnosaKlinis:    "Anemia",
			},
			Pemeriksaan: []laboratorium.ItemPemeriksaanLabPKRequest{
				{IdTindakan: "enc-tindakan-1"},
			},
		}

		errs := req.Validate()
		if errs == nil {
			t.Fatal("Expected validation errors for future time, got nil")
		}
		if _, ok := errs.Fields["tanggal_permintaan"]; !ok {
			t.Error("Expected error on future tanggal_permintaan")
		}
	})

	t.Run("Invalid empty id_template in slice", func(t *testing.T) {
		req := laboratorium.SimpanPermintaanLabPKRequest{
			PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
				TanggalPermintaan: nowStr,
				JamPermintaan:     jamNowStr,
				DiagnosaKlinis:    "Anemia",
			},
			Pemeriksaan: []laboratorium.ItemPemeriksaanLabPKRequest{
				{
					IdTindakan: "enc-tindakan-1",
					IdTemplate: []string{""},
				},
			},
		}

		errs := req.Validate()
		if errs == nil {
			t.Fatal("Expected validation errors for empty id_template, got nil")
		}
		if _, ok := errs.Fields["pemeriksaan[0].id_template[0]"]; !ok {
			t.Error("Expected error on pemeriksaan[0].id_template[0]")
		}
	})
}

func TestSimpanPermintaanLabPARequest_Sanitize(t *testing.T) {
	req := laboratorium.SimpanPermintaanLabPARequest{
		PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
			NoRawat:           "  2026/04/22/000001  ",
			TanggalPermintaan: "  2026-04-22  ",
			JamPermintaan:     "  14:30  ",
			DiagnosaKlinis:    "  Susp. Ca Mammae  ",
			InformasiTambahan: "   ",
		},
		DataKlinisJaringanPA: laboratorium.DataKlinisJaringanPA{
			PengambilanBahan: "  2026-04-21  ",
			DiperolehDengan:  "  Biopsi  ",
			LokasiJaringan:   "  Mammae Dextra  ",
			DiawetkanDengan:  "  Formalin 10%  ",
		},
		Pemeriksaan: []laboratorium.ItemPemeriksaanLabPARequest{
			{IdTindakan: "  enc-tindakan-pa  "},
		},
	}

	req.Sanitize()

	if req.NoRawat != "2026/04/22/000001" {
		t.Errorf("Expected sanitized NoRawat '2026/04/22/000001', got '%s'", req.NoRawat)
	}
	if req.JamPermintaan != "14:30:00" {
		t.Errorf("Expected sanitized JamPermintaan '14:30:00', got '%s'", req.JamPermintaan)
	}
	if req.InformasiTambahan != "-" {
		t.Errorf("Expected sanitized InformasiTambahan '-', got '%s'", req.InformasiTambahan)
	}
	if req.DiperolehDengan != "Biopsi" {
		t.Errorf("Expected DiperolehDengan 'Biopsi', got '%s'", req.DiperolehDengan)
	}
	if req.Pemeriksaan[0].IdTindakan != "enc-tindakan-pa" {
		t.Errorf("Expected IdTindakan 'enc-tindakan-pa', got '%s'", req.Pemeriksaan[0].IdTindakan)
	}
	if req.TanggalPASebelumnya != "0000-00-00" {
		t.Errorf("Expected TanggalPASebelumnya default '0000-00-00', got '%s'", req.TanggalPASebelumnya)
	}

	reqKosongBahan := laboratorium.SimpanPermintaanLabPARequest{
		PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
			TanggalPermintaan: "2026-04-22",
		},
		DataKlinisJaringanPA: laboratorium.DataKlinisJaringanPA{
			PengambilanBahan: "   ",
		},
	}
	reqKosongBahan.Sanitize()
	if reqKosongBahan.PengambilanBahan != "2026-04-22" {
		t.Errorf("Expected PengambilanBahan default to TanggalPermintaan '2026-04-22', got '%s'", reqKosongBahan.PengambilanBahan)
	}
}

func TestSimpanPermintaanLabPARequest_Validate(t *testing.T) {
	now := time.Now()
	nowStr := now.Format("2006-01-02")
	jamNowStr := now.Format("15:04:05")

	t.Run("Valid request with all optional fields", func(t *testing.T) {
		req := laboratorium.SimpanPermintaanLabPARequest{
			PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
				NoRawat:           "2026/04/22/000001",
				TanggalPermintaan: nowStr,
				JamPermintaan:     jamNowStr,
				DiagnosaKlinis:    "Susp. Tumor Mammae",
				InformasiTambahan: "Nodul teraba kenyal",
			},
			DataKlinisJaringanPA: laboratorium.DataKlinisJaringanPA{
				PengambilanBahan:     nowStr,
				DiperolehDengan:      "Biopsi Eksisi",
				LokasiJaringan:       "Mammae Dextra",
				DiawetkanDengan:      "Formalin Buffer 10%",
				PernahDilakukanDi:    "RSUD Lain",
				TanggalPASebelumnya:  "2025-01-10",
				NomorPASebelumnya:    "PA250001",
				DiagnosaPASebelumnya: "Fibroadenoma",
			},
			Pemeriksaan: []laboratorium.ItemPemeriksaanLabPARequest{
				{IdTindakan: "enc-tindakan-1"},
			},
		}

		errs := req.Validate()
		if errs != nil {
			t.Fatalf("Expected valid request, got errors: %v", errs)
		}
	})

	t.Run("Valid request minimal without optional fields", func(t *testing.T) {
		req := laboratorium.SimpanPermintaanLabPARequest{
			PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
				NoRawat:           "2026/04/22/000001",
				TanggalPermintaan: nowStr,
				JamPermintaan:     jamNowStr,
				DiagnosaKlinis:    "Susp. Tumor Mammae",
			},
			Pemeriksaan: []laboratorium.ItemPemeriksaanLabPARequest{
				{IdTindakan: "enc-tindakan-1"},
			},
		}

		errs := req.Validate()
		if errs != nil {
			t.Fatalf("Expected valid request, got errors: %v", errs)
		}
	})

	t.Run("Invalid empty fields", func(t *testing.T) {
		req := laboratorium.SimpanPermintaanLabPARequest{}
		errs := req.Validate()
		if errs == nil {
			t.Fatal("Expected validation errors, got nil")
		}
		if _, ok := errs.Fields["no_rawat"]; !ok {
			t.Error("Expected error on empty no_rawat")
		}
		if _, ok := errs.Fields["tanggal_permintaan"]; !ok {
			t.Error("Expected error on empty tanggal_permintaan")
		}
		if _, ok := errs.Fields["jam_permintaan"]; !ok {
			t.Error("Expected error on empty jam_permintaan")
		}
		if _, ok := errs.Fields["diagnosa_klinis"]; !ok {
			t.Error("Expected error on empty diagnosa_klinis")
		}
		if _, ok := errs.Fields["pemeriksaan"]; !ok {
			t.Error("Expected error on empty pemeriksaan")
		}
	})

	t.Run("Invalid format and future dates", func(t *testing.T) {
		besok := time.Now().Add(24 * time.Hour).Format("2006-01-02")
		req := laboratorium.SimpanPermintaanLabPARequest{
			PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
				NoRawat:           "2026/04/22/000001",
				TanggalPermintaan: besok,
				JamPermintaan:     "10:00:00",
				DiagnosaKlinis:    "Tumor",
			},
			DataKlinisJaringanPA: laboratorium.DataKlinisJaringanPA{
				PengambilanBahan:    besok,
				TanggalPASebelumnya: "invalid-date",
			},
			Pemeriksaan: []laboratorium.ItemPemeriksaanLabPARequest{
				{IdTindakan: ""},
			},
		}

		errs := req.Validate()
		if errs == nil {
			t.Fatal("Expected validation errors, got nil")
		}
		if _, ok := errs.Fields["tanggal_permintaan"]; !ok {
			t.Error("Expected error on future tanggal_permintaan")
		}
		if _, ok := errs.Fields["pengambilan_bahan"]; !ok {
			t.Error("Expected error on future pengambilan_bahan")
		}
		if _, ok := errs.Fields["tanggal_pa_sebelumnya"]; !ok {
			t.Error("Expected error on invalid tanggal_pa_sebelumnya")
		}
		if _, ok := errs.Fields["pemeriksaan[0].id_tindakan"]; !ok {
			t.Error("Expected error on empty pemeriksaan[0].id_tindakan")
		}
	})

	t.Run("Invalid character length limits", func(t *testing.T) {
		req := laboratorium.SimpanPermintaanLabPARequest{
			PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
				NoRawat:           "2026/04/22/000001",
				TanggalPermintaan: nowStr,
				JamPermintaan:     jamNowStr,
				DiagnosaKlinis:    string(make([]byte, 85)),
				InformasiTambahan: string(make([]byte, 65)),
			},
			DataKlinisJaringanPA: laboratorium.DataKlinisJaringanPA{
				DiperolehDengan:   string(make([]byte, 45)),
				LokasiJaringan:    string(make([]byte, 45)),
				DiawetkanDengan:   string(make([]byte, 45)),
				PernahDilakukanDi: string(make([]byte, 105)),
				NomorPASebelumnya: string(make([]byte, 25)),
			},
			Pemeriksaan: []laboratorium.ItemPemeriksaanLabPARequest{
				{IdTindakan: "enc-1"},
			},
		}

		errs := req.Validate()
		if errs == nil {
			t.Fatal("Expected length validation errors, got nil")
		}
		if _, ok := errs.Fields["diagnosa_klinis"]; !ok {
			t.Error("Expected error on long diagnosa_klinis")
		}
		if _, ok := errs.Fields["informasi_tambahan"]; !ok {
			t.Error("Expected error on long informasi_tambahan")
		}
		if _, ok := errs.Fields["diperoleh_dengan"]; !ok {
			t.Error("Expected error on long diperoleh_dengan")
		}
		if _, ok := errs.Fields["lokasi_jaringan"]; !ok {
			t.Error("Expected error on long lokasi_jaringan")
		}
		if _, ok := errs.Fields["diawetkan_dengan"]; !ok {
			t.Error("Expected error on long diawetkan_dengan")
		}
		if _, ok := errs.Fields["pernah_dilakukan_di"]; !ok {
			t.Error("Expected error on long pernah_dilakukan_di")
		}
		if _, ok := errs.Fields["nomor_pa_sebelumnya"]; !ok {
			t.Error("Expected error on long nomor_pa_sebelumnya")
		}
	})
}

func TestSimpanPermintaanLabMBRequest_ValidationAndSanitization(t *testing.T) {
	now := time.Now().Add(-1 * time.Minute)
	nowStr := now.Format("2006-01-02")
	jamNowStr := now.Format("15:04:05")

	t.Run("Valid request with full fields", func(t *testing.T) {
		req := laboratorium.SimpanPermintaanLabMBRequest{
			PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
				NoRawat:           "2026/09/04/000001",
				TanggalPermintaan: nowStr,
				JamPermintaan:     jamNowStr,
				DiagnosaKlinis:    "Kultur Sputum",
				InformasiTambahan: "Curiga TB",
			},
			Pemeriksaan: []laboratorium.ItemPemeriksaanLabMBRequest{
				{
					IdTindakan: "enc-tindakan-mb-1",
					IdTemplate: []string{"enc-tmpl-1", "enc-tmpl-2"},
				},
			},
		}

		req.Sanitize()
		errs := req.Validate()
		if errs != nil {
			t.Fatalf("Expected nil errors, got %v", errs)
		}
		if req.InformasiTambahan != "Curiga TB" {
			t.Errorf("Expected 'Curiga TB', got %s", req.InformasiTambahan)
		}
	})

	t.Run("Valid request with HH:MM format and empty informasi_tambahan defaults to hyphen", func(t *testing.T) {
		req := laboratorium.SimpanPermintaanLabMBRequest{
			PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
				NoRawat:           "2026/09/04/000001",
				TanggalPermintaan: nowStr,
				JamPermintaan:     now.Format("15:04"),
				DiagnosaKlinis:    "Kultur Darah",
				InformasiTambahan: "   ",
			},
			Pemeriksaan: []laboratorium.ItemPemeriksaanLabMBRequest{
				{
					IdTindakan: "  enc-tindakan-mb-1  ",
				},
			},
		}

		req.Sanitize()
		errs := req.Validate()
		if errs != nil {
			t.Fatalf("Expected nil errors, got %v", errs)
		}
		if req.InformasiTambahan != "-" {
			t.Errorf("Expected '-', got %s", req.InformasiTambahan)
		}
		if len(req.JamPermintaan) != 8 {
			t.Errorf("Expected jam format with seconds (8 chars), got %s", req.JamPermintaan)
		}
		if req.Pemeriksaan[0].IdTindakan != "enc-tindakan-mb-1" {
			t.Errorf("Expected trimmed id_tindakan, got %s", req.Pemeriksaan[0].IdTindakan)
		}
	})

	t.Run("Invalid empty required fields", func(t *testing.T) {
		req := laboratorium.SimpanPermintaanLabMBRequest{}
		req.Sanitize()
		errs := req.Validate()
		if errs == nil {
			t.Fatal("Expected validation errors, got nil")
		}
		if _, ok := errs.Fields["no_rawat"]; !ok {
			t.Error("Expected error on no_rawat")
		}
		if _, ok := errs.Fields["tanggal_permintaan"]; !ok {
			t.Error("Expected error on tanggal_permintaan")
		}
		if _, ok := errs.Fields["jam_permintaan"]; !ok {
			t.Error("Expected error on jam_permintaan")
		}
		if _, ok := errs.Fields["diagnosa_klinis"]; !ok {
			t.Error("Expected error on diagnosa_klinis")
		}
		if _, ok := errs.Fields["pemeriksaan"]; !ok {
			t.Error("Expected error on pemeriksaan")
		}
	})

	t.Run("Invalid date and time formats", func(t *testing.T) {
		req := laboratorium.SimpanPermintaanLabMBRequest{
			PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
				TanggalPermintaan: "04-09-2026",
				JamPermintaan:     "jam-10",
				DiagnosaKlinis:    "Sepsis",
			},
			Pemeriksaan: []laboratorium.ItemPemeriksaanLabMBRequest{
				{
					IdTindakan: "",
				},
			},
		}

		errs := req.Validate()
		if errs == nil {
			t.Fatal("Expected validation errors, got nil")
		}
		if _, ok := errs.Fields["tanggal_permintaan"]; !ok {
			t.Error("Expected error on format tanggal_permintaan")
		}
		if _, ok := errs.Fields["jam_permintaan"]; !ok {
			t.Error("Expected error on format jam_permintaan")
		}
		if _, ok := errs.Fields["pemeriksaan[0].id_tindakan"]; !ok {
			t.Error("Expected error on empty id_tindakan")
		}
	})

	t.Run("Invalid future time", func(t *testing.T) {
		besok := time.Now().Add(24 * time.Hour).Format("2006-01-02")
		req := laboratorium.SimpanPermintaanLabMBRequest{
			PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
				TanggalPermintaan: besok,
				JamPermintaan:     "10:00:00",
				DiagnosaKlinis:    "Sepsis",
			},
			Pemeriksaan: []laboratorium.ItemPemeriksaanLabMBRequest{
				{IdTindakan: "enc-tindakan-mb-1"},
			},
		}

		errs := req.Validate()
		if errs == nil {
			t.Fatal("Expected validation errors for future time, got nil")
		}
		if _, ok := errs.Fields["tanggal_permintaan"]; !ok {
			t.Error("Expected error on future tanggal_permintaan")
		}
	})

	t.Run("Invalid empty id_template in slice", func(t *testing.T) {
		req := laboratorium.SimpanPermintaanLabMBRequest{
			PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
				TanggalPermintaan: nowStr,
				JamPermintaan:     jamNowStr,
				DiagnosaKlinis:    "Sepsis",
			},
			Pemeriksaan: []laboratorium.ItemPemeriksaanLabMBRequest{
				{
					IdTindakan: "enc-tindakan-mb-1",
					IdTemplate: []string{""},
				},
			},
		}

		errs := req.Validate()
		if errs == nil {
			t.Fatal("Expected validation errors for empty template id, got nil")
		}
		if _, ok := errs.Fields["pemeriksaan[0].id_template[0]"]; !ok {
			t.Error("Expected error on empty id_template[0]")
		}
	})
}

func TestSimpanPermintaanLab_DuplicateTindakanAndTemplate_Validate(t *testing.T) {
	past := time.Now().Add(-5 * time.Minute)
	tgl := past.Format("2006-01-02")
	jam := past.Format("15:04:05")

	t.Run("PK menolak duplikat id_tindakan dan id_template", func(t *testing.T) {
		req := laboratorium.SimpanPermintaanLabPKRequest{
			PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
				NoRawat:           "2026/09/03/000001",
				TanggalPermintaan: tgl,
				JamPermintaan:     jam,
				DiagnosaKlinis:    "Febris",
			},
			Pemeriksaan: []laboratorium.ItemPemeriksaanLabPKRequest{
				{IdTindakan: "enc-pk-1", IdTemplate: []string{"enc-t1", "enc-t1"}},
				{IdTindakan: "enc-pk-1"},
			},
		}
		errs := req.Validate()
		if errs == nil {
			t.Fatal("expected validation errors, got nil")
		}
		if errs.Fields["pemeriksaan[0].id_template[1]"] == "" {
			t.Errorf("expected duplicate template error on pemeriksaan[0].id_template[1], got %v", errs)
		}
		if errs.Fields["pemeriksaan[1].id_tindakan"] == "" {
			t.Errorf("expected duplicate tindakan error on pemeriksaan[1].id_tindakan, got %v", errs)
		}
	})

	t.Run("PA menolak duplikat id_tindakan", func(t *testing.T) {
		req := laboratorium.SimpanPermintaanLabPARequest{
			PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
				NoRawat:           "2026/09/03/000001",
				TanggalPermintaan: tgl,
				JamPermintaan:     jam,
				DiagnosaKlinis:    "Tumor",
			},
			Pemeriksaan: []laboratorium.ItemPemeriksaanLabPARequest{
				{IdTindakan: "enc-pa-1"},
				{IdTindakan: "enc-pa-1"},
			},
		}
		req.Sanitize()
		errs := req.Validate()
		if errs == nil || errs.Fields["pemeriksaan[1].id_tindakan"] == "" {
			t.Fatalf("expected duplicate tindakan error on pemeriksaan[1].id_tindakan, got %v", errs)
		}
	})

	t.Run("MB menolak duplikat id_tindakan dan id_template", func(t *testing.T) {
		req := laboratorium.SimpanPermintaanLabMBRequest{
			PermintaanLabHeaderRequest: laboratorium.PermintaanLabHeaderRequest{
				NoRawat:           "2026/09/03/000001",
				TanggalPermintaan: tgl,
				JamPermintaan:     jam,
				DiagnosaKlinis:    "Sepsis",
			},
			Pemeriksaan: []laboratorium.ItemPemeriksaanLabMBRequest{
				{IdTindakan: "enc-mb-1", IdTemplate: []string{"enc-t1", "enc-t1"}},
				{IdTindakan: "enc-mb-1"},
			},
		}
		errs := req.Validate()
		if errs == nil {
			t.Fatal("expected validation errors, got nil")
		}
		if errs.Fields["pemeriksaan[0].id_template[1]"] == "" {
			t.Errorf("expected duplicate template error on pemeriksaan[0].id_template[1], got %v", errs)
		}
		if errs.Fields["pemeriksaan[1].id_tindakan"] == "" {
			t.Errorf("expected duplicate tindakan error on pemeriksaan[1].id_tindakan, got %v", errs)
		}
	})
}

func TestLaboratorium_Batch4Models(t *testing.T) {
	t.Run("JSON non-optional fields selalu tampil meski kosong/nol kecuali detail_pa/detail_pk sesuai kategori", func(t *testing.T) {
		pk := laboratorium.DetailPermintaanLabPK{
			PermintaanLabPK: laboratorium.PermintaanLabPK{
				PermintaanLabHeader: laboratorium.PermintaanLabHeader{Id: "id-1", NoPermintaan: "PK01"},
			},
			Pemeriksaan: []laboratorium.PemeriksaanLabPKItem{
				{KodeTindakan: "L01", DetailTemplate: []laboratorium.DetailTemplateLabPKItem{}},
			},
		}
		rawPK, _ := json.Marshal(pk)
		var mPK map[string]any
		_ = json.Unmarshal(rawPK, &mPK)
		for _, k := range []string{"tanggal_sampel", "jam_sampel", "tanggal_hasil", "jam_hasil"} {
			if _, ok := mPK[k]; !ok {
				t.Errorf("PermintaanLabPK missing key %q: %s", k, string(rawPK))
			}
		}
		itemsPK := mPK["pemeriksaan"].([]any)
		if _, ok := itemsPK[0].(map[string]any)["detail_template"]; !ok {
			t.Errorf("PemeriksaanLabPKItem missing detail_template: %s", string(rawPK))
		}

		pa := laboratorium.DetailPermintaanLabPA{
			PermintaanLabPA: laboratorium.PermintaanLabPA{
				PermintaanLabHeader: laboratorium.PermintaanLabHeader{Id: "id-2", NoPermintaan: "PA01"},
			},
			Pemeriksaan: []laboratorium.PemeriksaanLabPAItem{
				{KodeTindakan: "PA01", Biaya: 0},
			},
		}
		rawPA, _ := json.Marshal(pa)
		var mPA map[string]any
		_ = json.Unmarshal(rawPA, &mPA)
		for _, k := range []string{"pengambilan_bahan", "diperoleh_dengan", "lokasi_jaringan", "diawetkan_dengan", "pernah_dilakukan_di", "tanggal_pa_sebelumnya", "nomor_pa_sebelumnya", "diagnosa_pa_sebelumnya"} {
			if _, ok := mPA[k]; !ok {
				t.Errorf("PermintaanLabPA missing key %q: %s", k, string(rawPA))
			}
		}
		itemsPA := mPA["pemeriksaan"].([]any)
		if _, ok := itemsPA[0].(map[string]any)["biaya"]; !ok {
			t.Errorf("PemeriksaanLabPAItem missing biaya=0: %s", string(rawPA))
		}

		mb := laboratorium.DetailPermintaanLabMB{
			Pemeriksaan: []laboratorium.PemeriksaanLabMBItem{
				{KodeTindakan: "MB01", DetailTemplate: []laboratorium.DetailTemplateLabMBItem{}},
			},
		}
		rawMB, _ := json.Marshal(mb)
		var mMB map[string]any
		_ = json.Unmarshal(rawMB, &mMB)
		itemsMB := mMB["pemeriksaan"].([]any)
		if _, ok := itemsMB[0].(map[string]any)["detail_template"]; !ok {
			t.Errorf("PemeriksaanLabMBItem missing detail_template: %s", string(rawMB))
		}

		hasilPK := laboratorium.HasilLaboratorium{
			Kategori: "PK",
			DetailPK: []laboratorium.ItemHasilLabPK{{IdTemplate: "", NamaPemeriksaan: "Hb"}},
		}
		rawHasil, _ := json.Marshal(hasilPK)
		var mHasil map[string]any
		_ = json.Unmarshal(rawHasil, &mHasil)
		if _, ok := mHasil["detail_pa"]; ok {
			t.Errorf("HasilLaboratorium PK should omit detail_pa: %s", string(rawHasil))
		}
		detPK := mHasil["detail_pk"].([]any)[0].(map[string]any)
		if _, ok := detPK["id_template"]; !ok {
			t.Errorf("ItemHasilLabPK missing id_template: %s", string(rawHasil))
		}
	})

	t.Run("FilterRiwayatLab.Offset aman dari integer overflow", func(t *testing.T) {
		if got := (laboratorium.FilterRiwayatLab{Page: 0, Limit: 10}).Offset(); got != 0 {
			t.Errorf("expected 0, got %d", got)
		}
		if got := (laboratorium.FilterRiwayatLab{Page: math.MaxInt, Limit: 100}).Offset(); got != math.MaxInt {
			t.Errorf("expected math.MaxInt, got %d", got)
		}
	})

	t.Run("DataKlinisJaringanPA menerima tanggal hari ini dan menolak besok menggunakan zona lokal", func(t *testing.T) {
		today := time.Now().Format("2006-01-02")
		tomorrow := time.Now().AddDate(0, 0, 1).Format("2006-01-02")

		errsToday := make(map[string]string)
		laboratorium.DataKlinisJaringanPA{PengambilanBahan: today, TanggalPASebelumnya: today}.Validate(errsToday)
		if len(errsToday) != 0 {
			t.Fatalf("expected today to be valid, got %+v", errsToday)
		}

		errsTomorrow := make(map[string]string)
		laboratorium.DataKlinisJaringanPA{PengambilanBahan: tomorrow, TanggalPASebelumnya: tomorrow}.Validate(errsTomorrow)
		if errsTomorrow["pengambilan_bahan"] == "" || errsTomorrow["tanggal_pa_sebelumnya"] == "" {
			t.Fatalf("expected tomorrow errors on both PA date fields, got %+v", errsTomorrow)
		}
	})
}

func TestSimpanPermintaanLab_ItemAndTemplateLimits(t *testing.T) {
	past := time.Now().Add(-5 * time.Minute)
	hdr := laboratorium.PermintaanLabHeaderRequest{
		NoRawat:           "2026/09/03/000001",
		TanggalPermintaan: past.Format("2006-01-02"),
		JamPermintaan:     past.Format("15:04:05"),
		DiagnosaKlinis:    "Febris",
	}

	t.Run("PK: menolak >200 pemeriksaan, >200 template per item, dan >200 total template lintas item; menerima batas tepat 200", func(t *testing.T) {
		items200 := make([]laboratorium.ItemPemeriksaanLabPKRequest, laboratorium.MaxPemeriksaanLabPerRequest)
		for i := range items200 {
			items200[i] = laboratorium.ItemPemeriksaanLabPKRequest{IdTindakan: fmt.Sprintf("enc-pk-%d", i)}
		}
		if errs := (laboratorium.SimpanPermintaanLabPKRequest{
			PermintaanLabHeaderRequest: hdr,
			Pemeriksaan:                items200,
		}).Validate(); errs != nil {
			t.Fatalf("expected 200 PK items to pass, got %+v", errs)
		}

		items201 := append(items200, laboratorium.ItemPemeriksaanLabPKRequest{IdTindakan: "enc-pk-201"})
		if errs := (laboratorium.SimpanPermintaanLabPKRequest{
			PermintaanLabHeaderRequest: hdr,
			Pemeriksaan:                items201,
		}).Validate(); errs == nil || errs.Fields["pemeriksaan"] == "" {
			t.Fatalf("expected error on pemeriksaan for 201 PK items, got %+v", errs)
		}

		tmpl201 := make([]string, laboratorium.MaxTemplateLabPerItem+1)
		for i := range tmpl201 {
			tmpl201[i] = fmt.Sprintf("enc-t-%d", i)
		}
		if errs := (laboratorium.SimpanPermintaanLabPKRequest{
			PermintaanLabHeaderRequest: hdr,
			Pemeriksaan:                []laboratorium.ItemPemeriksaanLabPKRequest{{IdTindakan: "enc-pk-1", IdTemplate: tmpl201}},
		}).Validate(); errs == nil || errs.Fields["pemeriksaan[0].id_template"] == "" {
			t.Fatalf("expected error on pemeriksaan[0].id_template for 201 templates, got %+v", errs)
		}

		tmpl101a := make([]string, 101)
		tmpl101b := make([]string, 101)
		for i := 0; i < 101; i++ {
			tmpl101a[i] = fmt.Sprintf("enc-ta-%d", i)
			tmpl101b[i] = fmt.Sprintf("enc-tb-%d", i)
		}
		if errs := (laboratorium.SimpanPermintaanLabPKRequest{
			PermintaanLabHeaderRequest: hdr,
			Pemeriksaan: []laboratorium.ItemPemeriksaanLabPKRequest{
				{IdTindakan: "enc-pk-1", IdTemplate: tmpl101a},
				{IdTindakan: "enc-pk-2", IdTemplate: tmpl101b},
			},
		}).Validate(); errs == nil || errs.Fields["pemeriksaan"] == "" {
			t.Fatalf("expected error on pemeriksaan when total PK templates=202, got %+v", errs)
		}
	})

	t.Run("PA: menolak >200 pemeriksaan dan menerima tepat 200", func(t *testing.T) {
		items200 := make([]laboratorium.ItemPemeriksaanLabPARequest, laboratorium.MaxPemeriksaanLabPerRequest)
		for i := range items200 {
			items200[i] = laboratorium.ItemPemeriksaanLabPARequest{IdTindakan: fmt.Sprintf("enc-pa-%d", i)}
		}
		reqOK := laboratorium.SimpanPermintaanLabPARequest{
			PermintaanLabHeaderRequest: hdr,
			Pemeriksaan:                items200,
		}
		reqOK.Sanitize()
		if errs := reqOK.Validate(); errs != nil {
			t.Fatalf("expected 200 PA items to pass, got %+v", errs)
		}

		reqOver := reqOK
		reqOver.Pemeriksaan = append(items200, laboratorium.ItemPemeriksaanLabPARequest{IdTindakan: "enc-pa-201"})
		if errs := reqOver.Validate(); errs == nil || errs.Fields["pemeriksaan"] == "" {
			t.Fatalf("expected error on pemeriksaan for 201 PA items, got %+v", errs)
		}
	})

	t.Run("MB: menolak >200 pemeriksaan, >200 template per item, dan >200 total template lintas item; menerima batas tepat 200", func(t *testing.T) {
		items200 := make([]laboratorium.ItemPemeriksaanLabMBRequest, laboratorium.MaxPemeriksaanLabPerRequest)
		for i := range items200 {
			items200[i] = laboratorium.ItemPemeriksaanLabMBRequest{IdTindakan: fmt.Sprintf("enc-mb-%d", i)}
		}
		if errs := (laboratorium.SimpanPermintaanLabMBRequest{
			PermintaanLabHeaderRequest: hdr,
			Pemeriksaan:                items200,
		}).Validate(); errs != nil {
			t.Fatalf("expected 200 MB items to pass, got %+v", errs)
		}

		items201 := append(items200, laboratorium.ItemPemeriksaanLabMBRequest{IdTindakan: "enc-mb-201"})
		if errs := (laboratorium.SimpanPermintaanLabMBRequest{
			PermintaanLabHeaderRequest: hdr,
			Pemeriksaan:                items201,
		}).Validate(); errs == nil || errs.Fields["pemeriksaan"] == "" {
			t.Fatalf("expected error on pemeriksaan for 201 MB items, got %+v", errs)
		}

		tmpl201 := make([]string, laboratorium.MaxTemplateLabPerItem+1)
		for i := range tmpl201 {
			tmpl201[i] = fmt.Sprintf("enc-t-%d", i)
		}
		if errs := (laboratorium.SimpanPermintaanLabMBRequest{
			PermintaanLabHeaderRequest: hdr,
			Pemeriksaan:                []laboratorium.ItemPemeriksaanLabMBRequest{{IdTindakan: "enc-mb-1", IdTemplate: tmpl201}},
		}).Validate(); errs == nil || errs.Fields["pemeriksaan[0].id_template"] == "" {
			t.Fatalf("expected error on pemeriksaan[0].id_template for 201 MB templates, got %+v", errs)
		}

		tmpl101a := make([]string, 101)
		tmpl101b := make([]string, 101)
		for i := 0; i < 101; i++ {
			tmpl101a[i] = fmt.Sprintf("enc-ta-%d", i)
			tmpl101b[i] = fmt.Sprintf("enc-tb-%d", i)
		}
		if errs := (laboratorium.SimpanPermintaanLabMBRequest{
			PermintaanLabHeaderRequest: hdr,
			Pemeriksaan: []laboratorium.ItemPemeriksaanLabMBRequest{
				{IdTindakan: "enc-mb-1", IdTemplate: tmpl101a},
				{IdTindakan: "enc-mb-2", IdTemplate: tmpl101b},
			},
		}).Validate(); errs == nil || errs.Fields["pemeriksaan"] == "" {
			t.Fatalf("expected error on pemeriksaan when total MB templates=202, got %+v", errs)
		}
	})
}
