package resep_test

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"erm-dokter/internal/resep"
)

func TestSimpanResepRequest_Sanitize(t *testing.T) {
	req := resep.SimpanResepRequest{
		NoRawat: " 2026/08/28/000001 ",
		ResepDokter: []resep.ResepDokterInput{
			{
				ItemObatInput: resep.ItemObatInput{
					IdObat: "  OBAT123  ",
					Jumlah: 10,
				},
				AturanPakai: "  3x1 sehari  ",
			},
		},
		ResepRacikan: []resep.ResepRacikanInput{
			{
				NamaRacik:     "  Puyer Flu  ",
				KodeRacik:     "  R01  ",
				JumlahRacikan: 10,
				AturanPakai:   "  3x1  ",
				Keterangan:    "  Sebelum tidur  ",
				Detail: []resep.ResepRacikanDetailInput{
					{
						ItemObatInput: resep.ItemObatInput{
							IdObat: "  OBAT456  ",
							Jumlah: 5,
						},
						Kandungan: "  500mg  ",
					},
				},
			},
		},
	}

	req.Sanitize()

	if req.NoRawat != "2026/08/28/000001" {
		t.Errorf("expected trimmed no_rawat, got %q", req.NoRawat)
	}
	if req.TanggalPeresepan == "" {
		t.Error("expected default tanggal_peresepan to be set")
	}
	if req.JamPeresepan == "" {
		t.Error("expected default jam_peresepan to be set")
	}
	if req.ResepDokter[0].IdObat != "OBAT123" {
		t.Errorf("expected trimmed id_obat, got %q", req.ResepDokter[0].IdObat)
	}
	if req.ResepDokter[0].AturanPakai != "3x1 sehari" {
		t.Errorf("expected trimmed aturan_pakai, got %q", req.ResepDokter[0].AturanPakai)
	}
	if req.ResepRacikan[0].NamaRacik != "Puyer Flu" {
		t.Errorf("expected trimmed nama_racik, got %q", req.ResepRacikan[0].NamaRacik)
	}
	if req.ResepRacikan[0].KodeRacik != "R01" {
		t.Errorf("expected trimmed kode_racik, got %q", req.ResepRacikan[0].KodeRacik)
	}
	if req.ResepRacikan[0].Detail[0].IdObat != "OBAT456" {
		t.Errorf("expected trimmed detail id_obat, got %q", req.ResepRacikan[0].Detail[0].IdObat)
	}
}

func TestSimpanResepRequest_Validate_ValidNonRacikan(t *testing.T) {
	pastTime := time.Now().Add(-5 * time.Minute)
	req := resep.SimpanResepRequest{
		NoRawat:          "2026/08/28/000001",
		TanggalPeresepan: pastTime.Format("2006-01-02"),
		JamPeresepan:     pastTime.Format("15:04:05"),
		ResepDokter: []resep.ResepDokterInput{
			{
				ItemObatInput: resep.ItemObatInput{
					IdObat: "encrypted-obat-1",
					Jumlah: 10,
				},
				AturanPakai: "3 x 1 tablet",
			},
		},
	}

	errs := req.Validate()
	if errs != nil {
		t.Fatalf("expected no errors, got %+v", errs)
	}
}

func TestSimpanResepRequest_Validate_ValidRacikan(t *testing.T) {
	pastTime := time.Now().Add(-5 * time.Minute)
	req := resep.SimpanResepRequest{
		NoRawat:          "2026/08/28/000001",
		TanggalPeresepan: pastTime.Format("2006-01-02"),
		JamPeresepan:     pastTime.Format("15:04:05"),
		ResepRacikan: []resep.ResepRacikanInput{
			{
				NamaRacik:     "Puyer Batuk",
				KodeRacik:     "R01",
				JumlahRacikan: 10,
				AturanPakai:   "3 x 1 bungkus",
				Keterangan:    "Sesudah makan",
				Detail: []resep.ResepRacikanDetailInput{
					{
						ItemObatInput: resep.ItemObatInput{
							IdObat: "encrypted-obat-1",
							Jumlah: 5,
						},
						Kandungan: "500 mg",
					},
					{
						ItemObatInput: resep.ItemObatInput{
							IdObat: "encrypted-obat-2",
							Jumlah: 5,
						},
						Kandungan: "4 mg",
					},
				},
			},
		},
	}

	errs := req.Validate()
	if errs != nil {
		t.Fatalf("expected no errors, got %+v", errs)
	}
}

