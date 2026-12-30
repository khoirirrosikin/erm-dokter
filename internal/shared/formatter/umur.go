package formatter

import (
	"fmt"
	"strings"
	"time"
)

type Umur struct {
	Tahun int `json:"tahun"`
	Bulan int `json:"bulan"`
	Hari  int `json:"hari"`
}

func hitungUmurPada(tglLahirStr string, sekarang time.Time) (Umur, bool) {
	trimmed := strings.TrimSpace(tglLahirStr)
	if trimmed == "" || trimmed == "0000-00-00" {
		return Umur{}, false
	}

	tglLahir, err := time.Parse("2006-01-02", trimmed)
	if err != nil {
		return Umur{}, false
	}

	y1, m1, d1 := tglLahir.Date()
	y2, m2, d2 := sekarang.Date()

	lahirDate := time.Date(y1, m1, d1, 0, 0, 0, 0, time.UTC)
	sekarangDate := time.Date(y2, m2, d2, 0, 0, 0, 0, time.UTC)
	if lahirDate.After(sekarangDate) {
		return Umur{}, false
	}

	tahun := y2 - y1
	bulan := int(m2) - int(m1)
	hari := d2 - d1

	if hari < 0 {
		bulan--
		blnSebelumnya := int(m2) - 1
		thnSebelumnya := y2
		if blnSebelumnya == 0 {
			blnSebelumnya = 12
			thnSebelumnya--
		}
		hariDiBulanLalu := time.Date(thnSebelumnya, time.Month(blnSebelumnya+1), 0, 0, 0, 0, 0, time.UTC).Day()
		anchorDay := d1
		if anchorDay > hariDiBulanLalu {
			anchorDay = hariDiBulanLalu
		}
		hari = (hariDiBulanLalu - anchorDay) + d2
	}

	if bulan < 0 {
		tahun--
		bulan += 12
	}

	if tahun < 0 {
		return Umur{}, false
	}

	return Umur{
		Tahun: tahun,
		Bulan: bulan,
		Hari:  hari,
	}, true
}

func HitungUmur(tglLahirStr string) Umur {
	u, _ := hitungUmurPada(tglLahirStr, time.Now())
	return u
}

func FormatUmur(tglLahirStr string) string {
	u, ok := hitungUmurPada(tglLahirStr, time.Now())
	if !ok {
		return ""
	}
	return fmt.Sprintf("%d Th %d Bl %d Hr", u.Tahun, u.Bulan, u.Hari)
}
