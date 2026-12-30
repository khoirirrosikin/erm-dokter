package pemeriksaan_test

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
	"time"

	"erm-dokter/internal/pemeriksaan"
)

func TestPemeriksaan_CompositeKey(t *testing.T) {
	id := pemeriksaan.IdPemeriksaan{
		NoRawat:            "2026/09/03/000001",
		TanggalPemeriksaan: "2026-09-03",
		JamPemeriksaan:     "10:00:00",
	}

	key := id.CompositeKey()
	if key != "2026/09/03/000001~2026-09-03~10:00:00" {
		t.Errorf("Unexpected composite key: %s", key)
	}

	parsed, err := pemeriksaan.ParseIdPemeriksaan(key)
	if err != nil {
		t.Fatalf("Failed to parse composite key: %v", err)
	}
	if parsed.NoRawat != id.NoRawat || parsed.TanggalPemeriksaan != id.TanggalPemeriksaan || parsed.JamPemeriksaan != id.JamPemeriksaan {
		t.Errorf("Parsed mismatch: %+v", parsed)
	}

	invalidKeys := []string{"invalid~format", "~~", "2026/01/01~~", "~~10:00:00", ""}
	for _, k := range invalidKeys {
		if _, err := pemeriksaan.ParseIdPemeriksaan(k); err == nil {
			t.Errorf("Expected error for invalid composite key %q", k)
		}
	}
}

func TestSimpanPemeriksaanRequest_ValidationAndSanitization(t *testing.T) {
	now := time.Now()
	nowDate := now.Format("2006-01-02")
	nowTime := now.Format("15:04:05")

	t.Run("Valid Request", func(t *testing.T) {
		req := pemeriksaan.SimpanPemeriksaanRequest{
			NoRawat: "2026/09/03/000001",
			DataPemeriksaan: pemeriksaan.DataPemeriksaan{
				TanggalPemeriksaan:  nowDate,
				JamPemeriksaan:      nowTime,
				SuhuTubuh:           "36.5",
				Tensi:               "120/80",
				Nadi:                "80",
				Respirasi:           "20",
				TinggiBadan:         "170",
				BeratBadan:          "65",
				SpO2:                "98",
				Gcs:                 "E4V5M6",
				Kesadaran:           pemeriksaan.KesadaranComposMentis,
				Keluhan:             "Demam sejak 2 hari",
				Pemeriksaan:         "Kepala dbn",
				Penilaian:           "Febris",
				Instruksi:           "Paracetamol 3x500mg",
				RencanaTindakLanjut: "Kontrol 3 hari",
				Evaluasi:            "Membaik",
			},
		}
		req.Sanitize()
		if errs := req.Validate(); errs != nil {
			t.Errorf("Expected valid request, got errs: %+v", errs)
		}
	})

	t.Run("Invalid Future Date Time", func(t *testing.T) {
		future := time.Now().Add(24 * time.Hour)
		req := pemeriksaan.SimpanPemeriksaanRequest{
			NoRawat: "2026/09/03/000001",
			DataPemeriksaan: pemeriksaan.DataPemeriksaan{
				TanggalPemeriksaan: future.Format("2006-01-02"),
				JamPemeriksaan:     future.Format("15:04:05"),
				Kesadaran:          pemeriksaan.KesadaranComposMentis,
				Keluhan:            "Keluhan",
				Pemeriksaan:        "Pemeriksaan",
				Penilaian:          "Penilaian",
				Instruksi:          "Instruksi",
			},
		}
		req.Sanitize()
		errs := req.Validate()
		if errs == nil {
			t.Fatal("Expected validation error for future time")
		}
	})

	t.Run("Invalid Empty Required Fields", func(t *testing.T) {
		req := pemeriksaan.SimpanPemeriksaanRequest{}
		req.Sanitize()
		errs := req.Validate()
		if errs == nil {
			t.Fatal("Expected validation errors for empty fields")
		}
	})

	t.Run("Sanitize HH:mm Format to HH:mm:ss", func(t *testing.T) {
		req := pemeriksaan.SimpanPemeriksaanRequest{
			NoRawat: "2026/09/03/000001",
			DataPemeriksaan: pemeriksaan.DataPemeriksaan{
				TanggalPemeriksaan:  "2026-09-03",
				JamPemeriksaan:      "08:30",
				Kesadaran:           pemeriksaan.KesadaranComposMentis,
				Keluhan:             "Keluhan",
				Pemeriksaan:         "Pemeriksaan",
				Penilaian:           "Penilaian",
				Instruksi:           "Instruksi",
				RencanaTindakLanjut: "RTL",
				Evaluasi:            "Evaluasi",
			},
		}
		req.Sanitize()
		if req.JamPemeriksaan != "08:30:00" {
			t.Errorf("Expected sanitized JamPemeriksaan '08:30:00', got '%s'", req.JamPemeriksaan)
		}
		if errs := req.Validate(); errs != nil {
			t.Errorf("Expected valid request after sanitization, got errs: %+v", errs)
		}
	})
}

