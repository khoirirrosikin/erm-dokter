package pemeriksaan

import (
	"strings"

	"erm-dokter/internal/shared"
)

type Kesadaran string

const (
	KesadaranComposMentis Kesadaran = "Compos Mentis"
	KesadaranSomnolence   Kesadaran = "Somnolence"
	KesadaranSopor        Kesadaran = "Sopor"
	KesadaranComa         Kesadaran = "Coma"
	KesadaranAlert        Kesadaran = "Alert"
	KesadaranConfusion    Kesadaran = "Confusion"
	KesadaranVoice        Kesadaran = "Voice"
	KesadaranPain         Kesadaran = "Pain"
	KesadaranUnresponsive Kesadaran = "Unresponsive"
	KesadaranApatis       Kesadaran = "Apatis"
	KesadaranDelirium     Kesadaran = "Delirium"
	KesadaranUndersedasi  Kesadaran = "Undersedasi"
	KesadaranStrip        Kesadaran = "-"

	KesadaranSomnolen = KesadaranSomnolence
	KesadaranKoma     = KesadaranComa
)

var ListKesadaran = []Kesadaran{
	KesadaranComposMentis,
	KesadaranSomnolence,
	KesadaranSopor,
	KesadaranComa,
	KesadaranAlert,
	KesadaranConfusion,
	KesadaranVoice,
	KesadaranPain,
	KesadaranUnresponsive,
	KesadaranApatis,
	KesadaranDelirium,
}

var ListKesadaranRanap = []Kesadaran{
	KesadaranComposMentis,
	KesadaranSomnolence,
	KesadaranSopor,
	KesadaranComa,
	KesadaranAlert,
	KesadaranConfusion,
	KesadaranVoice,
	KesadaranPain,
	KesadaranUnresponsive,
	KesadaranApatis,
	KesadaranDelirium,
	KesadaranUndersedasi,
	KesadaranStrip,
}

func (k Kesadaran) Normalize() Kesadaran {
	trimmed := strings.TrimSpace(string(k))
	if trimmed == "" {
		return ""
	}
	if strings.EqualFold(trimmed, "Somnolen") {
		return KesadaranSomnolence
	}
	if strings.EqualFold(trimmed, "Koma") {
		return KesadaranComa
	}
	for _, item := range ListKesadaranRanap {
		if strings.EqualFold(trimmed, string(item)) {
			return item
		}
	}
	return Kesadaran(trimmed)
}

func (k Kesadaran) IsValid() bool {
	return k.IsValidForStatus(shared.StatusLanjutRawatJalan)
}

func (k Kesadaran) IsValidForStatus(statusLanjut shared.StatusLanjut) bool {
	daftar := ListKesadaran
	if statusLanjut == shared.StatusLanjutRawatInap {
		daftar = ListKesadaranRanap
	}
	for _, item := range daftar {
		if k == item {
			return true
		}
	}
	return false
}
