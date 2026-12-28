package diagnosa

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"erm-dokter/internal/shared"
)

type memDiagItem struct {
	kode           string
	prioritas      int
	statusPenyakit string
}

type memDiagStore struct {
	mu       sync.Mutex
	diagnosa []memDiagItem
	prosedur []memDiagItem
}

func (s *memDiagStore) snapshot(table string) []memDiagItem {
	src := s.diagnosa
	if table == "prosedur_pasien" {
		src = s.prosedur
	}
	cp := make([]memDiagItem, len(src))
	copy(cp, src)
	sort.Slice(cp, func(i, j int) bool {
		if cp[i].prioritas != cp[j].prioritas {
			return cp[i].prioritas < cp[j].prioritas
		}
		return cp[i].kode < cp[j].kode
	})
	return cp
}

func (s *memDiagStore) replace(table string, items []memDiagItem) {
	cp := make([]memDiagItem, len(items))
	copy(cp, items)
	if table == "prosedur_pasien" {
		s.prosedur = cp
	} else {
		s.diagnosa = cp
	}
}

type memDiagDriver struct {
	store *memDiagStore
}

func (d *memDiagDriver) Open(_ string) (driver.Conn, error) {
	return &memDiagConn{store: d.store}, nil
}

type memDiagConn struct {
	store *memDiagStore
	inTx  bool
	txD   []memDiagItem
	txP   []memDiagItem
}

func (c *memDiagConn) Prepare(_ string) (driver.Stmt, error) { return nil, driver.ErrSkip }
func (c *memDiagConn) Close() error                          { return nil }

func (c *memDiagConn) Begin() (driver.Tx, error) {
	c.store.mu.Lock()
	c.txD = c.store.snapshot("diagnosa_pasien")
	c.txP = c.store.snapshot("prosedur_pasien")
	c.store.mu.Unlock()
	c.inTx = true
	return c, nil
}

func (c *memDiagConn) Commit() error {
	if c.inTx {
		c.store.mu.Lock()
		c.store.replace("diagnosa_pasien", c.txD)
		c.store.replace("prosedur_pasien", c.txP)
		c.store.mu.Unlock()
		c.inTx = false
	}
	return nil
}

func (c *memDiagConn) Rollback() error {
	c.inTx = false
	c.txD = nil
	c.txP = nil
	return nil
}

func (c *memDiagConn) activeSlice(table string) *[]memDiagItem {
	if c.inTx {
		if table == "prosedur_pasien" {
			return &c.txP
		}
		return &c.txD
	}
	if table == "prosedur_pasien" {
		return &c.store.prosedur
	}
	return &c.store.diagnosa
}

func detectTable(query string) string {
	if strings.Contains(query, "prosedur_pasien") {
		return "prosedur_pasien"
	}
	return "diagnosa_pasien"
}

func (c *memDiagConn) QueryContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Rows, error) {
	table := detectTable(query)
	list := append([]memDiagItem(nil), (*c.activeSlice(table))...)
	sort.Slice(list, func(i, j int) bool {
		if list[i].prioritas != list[j].prioritas {
			return list[i].prioritas < list[j].prioritas
		}
		return list[i].kode < list[j].kode
	})

	if strings.Contains(query, "COUNT(DISTINCT prioritas)") {
		seen := make(map[int]bool, len(list))
		minP, maxP := 0, 0
		for i, it := range list {
			seen[it.prioritas] = true
			if i == 0 || it.prioritas < minP {
				minP = it.prioritas
			}
			if i == 0 || it.prioritas > maxP {
				maxP = it.prioritas
			}
		}
		return &memDiagRows{
			cols: []string{"total", "distinct_prio", "min_prio", "max_prio"},
			data: [][]driver.Value{{int64(len(list)), int64(len(seen)), int64(minP), int64(maxP)}},
		}, nil
	}

	data := make([][]driver.Value, len(list))
	for i, it := range list {
		data[i] = []driver.Value{it.kode, int64(it.prioritas)}
	}
	return &memDiagRows{cols: []string{"kode", "prioritas"}, data: data}, nil
}