func TestSimpanResepRequest_Validate_EmptyFields(t *testing.T) {
	req := resep.SimpanResepRequest{}
	errs := req.Validate()

	if errs == nil {
		t.Fatal("expected validation errors, got nil")
	}

	if _, ok := errs.Fields["no_rawat"]; !ok {
		t.Error("expected error for no_rawat")
	}
	if _, ok := errs.Fields["resep"]; !ok {
		t.Error("expected error for resep (empty list)")
	}
}

func TestSimpanResepRequest_Validate_InvalidDateTime(t *testing.T) {
	req := resep.SimpanResepRequest{
		NoRawat:          "2026/08/28/000001",
		TanggalPeresepan: "2026-13-45",
		JamPeresepan:     "25:70:99",
		ResepDokter: []resep.ResepDokterInput{
			{
				ItemObatInput: resep.ItemObatInput{
					IdObat: "obat-1",
					Jumlah: 5,
				},
				AturanPakai: "1x1",
			},
		},
	}

	errs := req.Validate()
	if errs == nil {
		t.Fatal("expected validation errors, got nil")
	}

	if _, ok := errs.Fields["tanggal_peresepan"]; !ok {
		t.Error("expected error for tanggal_peresepan")
	}
	if _, ok := errs.Fields["jam_peresepan"]; !ok {
		t.Error("expected error for jam_peresepan")
	}
}

func TestSimpanResepRequest_Validate_FutureTime(t *testing.T) {
	tomorrow := time.Now().Add(24 * time.Hour).Format("2006-01-02")
	req := resep.SimpanResepRequest{
		NoRawat:          "2026/08/28/000001",
		TanggalPeresepan: tomorrow,
		JamPeresepan:     "12:00:00",
		ResepDokter: []resep.ResepDokterInput{
			{
				ItemObatInput: resep.ItemObatInput{
					IdObat: "obat-1",
					Jumlah: 5,
				},
				AturanPakai: "1x1",
			},
		},
	}

	errs := req.Validate()
	if errs == nil {
		t.Fatal("expected validation error for future time, got nil")
	}

	if _, ok := errs.Fields["tanggal_peresepan"]; !ok {
		t.Error("expected error for future tanggal_peresepan")
	}
}

func TestSimpanResepRequest_Validate_InvalidResepDokter(t *testing.T) {
	req := resep.SimpanResepRequest{
		NoRawat: "2026/08/28/000001",
		ResepDokter: []resep.ResepDokterInput{
			{
				ItemObatInput: resep.ItemObatInput{
					IdObat: "",
					Jumlah: 0,
				},
				AturanPakai: "",
			},
		},
	}

	errs := req.Validate()
	if errs == nil {
		t.Fatal("expected validation errors, got nil")
	}

	if _, ok := errs.Fields["resep_dokter[0].id_obat"]; !ok {
		t.Error("expected error for resep_dokter[0].id_obat")
	}
	if _, ok := errs.Fields["resep_dokter[0].jumlah"]; !ok {
		t.Error("expected error for resep_dokter[0].jumlah")
	}
	if _, ok := errs.Fields["resep_dokter[0].aturan_pakai"]; !ok {
		t.Error("expected error for resep_dokter[0].aturan_pakai")
	}
}

