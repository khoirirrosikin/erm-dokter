package master

import (
	"context"
	"errors"
	"math"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestPaginateSlice_GuardsAndOverflow(t *testing.T) {
	items := []int{1, 2, 3, 4, 5}

	if got := paginateSlice(items, -1, 2); len(got) != 0 {
		t.Errorf("negative offset expected empty, got %v", got)
	}
	if got := paginateSlice(items, 5, 2); len(got) != 0 {
		t.Errorf("offset == total expected empty, got %v", got)
	}
	if got := paginateSlice(items, 0, 0); len(got) != 0 {
		t.Errorf("zero limit expected empty, got %v", got)
	}
	if got := paginateSlice(items, 0, -10); len(got) != 0 {
		t.Errorf("negative limit expected empty, got %v", got)
	}
	if got := paginateSlice(items, 2, math.MaxInt); len(got) != 3 || got[0] != 3 || got[2] != 5 {
		t.Errorf("overflow end expected [3 4 5], got %v", got)
	}
}

func TestFilterMasterICD_SanitizeOffsetAndValidate(t *testing.T) {
	f := FilterMasterICD{Page: 999999, Limit: 500, Keyword: "  stroke  "}
	f.Sanitize()
	if f.Page != maxMasterICDPage {
		t.Errorf("expected Page clamped to %d, got %d", maxMasterICDPage, f.Page)
	}
	if f.Limit != maxMasterICDLimit {
		t.Errorf("expected Limit clamped to %d, got %d", maxMasterICDLimit, f.Limit)
	}
	if f.Keyword != "stroke" {
		t.Errorf("expected trimmed Keyword 'stroke', got %q", f.Keyword)
	}

	overflowFilter := FilterMasterICD{Page: math.MaxInt, Limit: 100}
	if got := overflowFilter.Offset(); got != math.MaxInt {
		t.Errorf("expected Offset() overflow guard to return math.MaxInt, got %d", got)
	}

	negFilter := FilterMasterICD{Page: -3, Limit: 20}
	if got := negFilter.Offset(); got != 0 {
		t.Errorf("expected Offset() for negative page to be 0, got %d", got)
	}

	// Untrimmed short keyword must fail validation
	if err := (FilterMasterICD{Keyword: "  ab  "}).Validate(); err == nil {
		t.Error("expected validation error for trimmed 2-char keyword")
	}
	// Whitespace-only keyword is empty and passes validation
	if err := (FilterMasterICD{Keyword: "   "}).Validate(); err != nil {
		t.Errorf("expected whitespace-only keyword to pass validation, got %v", err)
	}
	// 2 multi-byte runes (4 bytes) must fail validation because rune count < 3
	if err := (FilterMasterICD{Keyword: "éé"}).Validate(); err == nil {
		t.Error("expected validation error for 2-rune multi-byte keyword (4 bytes)")
	}
	// 3 multi-byte runes must pass validation
	if err := (FilterMasterICD{Keyword: "ééé"}).Validate(); err != nil {
		t.Errorf("expected 3-rune multi-byte keyword to pass validation, got %v", err)
	}
}

type syncTestRepo struct {
	mu           sync.Mutex
	icd10        []ICD10
	icd9         []ICD9
	err          error
	fetch10Calls atomic.Int32
	fetch9Calls  atomic.Int32
	onFetch10    func()
}

func (r *syncTestRepo) DaftarPenjamin(context.Context) ([]Penjamin, error)        { return nil, nil }
func (r *syncTestRepo) DaftarDepo(context.Context) ([]Depo, error)                { return nil, nil }
func (r *syncTestRepo) DaftarPoliklinik(context.Context) ([]Poliklinik, error)    { return nil, nil }
func (r *syncTestRepo) DaftarBangsal(context.Context) ([]Bangsal, error)          { return nil, nil }
func (r *syncTestRepo) DaftarKelas(context.Context) ([]KelasKamar, error)         { return nil, nil }
func (r *syncTestRepo) DaftarICD10(context.Context, FilterMasterICD) ([]ICD10, int, error) {
	return nil, 0, nil
}
func (r *syncTestRepo) DaftarICD9(context.Context, FilterMasterICD) ([]ICD9, int, error) {
	return nil, 0, nil
}
func (r *syncTestRepo) CekKeberadaanICD10(context.Context, []string) (map[string]bool, error) {
	return nil, nil
}
func (r *syncTestRepo) CekKeberadaanICD9(context.Context, []string) (map[string]bool, error) {
	return nil, nil
}
func (r *syncTestRepo) FetchAllICD10(context.Context) ([]ICD10, error) {
	r.fetch10Calls.Add(1)
	if r.onFetch10 != nil {
		r.onFetch10()
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.err != nil {
		return nil, r.err
	}
	return r.icd10, nil
}
func (r *syncTestRepo) FetchAllICD9(context.Context) ([]ICD9, error) {
	r.fetch9Calls.Add(1)
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.err != nil {
		return nil, r.err
	}
	return r.icd9, nil
}

func TestSyncICD_CoalescingAndCooldown(t *testing.T) {
	repo := &syncTestRepo{
		icd10: []ICD10{{ItemMaster: ItemMaster{Kode: "A09", Nama: "Diare"}}},
		icd9:  []ICD9{{ItemMaster: ItemMaster{Kode: "87.03", Nama: "CT Head"}}},
	}

	entered := make(chan struct{}, 1)
	release := make(chan struct{})
	var gateActive atomic.Bool
	gateActive.Store(true)
	repo.onFetch10 = func() {
		if gateActive.Load() {
			select {
			case entered <- struct{}{}:
			default:
			}
			<-release
		}
	}

	svc := newServiceWithConfig(repo, nil, time.Hour, 40*time.Millisecond)

	const workers = 15
	var wg sync.WaitGroup
	wg.Add(workers)
	errCh := make(chan error, workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			res, err := svc.SyncICD(context.Background())
			if err != nil {
				errCh <- err
				return
			}
			if res == nil || res.TotalICD10 != 1 || res.TotalICD9 != 1 {
				errCh <- errors.New("unexpected sync result")
			}
		}()
	}

	select {
	case <-entered:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for SyncICD to enter FetchAllICD10")
	}
	time.Sleep(15 * time.Millisecond)
	close(release)
	wg.Wait()
	close(errCh)

	for err := range errCh {
		t.Fatalf("unexpected error from parallel SyncICD: %v", err)
	}
	if got := repo.fetch10Calls.Load(); got != 1 {
		t.Fatalf("expected 1 coalesced FetchAllICD10 call across %d parallel callers, got %d", workers, got)
	}

	// Call again immediately within cooldown -> must NOT hit DB again
	gateActive.Store(false)
	resCooldown, err := svc.SyncICD(context.Background())
	if err != nil || resCooldown.TotalICD10 != 1 {
		t.Fatalf("expected cached result during cooldown, got res=%+v err=%v", resCooldown, err)
	}
	if got := repo.fetch10Calls.Load(); got != 1 {
		t.Fatalf("expected cooldown to prevent second DB fetch, got %d calls", got)
	}

	// After cooldown expires -> must hit DB again
	time.Sleep(50 * time.Millisecond)
	repo.mu.Lock()
	repo.icd10 = append(repo.icd10, ICD10{ItemMaster: ItemMaster{Kode: "I10", Nama: "Hipertensi"}})
	repo.mu.Unlock()

	resAfter, err := svc.SyncICD(context.Background())
	if err != nil || resAfter.TotalICD10 != 2 {
		t.Fatalf("expected refreshed result after cooldown, got res=%+v err=%v", resAfter, err)
	}
	if got := repo.fetch10Calls.Load(); got != 2 {
		t.Fatalf("expected 2nd DB fetch after cooldown expiry, got %d", got)
	}
}

func TestSyncICD_FailedSyncDoesNotActivateCooldown(t *testing.T) {
	repo := &syncTestRepo{
		err: errors.New("temporary db error"),
	}
	svc := newServiceWithConfig(repo, nil, time.Hour, 30*time.Second)

	if _, err := svc.SyncICD(context.Background()); err == nil {
		t.Fatal("expected initial error")
	}

	repo.mu.Lock()
	repo.err = nil
	repo.icd10 = []ICD10{{ItemMaster: ItemMaster{Kode: "J00", Nama: "Nasopharyngitis"}}}
	repo.mu.Unlock()

	res, err := svc.SyncICD(context.Background())
	if err != nil {
		t.Fatalf("expected retry after failed sync not to be blocked by cooldown, got err=%v", err)
	}
	if res.TotalICD10 != 1 {
		t.Fatalf("expected TotalICD10=1, got %d", res.TotalICD10)
	}
	if got := repo.fetch10Calls.Load(); got != 2 {
		t.Fatalf("expected 2 FetchAllICD10 calls, got %d", got)
	}
}