func (c *memDiagConn) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	table := detectTable(query)
	slicePtr := c.activeSlice(table)
	q := strings.TrimSpace(query)

	switch {
	case strings.HasPrefix(q, "INSERT INTO"):
		kode := fmt.Sprint(args[1].Value)
		prio := int(args[3].Value.(int64))
		stPenyakit := ""
		if len(args) >= 5 && args[4].Value != nil {
			stPenyakit = fmt.Sprint(args[4].Value)
		}
		*slicePtr = append(*slicePtr, memDiagItem{kode: kode, prioritas: prio, statusPenyakit: stPenyakit})
		return driver.RowsAffected(1), nil

	case strings.HasPrefix(q, "UPDATE") && strings.Contains(q, "prioritas = ?, status_penyakit = ?"):
		prio := int(args[0].Value.(int64))
		stPenyakit := fmt.Sprint(args[1].Value)
		kode := fmt.Sprint(args[3].Value)
		for i := range *slicePtr {
			if strings.EqualFold((*slicePtr)[i].kode, kode) {
				(*slicePtr)[i].prioritas = prio
				(*slicePtr)[i].statusPenyakit = stPenyakit
				return driver.RowsAffected(1), nil
			}
		}
		return driver.RowsAffected(0), nil

	case strings.HasPrefix(q, "UPDATE") && strings.Contains(q, "SET prioritas = ?"):
		prio := int(args[0].Value.(int64))
		kode := fmt.Sprint(args[2].Value)
		for i := range *slicePtr {
			if strings.EqualFold((*slicePtr)[i].kode, kode) {
				(*slicePtr)[i].prioritas = prio
				return driver.RowsAffected(1), nil
			}
		}
		return driver.RowsAffected(0), nil

	case strings.HasPrefix(q, "UPDATE") && strings.Contains(q, "SET status_penyakit = ?"):
		stPenyakit := fmt.Sprint(args[0].Value)
		kode := fmt.Sprint(args[2].Value)
		for i := range *slicePtr {
			if strings.EqualFold((*slicePtr)[i].kode, kode) {
				(*slicePtr)[i].statusPenyakit = stPenyakit
				return driver.RowsAffected(1), nil
			}
		}
		return driver.RowsAffected(0), nil

	case strings.HasPrefix(q, "DELETE FROM"):
		kode := fmt.Sprint(args[1].Value)
		for i := range *slicePtr {
			if strings.EqualFold((*slicePtr)[i].kode, kode) {
				*slicePtr = append((*slicePtr)[:i], (*slicePtr)[i+1:]...)
				return driver.RowsAffected(1), nil
			}
		}
		return driver.RowsAffected(0), nil
	}

	return nil, fmt.Errorf("unexpected SQL in memDiagConn: %s", q)
}

type memDiagRows struct {
	cols []string
	data [][]driver.Value
	idx  int
}

func (r *memDiagRows) Columns() []string { return r.cols }
func (r *memDiagRows) Close() error      { return nil }
func (r *memDiagRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.data) {
		return io.EOF
	}
	copy(dest, r.data[r.idx])
	r.idx++
	return nil
}

var diagDriverSeq atomic.Uint64

