package pemeriksaan

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"erm-dokter/internal/shared"
)

type stubPemeriksaanExecCall struct {
	query string
	args  []driver.NamedValue
}

type stubPemeriksaanDriver struct {
	mu    sync.Mutex
	calls []stubPemeriksaanExecCall
}

func (d *stubPemeriksaanDriver) Open(_ string) (driver.Conn, error) {
	return &stubPemeriksaanConn{drv: d}, nil
}

type stubPemeriksaanConn struct {
	drv *stubPemeriksaanDriver
}

func (c *stubPemeriksaanConn) Prepare(_ string) (driver.Stmt, error) { return nil, driver.ErrSkip }
func (c *stubPemeriksaanConn) Close() error                          { return nil }
func (c *stubPemeriksaanConn) Begin() (driver.Tx, error)             { return nil, driver.ErrSkip }

func (c *stubPemeriksaanConn) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	copied := make([]driver.NamedValue, len(args))
	copy(copied, args)
	c.drv.mu.Lock()
	c.drv.calls = append(c.drv.calls, stubPemeriksaanExecCall{query: query, args: copied})
	c.drv.mu.Unlock()
	return driver.RowsAffected(1), nil
}

var pemeriksaanDriverSeq atomic.Uint64

func openStubPemeriksaanDB(t *testing.T) (*sql.DB, *stubPemeriksaanDriver) {
	t.Helper()
	drv := &stubPemeriksaanDriver{}
	name := fmt.Sprintf("stub-pemeriksaan-%d", pemeriksaanDriverSeq.Add(1))
	sql.Register(name, drv)
	db, err := sql.Open(name, "")
	if err != nil {
		t.Fatalf("failed to open stub db: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db, drv
}

func TestRepository_SimpanDanUpdatePemeriksaan_KesadaranArgs(t *testing.T) {
	db, drv := openStubPemeriksaanDB(t)
	repo := NewRepository(db)

	reqRalan := SimpanPemeriksaanRequest{
		NoRawat: "2026/11/16/000001",
		DataPemeriksaan: DataPemeriksaan{
			TanggalPemeriksaan:  "2026-11-16",
			JamPemeriksaan:      "10:00:00",
			Tensi:               "120/80",
			SpO2:                "98",
			Kesadaran:           KesadaranSomnolen,
			Keluhan:             "Lemas",
			Pemeriksaan:         "Objektif",
			Penilaian:           "Asesmen",
			RencanaTindakLanjut: "Plan",
			Instruksi:           "Instruksi",
			Evaluasi:            "Evaluasi",
		},
	}
	reqRalan.Sanitize()

	if err := repo.SimpanPemeriksaan(context.Background(), "DK001", shared.StatusLanjutRawatJalan, reqRalan); err != nil {
		t.Fatalf("SimpanPemeriksaan ralan failed: %v", err)
	}

	reqUpdateRanap := UpdatePemeriksaanRequest{
		DataPemeriksaan: DataPemeriksaan{
			TanggalPemeriksaan:  "2026-11-16",
			JamPemeriksaan:      "11:00:00",
			Tensi:               "110/70",
			SpO2:                "99",
			Kesadaran:           KesadaranUndersedasi,
			Keluhan:             "Pasca sedasi",
			Pemeriksaan:         "Objektif",
			Penilaian:           "Asesmen",
			RencanaTindakLanjut: "Plan",
			Instruksi:           "Instruksi",
			Evaluasi:            "Evaluasi",
		},
	}
	reqUpdateRanap.Sanitize()

	id := IdPemeriksaan{
		NoRawat:            "2026/11/16/000001",
		TanggalPemeriksaan: "2026-11-16",
		JamPemeriksaan:     "10:30:00",
	}
	if err := repo.UpdatePemeriksaan(context.Background(), id, shared.StatusLanjutRawatInap, reqUpdateRanap); err != nil {
		t.Fatalf("UpdatePemeriksaan ranap failed: %v", err)
	}

	if len(drv.calls) != 2 {
		t.Fatalf("expected 2 SQL exec calls, got %d", len(drv.calls))
	}

	if !strings.Contains(drv.calls[0].query, "INSERT INTO pemeriksaan_ralan") {
		t.Fatalf("expected INSERT INTO pemeriksaan_ralan, got %s", drv.calls[0].query)
	}
	if got := drv.calls[0].args[11].Value; got != "Somnolence" {
		t.Fatalf("expected kesadaran arg 'Somnolence' (sik.sql enum), got %v", got)
	}

	if !strings.Contains(drv.calls[1].query, "UPDATE pemeriksaan_ranap") {
		t.Fatalf("expected UPDATE pemeriksaan_ranap, got %s", drv.calls[1].query)
	}
	if got := drv.calls[1].args[10].Value; got != "Undersedasi" {
		t.Fatalf("expected kesadaran arg 'Undersedasi' for ranap, got %v", got)
	}
}

func TestRepository_DaftarPemeriksaan_EmptyListNoRawat(t *testing.T) {
	db, drv := openStubPemeriksaanDB(t)
	repo := NewRepository(db)

	for _, listNoRawat := range [][]string{nil, {}} {
		items, total, err := repo.DaftarPemeriksaan(context.Background(), listNoRawat, shared.StatusLanjutRawatJalan, FilterDaftarPemeriksaan{Page: 1, Limit: 20})
		if err != nil {
			t.Fatalf("unexpected error for empty listNoRawat: %v", err)
		}
		if items == nil || len(items) != 0 || total != 0 {
			t.Fatalf("expected non-nil empty slice and total=0, got nil=%v len=%d total=%d", items == nil, len(items), total)
		}
	}
	if len(drv.calls) != 0 {
		t.Fatalf("expected 0 DB calls for empty listNoRawat, got %d", len(drv.calls))
	}
}

func TestRepository_SelectQueriesWrapDateFormatWithCoalesce(t *testing.T) {
	if !strings.Contains(selectPemeriksaanRalan, "COALESCE(DATE_FORMAT(pr.tgl_perawatan, '%%Y-%%m-%%d'), '')") {
		t.Errorf("selectPemeriksaanRalan must wrap DATE_FORMAT with COALESCE")
	}
	if !strings.Contains(selectPemeriksaanRanap, "COALESCE(DATE_FORMAT(pr.tgl_perawatan, '%%Y-%%m-%%d'), '')") {
		t.Errorf("selectPemeriksaanRanap must wrap DATE_FORMAT with COALESCE")
	}
}