func TestUpdatePemeriksaanRequest_Bug35_OmitsWaktuAndClockSkew(t *testing.T) {
	reqUpdate := pemeriksaan.UpdatePemeriksaanRequest{
		DataPemeriksaan: pemeriksaan.DataPemeriksaan{
			Kesadaran:           pemeriksaan.KesadaranComposMentis,
			Keluhan:             "Keluhan",
			Pemeriksaan:         "Pemeriksaan",
			Penilaian:           "Penilaian",
			RencanaTindakLanjut: "RTL",
			Instruksi:           "Instruksi",
			Evaluasi:            "Evaluasi",
		},
	}
	reqUpdate.Sanitize()
	if reqUpdate.TanggalPemeriksaan != "" || reqUpdate.JamPemeriksaan != "" {
		t.Fatalf("expected empty tanggal/jam on UpdatePemeriksaanRequest.Sanitize(), got %q %q", reqUpdate.TanggalPemeriksaan, reqUpdate.JamPemeriksaan)
	}
	if errs := reqUpdate.Validate(); errs != nil {
		t.Fatalf("expected nil validation errors when tanggal/jam omitted on UpdatePemeriksaanRequest, got %+v", errs)
	}

	skewOK := time.Now().Add(3 * time.Minute)
	reqPost := pemeriksaan.SimpanPemeriksaanRequest{
		NoRawat: "2026/09/03/000001",
		DataPemeriksaan: pemeriksaan.DataPemeriksaan{
			TanggalPemeriksaan:  skewOK.Format("2006-01-02"),
			JamPemeriksaan:      skewOK.Format("15:04:05"),
			Kesadaran:           pemeriksaan.KesadaranComposMentis,
			Keluhan:             "Keluhan",
			Pemeriksaan:         "Pemeriksaan",
			Penilaian:           "Penilaian",
			RencanaTindakLanjut: "RTL",
			Instruksi:           "Instruksi",
			Evaluasi:            "Evaluasi",
		},
	}
	if errs := reqPost.Validate(); errs != nil {
		t.Fatalf("expected +3m within clock-skew tolerance to pass, got %+v", errs)
	}

	skewTooFar := time.Now().Add(10 * time.Minute)
	reqPost.TanggalPemeriksaan = skewTooFar.Format("2006-01-02")
	reqPost.JamPemeriksaan = skewTooFar.Format("15:04:05")
	if errs := reqPost.Validate(); errs == nil || errs.Fields["tanggal_pemeriksaan"] == "" {
		t.Fatalf("expected +10m beyond clock-skew tolerance to fail, got %+v", errs)
	}
}

