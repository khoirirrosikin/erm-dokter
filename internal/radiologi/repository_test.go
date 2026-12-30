package radiologi

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"strings"
	"sync/atomic"
	"testing"

	mysqlDriver "github.com/go-sql-driver/mysql"

	"erm-dokter/internal/shared"
)

type txTrackerDriver struct {
	attempt    atomic.Int32
	rollbacks  atomic.Int32
	commits    atomic.Int32
	stmtOpens  atomic.Int32
	stmtCloses atomic.Int32

	queryFn  func(attempt int, query string, args []driver.NamedValue) ([]string, [][]driver.Value, error)
	execFn   func(attempt int, query string, args []driver.NamedValue) error
	stmtExec func(attempt int, query string, args []driver.NamedValue) error
}

func (d *txTrackerDriver) Connect(context.Context) (driver.Conn, error) {
	return &txTrackerConn{drv: d}, nil
}
func (d *txTrackerDriver) Driver() driver.Driver { return nil }

type txTrackerConn struct {
	drv        *txTrackerDriver
	curAttempt int
}

func (c *txTrackerConn) Close() error { return nil }

func (c *txTrackerConn) Begin() (driver.Tx, error) {
	c.curAttempt = int(c.drv.attempt.Add(1))
	return &txTrackerTx{drv: c.drv}, nil
}

func (c *txTrackerConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	cols, rows, err := c.drv.queryFn(c.curAttempt, query, args)
	if err != nil {
		return nil, err
	}
	return &txTrackerRows{cols: cols, rows: rows}, nil
}

func (c *txTrackerConn) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	if c.drv.execFn != nil {
		if err := c.drv.execFn(c.curAttempt, query, args); err != nil {
			return nil, err
		}
	}
	return driver.RowsAffected(1), nil
}

func (c *txTrackerConn) Prepare(query string) (driver.Stmt, error) {
	c.drv.stmtOpens.Add(1)
	return &txTrackerStmt{drv: c.drv, attempt: c.curAttempt, query: query}, nil
}

type txTrackerTx struct {
	drv  *txTrackerDriver
	done bool
}

func (t *txTrackerTx) Commit() error {
	t.done = true
	t.drv.commits.Add(1)
	return nil
}

func (t *txTrackerTx) Rollback() error {
	if !t.done {
		t.done = true
		t.drv.rollbacks.Add(1)
	}
	return nil
}

type txTrackerStmt struct {
	drv     *txTrackerDriver
	attempt int
	query   string
}

func (s *txTrackerStmt) Close() error {
	s.drv.stmtCloses.Add(1)
	return nil
}
func (s *txTrackerStmt) NumInput() int { return -1 }
func (s *txTrackerStmt) Exec([]driver.Value) (driver.Result, error) {
	return nil, errors.New("unexpected Exec without context")
}
func (s *txTrackerStmt) Query([]driver.Value) (driver.Rows, error) {
	return nil, errors.New("unexpected Query")
}
func (s *txTrackerStmt) ExecContext(_ context.Context, args []driver.NamedValue) (driver.Result, error) {
	if s.drv.stmtExec != nil {
		if err := s.drv.stmtExec(s.attempt, s.query, args); err != nil {
			return nil, err
		}
	}
	return driver.RowsAffected(1), nil
}

type txTrackerRows struct {
	cols []string
	rows [][]driver.Value
	idx  int
}

func (r *txTrackerRows) Columns() []string { return r.cols }
func (r *txTrackerRows) Close() error      { return nil }
func (r *txTrackerRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.rows) {
		return io.EOF
	}
	copy(dest, r.rows[r.idx])
	r.idx++
	return nil
}

