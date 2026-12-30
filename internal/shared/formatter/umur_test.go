package formatter

import (
	"testing"
	"time"
)

func TestHitungUmurPada_March1And2NoNegativeDays(t *testing.T) {
	tests := []struct {
		name     string
		tglLahir string
		sekarang time.Time
		want     Umur
	}{
		{
			name:     "Non-leap March 1 with Jan 31 birth",
			tglLahir: "2000-01-31",
			sekarang: time.Date(2025, 3, 1, 10, 0, 0, 0, time.UTC),
			want:     Umur{Tahun: 25, Bulan: 1, Hari: 1},
		},
		{
			name:     "Non-leap March 2 with Jan 31 birth",
			tglLahir: "2000-01-31",
			sekarang: time.Date(2025, 3, 2, 10, 0, 0, 0, time.UTC),
			want:     Umur{Tahun: 25, Bulan: 1, Hari: 2},
		},
		{
			name:     "Non-leap March 1 with Jan 30 birth",
			tglLahir: "2000-01-30",
			sekarang: time.Date(2025, 3, 1, 10, 0, 0, 0, time.UTC),
			want:     Umur{Tahun: 25, Bulan: 1, Hari: 1},
		},
		{
			name:     "Leap year March 1 with Jan 31 birth",
			tglLahir: "2000-01-31",
			sekarang: time.Date(2024, 3, 1, 10, 0, 0, 0, time.UTC),
			want:     Umur{Tahun: 24, Bulan: 1, Hari: 1},
		},
		{
			name:     "Newborn same day",
			tglLahir: "2025-03-01",
			sekarang: time.Date(2025, 3, 1, 10, 0, 0, 0, time.UTC),
			want:     Umur{Tahun: 0, Bulan: 0, Hari: 0},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := hitungUmurPada(tc.tglLahir, tc.sekarang)
			if !ok {
				t.Fatalf("expected ok=true for %s", tc.tglLahir)
			}
			if got.Hari < 0 {
				t.Fatalf("expected non-negative Hari, got %+v", got)
			}
			if got != tc.want {
				t.Errorf("hitungUmurPada(%q, %s) = %+v, want %+v", tc.tglLahir, tc.sekarang.Format("2006-01-02"), got, tc.want)
			}
		})
	}
}

func TestFormatUmur_EmptyZeroAndFutureReturnEmptyString(t *testing.T) {
	future := time.Now().AddDate(0, 0, 2).Format("2006-01-02")
	for _, input := range []string{"", "   ", "0000-00-00", "invalid-date", future} {
		if got := FormatUmur(input); got != "" {
			t.Errorf("FormatUmur(%q) = %q, expected empty string", input, got)
		}
	}

	today := time.Now().Format("2006-01-02")
	if got := FormatUmur(today); got != "0 Th 0 Bl 0 Hr" {
		t.Errorf("FormatUmur(%q) = %q, expected '0 Th 0 Bl 0 Hr'", today, got)
	}
}