func openMemDiagnosaDB(t *testing.T, initialDiagnosa []memDiagItem, initialProsedur []memDiagItem) (*sql.DB, *memDiagStore) {
	t.Helper()
	store := &memDiagStore{
		diagnosa: append([]memDiagItem(nil), initialDiagnosa...),
		prosedur: append([]memDiagItem(nil), initialProsedur...),
	}
	name := fmt.Sprintf("diagnosa_mem_%d", diagDriverSeq.Add(1))
	sql.Register(name, &memDiagDriver{store: store})
	db, err := sql.Open(name, "")
	if err != nil {
		t.Fatalf("failed to open mem diagnosa db: %v", err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	return db, store
}

func TestRepository_PrioritasAutoShiftAndFullReorder(t *testing.T) {
	ctx := context.Background()
	const noRawat = "2026/11/26/000001"

	t.Run("TambahDiagnosa dengan prioritas eksplisit 1 menggeser item eksisting menjadi 1..N+1", func(t *testing.T) {
		db, store := openMemDiagnosaDB(t, []memDiagItem{
			{kode: "I10", prioritas: 1, statusPenyakit: "Lama"},
			{kode: "E11.9", prioritas: 2, statusPenyakit: "Baru"},
		}, nil)
		repo := NewRepository(db)

		err := repo.TambahDiagnosa(ctx, DiagnosaPasien{
			NoRawat:        noRawat,
			Kode:           "J06.9",
			Status:         shared.StatusLanjutRawatJalan,
			Prioritas:      1,
			StatusPenyakit: "Baru",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		got := store.snapshot("diagnosa_pasien")
		if len(got) != 3 || got[0].kode != "J06.9" || got[0].prioritas != 1 ||
			got[1].kode != "I10" || got[1].prioritas != 2 ||
			got[2].kode != "E11.9" || got[2].prioritas != 3 {
			t.Fatalf("expected [J06.9:1, I10:2, E11.9:3], got %+v", got)
		}

		dupErr := repo.TambahDiagnosa(ctx, DiagnosaPasien{
			NoRawat:   noRawat,
			Kode:      "i10",
			Status:    shared.StatusLanjutRawatJalan,
			Prioritas: 1,
		})
		if !errors.Is(dupErr, ErrDuplikasiKode) {
			t.Fatalf("expected case-insensitive ErrDuplikasiKode, got %v", dupErr)
		}
	})

	t.Run("UpdateDiagnosa memindahkan item ke prioritas 1 dan menggeser item lain tanpa duplikasi", func(t *testing.T) {
		db, store := openMemDiagnosaDB(t, []memDiagItem{
			{kode: "A01", prioritas: 1, statusPenyakit: "Baru"},
			{kode: "B02", prioritas: 2, statusPenyakit: "Baru"},
			{kode: "C03", prioritas: 3, statusPenyakit: "Baru"},
		}, nil)
		repo := NewRepository(db)

		prio1 := 1
		if err := repo.UpdateDiagnosa(ctx, noRawat, "c03", shared.StatusLanjutRawatJalan, &prio1, "Lama"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		got := store.snapshot("diagnosa_pasien")
		if len(got) != 3 ||
			got[0].kode != "C03" || got[0].prioritas != 1 || got[0].statusPenyakit != "Lama" ||
			got[1].kode != "A01" || got[1].prioritas != 2 ||
			got[2].kode != "B02" || got[2].prioritas != 3 {
			t.Fatalf("expected [C03:1(Lama), A01:2, B02:3], got %+v", got)
		}
	})

	t.Run("HapusDiagnosa pada prioritas 1 merapatkan kembali sisa urutan ke 1..N", func(t *testing.T) {
		db, store := openMemDiagnosaDB(t, []memDiagItem{
			{kode: "A01", prioritas: 1},
			{kode: "B02", prioritas: 2},
			{kode: "C03", prioritas: 3},
		}, nil)
		repo := NewRepository(db)

		if err := repo.HapusDiagnosa(ctx, noRawat, "A01", shared.StatusLanjutRawatJalan); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		got := store.snapshot("diagnosa_pasien")
		if len(got) != 2 || got[0].kode != "B02" || got[0].prioritas != 1 || got[1].kode != "C03" || got[1].prioritas != 2 {
			t.Fatalf("expected remaining compacted to [B02:1, C03:2], got %+v", got)
		}
	})

	t.Run("ReorderDiagnosa menolak subset parsial, menolak kode asing, dan menerima set penuh case-insensitive", func(t *testing.T) {
		db, store := openMemDiagnosaDB(t, []memDiagItem{
			{kode: "A01", prioritas: 1},
			{kode: "B02", prioritas: 2},
			{kode: "C03", prioritas: 3},
		}, nil)
		repo := NewRepository(db)

		partialErr := repo.ReorderDiagnosa(ctx, noRawat, shared.StatusLanjutRawatJalan, []ReorderItemRequest{
			{Kode: "C03", Prioritas: 1},
		})
		if !errors.Is(partialErr, ErrReorderTidakLengkap) {
			t.Fatalf("expected ErrReorderTidakLengkap on partial reorder, got %v", partialErr)
		}
		afterPartial := store.snapshot("diagnosa_pasien")
		if afterPartial[0].kode != "A01" || afterPartial[2].kode != "C03" {
			t.Fatalf("expected partial reorder rolled back cleanly, got %+v", afterPartial)
		}

		unknownErr := repo.ReorderDiagnosa(ctx, noRawat, shared.StatusLanjutRawatJalan, []ReorderItemRequest{
			{Kode: "A01", Prioritas: 1},
			{Kode: "B02", Prioritas: 2},
			{Kode: "Z99", Prioritas: 3},
		})
		if !errors.Is(unknownErr, sql.ErrNoRows) {
			t.Fatalf("expected sql.ErrNoRows for unknown code, got %v", unknownErr)
		}

		if err := repo.ReorderDiagnosa(ctx, noRawat, shared.StatusLanjutRawatJalan, []ReorderItemRequest{
			{Kode: "c03", Prioritas: 1},
			{Kode: "a01", Prioritas: 2},
			{Kode: "b02", Prioritas: 3},
		}); err != nil {
			t.Fatalf("expected full case-insensitive reorder to succeed, got %v", err)
		}
		got := store.snapshot("diagnosa_pasien")
		if got[0].kode != "C03" || got[0].prioritas != 1 || got[1].kode != "A01" || got[1].prioritas != 2 || got[2].kode != "B02" || got[2].prioritas != 3 {
			t.Fatalf("unexpected final order: %+v", got)
		}
	})
}