func TestSimpanPermintaanRadiologi_RetryDeadlockAndDuplicate_CleanRollbackAndStmtClose(t *testing.T) {
	t.Run("Attempt 1 Deadlock 1213, Attempt 2 Header Duplicate 1062, Attempt 3 Child Deadlock 1213, Attempt 4 Commits", func(t *testing.T) {
		drv := &txTrackerDriver{
			queryFn: func(attempt int, query string, args []driver.NamedValue) ([]string, [][]driver.Value, error) {
				if strings.Contains(strings.ToUpper(query), "FOR UPDATE") {
					t.Fatalf("SELECT must not contain FOR UPDATE: %s", query)
				}
				if attempt == 1 {
					return nil, nil, &mysqlDriver.MySQLError{Number: 1213, Message: "Deadlock found"}
				}
				if attempt == 2 {
					return []string{"noorder"}, nil, nil
				}
				return []string{"noorder"}, [][]driver.Value{{"PR202611120001"}}, nil
			},
			execFn: func(attempt int, query string, args []driver.NamedValue) error {
				if attempt == 2 {
					return &mysqlDriver.MySQLError{Number: 1062, Message: "Duplicate entry 'PR202611120001' for key 'PRIMARY'"}
				}
				return nil
			},
			stmtExec: func(attempt int, query string, args []driver.NamedValue) error {
				if attempt == 3 {
					return &mysqlDriver.MySQLError{Number: 1213, Message: "Deadlock found on child insert"}
				}
				return nil
			},
		}

		db := sql.OpenDB(drv)
		defer db.Close()
		repo := NewRepository(db)

		orderNo, err := repo.SimpanPermintaanRadiologi(
			context.Background(),
			"2026/11/12/000001",
			"DR001",
			shared.StatusLanjutRawatJalan,
			SimpanPermintaanRadiologiRequest{
				TanggalPermintaan: "2026-11-12",
				JamPermintaan:     "10:00:00",
				DiagnosaKlinis:    "Batuk Kronis",
			},
			[]string{"RAD01", "RAD02"},
		)
		if err != nil {
			t.Fatalf("expected success on attempt 4, got error: %v", err)
		}
		if orderNo != "PR202611120002" {
			t.Fatalf("expected PR202611120002, got %q", orderNo)
		}
		if got := drv.attempt.Load(); got != 4 {
			t.Fatalf("expected 4 attempts, got %d", got)
		}
		if got := drv.rollbacks.Load(); got != 3 {
			t.Fatalf("expected 3 failed attempts rolled back, got %d", got)
		}
		if got := drv.commits.Load(); got != 1 {
			t.Fatalf("expected 1 commit, got %d", got)
		}
		if opens, closes := drv.stmtOpens.Load(), drv.stmtCloses.Load(); opens != 2 || closes != 2 {
			t.Fatalf("expected all prepared statements closed per attempt (opens=%d closes=%d)", opens, closes)
		}
	})

	t.Run("Child duplicate 1062 does NOT waste retries", func(t *testing.T) {
		drv := &txTrackerDriver{
			queryFn: func(attempt int, query string, args []driver.NamedValue) ([]string, [][]driver.Value, error) {
				return []string{"noorder"}, nil, nil
			},
			stmtExec: func(attempt int, query string, args []driver.NamedValue) error {
				return &mysqlDriver.MySQLError{Number: 1062, Message: "Duplicate entry 'RAD202611120001-RAD01' for key 'PRIMARY'"}
			},
		}

		db := sql.OpenDB(drv)
		defer db.Close()
		repo := NewRepository(db)

		_, err := repo.SimpanPermintaanRadiologi(
			context.Background(),
			"2026/11/12/000001",
			"DR001",
			shared.StatusLanjutRawatJalan,
			SimpanPermintaanRadiologiRequest{
				TanggalPermintaan: "2026-11-12",
				JamPermintaan:     "10:00:00",
				DiagnosaKlinis:    "Batuk",
			},
			[]string{"RAD01", "RAD01"},
		)
		if err == nil {
			t.Fatal("expected error for child duplicate 1062")
		}
		if got := drv.attempt.Load(); got != 1 {
			t.Fatalf("expected child duplicate 1062 to fail immediately on attempt 1 without retry, got %d attempts", got)
		}
		if got := drv.rollbacks.Load(); got != 1 {
			t.Fatalf("expected 1 rollback, got %d", got)
		}
	})
}

type radZeroAffectedDriver struct {
	queries   []string
	rollbacks atomic.Int32
}

func (d *radZeroAffectedDriver) Connect(context.Context) (driver.Conn, error) {
	return &radZeroAffectedConn{drv: d}, nil
}
func (d *radZeroAffectedDriver) Driver() driver.Driver { return nil }

type radZeroAffectedConn struct {
	drv *radZeroAffectedDriver
}

func (c *radZeroAffectedConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("unexpected Prepare after failed header guard")
}
func (c *radZeroAffectedConn) Close() error { return nil }
func (c *radZeroAffectedConn) Begin() (driver.Tx, error) {
	return &radZeroAffectedTx{drv: c.drv}, nil
}
func (c *radZeroAffectedConn) ExecContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Result, error) {
	c.drv.queries = append(c.drv.queries, query)
	return driver.RowsAffected(0), nil
}

type radZeroAffectedTx struct {
	drv *radZeroAffectedDriver
}

func (t *radZeroAffectedTx) Commit() error { return nil }
func (t *radZeroAffectedTx) Rollback() error {
	t.drv.rollbacks.Add(1)
	return nil
}

