package obat

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"io"
	"math"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

type stubQueryCall struct {
	query string
	args  []driver.NamedValue
}

type stubQueryHandler func(query string, args []driver.NamedValue) (driver.Rows, error)

type stubDriver struct {
	mu      sync.Mutex
	calls   []stubQueryCall
	handler stubQueryHandler
}

func (d *stubDriver) record(query string, args []driver.NamedValue) {
	copied := make([]driver.NamedValue, len(args))
	copy(copied, args)
	d.mu.Lock()
	d.calls = append(d.calls, stubQueryCall{query: query, args: copied})
	d.mu.Unlock()
}

func (d *stubDriver) getCalls() []stubQueryCall {
	d.mu.Lock()
	defer d.mu.Unlock()
	out := make([]stubQueryCall, len(d.calls))
	copy(out, d.calls)
	return out
}

func (d *stubDriver) Open(_ string) (driver.Conn, error) {
	return &stubConn{drv: d}, nil
}

type stubConn struct {
	drv *stubDriver
}

func (c *stubConn) Prepare(_ string) (driver.Stmt, error) { return nil, driver.ErrSkip }
func (c *stubConn) Close() error                          { return nil }
func (c *stubConn) Begin() (driver.Tx, error)             { return nil, driver.ErrSkip }

func (c *stubConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	c.drv.record(query, args)
	return c.drv.handler(query, args)
}

type stubRows struct {
	cols []string
	data [][]driver.Value
	idx  int
}

func (r *stubRows) Columns() []string { return r.cols }
func (r *stubRows) Close() error      { return nil }
func (r *stubRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.data) {
		return io.EOF
	}
	copy(dest, r.data[r.idx])
	r.idx++
	return nil
}

var obatDriverSeq atomic.Uint64