func TestSimpanResepRequest_Validate_InvalidRacikan(t *testing.T) {
	req := resep.SimpanResepRequest{
		NoRawat: "2026/08/28/000001",
		ResepRacikan: []resep.ResepRacikanInput{
			{
				NamaRacik:     "",
				KodeRacik:     "",
				JumlahRacikan: 0,
				AturanPakai:   "",
				Detail:        []resep.ResepRacikanDetailInput{},
			},
		},
	}

	errs := req.Validate()
	if errs == nil {
		t.Fatal("expected validation errors, got nil")
	}

	if _, ok := errs.Fields["resep_racikan[0].nama_racik"]; !ok {
		t.Error("expected error for nama_racik")
	}
	if _, ok := errs.Fields["resep_racikan[0].kode_racik"]; !ok {
		t.Error("expected error for kode_racik")
	}
	if _, ok := errs.Fields["resep_racikan[0].jumlah_racikan"]; !ok {
		t.Error("expected error for jumlah_racikan")
	}
	if _, ok := errs.Fields["resep_racikan[0].aturan_pakai"]; !ok {
		t.Error("expected error for aturan_pakai")
	}
	if _, ok := errs.Fields["resep_racikan[0].detail"]; !ok {
		t.Error("expected error for detail")
	}
}

func TestSimpanResepRequest_Validate_InvalidRacikanDetail(t *testing.T) {
	req := resep.SimpanResepRequest{
		NoRawat: "2026/08/28/000001",
		ResepRacikan: []resep.ResepRacikanInput{
			{
				NamaRacik:     "Puyer",
				KodeRacik:     "R01",
				JumlahRacikan: 10,
				AturanPakai:   "3x1",
				Detail: []resep.ResepRacikanDetailInput{
					{
						ItemObatInput: resep.ItemObatInput{
							IdObat: "",
							Jumlah: -1,
						},
					},
				},
			},
		},
	}

	errs := req.Validate()
	if errs == nil {
		t.Fatal("expected validation errors, got nil")
	}

	if _, ok := errs.Fields["resep_racikan[0].detail[0].id_obat"]; !ok {
		t.Error("expected error for detail id_obat")
	}
	if _, ok := errs.Fields["resep_racikan[0].detail[0].jumlah"]; !ok {
		t.Error("expected error for detail jumlah")
	}
}