func TestRepository_UpdateAndHapusPermintaanRadiologi_AtomicUnlockedGuard(t *testing.T) {
	drv := &radZeroAffectedDriver{}
	db := sql.OpenDB(drv)
	defer db.Close()
	repo := NewRepository(db)

	err := repo.UpdatePermintaanRadiologi(context.Background(), "RAD202611160001", SimpanPermintaanRadiologiRequest{
		TanggalPermintaan: "2026-11-16",
		JamPermintaan:     "10:00:00",
		DiagnosaKlinis:    "Batuk",
	}, []string{"RAD01"})
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected sql.ErrNoRows when cashier paid concurrently, got %v", err)
	}
	if len(drv.queries) != 1 || drv.rollbacks.Load() != 1 {
		t.Fatalf("expected abort before child DELETE, got queries=%d rollbacks=%d", len(drv.queries), drv.rollbacks.Load())
	}
	if !strings.Contains(drv.queries[0], "NOT EXISTS") || !strings.Contains(drv.queries[0], "stts_bayar = 'Sudah'") || strings.Contains(strings.ToUpper(drv.queries[0]), "FOR UPDATE") {
		t.Fatalf("expected atomic stts_bayar/sampel guard without FOR UPDATE, got: %s", drv.queries[0])
	}

	err = repo.HapusPermintaanRadiologi(context.Background(), "RAD202611160001")
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected sql.ErrNoRows on guarded HapusPermintaanRadiologi, got %v", err)
	}
	if len(drv.queries) != 2 || !strings.HasPrefix(drv.queries[1], "DELETE FROM permintaan_radiologi WHERE noorder = ? AND ") {
		t.Fatalf("expected single guarded DELETE FROM permintaan_radiologi, got: %v", drv.queries)
	}
}

func TestRepository_DateFormatCoalesceGuards(t *testing.T) {
	ctx := context.Background()
	var capturedQueries []string

	drv := &txTrackerDriver{
		queryFn: func(_ int, query string, _ []driver.NamedValue) ([]string, [][]driver.Value, error) {
			capturedQueries = append(capturedQueries, query)
			if strings.Contains(query, "COUNT(") {
				return []string{"total"}, [][]driver.Value{{int64(1)}}, nil
			}
			if strings.Contains(query, "FROM permintaan_radiologi") {
				return []string{
					"no_permintaan", "no_rawat", "tanggal_permintaan", "jam_permintaan",
					"tanggal_sampel", "jam_sampel", "tanggal_hasil", "jam_hasil",
					"kd_dokter_perujuk", "nm_dokter_perujuk", "status", "informasi_tambahan", "diagnosa_klinis",
				}, nil, nil
			}
			return []string{
				"no_rawat", "kode_tindakan", "nama_tindakan", "status",
				"tanggal_periksa", "jam_periksa", "kd_dokter_perujuk", "nm_dokter_perujuk",
				"kd_dokter_radiologi", "nm_dokter_radiologi", "nip_petugas", "nama_petugas", "hasil",
			}, nil, nil
		},
	}

	db := sql.OpenDB(drv)
	defer db.Close()
	repo := NewRepository(db)

	if _, _, err := repo.DaftarHasilRadiologiKunjungan(ctx, "2026/12/28/000001", shared.StatusLanjutRawatJalan, FilterRiwayatRadiologi{Page: 1, Limit: 10}); err != nil {
		t.Fatalf("DaftarHasilRadiologiKunjungan failed: %v", err)
	}
	if _, err := repo.DetailHasilRadiologi(ctx, IdHasilRadiologi{NoRawat: "2026/12/28/000001", KodeTindakan: "RAD01", TanggalPeriksa: "2026-12-28", JamPeriksa: "10:00:00"}); err != nil {
		t.Fatalf("DetailHasilRadiologi failed: %v", err)
	}
	if _, err := repo.DaftarPermintaanRadiologiKunjungan(ctx, "2026/12/28/000001", shared.StatusLanjutRawatJalan); err != nil {
		t.Fatalf("DaftarPermintaanRadiologiKunjungan failed: %v", err)
	}

	var checkedHasilList, checkedHasilDetail, checkedPermintaanList bool
	for _, q := range capturedQueries {
		if strings.Contains(q, "%%") || strings.Contains(q, "%!") {
			t.Fatalf("malformed SQL format specifier: %s", q)
		}
		if strings.Contains(q, "FROM periksa_radiologi") && strings.Contains(q, "LIMIT ? OFFSET ?") {
			checkedHasilList = true
			if !strings.Contains(q, "COALESCE(DATE_FORMAT(pr.tgl_periksa, '%Y-%m-%d'), '') AS tanggal_periksa") {
				t.Errorf("DaftarHasilRadiologi missing COALESCE(DATE_FORMAT): %s", q)
			}
		}
		if strings.Contains(q, "FROM periksa_radiologi") && !strings.Contains(q, "LIMIT ? OFFSET ?") && !strings.Contains(q, "COUNT(") {
			checkedHasilDetail = true
			if !strings.Contains(q, "COALESCE(DATE_FORMAT(pr.tgl_periksa, '%Y-%m-%d'), '') AS tanggal_periksa") {
				t.Errorf("DetailHasilRadiologi missing COALESCE(DATE_FORMAT): %s", q)
			}
		}
		if strings.Contains(q, "FROM permintaan_radiologi") {
			checkedPermintaanList = true
			for _, expr := range []string{
				"COALESCE(DATE_FORMAT(pr.tgl_permintaan, '%Y-%m-%d'), '') AS tanggal_permintaan",
				"COALESCE(DATE_FORMAT(pr.tgl_sampel, '%Y-%m-%d'), '') AS tanggal_sampel",
				"COALESCE(DATE_FORMAT(pr.tgl_hasil, '%Y-%m-%d'), '') AS tanggal_hasil",
			} {
				if !strings.Contains(q, expr) {
					t.Errorf("DaftarPermintaanRadiologiKunjungan missing %q: %s", expr, q)
				}
			}
		}
	}
	if !checkedHasilList || !checkedHasilDetail || !checkedPermintaanList {
		t.Fatalf("expected all 3 queries checked, got hasilList=%v hasilDetail=%v permintaanList=%v", checkedHasilList, checkedHasilDetail, checkedPermintaanList)
	}
}

