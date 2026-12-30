package diagnosa_test

import (
	"testing"

	"erm-dokter/internal/diagnosa"
)

func intPtr(v int) *int {
	return &v
}

func TestDiagnosaProsedurRequests_PrioritasBounds(t *testing.T) {
	t.Run("TambahDiagnosaRequest batas prioritas 1..127", func(t *testing.T) {
		okReq := diagnosa.TambahDiagnosaRequest{Kode: "I10", Prioritas: intPtr(127)}
		if errs := okReq.Validate(); errs != nil {
			t.Fatalf("expected prioritas 127 valid, got %v", errs)
		}

		zeroReq := diagnosa.TambahDiagnosaRequest{Kode: "I10", Prioritas: intPtr(0)}
		if errs := zeroReq.Validate(); errs == nil || errs.Fields["prioritas"] == "" {
			t.Fatalf("expected prioritas < 1 error, got %v", errs)
		}

		overReq := diagnosa.TambahDiagnosaRequest{Kode: "I10", Prioritas: intPtr(128)}
		if errs := overReq.Validate(); errs == nil || errs.Fields["prioritas"] == "" {
			t.Fatalf("expected prioritas > 127 error, got %v", errs)
		}
	})

	t.Run("UpdateDiagnosaRequest batas prioritas 1..127", func(t *testing.T) {
		okReq := diagnosa.UpdateDiagnosaRequest{Prioritas: intPtr(127)}
		if errs := okReq.Validate(); errs != nil {
			t.Fatalf("expected prioritas 127 valid, got %v", errs)
		}

		overReq := diagnosa.UpdateDiagnosaRequest{Prioritas: intPtr(128)}
		if errs := overReq.Validate(); errs == nil || errs.Fields["prioritas"] == "" {
			t.Fatalf("expected prioritas > 127 error, got %v", errs)
		}
	})

	t.Run("TambahProsedurRequest batas prioritas 1..127", func(t *testing.T) {
		okReq := diagnosa.TambahProsedurRequest{Kode: "87.03", Prioritas: intPtr(127)}
		if errs := okReq.Validate(); errs != nil {
			t.Fatalf("expected prioritas 127 valid, got %v", errs)
		}

		overReq := diagnosa.TambahProsedurRequest{Kode: "87.03", Prioritas: intPtr(128)}
		if errs := overReq.Validate(); errs == nil || errs.Fields["prioritas"] == "" {
			t.Fatalf("expected prioritas > 127 error, got %v", errs)
		}
	})

	t.Run("UpdateProsedurRequest batas prioritas 1..127", func(t *testing.T) {
		okReq := diagnosa.UpdateProsedurRequest{Prioritas: intPtr(127)}
		if errs := okReq.Validate(); errs != nil {
			t.Fatalf("expected prioritas 127 valid, got %v", errs)
		}

		overReq := diagnosa.UpdateProsedurRequest{Prioritas: intPtr(128)}
		if errs := overReq.Validate(); errs == nil || errs.Fields["prioritas"] == "" {
			t.Fatalf("expected prioritas > 127 error, got %v", errs)
		}
	})

	t.Run("ReorderRequest prioritas rapat 1..N, batas 127, dan duplikasi case-insensitive", func(t *testing.T) {
		okReq := diagnosa.ReorderRequest{
			Items: []diagnosa.ReorderItemRequest{
				{Kode: "I10", Prioritas: 2},
				{Kode: "E11.9", Prioritas: 1},
			},
		}
		if errs := okReq.Validate(); errs != nil {
			t.Fatalf("expected contiguous 1..2 valid, got %v", errs)
		}

		gapReq := diagnosa.ReorderRequest{
			Items: []diagnosa.ReorderItemRequest{
				{Kode: "I10", Prioritas: 1},
				{Kode: "E11.9", Prioritas: 3},
			},
		}
		if errs := gapReq.Validate(); errs == nil || errs.Fields["items[1].prioritas"] == "" {
			t.Fatalf("expected non-contiguous prioritas gap error, got %v", errs)
		}

		caseDupReq := diagnosa.ReorderRequest{
			Items: []diagnosa.ReorderItemRequest{
				{Kode: "i10", Prioritas: 1},
				{Kode: "I10", Prioritas: 2},
			},
		}
		if errs := caseDupReq.Validate(); errs == nil || errs.Fields["items[1]"] == "" {
			t.Fatalf("expected case-insensitive duplicate kode error, got %v", errs)
		}

		overReq := diagnosa.ReorderRequest{
			Items: []diagnosa.ReorderItemRequest{{Kode: "I10", Prioritas: 128}},
		}
		if errs := overReq.Validate(); errs == nil || errs.Fields["items[0].prioritas"] == "" {
			t.Fatalf("expected items[0].prioritas > 127 error, got %v", errs)
		}
	})
}