func TestDataPemeriksaan_CommaDecimalNormalizationAndRuneCount(t *testing.T) {
	now := time.Now()
	req := pemeriksaan.SimpanPemeriksaanRequest{
		NoRawat: "2026/09/03/000001",
		DataPemeriksaan: pemeriksaan.DataPemeriksaan{
			TanggalPemeriksaan:  now.Format("2006-01-02"),
			JamPemeriksaan:      now.Format("15:04:05"),
			SuhuTubuh:           " 36,5 ",
			Tensi:               "120 / 80",
			Nadi:                "80",
			Respirasi:           "20",
			TinggiBadan:         "165,5",
			BeratBadan:          "62,4",
			SpO2:                "98",
			LingkarPerut:        "82,5",
			Alergi:              strings.Repeat("é", 50),
			Kesadaran:           pemeriksaan.KesadaranComposMentis,
			Keluhan:             "Demam",
			Pemeriksaan:         "Normal",
			Penilaian:           "Febris",
			RencanaTindakLanjut: "Kontrol",
			Instruksi:           "Istirahat",
			Evaluasi:            "Baik",
		},
	}

	req.Sanitize()
	if req.SuhuTubuh != "36.5" {
		t.Errorf("expected SuhuTubuh '36.5', got %q", req.SuhuTubuh)
	}
	if req.TinggiBadan != "165.5" {
		t.Errorf("expected TinggiBadan '165.5', got %q", req.TinggiBadan)
	}
	if req.BeratBadan != "62.4" {
		t.Errorf("expected BeratBadan '62.4', got %q", req.BeratBadan)
	}
	if req.LingkarPerut != "82.5" {
		t.Errorf("expected LingkarPerut '82.5', got %q", req.LingkarPerut)
	}
	if errs := req.Validate(); errs != nil {
		t.Fatalf("expected 50-rune multibyte Alergi and normalized decimals to pass, got %+v", errs)
	}

	req.Alergi = strings.Repeat("é", 51)
	if errs := req.Validate(); errs == nil || errs.Fields["alergi"] == "" {
		t.Fatalf("expected 51-rune Alergi to fail validation, got %+v", errs)
	}
}

func TestDataPemeriksaan_NaNInfAndLingkarPerutAndOffsetOverflow(t *testing.T) {
	now := time.Now()
	makeBase := func() pemeriksaan.SimpanPemeriksaanRequest {
		return pemeriksaan.SimpanPemeriksaanRequest{
			NoRawat: "2026/09/03/000001",
			DataPemeriksaan: pemeriksaan.DataPemeriksaan{
				TanggalPemeriksaan:  now.Format("2006-01-02"),
				JamPemeriksaan:      now.Format("15:04:05"),
				Kesadaran:           pemeriksaan.KesadaranComposMentis,
				Keluhan:             "Demam",
				Pemeriksaan:         "Normal",
				Penilaian:           "Febris",
				RencanaTindakLanjut: "Kontrol",
				Instruksi:           "Istirahat",
				Evaluasi:            "Baik",
			},
		}
	}

	for _, bad := range []string{"NaN", "nan", "Inf", "+Inf", "-Inf"} {
		r := makeBase()
		r.SuhuTubuh = bad
		r.TinggiBadan = bad
		r.BeratBadan = bad
		r.LingkarPerut = bad
		errs := r.Validate()
		if errs == nil {
			t.Fatalf("expected validation errors for %q, got nil", bad)
		}
		for _, field := range []string{"suhu_tubuh", "tinggi_badan", "berat_badan", "lingkar_perut"} {
			if errs.Fields[field] == "" {
				t.Errorf("expected validation error on %s for %q", field, bad)
			}
		}
	}

	for _, badLP := range []string{"0", "-10", "abc", "123456", "500.1", "501", "99999", "1e300", "1e5"} {
		r := makeBase()
		r.LingkarPerut = badLP
		errs := r.Validate()
		if errs == nil || errs.Fields["lingkar_perut"] == "" {
			t.Errorf("expected validation error on lingkar_perut for %q, got %+v", badLP, errs)
		}
	}

	for _, goodLP := range []string{"0.5", "82.5", "500", "500.0"} {
		r := makeBase()
		r.LingkarPerut = goodLP
		if errs := r.Validate(); errs != nil {
			t.Errorf("expected valid lingkar_perut for %q, got %+v", goodLP, errs)
		}
	}

	// Pastikan lingkar_perut tidak memiliki omitempty saat marshalling JSON
	raw, err := json.Marshal(pemeriksaan.DataPemeriksaan{})
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}
	if !strings.Contains(string(raw), `"lingkar_perut":""`) {
		t.Fatalf("expected lingkar_perut key even when empty (no omitempty), got %s", string(raw))
	}

	// Pastikan Offset() aman terhadap int64 overflow
	fOverflow := pemeriksaan.FilterDaftarPemeriksaan{Page: math.MaxInt, Limit: 100}
	if off := fOverflow.Offset(); off != math.MaxInt || off < 0 {
		t.Fatalf("expected safe clamped offset math.MaxInt, got %d", off)
	}
	fZero := pemeriksaan.FilterDaftarPemeriksaan{Page: 0, Limit: 20}
	if off := fZero.Offset(); off != 0 {
		t.Fatalf("expected offset 0 for page <= 1, got %d", off)
	}
}