func TestRepository_SingleDateFilterAndNonNilEmptyPages(t *testing.T) {
	ctx := context.Background()
	var capturedCountSQL string
	var capturedCountArgs []driver.NamedValue

	drv := &txTrackerDriver{
		queryFn: func(_ int, query string, args []driver.NamedValue) ([]string, [][]driver.Value, error) {
			if strings.Contains(query, "COUNT(") {
				capturedCountSQL = query
				capturedCountArgs = append([]driver.NamedValue(nil), args...)
				return []string{"total"}, [][]driver.Value{{int64(3)}}, nil
			}
			if strings.Contains(query, "FROM permintaan_radiologi") {
				return []string{
					"no_permintaan", "no_rawat", "tanggal_permintaan", "jam_permintaan",
					"tanggal_sampel", "jam_sampel", "tanggal_hasil", "jam_hasil",
					"kd_dokter_perujuk", "nm_dokter_perujuk", "status", "informasi_tambahan", "diagnosa_klinis",
				}, nil, nil
			}
			return []string{
				"no_rawat", "kode_tindakan", "nama_tindakan", "status",
				"tanggal_periksa", "jam_periksa", "kd_dokter_perujuk", "nm_dokter_perujuk",
				"kd_dokter_radiologi", "nm_dokter_radiologi", "nip_petugas", "nama_petugas", "hasil",
			}, nil, nil
		},
	}

	db := sql.OpenDB(drv)
	defer db.Close()
	repo := NewRepository(db)

	permList, permTotal, err := repo.DaftarPermintaanRadiologiPasien(ctx, "000123", shared.StatusLanjutRawatJalan, FilterRiwayatPermintaanRadiologi{
		Tanggal: "2026-09-04",
		Page:    5,
		Limit:   10,
	})
	if err != nil {
		t.Fatalf("DaftarPermintaanRadiologiPasien failed: %v", err)
	}
	if !strings.Contains(capturedCountSQL, "pr.tgl_permintaan BETWEEN ? AND ?") {
		t.Fatalf("expected single-date BETWEEN filter in SQL, got: %s", capturedCountSQL)
	}
	if len(capturedCountArgs) != 3 || capturedCountArgs[1].Value != "2026-09-04" || capturedCountArgs[2].Value != "2026-09-04" {
		t.Fatalf("expected single-date args ('000123','2026-09-04','2026-09-04'), got: %+v", capturedCountArgs)
	}
	if permTotal != 3 || permList == nil || len(permList) != 0 {
		t.Fatalf("expected non-nil empty slice with total=3 on out-of-range page, got nil=%v len=%d total=%d", permList == nil, len(permList), permTotal)
	}

	hasilList, hasilTotal, err := repo.DaftarHasilRadiologiPasien(ctx, "000123", shared.StatusLanjutRawatJalan, FilterRiwayatRadiologi{
		Tanggal: "2026-09-04",
		Page:    5,
		Limit:   10,
	})
	if err != nil {
		t.Fatalf("DaftarHasilRadiologiPasien failed: %v", err)
	}
	if hasilTotal != 3 || hasilList == nil || len(hasilList) != 0 {
		t.Fatalf("expected non-nil empty hasil slice with total=3 on out-of-range page, got nil=%v len=%d total=%d", hasilList == nil, len(hasilList), hasilTotal)
	}
}

