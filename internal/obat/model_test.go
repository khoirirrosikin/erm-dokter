package obat_test

import (
	"math"
	"testing"

	"erm-dokter/internal/obat"
)

func TestFilterDaftarObat_Validation(t *testing.T) {
	t.Run("Valid default filter", func(t *testing.T) {
		f := obat.FilterDaftarObat{
			Depo:  "DPRJ",
			Page:  1,
			Limit: 20,
		}
		f.Sanitize()
		if errs := f.Validate(); errs != nil {
			t.Errorf("Expected nil validation errors, got: %+v", errs)
		}
	})

	t.Run("Invalid OrderBy and SortOrder", func(t *testing.T) {
		f := obat.FilterDaftarObat{
			OrderBy:   "malicious_col",
			SortOrder: "DROP TABLE",
		}
		errs := f.Validate()
		if errs == nil {
			t.Fatal("Expected validation error for invalid order_by and sort_order")
		}
		if _, exists := errs.Fields["order_by"]; !exists {
			t.Error("Expected error on order_by")
		}
		if _, exists := errs.Fields["sort_order"]; !exists {
			t.Error("Expected error on sort_order")
		}
	})

	t.Run("Offset prevents int64 overflow", func(t *testing.T) {
		f := obat.FilterDaftarObat{Page: math.MaxInt, Limit: 100}
		if got := f.Offset(); got != math.MaxInt {
			t.Errorf("Expected math.MaxInt on overflow, got %d", got)
		}
		fZero := obat.FilterDaftarObat{Page: 0, Limit: 20}
		if got := fZero.Offset(); got != 0 {
			t.Errorf("Expected 0 for Page<=0, got %d", got)
		}
	})
}
