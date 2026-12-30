package database

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"unicode/utf8"

	"erm-dokter/internal/middleware"
	"erm-dokter/internal/pkg/token"
)

func TestFormatTrackerSQL_Insert(t *testing.T) {
	query := `
		INSERT INTO pemeriksaan_ranap (
			no_rawat, tgl_perawatan, jam_rawat, suhu_tubuh, tensi, nadi, respirasi,
			tinggi, berat, spo2, gcs, kesadaran, keluhan, pemeriksaan, alergi,
			rtl, penilaian, instruksi, evaluasi, nip
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	args := []any{
		"2026/10/12/099101", "2026-10-26", "12:00:53", "", "", "", "",
		"159", "60", "", "425", "Delirium", "Pasien belum dapat di ajak komunikasi",
		"K/U LEMAH, TERPASANG NC 4 LPM\nterpasang O2 NC 3 lpm", "-",
		"BERSIHAN JALAN NAFAS TIDAK EFEKTIF", "1. Monitor pola napas",
		"implementasi\n1. Memonitor pola napas", "DIHARAPKAN SETELAH DILAKUKAN ASKEP", "VARIHATUL",
	}

	result, isCUD := FormatTrackerSQL(query, args)
	if !isCUD {
		t.Fatalf("expected isCUD=true, got false")
	}

	expectedPrefix := "insert into pemeriksaan_ranap values(|2026/10/12/099101|2026-10-26|12:00:53|||||159|60||425|Delirium|Pasien belum dapat di ajak komunikasi|"
	expectedSuffix := "|VARIHATUL)"

	if !strings.HasPrefix(result, expectedPrefix) {
		t.Errorf("expected prefix:\n%s\ngot:\n%s", expectedPrefix, result)
	}
	if !strings.HasSuffix(result, expectedSuffix) {
		t.Errorf("expected suffix:\n%s\ngot:\n%s", expectedSuffix, result)
	}
}

func TestFormatTrackerSQL_Update(t *testing.T) {
	query := `
		UPDATE pemeriksaan_ranap SET
			tgl_perawatan = ?, jam_rawat = ?,
			suhu_tubuh = ?, tensi = ?
		WHERE no_rawat = ? AND tgl_perawatan = ?
	`
	args := []any{
		"2026-10-26", "12:00:53", "36.5", "120/80", "2026/10/12/099101", "2026-10-26",
	}

	result, isCUD := FormatTrackerSQL(query, args)
	if !isCUD {
		t.Fatalf("expected isCUD=true, got false")
	}

	expected := "update pemeriksaan_ranap set tgl_perawatan = |2026-10-26|, jam_rawat = |12:00:53|, suhu_tubuh = |36.5|, tensi = |120/80| where no_rawat = |2026/10/12/099101| and tgl_perawatan = |2026-10-26|"
	if result != expected {
		t.Errorf("expected:\n%s\ngot:\n%s", expected, result)
	}
}

func TestFormatTrackerSQL_Delete(t *testing.T) {
	query := "DELETE FROM pemeriksaan_ranap WHERE no_rawat = ? AND tgl_perawatan = ? AND jam_rawat = ?"
	args := []any{
		"2026/10/12/099101", "2026-10-26", "12:00:53",
	}

	result, isCUD := FormatTrackerSQL(query, args)
	if !isCUD {
		t.Fatalf("expected isCUD=true, got false")
	}

	expected := "delete from pemeriksaan_ranap where no_rawat = |2026/10/12/099101| and tgl_perawatan = |2026-10-26| and jam_rawat = |12:00:53|"
	if result != expected {
		t.Errorf("expected:\n%s\ngot:\n%s", expected, result)
	}
}

func TestFormatTrackerSQL_SelectIgnored(t *testing.T) {
	query := "SELECT * FROM pemeriksaan_ranap WHERE no_rawat = ?"
	args := []any{"2026/10/12/099101"}

	_, isCUD := FormatTrackerSQL(query, args)
	if isCUD {
		t.Errorf("expected isCUD=false for SELECT query, got true")
	}
}

func TestFormatTrackerSQL_TrackerSQLIgnored(t *testing.T) {
	query := "INSERT INTO trackersql (tanggal, sqle, usere) VALUES (NOW(), ?, ?)"
	args := []any{"insert into test values(1)", "D001"}

	_, isCUD := FormatTrackerSQL(query, args)
	if isCUD {
		t.Errorf("expected isCUD=false for query touching trackersql, got true")
	}
}

func TestTrackerHookIntegration(t *testing.T) {
	hook := NewTrackerHook(nil)
	ctx := context.WithValue(context.Background(), middleware.UserClaimKey, &token.Claims{
		KodeDokter: "D0001",
		NamaUser:   "dr. Budi",
	})

	var capturedQuery, capturedUser string
	hook.SetOnTrack(func(sqle, usere string) {
		capturedQuery = sqle
		capturedUser = usere
	})

	query := "UPDATE pemeriksaan_ranap SET keluhan = ? WHERE no_rawat = ?"
	args := []any{"Pusing berputar", "2026/10/26/000001"}

	_, err := hook.After(ctx, query, args...)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if capturedUser != "D0001" {
		t.Errorf("expected user D0001, got %s", capturedUser)
	}
	expectedSQL := "update pemeriksaan_ranap set keluhan = |Pusing berputar| where no_rawat = |2026/10/26/000001|"
	if capturedQuery != expectedSQL {
		t.Errorf("expected SQL:\n%s\ngot:\n%s", expectedSQL, capturedQuery)
	}
	_ = hook.Shutdown(context.Background())
}

func TestFormatTrackerSQL_InsertPreservesLiteralsOptionA(t *testing.T) {
	t.Run("resep_obat mixed ? and date/time literals", func(t *testing.T) {
		query := `
			INSERT INTO resep_obat (
				no_resep, tgl_perawatan, jam, no_rawat, kd_dokter,
				tgl_peresepan, jam_peresepan, status, tgl_penyerahan, jam_penyerahan
			) VALUES (?, '0000-00-00', '00:00:00', ?, ?, ?, ?, ?, '0000-00-00', '00:00:00')`
		args := []any{"202611160001", "2026/11/16/000001", "DK001", "2026-11-16", "10:15:00", "ralan"}

		got, ok := FormatTrackerSQL(query, args)
		if !ok {
			t.Fatal("expected isCUD=true")
		}
		want := "insert into resep_obat values(|202611160001|0000-00-00|00:00:00|2026/11/16/000001|DK001|2026-11-16|10:15:00|ralan|0000-00-00|00:00:00)"
		if got != want {
			t.Fatalf("got:\n%s\nwant:\n%s", got, want)
		}
	})

	t.Run("racikan detail numeric literals and lab string literal", func(t *testing.T) {
		qRacik := `INSERT INTO resep_dokter_racikan_detail (no_resep, no_racik, kode_brng, p1, p2, kandungan, jml) VALUES (?, ?, ?, 1, 1, ?, ?)`
		gotRacik, ok := FormatTrackerSQL(qRacik, []any{"202611160001", 1, "B001", "250", 5})
		if !ok {
			t.Fatal("expected isCUD=true")
		}
		wantRacik := "insert into resep_dokter_racikan_detail values(|202611160001|1|B001|1|1|250|5)"
		if gotRacik != wantRacik {
			t.Fatalf("got %q, want %q", gotRacik, wantRacik)
		}

		qLab := `INSERT INTO permintaan_pemeriksaan_lab (noorder, kd_jenis_prw, stts_bayar) VALUES (?, ?, 'Belum')`
		gotLab, ok := FormatTrackerSQL(qLab, []any{"PK202611160001", "LAB01"})
		if !ok {
			t.Fatal("expected isCUD=true")
		}
		wantLab := "insert into permintaan_pemeriksaan_lab values(|PK202611160001|LAB01|Belum)"
		if gotLab != wantLab {
			t.Fatalf("got %q, want %q", gotLab, wantLab)
		}
	})

	t.Run("UPDATE ignores question mark inside SQL string literal", func(t *testing.T) {
		query := "UPDATE pemeriksaan_ralan SET keluhan = 'Demam?' WHERE no_rawat = ?"
		got, ok := FormatTrackerSQL(query, []any{"2026/11/16/000001"})
		if !ok {
			t.Fatal("expected isCUD=true")
		}
		want := "update pemeriksaan_ralan set keluhan = 'Demam?' where no_rawat = |2026/11/16/000001|"
		if got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	})
}

type txStubRecordedExec struct {
	query string
	args  []any
}

type txStubDriver struct {
	mu          sync.Mutex
	trackerSQLs []txStubRecordedExec
}

func (d *txStubDriver) Open(_ string) (driver.Conn, error) {
	return &txStubConn{drv: d}, nil
}

type txStubConn struct {
	drv *txStubDriver
}

func (c *txStubConn) Prepare(query string) (driver.Stmt, error) {
	return &txStubStmt{conn: c, query: query}, nil
}
func (c *txStubConn) Close() error              { return nil }
func (c *txStubConn) Begin() (driver.Tx, error) { return &txStubTx{}, nil }
func (c *txStubConn) BeginTx(_ context.Context, _ driver.TxOptions) (driver.Tx, error) {
	return &txStubTx{}, nil
}

func (c *txStubConn) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	if strings.Contains(strings.ToLower(query), "trackersql") {
		c.drv.mu.Lock()
		c.drv.trackerSQLs = append(c.drv.trackerSQLs, txStubRecordedExec{
			query: query,
			args:  namedValuesToAny(args),
		})
		c.drv.mu.Unlock()
	}
	return driver.RowsAffected(1), nil
}

type txStubTx struct{}

func (t *txStubTx) Commit() error   { return nil }
func (t *txStubTx) Rollback() error { return nil }

type txStubStmt struct {
	conn  *txStubConn
	query string
}

func (s *txStubStmt) Close() error  { return nil }
func (s *txStubStmt) NumInput() int { return -1 }
func (s *txStubStmt) Exec(_ []driver.Value) (driver.Result, error) {
	return driver.RowsAffected(1), nil
}
func (s *txStubStmt) ExecContext(ctx context.Context, args []driver.NamedValue) (driver.Result, error) {
	return s.conn.ExecContext(ctx, s.query, args)
}
func (s *txStubStmt) Query(_ []driver.Value) (driver.Rows, error) { return nil, nil }
func (s *txStubStmt) QueryContext(_ context.Context, _ []driver.NamedValue) (driver.Rows, error) {
	return nil, nil
}

var trackerTestSeq atomic.Uint64

func TestTrackerDriver_RollbackDiscardsAndCommitBatchesWithGracefulShutdown(t *testing.T) {
	rawDrv := &txStubDriver{}
	hook := NewTrackerHook(nil)

	var mu sync.Mutex
	var tracked []string
	hook.SetOnTrack(func(sqle, usere string) {
		mu.Lock()
		tracked = append(tracked, usere+":"+sqle)
		mu.Unlock()
	})

	drvName := fmt.Sprintf("tracker_tx_test_%d", trackerTestSeq.Add(1))
	sql.Register(drvName, wrapDriverWithTracker(rawDrv, hook))
	db, err := sql.Open(drvName, "")
	if err != nil {
		t.Fatalf("failed to open db: %v", err)
	}
	defer db.Close()
	hook.SetDB(db)

	ctx := context.WithValue(context.Background(), middleware.UserClaimKey, &token.Claims{KodeDokter: "DK001"})

	txRollback, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("BeginTx failed: %v", err)
	}
	if _, err := txRollback.ExecContext(ctx, "INSERT INTO resep_obat (no_resep, no_rawat) VALUES (?, ?)", "R001", "2026/11/16/000001"); err != nil {
		t.Fatalf("ExecContext failed: %v", err)
	}
	if err := txRollback.Rollback(); err != nil {
		t.Fatalf("Rollback failed: %v", err)
	}

	mu.Lock()
	if len(tracked) != 0 {
		t.Fatalf("expected 0 tracked queries after Rollback, got %v", tracked)
	}
	mu.Unlock()

	txCommit, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("BeginTx failed: %v", err)
	}
	if _, err := txCommit.ExecContext(ctx, "INSERT INTO resep_obat (no_resep, no_rawat) VALUES (?, ?)", "R002", "2026/11/16/000001"); err != nil {
		t.Fatalf("ExecContext header failed: %v", err)
	}
	stmt, err := txCommit.PrepareContext(ctx, "INSERT INTO resep_dokter (no_resep, kode_brng, jml, aturan_pakai) VALUES (?, ?, ?, ?)")
	if err != nil {
		t.Fatalf("PrepareContext failed: %v", err)
	}
	if _, err := stmt.ExecContext(ctx, "R002", "OB01", 10, "3x1"); err != nil {
		t.Fatalf("stmt.ExecContext 1 failed: %v", err)
	}
	if _, err := stmt.ExecContext(ctx, "R002", "OB02", 5, "2x1"); err != nil {
		t.Fatalf("stmt.ExecContext 2 failed: %v", err)
	}
	_ = stmt.Close()

	mu.Lock()
	if len(tracked) != 0 {
		t.Fatalf("expected 0 tracked queries before Commit, got %v", tracked)
	}
	mu.Unlock()

	if err := txCommit.Commit(); err != nil {
		t.Fatalf("Commit failed: %v", err)
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := hook.Shutdown(shutdownCtx); err != nil {
		t.Fatalf("Shutdown failed: %v", err)
	}

	mu.Lock()
	if len(tracked) != 3 {
		t.Fatalf("expected 3 tracked queries after Commit, got %d: %v", len(tracked), tracked)
	}
	mu.Unlock()

	rawDrv.mu.Lock()
	defer rawDrv.mu.Unlock()
	if len(rawDrv.trackerSQLs) != 1 {
		t.Fatalf("expected 1 batched multi-row INSERT into trackersql, got %d", len(rawDrv.trackerSQLs))
	}
	wantInsert := "INSERT INTO trackersql (tanggal, sqle, usere) VALUES (?, ?, ?), (?, ?, ?), (?, ?, ?)"
	if rawDrv.trackerSQLs[0].query != wantInsert {
		t.Fatalf("unexpected trackersql batch query: %s", rawDrv.trackerSQLs[0].query)
	}
	if len(rawDrv.trackerSQLs[0].args) != 9 {
		t.Fatalf("expected 9 bound args for 3 entries, got %d", len(rawDrv.trackerSQLs[0].args))
	}
	for i := 0; i < 3; i++ {
		tsStr, ok := rawDrv.trackerSQLs[0].args[i*3].(string)
		if !ok {
			t.Fatalf("entry %d expected string WIB timestamp, got %T", i, rawDrv.trackerSQLs[0].args[i*3])
		}
		parsed, err := time.ParseInLocation("2006-01-02 15:04:05", tsStr, wibLocation)
		if err != nil {
			t.Fatalf("entry %d invalid timestamp format %q: %v", i, tsStr, err)
		}
		diff := nowWIB().Sub(parsed)
		if diff < -5*time.Second || diff > 10*time.Second {
			t.Fatalf("entry %d timestamp %q not synchronized with WIB now (diff=%v)", i, tsStr, diff)
		}
	}
}

func TestTrackerHook_WIBTimestampAndFieldTruncation(t *testing.T) {
	rawDrv := &txStubDriver{}
	hook := NewTrackerHook(nil)

	drvName := fmt.Sprintf("tracker_trunc_test_%d", trackerTestSeq.Add(1))
	sql.Register(drvName, wrapDriverWithTracker(rawDrv, hook))
	db, err := sql.Open(drvName, "")
	if err != nil {
		t.Fatalf("failed to open db: %v", err)
	}
	defer db.Close()
	hook.SetDB(db)

	utcTime := time.Date(2026, 5, 10, 18, 30, 45, 0, time.UTC) // 2026-05-11 01:30:45 WIB
	longSQL := strings.Repeat("a", maxTrackerSQLBytes-2) + "ééé"
	longUser := strings.Repeat("é", maxTrackerUserRunes+25)

	hook.flushBatch([]trackerEntry{{
		tanggal: utcTime,
		sqle:    longSQL,
		usere:   longUser,
	}})

	_ = hook.Shutdown(context.Background())

	rawDrv.mu.Lock()
	defer rawDrv.mu.Unlock()
	if len(rawDrv.trackerSQLs) != 1 {
		t.Fatalf("expected 1 trackersql insert, got %d", len(rawDrv.trackerSQLs))
	}
	args := rawDrv.trackerSQLs[0].args
	if len(args) != 3 {
		t.Fatalf("expected 3 args, got %d", len(args))
	}

	gotTanggal, _ := args[0].(string)
	if gotTanggal != "2026-05-11 01:30:45" {
		t.Errorf("expected WIB converted timestamp '2026-05-11 01:30:45', got %q", gotTanggal)
	}

	gotSQL, _ := args[1].(string)
	if len(gotSQL) > maxTrackerSQLBytes {
		t.Errorf("expected sqle <= %d bytes, got %d", maxTrackerSQLBytes, len(gotSQL))
	}
	if !utf8.ValidString(gotSQL) {
		t.Errorf("expected truncated sqle to remain valid UTF-8")
	}

	gotUser, _ := args[2].(string)
	if utf8.RuneCountInString(gotUser) != maxTrackerUserRunes {
		t.Errorf("expected usere truncated to %d runes, got %d", maxTrackerUserRunes, utf8.RuneCountInString(gotUser))
	}
}