func TestSimpanResepRequest_Validate_DuplicateObat(t *testing.T) {
	pastTime := time.Now().Add(-5 * time.Minute)
	tgl := pastTime.Format("2006-01-02")
	jam := pastTime.Format("15:04:05")

	t.Run("Duplikat id_obat pada resep_dokter ditolak", func(t *testing.T) {
		req := resep.SimpanResepRequest{
			NoRawat:          "2026/08/28/000001",
			TanggalPeresepan: tgl,
			JamPeresepan:     jam,
			ResepDokter: []resep.ResepDokterInput{
				{ItemObatInput: resep.ItemObatInput{IdObat: "enc-obat-1", Jumlah: 5}, AturanPakai: "3x1"},
				{ItemObatInput: resep.ItemObatInput{IdObat: "enc-obat-1", Jumlah: 10}, AturanPakai: "2x1"},
			},
		}
		errs := req.Validate()
		if errs == nil || errs.Fields["resep_dokter[1].id_obat"] == "" {
			t.Fatalf("expected validation error on resep_dokter[1].id_obat, got %+v", errs)
		}
	})

	t.Run("Duplikat id_obat dalam satu racikan ditolak", func(t *testing.T) {
		req := resep.SimpanResepRequest{
			NoRawat:          "2026/08/28/000001",
			TanggalPeresepan: tgl,
			JamPeresepan:     jam,
			ResepRacikan: []resep.ResepRacikanInput{
				{
					NamaRacik:     "Puyer",
					KodeRacik:     "R01",
					JumlahRacikan: 10,
					AturanPakai:   "3x1",
					Detail: []resep.ResepRacikanDetailInput{
						{ItemObatInput: resep.ItemObatInput{IdObat: "enc-obat-1", Jumlah: 5}},
						{ItemObatInput: resep.ItemObatInput{IdObat: "enc-obat-1", Jumlah: 2}},
					},
				},
			},
		}
		errs := req.Validate()
		if errs == nil || errs.Fields["resep_racikan[0].detail[1].id_obat"] == "" {
			t.Fatalf("expected validation error on resep_racikan[0].detail[1].id_obat, got %+v", errs)
		}
	})

	t.Run("Obat yang sama antara non-racikan dan racikan atau antar-racikan berbeda tetap diizinkan", func(t *testing.T) {
		req := resep.SimpanResepRequest{
			NoRawat:          "2026/08/28/000001",
			TanggalPeresepan: tgl,
			JamPeresepan:     jam,
			ResepDokter: []resep.ResepDokterInput{
				{ItemObatInput: resep.ItemObatInput{IdObat: "enc-obat-1", Jumlah: 5}, AturanPakai: "3x1"},
			},
			ResepRacikan: []resep.ResepRacikanInput{
				{
					NamaRacik:     "Puyer Pagi",
					KodeRacik:     "R01",
					JumlahRacikan: 10,
					AturanPakai:   "1x1 pagi",
					Detail: []resep.ResepRacikanDetailInput{
						{ItemObatInput: resep.ItemObatInput{IdObat: "enc-obat-1", Jumlah: 5}},
					},
				},
				{
					NamaRacik:     "Puyer Malam",
					KodeRacik:     "R01",
					JumlahRacikan: 10,
					AturanPakai:   "1x1 malam",
					Detail: []resep.ResepRacikanDetailInput{
						{ItemObatInput: resep.ItemObatInput{IdObat: "enc-obat-1", Jumlah: 5}},
					},
				},
			},
		}
		if errs := req.Validate(); errs != nil {
			t.Fatalf("expected no validation error across separate racikan/non-racikan, got %+v", errs)
		}
	})
}

func TestSimpanResepRequest_UpdateAndClockSkew(t *testing.T) {
	t.Run("SanitizeForUpdate dan ValidateForUpdate mengizinkan tanggal/jam kosong", func(t *testing.T) {
		req := resep.SimpanResepRequest{
			NoRawat: " 2026/08/28/000001 ",
			ResepDokter: []resep.ResepDokterInput{
				{ItemObatInput: resep.ItemObatInput{IdObat: " enc-obat-1 ", Jumlah: 5}, AturanPakai: " 3x1 "},
			},
		}
		req.SanitizeForUpdate()
		if req.TanggalPeresepan != "" || req.JamPeresepan != "" {
			t.Fatalf("expected empty tanggal/jam on SanitizeForUpdate, got %q %q", req.TanggalPeresepan, req.JamPeresepan)
		}
		if errs := req.ValidateForUpdate(); errs != nil {
			t.Fatalf("expected nil validation errors when tanggal/jam omitted on update, got %+v", errs)
		}
	})

	t.Run("Sanitize menormalisasi HH:mm ke HH:mm:ss", func(t *testing.T) {
		now := time.Now().Add(-10 * time.Minute)
		req := resep.SimpanResepRequest{
			NoRawat:          "2026/08/28/000001",
			TanggalPeresepan: now.Format("2006-01-02"),
			JamPeresepan:     "08:30",
			ResepDokter: []resep.ResepDokterInput{
				{ItemObatInput: resep.ItemObatInput{IdObat: "enc-obat-1", Jumlah: 5}, AturanPakai: "3x1"},
			},
		}
		req.SanitizeForUpdate()
		if req.JamPeresepan != "08:30:00" {
			t.Fatalf("expected normalized jam 08:30:00, got %q", req.JamPeresepan)
		}
	})

	t.Run("Toleransi clock-skew 5 menit mengizinkan +3 menit dan menolak +10 menit", func(t *testing.T) {
		skewedOK := time.Now().Add(3 * time.Minute)
		reqOK := resep.SimpanResepRequest{
			NoRawat:          "2026/08/28/000001",
			TanggalPeresepan: skewedOK.Format("2006-01-02"),
			JamPeresepan:     skewedOK.Format("15:04:05"),
			ResepDokter: []resep.ResepDokterInput{
				{ItemObatInput: resep.ItemObatInput{IdObat: "enc-obat-1", Jumlah: 5}, AturanPakai: "3x1"},
			},
		}
		if errs := reqOK.Validate(); errs != nil {
			t.Fatalf("expected +3m within clock-skew tolerance to pass, got %+v", errs)
		}

		skewedTooFar := time.Now().Add(10 * time.Minute)
		reqTooFar := reqOK
		reqTooFar.TanggalPeresepan = skewedTooFar.Format("2006-01-02")
		reqTooFar.JamPeresepan = skewedTooFar.Format("15:04:05")
		if errs := reqTooFar.Validate(); errs == nil || errs.Fields["tanggal_peresepan"] == "" {
			t.Fatalf("expected +10m beyond clock-skew tolerance to fail, got %+v", errs)
		}
	})
}