func openStubObatDB(t *testing.T, handler stubQueryHandler) (*sql.DB, *stubDriver) {
	t.Helper()
	drv := &stubDriver{handler: handler}
	name := fmt.Sprintf("obat_stub_%d", obatDriverSeq.Add(1))
	sql.Register(name, drv)
	db, err := sql.Open(name, "")
	if err != nil {
		t.Fatalf("failed to open stub db: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db, drv
}

var obatSelectColumns = []string{
	"kode_obat", "nama_obat", "komposisi", "harga", "satuan",
	"stok", "kapasitas", "kode_depo", "nama_depo",
	"kode_jenis", "nama_jenis", "kode_golongan", "nama_golongan",
	"kode_kategori", "nama_kategori",
}

func sampleObatRow(kode, nama string, stok float64, kodeDepo, namaDepo string) []driver.Value {
	return []driver.Value{
		kode, nama, "Paracetamol 500mg", "2500", "TAB",
		stok, float64(500), kodeDepo, namaDepo,
		"J01", "Tablet", "G01", "Obat Bebas", "K01", "Generik",
	}
}

func TestBuildOrderClause(t *testing.T) {
	tests := []struct {
		name      string
		orderBy   string
		sortOrder string
		hasDepo   bool
		want      string
	}{
		{
			name:      "nama_depo without depo falls back to dtb.nama_brng",
			orderBy:   "nama_depo",
			sortOrder: "DESC",
			hasDepo:   false,
			want:      "dtb.nama_brng DESC, dtb.kode_brng ASC",
		},
		{
			name:      "nama_depo with depo uses bg.nm_bangsal with deterministic tie-breaker",
			orderBy:   "nama_depo",
			sortOrder: "ASC",
			hasDepo:   true,
			want:      "bg.nm_bangsal ASC, dtb.nama_brng ASC, dtb.kode_brng ASC",
		},
		{
			name:      "stok without depo uses alias stok",
			orderBy:   "stok",
			sortOrder: "DESC",
			hasDepo:   false,
			want:      "stok DESC, dtb.nama_brng ASC, dtb.kode_brng ASC",
		},
		{
			name:      "stok with depo uses alias stok",
			orderBy:   "stok",
			sortOrder: "ASC",
			hasDepo:   true,
			want:      "stok ASC, dtb.nama_brng ASC, dtb.kode_brng ASC",
		},
		{
			name:      "unknown column falls back to dtb.nama_brng",
			orderBy:   "unknown",
			sortOrder: "ASC",
			hasDepo:   false,
			want:      "dtb.nama_brng ASC, dtb.kode_brng ASC",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := buildOrderClause(tc.orderBy, tc.sortOrder, tc.hasDepo)
			if got != tc.want {
				t.Errorf("buildOrderClause(%q, %q, %v) = %q, want %q", tc.orderBy, tc.sortOrder, tc.hasDepo, got, tc.want)
			}
		})
	}
}

func TestDaftarObat_EmptyDepo_OrderByNamaDepo_NoUnknownColumn(t *testing.T) {
	db, drv := openStubObatDB(t, func(query string, _ []driver.NamedValue) (driver.Rows, error) {
		switch {
		case strings.HasPrefix(query, "SELECT COUNT(*)"):
			return &stubRows{cols: []string{"count"}, data: [][]driver.Value{{int64(1)}}}, nil
		case strings.Contains(query, "FROM gudangbarang") && strings.Contains(query, "GROUP BY gdb.kode_brng"):
			return &stubRows{
				cols: []string{"kode_brng", "total_stok"},
				data: [][]driver.Value{{"OBT001", float64(42)}},
			}, nil
		default:
			return &stubRows{
				cols: obatSelectColumns,
				data: [][]driver.Value{sampleObatRow("OBT001", "Paracetamol", 0, "", "")},
			}, nil
		}
	})

	repo := NewRepository(db, "DPRJ", "DPRI")
	filter := FilterDaftarObat{
		OrderBy:   "nama_depo",
		SortOrder: "DESC",
		Page:      1,
		Limit:     20,
	}
	filter.Sanitize()

	items, total, err := repo.DaftarObat(context.Background(), filter)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if total != 1 || len(items) != 1 {
		t.Fatalf("expected 1 item (total=1), got len=%d total=%d", len(items), total)
	}
	if items[0].Stok != 42 {
		t.Errorf("expected hydrated stok 42, got %v", items[0].Stok)
	}
	if items[0].NamaDepo != "" {
		t.Errorf("expected empty nama_depo when depo is not specified, got %q", items[0].NamaDepo)
	}

	calls := drv.getCalls()
	var foundSelect, foundHydrate bool
	for _, c := range calls {
		if strings.Contains(c.query, "AS kode_obat") {
			foundSelect = true
			if strings.Contains(c.query, "'Semua Depo'") {
				t.Errorf("select query must use '' AS nama_depo when depo is empty: %s", c.query)
			}
			if !strings.Contains(c.query, "'' AS nama_depo") {
				t.Errorf("expected '' AS nama_depo when depo is empty: %s", c.query)
			}
			if strings.Contains(c.query, "bg.nm_bangsal") {
				t.Errorf("select query must not reference bg.nm_bangsal when depo is empty: %s", c.query)
			}
			if !strings.Contains(c.query, "ORDER BY dtb.nama_brng DESC, dtb.kode_brng ASC") {
				t.Errorf("expected fallback ORDER BY dtb.nama_brng DESC, got: %s", c.query)
			}
			if !strings.Contains(c.query, "0 AS stok") {
				t.Errorf("expected lightweight 0 AS stok when order_by != stok, got: %s", c.query)
			}
		}
		if strings.Contains(c.query, "GROUP BY gdb.kode_brng") {
			foundHydrate = true
		}
	}
	if !foundSelect || !foundHydrate {
		t.Errorf("expected both select and hydrateStok queries, got foundSelect=%v foundHydrate=%v", foundSelect, foundHydrate)
	}
}

func TestDaftarObat_EmptyDepo_OrderByStok_SortsGloballyAndSkipsHydrate(t *testing.T) {
	db, drv := openStubObatDB(t, func(query string, _ []driver.NamedValue) (driver.Rows, error) {
		switch {
		case strings.HasPrefix(query, "SELECT COUNT(*)"):
			return &stubRows{cols: []string{"count"}, data: [][]driver.Value{{int64(2)}}}, nil
		case strings.HasPrefix(query, "SELECT gdb.kode_brng, COALESCE(SUM(gdb.stok), 0)"):
			t.Errorf("hydrateStok should not be called when order_by=stok: %s", query)
			return &stubRows{cols: []string{"kode_brng", "total_stok"}}, nil
		default:
			return &stubRows{
				cols: obatSelectColumns,
				data: [][]driver.Value{
					sampleObatRow("OBT002", "Cetirizine", 150.5, "", ""),
					sampleObatRow("OBT001", "Amoxicillin", 80, "", ""),
				},
			}, nil
		}
	})

	repo := NewRepository(db, "DPRJ", "DPRI")
	filter := FilterDaftarObat{
		OrderBy:   "  STOK ",
		SortOrder: "desc",
		Page:      1,
		Limit:     20,
	}

	items, total, err := repo.DaftarObat(context.Background(), filter)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if total != 2 || len(items) != 2 {
		t.Fatalf("expected 2 items (total=2), got len=%d total=%d", len(items), total)
	}
	if items[0].Stok != 150.5 || items[1].Stok != 80 {
		t.Errorf("unexpected stok values: got %v and %v", items[0].Stok, items[1].Stok)
	}

	calls := drv.getCalls()
	if len(calls) != 2 {
		t.Fatalf("expected exactly 2 queries (COUNT + SELECT, without hydrateStok), got %d", len(calls))
	}

	var foundSelect bool
	for _, c := range calls {
		if strings.Contains(c.query, "AS kode_obat") {
			foundSelect = true
			if strings.Contains(c.query, "WHERE gdb.kode_brng = dtb.kode_brng") {
				t.Errorf("expected derived table instead of correlated subquery in SELECT, got: %s", c.query)
			}
			if !strings.Contains(c.query, "COALESCE(gs.total_stok, 0) AS stok") || !strings.Contains(c.query, ") gs ON gs.kode_brng = dtb.kode_brng") {
				t.Errorf("expected derived table gs ON gs.kode_brng = dtb.kode_brng in SELECT, got: %s", c.query)
			}
			if !strings.Contains(c.query, "ORDER BY stok DESC, dtb.nama_brng ASC, dtb.kode_brng ASC") {
				t.Errorf("expected ORDER BY stok DESC with tie-breakers, got: %s", c.query)
			}
			if len(c.args) != 4 || c.args[0].Value != "DPRJ" || c.args[1].Value != "DPRI" {
				t.Errorf("expected bound depo args [DPRJ DPRI 20 0], got %+v", c.args)
			}
		}
	}
	if !foundSelect {
		t.Error("expected main SELECT query to be recorded")
	}
}

func TestDaftarObat_WithDepo_AggregatesBatchesAndRestrictsToFarmasiDepo(t *testing.T) {
	t.Run("aggregates multi-batch stock via EXISTS + hydrateStok and resolves canonical depo", func(t *testing.T) {
		db, drv := openStubObatDB(t, func(query string, _ []driver.NamedValue) (driver.Rows, error) {
			switch {
			case strings.HasPrefix(query, "SELECT kd_bangsal"):
				return &stubRows{
					cols: []string{"kd_bangsal", "nm_bangsal"},
					data: [][]driver.Value{{"DPRJ", "Depo Rawat Jalan"}},
				}, nil
			case strings.HasPrefix(query, "SELECT COUNT(*)"):
				return &stubRows{cols: []string{"count"}, data: [][]driver.Value{{int64(1)}}}, nil
			case strings.Contains(query, "GROUP BY gdb.kode_brng"):
				return &stubRows{
					cols: []string{"kode_brng", "total_stok"},
					data: [][]driver.Value{{"OBT001", float64(200)}},
				}, nil
			default:
				return &stubRows{
					cols: obatSelectColumns,
					data: [][]driver.Value{sampleObatRow("OBT001", "Paracetamol", 0, "DPRJ", "Depo Rawat Jalan")},
				}, nil
			}
		})

		repo := NewRepository(db, "DPRJ", "DPRI")
		filter := FilterDaftarObat{
			Depo:      " dprj ",
			OrderBy:   "nama_depo",
			SortOrder: "DROP TABLE",
			Page:      1,
			Limit:     10,
		}
		filter.Sanitize()

		items, total, err := repo.DaftarObat(context.Background(), filter)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if total != 1 || len(items) != 1 {
			t.Fatalf("expected 1 unique medicine (total=1), got total=%d len=%d", total, len(items))
		}
		if items[0].KodeDepo != "DPRJ" || items[0].NamaDepo != "Depo Rawat Jalan" || items[0].Stok != 200 {
			t.Fatalf("unexpected item: %+v", items[0])
		}

		calls := drv.getCalls()
		if len(calls) != 4 {
			t.Fatalf("expected 4 sequential queries (bangsal PK + COUNT + SELECT + hydrateStok), got %d", len(calls))
		}
		if !strings.Contains(calls[1].query, "EXISTS (SELECT 1 FROM gudangbarang gdb WHERE gdb.kode_brng = dtb.kode_brng AND gdb.kd_bangsal = ?)") {
			t.Errorf("expected EXISTS semi-join in COUNT query, got: %s", calls[1].query)
		}
		if strings.Contains(calls[2].query, "INNER JOIN gudangbarang") {
			t.Errorf("SELECT query must not INNER JOIN gudangbarang directly (causes batch duplicates): %s", calls[2].query)
		}
		if !strings.Contains(calls[2].query, "INNER JOIN bangsal bg ON bg.kd_bangsal = ?") || !strings.Contains(calls[2].query, "ORDER BY bg.nm_bangsal ASC") {
			t.Errorf("expected bangsal join and ORDER BY bg.nm_bangsal when hasDepo && order_by=nama_depo: %s", calls[2].query)
		}
		if !strings.Contains(calls[3].query, "WHERE gdb.kode_brng IN (?) AND gdb.kd_bangsal = ?") {
			t.Errorf("expected single-depo hydrateStok PK query, got: %s", calls[3].query)
		}
	})

	t.Run("depo with order_by=stok sorts by summed stock via derived table and skips hydrateStok", func(t *testing.T) {
		db, drv := openStubObatDB(t, func(query string, _ []driver.NamedValue) (driver.Rows, error) {
			switch {
			case strings.HasPrefix(query, "SELECT kd_bangsal"):
				return &stubRows{
					cols: []string{"kd_bangsal", "nm_bangsal"},
					data: [][]driver.Value{{"DPRJ", "Depo Rawat Jalan"}},
				}, nil
			case strings.HasPrefix(query, "SELECT COUNT(*)"):
				return &stubRows{cols: []string{"count"}, data: [][]driver.Value{{int64(1)}}}, nil
			case strings.HasPrefix(query, "SELECT gdb.kode_brng, COALESCE(SUM(gdb.stok), 0)"):
				t.Errorf("hydrateStok must be skipped when order_by=stok: %s", query)
				return &stubRows{cols: []string{"kode_brng", "total_stok"}}, nil
			default:
				return &stubRows{
					cols: obatSelectColumns,
					data: [][]driver.Value{sampleObatRow("OBT001", "Paracetamol", 200, "DPRJ", "Depo Rawat Jalan")},
				}, nil
			}
		})

		repo := NewRepository(db, "DPRJ", "DPRI")
		filter := FilterDaftarObat{Depo: "DPRJ", OrderBy: "stok", SortOrder: "DESC", Page: 1, Limit: 20}
		filter.Sanitize()

		items, total, err := repo.DaftarObat(context.Background(), filter)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if total != 1 || len(items) != 1 || items[0].Stok != 200 {
			t.Fatalf("unexpected result: total=%d items=%+v", total, items)
		}
		calls := drv.getCalls()
		if len(calls) != 3 {
			t.Fatalf("expected 3 queries (bangsal + COUNT + SELECT), got %d", len(calls))
		}
		if !strings.Contains(calls[2].query, "INNER JOIN (SELECT kode_brng, SUM(stok) AS total_stok FROM gudangbarang WHERE kd_bangsal IN (?) GROUP BY kode_brng) gs ON gs.kode_brng = dtb.kode_brng") {
			t.Errorf("expected derived table INNER JOIN gs in SELECT, got: %s", calls[2].query)
		}
		if !strings.Contains(calls[2].query, "COALESCE(gs.total_stok, 0) AS stok") {
			t.Errorf("expected COALESCE(gs.total_stok, 0) AS stok in SELECT, got: %s", calls[2].query)
		}
	})

	t.Run("depo outside KODE_DEPO_FARMASI returns empty slice with zero DB queries", func(t *testing.T) {
		db, drv := openStubObatDB(t, func(query string, _ []driver.NamedValue) (driver.Rows, error) {
			t.Fatalf("expected zero DB queries for non-farmasi depo, got: %s", query)
			return nil, nil
		})

		repo := NewRepository(db, "DPRJ", "DPRI")
		items, total, err := repo.DaftarObat(context.Background(), FilterDaftarObat{Depo: "BANGSAL_MAWAR", Page: 1, Limit: 20})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if items == nil || len(items) != 0 || total != 0 {
			t.Fatalf("expected non-nil empty slice and total=0, got total=%d items=%+v", total, items)
		}
		if len(drv.getCalls()) != 0 {
			t.Fatalf("expected 0 DB queries, got %d", len(drv.getCalls()))
		}
	})

	t.Run("inactive depo in bangsal returns empty slice without querying databarang", func(t *testing.T) {
		db, drv := openStubObatDB(t, func(query string, _ []driver.NamedValue) (driver.Rows, error) {
			if strings.HasPrefix(query, "SELECT kd_bangsal") {
				return &stubRows{cols: []string{"kd_bangsal", "nm_bangsal"}}, nil
			}
			t.Fatalf("unexpected query after inactive bangsal: %s", query)
			return nil, nil
		})

		repo := NewRepository(db, "DPRJ")
		items, total, err := repo.DaftarObat(context.Background(), FilterDaftarObat{Depo: "DPRJ", Page: 1, Limit: 20})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if items == nil || len(items) != 0 || total != 0 || len(drv.getCalls()) != 1 {
			t.Fatalf("expected empty result after 1 bangsal lookup, got total=%d len=%d calls=%d", total, len(items), len(drv.getCalls()))
		}
	})
}

type trackedRows struct {
	stubRows
	closed *atomic.Bool
	active *atomic.Int32
}

func (r *trackedRows) Close() error {
	if r.closed.CompareAndSwap(false, true) {
		r.active.Add(-1)
	}
	return nil
}

func TestDaftarObat_NeverHoldsMultipleConnectionsAndSkipsOutOfBoundsSelect(t *testing.T) {
	var activeRows atomic.Int32
	var maxActive atomic.Int32

	db, drv := openStubObatDB(t, func(query string, _ []driver.NamedValue) (driver.Rows, error) {
		cur := activeRows.Add(1)
		for {
			prev := maxActive.Load()
			if cur <= prev || maxActive.CompareAndSwap(prev, cur) {
				break
			}
		}

		mk := func(cols []string, data [][]driver.Value) driver.Rows {
			return &trackedRows{
				stubRows: stubRows{cols: cols, data: data},
				closed:   &atomic.Bool{},
				active:   &activeRows,
			}
		}

		switch {
		case strings.HasPrefix(query, "SELECT COUNT(*)"):
			return mk([]string{"count"}, [][]driver.Value{{int64(5)}}), nil
		case strings.Contains(query, "GROUP BY gdb.kode_brng"):
			return mk([]string{"kode_brng", "total_stok"}, [][]driver.Value{{"OBT001", float64(15)}}), nil
		default:
			return mk(obatSelectColumns, [][]driver.Value{sampleObatRow("OBT001", "Paracetamol", 0, "", "Semua Depo")}), nil
		}
	})

	repo := NewRepository(db, "DPRJ")

	items, total, err := repo.DaftarObat(context.Background(), FilterDaftarObat{Page: 1, Limit: 20})
	if err != nil || total != 5 || len(items) != 1 || items[0].Stok != 15 {
		t.Fatalf("unexpected result: err=%v total=%d items=%+v", err, total, items)
	}
	if gotMax := maxActive.Load(); gotMax > 1 {
		t.Fatalf("expected at most 1 active result set/connection at a time, got %d", gotMax)
	}

	beforeCalls := len(drv.getCalls())
	emptyPage, totalOut, err := repo.DaftarObat(context.Background(), FilterDaftarObat{Page: 2, Limit: 20})
	if err != nil {
		t.Fatalf("unexpected error on out-of-bounds page: %v", err)
	}
	if emptyPage == nil || len(emptyPage) != 0 || totalOut != 5 {
		t.Fatalf("expected empty non-nil slice with total=5 on page 2, got total=%d items=%+v", totalOut, emptyPage)
	}
	if afterCalls := len(drv.getCalls()) - beforeCalls; afterCalls != 1 {
		t.Fatalf("expected only COUNT query (1 call) when offset >= total, got %d calls", afterCalls)
	}
}

func TestDetailObat_ParameterizedDepoAndZeroDepoSafety(t *testing.T) {
	t.Run("parameterized depo args in main query and stok breakdown", func(t *testing.T) {
		db, drv := openStubObatDB(t, func(query string, _ []driver.NamedValue) (driver.Rows, error) {
			if strings.Contains(query, "AS kode_obat") {
				return &stubRows{
					cols: []string{
						"kode_obat", "nama_obat", "komposisi", "harga", "satuan",
						"stok", "kapasitas", "kode_jenis", "nama_jenis",
						"kode_golongan", "nama_golongan", "kode_kategori", "nama_kategori",
					},
					data: [][]driver.Value{{
						"OBT001", "Paracetamol", "500mg", "2500", "TAB",
						float64(75), float64(500), "J01", "Tablet", "G01", "Bebas", "K01", "Generik",
					}},
				}, nil
			}
			return &stubRows{
				cols: []string{"kode_depo", "nama_depo", "stok"},
				data: [][]driver.Value{{"DPRJ", "Depo Rawat Jalan", float64(75)}},
			}, nil
		})

		repo := NewRepository(db, " DPRJ ", "DPRI", "DPRJ")
		detail, err := repo.DetailObat(context.Background(), "OBT001")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if detail == nil || len(detail.StokDepo) != 1 || detail.StokDepo[0].KodeDepo != "DPRJ" {
			t.Fatalf("unexpected detail: %+v", detail)
		}

		calls := drv.getCalls()
		if len(calls) != 2 {
			t.Fatalf("expected 2 queries, got %d", len(calls))
		}
		if len(calls[0].args) != 3 || calls[0].args[0].Value != "DPRJ" || calls[0].args[1].Value != "DPRI" || calls[0].args[2].Value != "OBT001" {
			t.Fatalf("expected main query args [DPRJ DPRI OBT001], got %+v", calls[0].args)
		}
		if len(calls[1].args) != 3 || calls[1].args[0].Value != "OBT001" || calls[1].args[1].Value != "DPRJ" || calls[1].args[2].Value != "DPRI" {
			t.Fatalf("expected stok breakdown args [OBT001 DPRJ DPRI], got %+v", calls[1].args)
		}
		if !strings.Contains(calls[1].query, "COALESCE(SUM(gdb.stok), 0) AS stok") || !strings.Contains(calls[1].query, "GROUP BY gdb.kd_bangsal, bg.nm_bangsal") {
			t.Fatalf("expected DetailObat stok_depo query to aggregate SUM(gdb.stok) with GROUP BY, got: %s", calls[1].query)
		}
	})

	t.Run("zero depo skips invalid IN () queries safely", func(t *testing.T) {
		db, drv := openStubObatDB(t, func(query string, _ []driver.NamedValue) (driver.Rows, error) {
			if strings.Contains(query, "IN ()") {
				t.Fatalf("must never execute empty IN (): %s", query)
			}
			return &stubRows{
				cols: []string{
					"kode_obat", "nama_obat", "komposisi", "harga", "satuan",
					"stok", "kapasitas", "kode_jenis", "nama_jenis",
					"kode_golongan", "nama_golongan", "kode_kategori", "nama_kategori",
				},
				data: [][]driver.Value{{
					"OBT001", "Paracetamol", "500mg", "0", "TAB",
					float64(0), float64(500), "J01", "Tablet", "G01", "Bebas", "K01", "Generik",
				}},
			}, nil
		})

		repo := NewRepository(db)
		detail, err := repo.DetailObat(context.Background(), "OBT001")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if detail == nil || detail.StokDepo == nil || len(detail.StokDepo) != 0 {
			t.Fatalf("expected empty non-nil StokDepo, got %+v", detail)
		}
		if len(drv.getCalls()) != 1 {
			t.Fatalf("expected only 1 query when kodeDepo is empty, got %d", len(drv.getCalls()))
		}
	})
}

func TestCekKeberadaanObat_FiltersActiveStatus(t *testing.T) {
	db, drv := openStubObatDB(t, func(_ string, _ []driver.NamedValue) (driver.Rows, error) {
		return &stubRows{
			cols: []string{"kode_brng"},
			data: [][]driver.Value{{"OBT001"}},
		}, nil
	})

	repo := NewRepository(db, "DPRJ")
	found, err := repo.CekKeberadaanObat(context.Background(), []string{"obt001", "OBT002"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !found["obt001"] || !found["OBT001"] || found["OBT002"] {
		t.Fatalf("expected case-insensitive lookup match for obt001/OBT001, got: %+v", found)
	}

	calls := drv.getCalls()
	if len(calls) != 1 {
		t.Fatalf("expected 1 query, got %d", len(calls))
	}
	if !strings.Contains(calls[0].query, "WHERE status = '1' AND kode_brng IN (?,?)") {
		t.Fatalf("expected status = '1' filter in CekKeberadaanObat, got: %s", calls[0].query)
	}
}

func TestDaftarObat_KeywordLikeWildcardAndKodeBrng_AndOffsetOverflowSafe(t *testing.T) {
	db, drv := openStubObatDB(t, func(query string, _ []driver.NamedValue) (driver.Rows, error) {
		if strings.HasPrefix(query, "SELECT COUNT(*)") {
			return &stubRows{cols: []string{"count"}, data: [][]driver.Value{{int64(1)}}}, nil
		}
		return &stubRows{cols: obatSelectColumns}, nil
	})

	repo := NewRepository(db, "DPRJ")
	items, total, err := repo.DaftarObat(context.Background(), FilterDaftarObat{
		Keyword: "para",
		Page:    math.MaxInt,
		Limit:   20,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if total != 1 || len(items) != 0 {
		t.Fatalf("expected short-circuit empty slice on huge page overflow, got total=%d len=%d", total, len(items))
	}

	calls := drv.getCalls()
	if len(calls) != 1 {
		t.Fatalf("expected only COUNT query on huge page overflow, got %d", len(calls))
	}
	if !strings.Contains(calls[0].query, "(dtb.nama_brng LIKE ? OR dtb.kode_brng LIKE ? OR dtb.letak_barang LIKE ?)") {
		t.Errorf("expected LIKE on nama_brng, kode_brng, letak_barang: %s", calls[0].query)
	}
	if len(calls[0].args) != 3 || calls[0].args[0].Value != "%para%" || calls[0].args[1].Value != "%para%" || calls[0].args[2].Value != "%para%" {
		t.Errorf("expected %%para%% wildcard args, got: %+v", calls[0].args)
	}
}

