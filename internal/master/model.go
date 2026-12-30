package master

import (
	"math"
	"strings"
	"time"
	"unicode/utf8"

	"erm-dokter/internal/shared/apperror"
)

const (
	defaultMasterICDLimit = 20
	maxMasterICDLimit     = 100
	maxMasterICDPage      = 10000
)

type ItemMaster struct {
	Kode string `json:"kode"`
	Nama string `json:"nama"`
}

type Penjamin struct {
	ItemMaster
}

type Depo struct {
	ItemMaster
}

type Poliklinik struct {
	ItemMaster
}

type Bangsal struct {
	ItemMaster
}

type KelasKamar struct {
	ItemMaster
}

type ICD10 struct {
	ItemMaster
}

type ICD9 struct {
	ItemMaster
}

type FilterMasterICD struct {
	Keyword string `json:"keyword,omitempty"`
	Page    int    `json:"page,omitempty"`
	Limit   int    `json:"limit,omitempty"`
}

func (f *FilterMasterICD) Sanitize() {
	if f.Page <= 0 {
		f.Page = 1
	} else if f.Page > maxMasterICDPage {
		f.Page = maxMasterICDPage
	}
	if f.Limit <= 0 {
		f.Limit = defaultMasterICDLimit
	} else if f.Limit > maxMasterICDLimit {
		f.Limit = maxMasterICDLimit
	}
	f.Keyword = strings.TrimSpace(f.Keyword)
}

func (f FilterMasterICD) Offset() int {
	if f.Page <= 1 || f.Limit <= 0 {
		return 0
	}
	pageMinusOne := int64(f.Page - 1)
	limit64 := int64(f.Limit)
	if pageMinusOne > int64(math.MaxInt)/limit64 {
		return math.MaxInt
	}
	return int(pageMinusOne * limit64)
}

func (f FilterMasterICD) Validate() *apperror.ValidationError {
	errs := make(map[string]string)

	keyword := strings.TrimSpace(f.Keyword)
	if keyword != "" && utf8.RuneCountInString(keyword) < 3 {
		errs["keyword"] = "Kata kunci pencarian minimal 3 karakter"
	}

	if len(errs) > 0 {
		return apperror.NewValidationError(errs)
	}
	return nil
}

type SyncICDResult struct {
	TotalICD10 int       `json:"total_icd10"`
	TotalICD9  int       `json:"total_icd9"`
	SyncedAt   time.Time `json:"synced_at"`
}