func TestSimpanResepRequest_Validate_ColumnLengthsAndMaxRacikan(t *testing.T) {
	now := time.Now().Add(-5 * time.Minute)
	tgl := now.Format("2006-01-02")
	jam := now.Format("15:04:05")

	t.Run("Menolak field melebihi batas kolom DB", func(t *testing.T) {
		req := resep.SimpanResepRequest{
			NoRawat:          "2026/08/28/000001",
			TanggalPeresepan: tgl,
			JamPeresepan:     jam,
			ResepDokter: []resep.ResepDokterInput{
				{
					ItemObatInput: resep.ItemObatInput{IdObat: "enc-1", Jumlah: 5},
					AturanPakai:   strings.Repeat("a", 151),
				},
			},
			ResepRacikan: []resep.ResepRacikanInput{
				{
					NamaRacik:     strings.Repeat("n", 101),
					KodeRacik:     "R001",
					JumlahRacikan: 10,
					AturanPakai:   strings.Repeat("b", 151),
					Keterangan:    strings.Repeat("k", 51),
					Detail: []resep.ResepRacikanDetailInput{
						{
							ItemObatInput: resep.ItemObatInput{IdObat: "enc-2", Jumlah: 2},
							Kandungan:     "12345678901",
						},
					},
				},
			},
		}

		errs := req.Validate()
		if errs == nil {
			t.Fatal("expected column length validation errors")
		}
		for _, key := range []string{
			"resep_dokter[0].aturan_pakai",
			"resep_racikan[0].nama_racik",
			"resep_racikan[0].kode_racik",
			"resep_racikan[0].aturan_pakai",
			"resep_racikan[0].keterangan",
			"resep_racikan[0].detail[0].kandungan",
		} {
			if errs.Fields[key] == "" {
				t.Errorf("expected error for %q, got %+v", key, errs.Fields)
			}
		}
	})

	t.Run("Menolak lebih dari 99 racikan dengan early-return sebelum iterasi per-racikan", func(t *testing.T) {
		racikan100 := make([]resep.ResepRacikanInput, resep.MaxRacikanPerRequest+1)
		for i := range racikan100 {
			racikan100[i] = resep.ResepRacikanInput{
				NamaRacik:     "",
				KodeRacik:     "R01",
				JumlahRacikan: 5,
				AturanPakai:   "3x1",
				Detail: []resep.ResepRacikanDetailInput{
					{
						ItemObatInput: resep.ItemObatInput{IdObat: "enc-1", Jumlah: 1},
						Kandungan:     "10±≤≥mg123",
					},
				},
			}
		}
		req := resep.SimpanResepRequest{
			NoRawat:          "2026/08/28/000001",
			TanggalPeresepan: tgl,
			JamPeresepan:     jam,
			ResepRacikan:     racikan100,
		}
		errs := req.Validate()
		if errs == nil || errs.Fields["resep_racikan"] == "" {
			t.Fatalf("expected error on resep_racikan for 100 items, got %+v", errs)
		}
		if errs.Fields["resep_racikan[0].nama_racik"] != "" {
			t.Errorf("expected early-return when ResepRacikan > MaxRacikanPerRequest, got per-item error: %+v", errs.Fields)
		}
	})

	t.Run("Menerima 10 rune UTF-8 pada kandungan saat jumlah racikan valid", func(t *testing.T) {
		req := resep.SimpanResepRequest{
			NoRawat:          "2026/08/28/000001",
			TanggalPeresepan: tgl,
			JamPeresepan:     jam,
			ResepRacikan: []resep.ResepRacikanInput{
				{
					NamaRacik:     "Puyer",
					KodeRacik:     "R01",
					JumlahRacikan: 5,
					AturanPakai:   "3x1",
					Detail: []resep.ResepRacikanDetailInput{
						{
							ItemObatInput: resep.ItemObatInput{IdObat: "enc-1", Jumlah: 1},
							Kandungan:     "10±≤≥mg123",
						},
					},
				},
			},
		}
		if errs := req.Validate(); errs != nil {
			t.Errorf("expected 10 UTF-8 runes (16 bytes) to pass kandungan limit, got: %+v", errs)
		}
	})
}