func TestSimulasiEklaimRequest_Bug29_SanitizeDoesNotDisableValidate(t *testing.T) {
	t.Run("Payload kosong tetap valid (fallback ke diagnosa/prosedur tersimpan)", func(t *testing.T) {
		req := diagnosa.SimulasiEklaimRequest{}
		req.Sanitize()
		if errs := req.Validate(); errs != nil {
			t.Fatalf("expected empty request to be valid, got %+v", errs)
		}
	})

	t.Run("Kode valid dengan spasi di-trim tanpa error", func(t *testing.T) {
		req := diagnosa.SimulasiEklaimRequest{
			Diagnosa: []string{" I10 "},
			Prosedur: []string{" 87.03 "},
		}
		req.Sanitize()
		if req.Diagnosa[0] != "I10" || req.Prosedur[0] != "87.03" {
			t.Fatalf("expected trimmed codes, got diagnosa=%v prosedur=%v", req.Diagnosa, req.Prosedur)
		}
		if errs := req.Validate(); errs != nil {
			t.Fatalf("expected valid trimmed request, got %+v", errs)
		}
	})

	t.Run("Elemen kosong/spasi tidak dihapus oleh Sanitize sehingga Validate mengembalikan error", func(t *testing.T) {
		req := diagnosa.SimulasiEklaimRequest{
			Diagnosa: []string{"I10", "   "},
			Prosedur: []string{""},
		}
		req.Sanitize()
		errs := req.Validate()
		if errs == nil {
			t.Fatal("expected validation error for blank diagnosa/prosedur entries")
		}
		if errs.Fields["diagnosa[1]"] == "" {
			t.Errorf("expected error on diagnosa[1], got %+v", errs.Fields)
		}
		if errs.Fields["prosedur[0]"] == "" {
			t.Errorf("expected error on prosedur[0], got %+v", errs.Fields)
		}
	})
}

func TestSanitize_UppercasesICDCodes(t *testing.T) {
	td := diagnosa.TambahDiagnosaRequest{Kode: "  j06.9  "}
	td.Sanitize()
	if td.Kode != "J06.9" {
		t.Fatalf("expected J06.9, got %q", td.Kode)
	}

	tp := diagnosa.TambahProsedurRequest{Kode: "  a12.3  "}
	tp.Sanitize()
	if tp.Kode != "A12.3" {
		t.Fatalf("expected A12.3, got %q", tp.Kode)
	}

	ro := diagnosa.ReorderRequest{
		Items: []diagnosa.ReorderItemRequest{{Kode: " i10 ", Prioritas: 1}},
	}
	ro.Sanitize()
	if ro.Items[0].Kode != "I10" {
		t.Fatalf("expected I10, got %q", ro.Items[0].Kode)
	}

	sim := diagnosa.SimulasiEklaimRequest{
		Diagnosa: []string{" i50.9 "},
		Prosedur: []string{" b88.72 "},
	}
	sim.Sanitize()
	if sim.Diagnosa[0] != "I50.9" || sim.Prosedur[0] != "B88.72" {
		t.Fatalf("expected uppercased simulasi codes, got %v / %v", sim.Diagnosa, sim.Prosedur)
	}
}

