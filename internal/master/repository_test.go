package master

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"io"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

type stubMasterCall struct {
	query string
	args  []driver.NamedValue
}

type stubMasterDriver struct {
	mu      sync.Mutex
	calls   []stubMasterCall
	handler func(query string, args []driver.NamedValue) (driver.Rows, error)
}

func (d *stubMasterDriver) Open(_ string) (driver.Conn, error) {
	return &stubMasterConn{drv: d}, nil
}

type stubMasterConn struct {
	drv *stubMasterDriver
}

func (c *stubMasterConn) Prepare(_ string) (driver.Stmt, error) { return nil, driver.ErrSkip }
func (c *stubMasterConn) Close() error                          { return nil }
func (c *stubMasterConn) Begin() (driver.Tx, error)             { return nil, driver.ErrSkip }

func (c *stubMasterConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	copied := make([]driver.NamedValue, len(args))
	copy(copied, args)
	c.drv.mu.Lock()
	c.drv.calls = append(c.drv.calls, stubMasterCall{query: query, args: copied})
	c.drv.mu.Unlock()
	return c.drv.handler(query, args)
}

type stubMasterRows struct {
	cols []string
	data [][]driver.Value
	idx  int
}

func (r *stubMasterRows) Columns() []string { return r.cols }
func (r *stubMasterRows) Close() error      { return nil }
func (r *stubMasterRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.data) {
		return io.EOF
	}
	copy(dest, r.data[r.idx])
	r.idx++
	return nil
}

var masterDriverSeq atomic.Uint64

func openStubMasterDB(t *testing.T, handler func(query string, args []driver.NamedValue) (driver.Rows, error)) (*sql.DB, *stubMasterDriver) {
	t.Helper()
	drv := &stubMasterDriver{handler: handler}
	name := fmt.Sprintf("master_stub_%d", masterDriverSeq.Add(1))
	sql.Register(name, drv)
	db, err := sql.Open(name, "")
	if err != nil {
		t.Fatalf("failed to open stub db: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db, drv
}

func TestDaftarDepo_ParameterizedAndActiveFilter(t *testing.T) {
	t.Run("empty kodeDepo returns empty non-nil slice without querying DB", func(t *testing.T) {
		db, drv := openStubMasterDB(t, func(query string, _ []driver.NamedValue) (driver.Rows, error) {
			t.Fatalf("unexpected query when kodeDepo is empty: %s", query)
			return nil, nil
		})

		repo := NewRepository(db)
		list, err := repo.DaftarDepo(context.Background())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if list == nil || len(list) != 0 {
			t.Fatalf("expected empty non-nil slice, got %+v", list)
		}
		if len(drv.calls) != 0 {
			t.Fatalf("expected 0 DB calls, got %d", len(drv.calls))
		}
	})

	t.Run("uses bound IN placeholders and status = '1' with deduplication", func(t *testing.T) {
		db, drv := openStubMasterDB(t, func(_ string, _ []driver.NamedValue) (driver.Rows, error) {
			return &stubMasterRows{
				cols: []string{"kode", "nama"},
				data: [][]driver.Value{
					{"DPRI", "Depo Rawat Inap"},
					{"DPRJ", "Depo Rawat Jalan"},
				},
			}, nil
		})

		repo := NewRepository(db, " DPRJ ", "DPRI", "DPRJ", "")
		list, err := repo.DaftarDepo(context.Background())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(list) != 2 {
			t.Fatalf("expected 2 items, got %d", len(list))
		}
		if len(drv.calls) != 1 {
			t.Fatalf("expected 1 DB call, got %d", len(drv.calls))
		}
		q := drv.calls[0].query
		if !strings.Contains(q, "WHERE status = '1' AND kd_bangsal IN (?,?)") || !strings.Contains(q, "COALESCE(nm_bangsal, '')") {
			t.Fatalf("unexpected query: %s", q)
		}
		if len(drv.calls[0].args) != 2 || drv.calls[0].args[0].Value != "DPRJ" || drv.calls[0].args[1].Value != "DPRI" {
			t.Fatalf("expected bound args [DPRJ DPRI], got %+v", drv.calls[0].args)
		}
	})
}

func TestFetchAllICD_UsesCoalesce(t *testing.T) {
	db, drv := openStubMasterDB(t, func(_ string, _ []driver.NamedValue) (driver.Rows, error) {
		return &stubMasterRows{
			cols: []string{"kode", "nama"},
			data: [][]driver.Value{{"A00", ""}},
		}, nil
	})

	repo := NewRepository(db, "DPRJ")
	if _, err := repo.FetchAllICD10(context.Background()); err != nil {
		t.Fatalf("FetchAllICD10 failed: %v", err)
	}
	if _, err := repo.FetchAllICD9(context.Background()); err != nil {
		t.Fatalf("FetchAllICD9 failed: %v", err)
	}
	if len(drv.calls) != 2 {
		t.Fatalf("expected 2 calls, got %d", len(drv.calls))
	}
	if !strings.Contains(drv.calls[0].query, "COALESCE(nm_penyakit, '')") {
		t.Errorf("expected COALESCE(nm_penyakit, '') in FetchAllICD10: %s", drv.calls[0].query)
	}
	if !strings.Contains(drv.calls[1].query, "COALESCE(deskripsi_panjang, '')") {
		t.Errorf("expected COALESCE(deskripsi_panjang, '') in FetchAllICD9: %s", drv.calls[1].query)
	}
}