func TestResep_Batch4Hardening(t *testing.T) {
	t.Run("JSON Resep selalu menyertakan 4 field perawatan/penyerahan meski kosong", func(t *testing.T) {
		r := resep.Resep{
			Id:                 "tok-1",
			NoResep:            "202609040001",
			ResepDokter:        []resep.ResepDokter{},
			ResepDokterRacikan: []resep.ResepDokterRacikan{},
		}
		raw, err := json.Marshal(r)
		if err != nil {
			t.Fatalf("marshal error: %v", err)
		}
		var m map[string]any
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatalf("unmarshal error: %v", err)
		}
		for _, field := range []string{"tanggal_perawatan", "jam_perawatan", "tanggal_penyerahan", "jam_penyerahan"} {
			if _, ok := m[field]; !ok {
				t.Errorf("expected field %q to be present in JSON, got %s", field, string(raw))
			}
		}
	})

	t.Run("JumlahRacikan dibatasi maksimal 2147483647", func(t *testing.T) {
		past := time.Now().Add(-5 * time.Minute)
		makeReq := func(jml int) resep.SimpanResepRequest {
			return resep.SimpanResepRequest{
				NoRawat:          "2026/08/28/000001",
				TanggalPeresepan: past.Format("2006-01-02"),
				JamPeresepan:     past.Format("15:04:05"),
				ResepRacikan: []resep.ResepRacikanInput{
					{
						NamaRacik:     "Puyer",
						KodeRacik:     "R01",
						JumlahRacikan: jml,
						AturanPakai:   "3x1",
						Detail: []resep.ResepRacikanDetailInput{
							{ItemObatInput: resep.ItemObatInput{IdObat: "enc-1", Jumlah: 1}},
						},
					},
				},
			}
		}

		reqOK := makeReq(math.MaxInt32)
		if errs := reqOK.Validate(); errs != nil {
			t.Fatalf("expected MaxInt32 to pass validation, got %+v", errs)
		}
		if math.MaxInt > math.MaxInt32 {
			reqOver := makeReq(math.MaxInt32 + 1)
			errs := reqOver.Validate()
			if errs == nil || errs.Fields["resep_racikan[0].jumlah_racikan"] == "" {
				t.Fatalf("expected validation error for JumlahRacikan > MaxInt32, got %+v", errs)
			}
		}
	})

	t.Run("FilterDaftarResep.Offset aman dari integer overflow dan nilai negatif", func(t *testing.T) {
		if got := (resep.FilterDaftarResep{Page: 0, Limit: 10}).Offset(); got != 0 {
			t.Errorf("expected 0 for Page=0, got %d", got)
		}
		if got := (resep.FilterDaftarResep{Page: 5, Limit: 0}).Offset(); got != 0 {
			t.Errorf("expected 0 for Limit=0, got %d", got)
		}
		if got := (resep.FilterDaftarResep{Page: math.MaxInt, Limit: 100}).Offset(); got != math.MaxInt {
			t.Errorf("expected math.MaxInt on overflow, got %d", got)
		}
	})
}

