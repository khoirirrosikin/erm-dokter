package auth

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"io"
	"strings"
	"sync/atomic"
	"testing"
)

type stubAuthDriver struct {
	lastQuery string
	rows      [][]driver.Value
}

func (d *stubAuthDriver) Open(_ string) (driver.Conn, error) {
	return &stubAuthConn{drv: d}, nil
}

type stubAuthConn struct {
	drv *stubAuthDriver
}

func (c *stubAuthConn) Prepare(_ string) (driver.Stmt, error) { return nil, driver.ErrSkip }
func (c *stubAuthConn) Close() error                          { return nil }
func (c *stubAuthConn) Begin() (driver.Tx, error)             { return nil, driver.ErrSkip }

func (c *stubAuthConn) QueryContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Rows, error) {
	c.drv.lastQuery = query
	return &stubAuthRows{data: c.drv.rows}, nil
}

type stubAuthRows struct {
	data [][]driver.Value
	idx  int
}

func (r *stubAuthRows) Columns() []string { return []string{"kode_dokter", "nama_user"} }
func (r *stubAuthRows) Close() error      { return nil }
func (r *stubAuthRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.data) {
		return io.EOF
	}
	copy(dest, r.data[r.idx])
	r.idx++
	return nil
}

var authDriverSeq atomic.Uint64

func TestVerifikasiLogin_FiltersActiveDoctorAndCoalescesName(t *testing.T) {
	drv := &stubAuthDriver{
		rows: [][]driver.Value{{"DK001", ""}},
	}
	name := fmt.Sprintf("auth_stub_%d", authDriverSeq.Add(1))
	sql.Register(name, drv)
	db, err := sql.Open(name, "")
	if err != nil {
		t.Fatalf("failed to open stub db: %v", err)
	}
	defer db.Close()

	repo := NewRepository(db, "user-key", "pass-key")
	u, err := repo.VerifikasiLogin(context.Background(), "DK001", "secret")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if u == nil || u.IDUser != "DK001" {
		t.Fatalf("unexpected user: %+v", u)
	}
	if !strings.Contains(drv.lastQuery, "AND d.status = '1'") {
		t.Errorf("expected active doctor filter AND d.status = '1', got: %s", drv.lastQuery)
	}
	if !strings.Contains(drv.lastQuery, "COALESCE(d.nm_dokter, '')") {
		t.Errorf("expected COALESCE(d.nm_dokter, ''), got: %s", drv.lastQuery)
	}
}