func TestSimpanResepRequest_SecurityHardening_JumlahAndItemLimits(t *testing.T) {
	past := time.Now().Add(-5 * time.Minute)
	tgl := past.Format("2006-01-02")
	jam := past.Format("15:04:05")

	t.Run("Menolak NaN, +Inf, -Inf, dan melebihi batas atas 100000 pada Jumlah non-racikan dan racikan", func(t *testing.T) {
		badValues := []float64{math.NaN(), math.Inf(1), math.Inf(-1), resep.MaxJumlahObatPerItem + 0.01, 1e300}
		for _, val := range badValues {
			req := resep.SimpanResepRequest{
				NoRawat:          "2026/08/28/000001",
				TanggalPeresepan: tgl,
				JamPeresepan:     jam,
				ResepDokter: []resep.ResepDokterInput{
					{ItemObatInput: resep.ItemObatInput{IdObat: "enc-1", Jumlah: val}, AturanPakai: "3x1"},
				},
				ResepRacikan: []resep.ResepRacikanInput{
					{
						NamaRacik:     "Puyer",
						KodeRacik:     "R01",
						JumlahRacikan: 10,
						AturanPakai:   "3x1",
						Detail: []resep.ResepRacikanDetailInput{
							{ItemObatInput: resep.ItemObatInput{IdObat: "enc-2", Jumlah: val}},
						},
					},
				},
			}
			errs := req.Validate()
			if errs == nil {
				t.Fatalf("expected validation error for jumlah=%v, got nil", val)
			}
			if errs.Fields["resep_dokter[0].jumlah"] == "" {
				t.Errorf("expected error on resep_dokter[0].jumlah for jumlah=%v, got %+v", val, errs.Fields)
			}
			if errs.Fields["resep_racikan[0].detail[0].jumlah"] == "" {
				t.Errorf("expected error on resep_racikan[0].detail[0].jumlah for jumlah=%v, got %+v", val, errs.Fields)
			}
		}
	})

	t.Run("Menerima batas tepat Jumlah=100000 dan pecahan positif", func(t *testing.T) {
		req := resep.SimpanResepRequest{
			NoRawat:          "2026/08/28/000001",
			TanggalPeresepan: tgl,
			JamPeresepan:     jam,
			ResepDokter: []resep.ResepDokterInput{
				{ItemObatInput: resep.ItemObatInput{IdObat: "enc-1", Jumlah: resep.MaxJumlahObatPerItem}, AturanPakai: "3x1"},
				{ItemObatInput: resep.ItemObatInput{IdObat: "enc-2", Jumlah: 0.5}, AturanPakai: "1x1"},
			},
		}
		if errs := req.Validate(); errs != nil {
			t.Fatalf("expected boundary jumlah=%d to pass, got %+v", resep.MaxJumlahObatPerItem, errs)
		}
	})

	t.Run("Membatasi item non-racikan maksimal 200 dan menerima tepat 200 item", func(t *testing.T) {
		items200 := make([]resep.ResepDokterInput, resep.MaxItemObatPerRequest)
		for i := range items200 {
			items200[i] = resep.ResepDokterInput{
				ItemObatInput: resep.ItemObatInput{IdObat: fmt.Sprintf("enc-%d", i), Jumlah: 1},
				AturanPakai:   "1x1",
			}
		}
		reqOK := resep.SimpanResepRequest{
			NoRawat:          "2026/08/28/000001",
			TanggalPeresepan: tgl,
			JamPeresepan:     jam,
			ResepDokter:      items200,
		}
		if errs := reqOK.Validate(); errs != nil {
			t.Fatalf("expected %d non-racikan items to pass, got %+v", resep.MaxItemObatPerRequest, errs)
		}

		items201 := append(items200, resep.ResepDokterInput{
			ItemObatInput: resep.ItemObatInput{IdObat: "enc-201", Jumlah: 1},
			AturanPakai:   "1x1",
		})
		reqOver := reqOK
		reqOver.ResepDokter = items201
		errs := reqOver.Validate()
		if errs == nil || errs.Fields["resep_dokter"] == "" {
			t.Fatalf("expected validation error on resep_dokter for 201 items, got %+v", errs)
		}
		errsUpd := reqOver.ValidateForUpdate()
		if errsUpd == nil || errsUpd.Fields["resep_dokter"] == "" {
			t.Fatalf("expected ValidateForUpdate error on resep_dokter for 201 items, got %+v", errsUpd)
		}
	})

	t.Run("Menolak total gabungan non-racikan dan bahan racikan melebihi 200 item", func(t *testing.T) {
		nonRacik := make([]resep.ResepDokterInput, 150)
		for i := range nonRacik {
			nonRacik[i] = resep.ResepDokterInput{
				ItemObatInput: resep.ItemObatInput{IdObat: fmt.Sprintf("enc-nr-%d", i), Jumlah: 1},
				AturanPakai:   "1x1",
			}
		}
		detail := make([]resep.ResepRacikanDetailInput, 51)
		for i := range detail {
			detail[i] = resep.ResepRacikanDetailInput{
				ItemObatInput: resep.ItemObatInput{IdObat: fmt.Sprintf("enc-r-%d", i), Jumlah: 1},
			}
		}
		req := resep.SimpanResepRequest{
			NoRawat:          "2026/08/28/000001",
			TanggalPeresepan: tgl,
			JamPeresepan:     jam,
			ResepDokter:      nonRacik,
			ResepRacikan: []resep.ResepRacikanInput{
				{
					NamaRacik:     "Puyer Gabungan",
					KodeRacik:     "R01",
					JumlahRacikan: 10,
					AturanPakai:   "3x1",
					Detail:        detail,
				},
			},
		}
		errs := req.Validate()
		if errs == nil || errs.Fields["resep"] == "" {
			t.Fatalf("expected validation error on resep when combined items=201, got %+v", errs)
		}
	})

	t.Run("Menolak bahan dalam satu racikan melebihi 200 item", func(t *testing.T) {
		detail201 := make([]resep.ResepRacikanDetailInput, resep.MaxDetailObatPerRacikan+1)
		for i := range detail201 {
			detail201[i] = resep.ResepRacikanDetailInput{
				ItemObatInput: resep.ItemObatInput{IdObat: fmt.Sprintf("enc-d-%d", i), Jumlah: 1},
			}
		}
		req := resep.SimpanResepRequest{
			NoRawat:          "2026/08/28/000001",
			TanggalPeresepan: tgl,
			JamPeresepan:     jam,
			ResepRacikan: []resep.ResepRacikanInput{
				{
					NamaRacik:     "Puyer Besar",
					KodeRacik:     "R01",
					JumlahRacikan: 10,
					AturanPakai:   "3x1",
					Detail:        detail201,
				},
			},
		}
		errs := req.Validate()
		if errs == nil || errs.Fields["resep_racikan[0].detail"] == "" {
			t.Fatalf("expected validation error on resep_racikan[0].detail for 201 items, got %+v", errs)
		}
	})
}
