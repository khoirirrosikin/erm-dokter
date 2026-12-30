package laboratorium

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	mysqlDriver "github.com/go-sql-driver/mysql"

	"erm-dokter/internal/pkg/crypto"
	"erm-dokter/internal/shared"
)

type stubLabQueryFunc func(query string, args []driver.NamedValue) ([]string, [][]driver.Value, error)

type stubLabConnector struct {
	fn stubLabQueryFunc
}

func (c *stubLabConnector) Connect(context.Context) (driver.Conn, error) {
	return &stubLabConn{fn: c.fn}, nil
}

func (c *stubLabConnector) Driver() driver.Driver { return nil }

type stubLabConn struct {
	fn stubLabQueryFunc
}

func (c *stubLabConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("prepare not supported in stub")
}
func (c *stubLabConn) Close() error              { return nil }
func (c *stubLabConn) Begin() (driver.Tx, error) { return nil, errors.New("tx not supported in stub") }

func (c *stubLabConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	cols, rows, err := c.fn(query, args)
	if err != nil {
		return nil, err
	}
	return &stubLabRows{cols: cols, rows: rows}, nil
}

type stubLabRows struct {
	cols []string
	rows [][]driver.Value
	idx  int
}

func (r *stubLabRows) Columns() []string { return r.cols }
func (r *stubLabRows) Close() error      { return nil }
func (r *stubLabRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.rows) {
		return io.EOF
	}
	copy(dest, r.rows[r.idx])
	r.idx++
	return nil
}

func newStubLabDB(t *testing.T, fn stubLabQueryFunc) *sql.DB {
	t.Helper()
	db := sql.OpenDB(&stubLabConnector{fn: fn})
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func assertDateFormatSQL(t *testing.T, query string, expectedExprs ...string) {
	t.Helper()
	if strings.Contains(query, "%%") || strings.Contains(query, "%!") {
		t.Fatalf("malformed format specifier in rendered SQL: %s", query)
	}
	for _, expr := range expectedExprs {
		if !strings.Contains(query, expr) {
			t.Fatalf("expected SQL to contain %q, got:\n%s", expr, query)
		}
	}
}

func TestRepository_DateFormattingOnLabQueries(t *testing.T) {
	ctx := context.Background()
	filter := FilterRiwayatLab{Page: 1, Limit: 10}

	t.Run("DaftarHasilLabPK & DetailHasilLabPK format pl.tgl_periksa", func(t *testing.T) {
		var capturedSelect string
		db := newStubLabDB(t, func(query string, _ []driver.NamedValue) ([]string, [][]driver.Value, error) {
			if strings.Contains(query, "COUNT(*)") {
				return []string{"total"}, [][]driver.Value{{int64(1)}}, nil
			}
			capturedSelect = query
			return []string{
				"no_rawat", "kode_tindakan", "nama_tindakan", "kategori", "status",
				"tgl_periksa", "jam_periksa", "kd_dokter_perujuk", "nm_dokter_perujuk",
				"kd_dokter_pj", "nm_dokter_pj", "nip_petugas", "nama_petugas",
			}, nil, nil
		})
		repo := NewRepository(db)

		if _, _, err := repo.DaftarHasilLabPK(ctx, "2026/09/04/000001", shared.StatusLanjutRawatJalan, filter); err != nil {
			t.Fatalf("DaftarHasilLabPK unexpected error: %v", err)
		}
		assertDateFormatSQL(t, capturedSelect, "COALESCE(DATE_FORMAT(pl.tgl_periksa, '%Y-%m-%d'), '') AS tgl_periksa")

		capturedSelect = ""
		_, err := repo.DetailHasilLabPK(ctx, "2026/09/04/000001", shared.StatusLanjutRawatJalan, "J01", "2026-09-04", "10:00:00")
		if !errors.Is(err, sql.ErrNoRows) {
			t.Fatalf("expected sql.ErrNoRows, got %v", err)
		}
		assertDateFormatSQL(t, capturedSelect, "COALESCE(DATE_FORMAT(pl.tgl_periksa, '%Y-%m-%d'), '') AS tgl_periksa")
	})

	t.Run("DaftarHasilLabPA & DetailHasilLabPA format pl.tgl_periksa", func(t *testing.T) {
		var capturedSelect string
		db := newStubLabDB(t, func(query string, _ []driver.NamedValue) ([]string, [][]driver.Value, error) {
			if strings.Contains(query, "COUNT(*)") {
				return []string{"total"}, [][]driver.Value{{int64(1)}}, nil
			}
			capturedSelect = query
			return []string{
				"no_rawat", "kode_tindakan", "nama_tindakan", "kategori", "status",
				"tgl_periksa", "jam_periksa", "kd_dokter_perujuk", "nm_dokter_perujuk",
				"kd_dokter_pj", "nm_dokter_pj", "nip_petugas", "nama_petugas",
			}, nil, nil
		})
		repo := NewRepository(db)

		if _, _, err := repo.DaftarHasilLabPA(ctx, "2026/09/04/000001", shared.StatusLanjutRawatJalan, filter); err != nil {
			t.Fatalf("DaftarHasilLabPA unexpected error: %v", err)
		}
		assertDateFormatSQL(t, capturedSelect, "COALESCE(DATE_FORMAT(pl.tgl_periksa, '%Y-%m-%d'), '') AS tgl_periksa")

		capturedSelect = ""
		_, err := repo.DetailHasilLabPA(ctx, "2026/09/04/000001", shared.StatusLanjutRawatJalan, "J01", "2026-09-04", "10:00:00")
		if !errors.Is(err, sql.ErrNoRows) {
			t.Fatalf("expected sql.ErrNoRows, got %v", err)
		}
		assertDateFormatSQL(t, capturedSelect, "COALESCE(DATE_FORMAT(pl.tgl_periksa, '%Y-%m-%d'), '') AS tgl_periksa")
	})

	t.Run("DaftarHasilLabMB & DetailHasilLabMB format pl.tgl_periksa", func(t *testing.T) {
		var capturedSelect string
		db := newStubLabDB(t, func(query string, _ []driver.NamedValue) ([]string, [][]driver.Value, error) {
			if strings.Contains(query, "COUNT(*)") {
				return []string{"total"}, [][]driver.Value{{int64(1)}}, nil
			}
			capturedSelect = query
			return []string{
				"no_rawat", "kode_tindakan", "nama_tindakan", "kategori", "status",
				"tgl_periksa", "jam_periksa", "kd_dokter_perujuk", "nm_dokter_perujuk",
				"kd_dokter_pj", "nm_dokter_pj", "nip_petugas", "nama_petugas",
			}, nil, nil
		})
		repo := NewRepository(db)

		if _, _, err := repo.DaftarHasilLabMB(ctx, "2026/09/04/000001", shared.StatusLanjutRawatJalan, filter); err != nil {
			t.Fatalf("DaftarHasilLabMB unexpected error: %v", err)
		}
		assertDateFormatSQL(t, capturedSelect, "COALESCE(DATE_FORMAT(pl.tgl_periksa, '%Y-%m-%d'), '') AS tgl_periksa")

		capturedSelect = ""
		_, err := repo.DetailHasilLabMB(ctx, "2026/09/04/000001", shared.StatusLanjutRawatJalan, "J01", "2026-09-04", "10:00:00")
		if !errors.Is(err, sql.ErrNoRows) {
			t.Fatalf("expected sql.ErrNoRows, got %v", err)
		}
		assertDateFormatSQL(t, capturedSelect, "COALESCE(DATE_FORMAT(pl.tgl_periksa, '%Y-%m-%d'), '') AS tgl_periksa")
	})

	t.Run("Permintaan Lab PA queries format pengambilan_bahan & tanggal_pa_sebelumnya", func(t *testing.T) {
		var capturedSelect string
		cols := []string{
			"no_permintaan", "no_rawat", "tgl_permintaan", "jam_permintaan",
			"tgl_sampel", "jam_sampel", "tgl_hasil", "jam_hasil",
			"dokter_perujuk", "nama_dokter_perujuk", "status", "informasi_tambahan",
			"diagnosa_klinis", "pengambilan_bahan", "diperoleh_dengan", "lokasi_jaringan",
			"diawetkan_dengan", "pernah_dilakukan_di", "tanggal_pa_sebelumnya",
			"nomor_pa_sebelumnya", "diagnosa_pa_sebelumnya",
		}
		db := newStubLabDB(t, func(query string, _ []driver.NamedValue) ([]string, [][]driver.Value, error) {
			if strings.Contains(query, "COUNT(") {
				return []string{"total"}, [][]driver.Value{{int64(1)}}, nil
			}
			capturedSelect = query
			return cols, nil, nil
		})
		repo := NewRepository(db)

		wantExprs := []string{
			"COALESCE(DATE_FORMAT(pl.tgl_permintaan, '%Y-%m-%d'), '') AS tgl_permintaan",
			"COALESCE(DATE_FORMAT(pl.tgl_sampel, '%Y-%m-%d'), '') AS tgl_sampel",
			"COALESCE(DATE_FORMAT(pl.tgl_hasil, '%Y-%m-%d'), '') AS tgl_hasil",
			"COALESCE(DATE_FORMAT(pl.pengambilan_bahan, '%Y-%m-%d'), '') AS pengambilan_bahan",
			"COALESCE(DATE_FORMAT(pl.tanggal_pa_sebelumnya, '%Y-%m-%d'), '') AS tanggal_pa_sebelumnya",
		}

		if _, err := repo.DaftarPermintaanLabPA(ctx, "2026/09/04/000001", shared.StatusLanjutRawatJalan); err != nil {
			t.Fatalf("DaftarPermintaanLabPA unexpected error: %v", err)
		}
		assertDateFormatSQL(t, capturedSelect, wantExprs...)

		capturedSelect = ""
		if _, _, err := repo.DaftarPermintaanLabPAByRM(ctx, "000001", shared.StatusLanjutRawatJalan, filter); err != nil {
			t.Fatalf("DaftarPermintaanLabPAByRM unexpected error: %v", err)
		}
		assertDateFormatSQL(t, capturedSelect, wantExprs...)

		capturedSelect = ""
		_, err := repo.DetailPermintaanLabPA(ctx, "PA202609040001")
		if !errors.Is(err, sql.ErrNoRows) {
			t.Fatalf("expected sql.ErrNoRows, got %v", err)
		}
		assertDateFormatSQL(t, capturedSelect, wantExprs...)
	})

	t.Run("Permintaan Lab PK and MB wrap DATE_FORMAT with COALESCE", func(t *testing.T) {
		var capturedSelect string
		cols := []string{
			"no_permintaan", "no_rawat", "tgl_permintaan", "jam_permintaan",
			"tgl_sampel", "jam_sampel", "tgl_hasil", "jam_hasil",
			"dokter_perujuk", "nama_dokter_perujuk", "status", "informasi_tambahan",
			"diagnosa_klinis",
		}
		db := newStubLabDB(t, func(query string, _ []driver.NamedValue) ([]string, [][]driver.Value, error) {
			if strings.Contains(query, "COUNT(") {
				return []string{"total"}, [][]driver.Value{{int64(1)}}, nil
			}
			capturedSelect = query
			return cols, nil, nil
		})
		repo := NewRepository(db)

		wantExprs := []string{
			"COALESCE(DATE_FORMAT(pl.tgl_permintaan, '%Y-%m-%d'), '') AS tgl_permintaan",
			"COALESCE(DATE_FORMAT(pl.tgl_sampel, '%Y-%m-%d'), '') AS tgl_sampel",
			"COALESCE(DATE_FORMAT(pl.tgl_hasil, '%Y-%m-%d'), '') AS tgl_hasil",
		}

		for _, fn := range []struct {
			name string
			run  func() error
		}{
			{"DaftarPermintaanLabPK", func() error { _, err := repo.DaftarPermintaanLabPK(ctx, "2026/09/04/000001", shared.StatusLanjutRawatJalan); return err }},
			{"DaftarPermintaanLabPKByRM", func() error { _, _, err := repo.DaftarPermintaanLabPKByRM(ctx, "000001", shared.StatusLanjutRawatJalan, filter); return err }},
			{"DetailPermintaanLabPK", func() error { _, err := repo.DetailPermintaanLabPK(ctx, "PK01"); if errors.Is(err, sql.ErrNoRows) { return nil }; return err }},
			{"DaftarPermintaanLabMB", func() error { _, err := repo.DaftarPermintaanLabMB(ctx, "2026/09/04/000001", shared.StatusLanjutRawatJalan); return err }},
			{"DaftarPermintaanLabMBByRM", func() error { _, _, err := repo.DaftarPermintaanLabMBByRM(ctx, "000001", shared.StatusLanjutRawatJalan, filter); return err }},
			{"DetailPermintaanLabMB", func() error { _, err := repo.DetailPermintaanLabMB(ctx, "MB01"); if errors.Is(err, sql.ErrNoRows) { return nil }; return err }},
		} {
			capturedSelect = ""
			if err := fn.run(); err != nil {
				t.Fatalf("%s unexpected error: %v", fn.name, err)
			}
			assertDateFormatSQL(t, capturedSelect, wantExprs...)
		}
	})
}

func TestDaftarHasilLabMB_BatchHydratesDetailPKWithoutNestedConn(t *testing.T) {
	headerCols := []string{
		"no_rawat", "kode_tindakan", "nama_tindakan", "kategori", "status",
		"tgl_periksa", "jam_periksa", "kd_dokter_perujuk", "nm_dokter_perujuk",
		"kd_dokter_pj", "nm_dokter_pj", "nip_petugas", "nama_petugas",
	}
	detailCols := []string{
		"no_rawat", "kode_tindakan", "tgl_periksa", "jam_periksa",
		"id_template", "nama_pemeriksaan", "nilai", "satuan", "nilai_rujukan", "keterangan",
	}

	var detailQueryCount int
	var capturedDetailSQL string
	var capturedDetailArgs []driver.NamedValue

	db := newStubLabDB(t, func(query string, args []driver.NamedValue) ([]string, [][]driver.Value, error) {
		switch {
		case strings.Contains(query, "COUNT(*)"):
			return []string{"total"}, [][]driver.Value{{int64(2)}}, nil
		case strings.Contains(query, "FROM detail_periksa_lab dpl"):
			detailQueryCount++
			capturedDetailSQL = query
			capturedDetailArgs = args
			return detailCols, [][]driver.Value{
				{
					"2026/09/04/000001", "MB001", "2026-09-04", "10:15:00",
					int64(101), "Bakteri Aerob", "Klebsiella pneumoniae", "", "Negatif", "Positif",
				},
				{
					"2026/09/04/000001", "MB001", "2026-09-04", "10:15:00",
					int64(0), "Sensitivitas Meropenem", "Sensitif", "mm", ">= 23", "S",
				},
			}, nil
		default:
			return headerCols, [][]driver.Value{
				{
					"2026/09/04/000001", "MB001", "Kultur Sputum", "MB", "Ralan",
					"2026-09-04", "10:15:00", "D001", "dr. Perujuk", "D002", "dr. PJ", "P001", "Analis A",
				},
				{
					"2026/09/04/000002", "MB002", "Pewarnaan Gram", "MB", "Ralan",
					"2026-09-04", "11:00:00", "D001", "dr. Perujuk", "D002", "dr. PJ", "P001", "Analis A",
				},
			}, nil
		}
	})
	db.SetMaxOpenConns(1)

	repo := NewRepository(db)
	filter := FilterRiwayatLab{Page: 1, Limit: 10}

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	list, total, err := repo.DaftarHasilLabMB(ctx, "2026/09/04/000001", shared.StatusLanjutRawatJalan, filter)
	if err != nil {
		t.Fatalf("DaftarHasilLabMB unexpected error: %v", err)
	}
	if total != 2 || len(list) != 2 {
		t.Fatalf("expected total=2 len=2, got total=%d len=%d", total, len(list))
	}
	if detailQueryCount != 1 {
		t.Fatalf("expected 1 batch detail query, got %d", detailQueryCount)
	}
	assertDateFormatSQL(t, capturedDetailSQL, "COALESCE(DATE_FORMAT(dpl.tgl_periksa, '%Y-%m-%d'), '') AS tgl_periksa")
	if len(capturedDetailArgs) != 8 {
		t.Fatalf("expected 8 composite PK args for 2 headers, got %d", len(capturedDetailArgs))
	}

	if len(list[0].DetailPK) != 2 {
		t.Fatalf("expected 2 detail items for first MB header, got %d", len(list[0].DetailPK))
	}
	if list[0].DetailPK[0].IdTemplate != "101" || list[0].DetailPK[0].Nilai != "Klebsiella pneumoniae" {
		t.Fatalf("unexpected first detail item: %+v", list[0].DetailPK[0])
	}
	if list[0].DetailPK[1].IdTemplate != "" || list[0].DetailPK[1].Nilai != "Sensitif" {
		t.Fatalf("unexpected second detail item: %+v", list[0].DetailPK[1])
	}
	if list[1].DetailPK == nil || len(list[1].DetailPK) != 0 {
		t.Fatalf("expected non-nil empty DetailPK slice for header without details, got %#v", list[1].DetailPK)
	}

	detailQueryCount = 0
	listByRM, totalByRM, err := repo.DaftarHasilLabMBByRM(ctx, "000001", shared.StatusLanjut("Semua"), filter)
	if err != nil {
		t.Fatalf("DaftarHasilLabMBByRM unexpected error: %v", err)
	}
	if totalByRM != 2 || len(listByRM) != 2 || detailQueryCount != 1 || len(listByRM[0].DetailPK) != 2 {
		t.Fatalf("unexpected DaftarHasilLabMBByRM result: total=%d len=%d detailQueries=%d", totalByRM, len(listByRM), detailQueryCount)
	}
}

func TestDaftarHasilLabPKAndPA_BatchHydratesWithoutNestedConn(t *testing.T) {
	headerCols := []string{
		"no_rawat", "kode_tindakan", "nama_tindakan", "kategori", "status",
		"tgl_periksa", "jam_periksa", "kd_dokter_perujuk", "nm_dokter_perujuk",
		"kd_dokter_pj", "nm_dokter_pj", "nip_petugas", "nama_petugas",
	}
	filter := FilterRiwayatLab{Page: 1, Limit: 10}

	t.Run("DaftarHasilLabPK & DaftarHasilLabPKByRM succeed with MaxOpenConns=1 in 1 batch query", func(t *testing.T) {
		var detailQueryCount int
		db := newStubLabDB(t, func(query string, _ []driver.NamedValue) ([]string, [][]driver.Value, error) {
			switch {
			case strings.Contains(query, "COUNT(*)"):
				return []string{"total"}, [][]driver.Value{{int64(2)}}, nil
			case strings.Contains(query, "FROM detail_periksa_lab dpl"):
				detailQueryCount++
				return []string{
					"no_rawat", "kode_tindakan", "tgl_periksa", "jam_periksa",
					"id_template", "nama_pemeriksaan", "nilai", "satuan", "nilai_rujukan", "keterangan",
				}, [][]driver.Value{
					{"2026/09/04/000001", "PK001", "2026-09-04", "08:00:00", int64(11), "Hemoglobin", "13.5", "g/dL", "13-17", "N"},
				}, nil
			default:
				return headerCols, [][]driver.Value{
					{"2026/09/04/000001", "PK001", "Darah Lengkap", "PK", "Ralan", "2026-09-04", "08:00:00", "D01", "dr. A", "D02", "dr. B", "P01", "Analis"},
					{"2026/09/04/000002", "PK002", "GDS", "PK", "Ralan", "2026-09-04", "09:00:00", "D01", "dr. A", "D02", "dr. B", "P01", "Analis"},
				}, nil
			}
		})
		db.SetMaxOpenConns(1)
		repo := NewRepository(db)

		ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
		defer cancel()

		list, total, err := repo.DaftarHasilLabPK(ctx, "2026/09/04/000001", shared.StatusLanjutRawatJalan, filter)
		if err != nil {
			t.Fatalf("DaftarHasilLabPK unexpected error: %v", err)
		}
		if total != 2 || len(list) != 2 || detailQueryCount != 1 {
			t.Fatalf("expected total=2 len=2 detailQueries=1, got total=%d len=%d detailQueries=%d", total, len(list), detailQueryCount)
		}
		if len(list[0].DetailPK) != 1 || list[0].DetailPK[0].Nilai != "13.5" {
			t.Fatalf("unexpected PK detail[0]: %+v", list[0].DetailPK)
		}
		if list[1].DetailPK == nil || len(list[1].DetailPK) != 0 {
			t.Fatalf("expected non-nil empty DetailPK on second item, got %#v", list[1].DetailPK)
		}
	})

	t.Run("DaftarHasilLabPA & DaftarHasilLabPAByRM succeed with MaxOpenConns=1 in 1 batch query", func(t *testing.T) {
		var detailQueryCount int
		db := newStubLabDB(t, func(query string, _ []driver.NamedValue) ([]string, [][]driver.Value, error) {
			switch {
			case strings.Contains(query, "COUNT(*)"):
				return []string{"total"}, [][]driver.Value{{int64(2)}}, nil
			case strings.Contains(query, "FROM detail_periksa_labpa dpl"):
				detailQueryCount++
				return []string{
					"no_rawat", "kode_tindakan", "tgl_periksa", "jam_periksa",
					"diagnosa_klinik", "makroskopis", "mikroskopis", "kesimpulan", "kesan",
				}, [][]driver.Value{
					{"2026/09/04/000001", "PA001", "2026-09-04", "10:00:00", "Tumor mammae", "Jaringan padat", "Sel jinak", "Fibroadenoma", "Jinak"},
				}, nil
			default:
				return headerCols, [][]driver.Value{
					{"2026/09/04/000001", "PA001", "Biopsi PA", "PA", "Ralan", "2026-09-04", "10:00:00", "D01", "dr. A", "D02", "dr. B", "P01", "Analis"},
					{"2026/09/04/000002", "PA002", "FNAB", "PA", "Ralan", "2026-09-04", "11:00:00", "D01", "dr. A", "D02", "dr. B", "P01", "Analis"},
				}, nil
			}
		})
		db.SetMaxOpenConns(1)
		repo := NewRepository(db)

		ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
		defer cancel()

		list, total, err := repo.DaftarHasilLabPA(ctx, "2026/09/04/000001", shared.StatusLanjutRawatJalan, filter)
		if err != nil {
			t.Fatalf("DaftarHasilLabPA unexpected error: %v", err)
		}
		if total != 2 || len(list) != 2 || detailQueryCount != 1 {
			t.Fatalf("expected total=2 len=2 detailQueries=1, got total=%d len=%d detailQueries=%d", total, len(list), detailQueryCount)
		}
		if list[0].DetailPA == nil || list[0].DetailPA.Kesimpulan != "Fibroadenoma" {
			t.Fatalf("unexpected PA detail[0]: %+v", list[0].DetailPA)
		}
		if list[1].DetailPA == nil || list[1].DetailPA.Kesimpulan != "" {
			t.Fatalf("expected default empty HasilLabPA struct on second item, got %+v", list[1].DetailPA)
		}
	})
}

func TestDetailHasilLabMB_LoadsDetailPK(t *testing.T) {
	headerCols := []string{
		"no_rawat", "kode_tindakan", "nama_tindakan", "kategori", "status",
		"tgl_periksa", "jam_periksa", "kd_dokter_perujuk", "nm_dokter_perujuk",
		"kd_dokter_pj", "nm_dokter_pj", "nip_petugas", "nama_petugas",
	}

	t.Run("loads detail_periksa_lab and encrypts IdTemplate on handler", func(t *testing.T) {
		db := newStubLabDB(t, func(query string, _ []driver.NamedValue) ([]string, [][]driver.Value, error) {
			if strings.Contains(query, "FROM detail_periksa_lab dpl") {
				return []string{"id_template", "nama_pemeriksaan", "nilai", "satuan", "nilai_rujukan", "keterangan"},
					[][]driver.Value{
						{int64(205), "Kultur Darah", "Tidak ditemukan pertumbuhan kuman", "", "Steril", "Normal"},
					}, nil
			}
			return headerCols, [][]driver.Value{
				{
					"2026/09/04/000001", "MB010", "Kultur Darah Aerob", "MB", "Ranap",
					"2026-09-04", "14:30:00", "D001", "dr. Perujuk", "D002", "dr. PJ", "P001", "Analis B",
				},
			}, nil
		})
		db.SetMaxOpenConns(1)

		repo := NewRepository(db)
		item, err := repo.DetailHasilLabMB(context.Background(), "2026/09/04/000001", shared.StatusLanjutRawatInap, "MB010", "2026-09-04", "14:30:00")
		if err != nil {
			t.Fatalf("DetailHasilLabMB unexpected error: %v", err)
		}
		if len(item.DetailPK) != 1 || item.DetailPK[0].IdTemplate != "205" {
			t.Fatalf("expected DetailPK with IdTemplate=205, got %+v", item.DetailPK)
		}

		encKey := "0123456789abcdef0123456789abcdef"
		h := NewHandler(nil, encKey)
		h.encryptHasilLab(item, "")

		decTemplateID, err := crypto.Decrypt(item.DetailPK[0].IdTemplate, encKey)
		if err != nil || decTemplateID != "205" {
			t.Fatalf("expected encrypted IdTemplate to decrypt to 205, got %q (err=%v)", decTemplateID, err)
		}
	})

	t.Run("propagates error when fetchDetailPK fails", func(t *testing.T) {
		wantErr := errors.New("detail_periksa_lab read error")
		db := newStubLabDB(t, func(query string, _ []driver.NamedValue) ([]string, [][]driver.Value, error) {
			if strings.Contains(query, "FROM detail_periksa_lab dpl") {
				return nil, nil, wantErr
			}
			return headerCols, [][]driver.Value{
				{
					"2026/09/04/000001", "MB010", "Kultur Darah Aerob", "MB", "Ranap",
					"2026-09-04", "14:30:00", "D001", "dr. Perujuk", "D002", "dr. PJ", "P001", "Analis B",
				},
			}, nil
		})

		repo := NewRepository(db)
		_, err := repo.DetailHasilLabMB(context.Background(), "2026/09/04/000001", shared.StatusLanjutRawatInap, "MB010", "2026-09-04", "14:30:00")
		if !errors.Is(err, wantErr) {
			t.Fatalf("expected %v, got %v", wantErr, err)
		}
	})
}

type labTxDriver struct {
	attempt    atomic.Int32
	rollbacks  atomic.Int32
	commits    atomic.Int32
	stmtOpens  atomic.Int32
	stmtCloses atomic.Int32

	queryFn  func(attempt int, query string, args []driver.NamedValue) ([]string, [][]driver.Value, error)
	execFn   func(attempt int, query string, args []driver.NamedValue) error
	stmtExec func(attempt int, query string, args []driver.NamedValue) error
}

func (d *labTxDriver) Connect(context.Context) (driver.Conn, error) {
	return &labTxConn{drv: d}, nil
}
func (d *labTxDriver) Driver() driver.Driver { return nil }

type labTxConn struct {
	drv        *labTxDriver
	curAttempt int
}

func (c *labTxConn) Close() error { return nil }

func (c *labTxConn) Begin() (driver.Tx, error) {
	c.curAttempt = int(c.drv.attempt.Add(1))
	return &labTx{drv: c.drv}, nil
}

func (c *labTxConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	cols, rows, err := c.drv.queryFn(c.curAttempt, query, args)
	if err != nil {
		return nil, err
	}
	return &stubLabRows{cols: cols, rows: rows}, nil
}

func (c *labTxConn) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	if c.drv.execFn != nil {
		if err := c.drv.execFn(c.curAttempt, query, args); err != nil {
			return nil, err
		}
	}
	return driver.RowsAffected(1), nil
}

func (c *labTxConn) Prepare(query string) (driver.Stmt, error) {
	c.drv.stmtOpens.Add(1)
	return &labTxStmt{drv: c.drv, attempt: c.curAttempt, query: query}, nil
}

type labTx struct {
	drv  *labTxDriver
	done bool
}

func (t *labTx) Commit() error {
	t.done = true
	t.drv.commits.Add(1)
	return nil
}

func (t *labTx) Rollback() error {
	if !t.done {
		t.done = true
		t.drv.rollbacks.Add(1)
	}
	return nil
}

type labTxStmt struct {
	drv     *labTxDriver
	attempt int
	query   string
}

func (s *labTxStmt) Close() error {
	s.drv.stmtCloses.Add(1)
	return nil
}
func (s *labTxStmt) NumInput() int                                 { return -1 }
func (s *labTxStmt) Exec([]driver.Value) (driver.Result, error)    { return nil, errors.New("unexpected Exec") }
func (s *labTxStmt) Query([]driver.Value) (driver.Rows, error)     { return nil, errors.New("unexpected Query") }
func (s *labTxStmt) ExecContext(_ context.Context, args []driver.NamedValue) (driver.Result, error) {
	if s.drv.stmtExec != nil {
		if err := s.drv.stmtExec(s.attempt, s.query, args); err != nil {
			return nil, err
		}
	}
	return driver.RowsAffected(1), nil
}

func TestSimpanPermintaanLab_PK_PA_MB_RetryAndCleanClose(t *testing.T) {
	newRetryDriver := func(t *testing.T, prefix string) *labTxDriver {
		t.Helper()
		return &labTxDriver{
			queryFn: func(attempt int, query string, _ []driver.NamedValue) ([]string, [][]driver.Value, error) {
				if strings.Contains(strings.ToUpper(query), "FOR UPDATE") {
					t.Fatalf("query must NOT contain FOR UPDATE: %s", query)
				}
				if attempt == 1 {
					return nil, nil, &mysqlDriver.MySQLError{Number: 1213, Message: "Deadlock found"}
				}
				if attempt == 2 {
					return []string{"noorder"}, nil, nil
				}
				return []string{"noorder"}, [][]driver.Value{{prefix + "202611120001"}}, nil
			},
			execFn: func(attempt int, _ string, _ []driver.NamedValue) error {
				if attempt == 2 {
					return &mysqlDriver.MySQLError{Number: 1062, Message: "Duplicate entry"}
				}
				return nil
			},
		}
	}

	t.Run("Lab PK recovers after 1213 and 1062 and closes both prepared statements", func(t *testing.T) {
		drv := newRetryDriver(t, "PK")
		db := sql.OpenDB(drv)
		defer db.Close()
		repo := NewRepository(db)

		got, err := repo.SimpanPermintaanLabPK(
			context.Background(),
			"2026/11/12/000001", "DR001", shared.StatusLanjutRawatJalan,
			SimpanPermintaanLabPKRequest{
				PermintaanLabHeaderRequest: PermintaanLabHeaderRequest{
					TanggalPermintaan: "2026-11-12", JamPermintaan: "09:00:00", DiagnosaKlinis: "Demam",
				},
			},
			[]string{"PK01"},
			map[string][]int{"PK01": {101, 102}},
		)
		if err != nil || got != "PK202611120002" {
			t.Fatalf("expected PK202611120002, got %q (err=%v)", got, err)
		}
		if drv.attempt.Load() != 3 || drv.rollbacks.Load() != 2 || drv.commits.Load() != 1 {
			t.Fatalf("unexpected tx counts: attempts=%d rollbacks=%d commits=%d", drv.attempt.Load(), drv.rollbacks.Load(), drv.commits.Load())
		}
		if opens, closes := drv.stmtOpens.Load(), drv.stmtCloses.Load(); opens != 2 || closes != 2 {
			t.Fatalf("expected 2 stmts opened & closed, got opens=%d closes=%d", opens, closes)
		}
	})

	t.Run("Lab PA recovers after 1213 and 1062 and closes prepared statement", func(t *testing.T) {
		drv := newRetryDriver(t, "PA")
		db := sql.OpenDB(drv)
		defer db.Close()
		repo := NewRepository(db)

		got, err := repo.SimpanPermintaanLabPA(
			context.Background(),
			"2026/11/12/000001", "DR001", shared.StatusLanjutRawatJalan,
			SimpanPermintaanLabPARequest{
				PermintaanLabHeaderRequest: PermintaanLabHeaderRequest{
					TanggalPermintaan: "2026-11-12", JamPermintaan: "09:00:00", DiagnosaKlinis: "Biopsi",
				},
			},
			[]string{"PA01"},
		)
		if err != nil || got != "PA202611120002" {
			t.Fatalf("expected PA202611120002, got %q (err=%v)", got, err)
		}
		if drv.attempt.Load() != 3 || drv.rollbacks.Load() != 2 || drv.commits.Load() != 1 {
			t.Fatalf("unexpected tx counts: attempts=%d rollbacks=%d commits=%d", drv.attempt.Load(), drv.rollbacks.Load(), drv.commits.Load())
		}
		if opens, closes := drv.stmtOpens.Load(), drv.stmtCloses.Load(); opens != 1 || closes != 1 {
			t.Fatalf("expected 1 stmt opened & closed, got opens=%d closes=%d", opens, closes)
		}
	})

	t.Run("Lab MB recovers after 1213 and 1062 and child 1062 fails immediately", func(t *testing.T) {
		drv := newRetryDriver(t, "MB")
		db := sql.OpenDB(drv)
		defer db.Close()
		repo := NewRepository(db)

		got, err := repo.SimpanPermintaanLabMB(
			context.Background(),
			"2026/11/12/000001", "DR001", shared.StatusLanjutRawatJalan,
			SimpanPermintaanLabMBRequest{
				PermintaanLabHeaderRequest: PermintaanLabHeaderRequest{
					TanggalPermintaan: "2026-11-12", JamPermintaan: "09:00:00", DiagnosaKlinis: "Kultur",
				},
			},
			[]string{"MB01"},
			map[string][]int{"MB01": {201}},
		)
		if err != nil || got != "MB202611120002" {
			t.Fatalf("expected MB202611120002, got %q (err=%v)", got, err)
		}

		childDupDrv := &labTxDriver{
			queryFn: func(_ int, _ string, _ []driver.NamedValue) ([]string, [][]driver.Value, error) {
				return []string{"noorder"}, nil, nil
			},
			stmtExec: func(_ int, _ string, _ []driver.NamedValue) error {
				return &mysqlDriver.MySQLError{Number: 1062, Message: "Duplicate child entry"}
			},
		}
		dbDup := sql.OpenDB(childDupDrv)
		defer dbDup.Close()
		repoDup := NewRepository(dbDup)

		_, err = repoDup.SimpanPermintaanLabMB(
			context.Background(),
			"2026/11/12/000001", "DR001", shared.StatusLanjutRawatJalan,
			SimpanPermintaanLabMBRequest{
				PermintaanLabHeaderRequest: PermintaanLabHeaderRequest{
					TanggalPermintaan: "2026-11-12", JamPermintaan: "09:00:00", DiagnosaKlinis: "Kultur",
				},
			},
			[]string{"MB01", "MB01"},
			nil,
		)
		if err == nil || childDupDrv.attempt.Load() != 1 || childDupDrv.rollbacks.Load() != 1 {
			t.Fatalf("expected immediate stop on child 1062, got err=%v attempts=%d rollbacks=%d", err, childDupDrv.attempt.Load(), childDupDrv.rollbacks.Load())
		}
	})
}

type labZeroAffectedDriver struct {
	queries   []string
	rollbacks atomic.Int32
}

func (d *labZeroAffectedDriver) Connect(context.Context) (driver.Conn, error) {
	return &labZeroAffectedConn{drv: d}, nil
}
func (d *labZeroAffectedDriver) Driver() driver.Driver { return nil }

type labZeroAffectedConn struct {
	drv *labZeroAffectedDriver
}

func (c *labZeroAffectedConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("unexpected Prepare after failed header guard")
}
func (c *labZeroAffectedConn) Close() error { return nil }
func (c *labZeroAffectedConn) Begin() (driver.Tx, error) {
	return &labZeroAffectedTx{drv: c.drv}, nil
}
func (c *labZeroAffectedConn) ExecContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Result, error) {
	c.drv.queries = append(c.drv.queries, query)
	return driver.RowsAffected(0), nil
}

type labZeroAffectedTx struct {
	drv *labZeroAffectedDriver
}

func (t *labZeroAffectedTx) Commit() error { return nil }
func (t *labZeroAffectedTx) Rollback() error {
	t.drv.rollbacks.Add(1)
	return nil
}

func TestRepository_UpdateAndHapusLab_AtomicUnlockedGuard(t *testing.T) {
	drv := &labZeroAffectedDriver{}
	db := sql.OpenDB(drv)
	defer db.Close()
	repo := NewRepository(db)

	hdr := PermintaanLabHeaderRequest{
		TanggalPermintaan: "2026-11-16",
		JamPermintaan:     "10:00:00",
		DiagnosaKlinis:    "Febris",
	}

	if err := repo.UpdatePermintaanLabPK(context.Background(), "PK01", SimpanPermintaanLabPKRequest{PermintaanLabHeaderRequest: hdr}, []string{"L01"}, nil); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected sql.ErrNoRows for PK update, got %v", err)
	}
	if err := repo.HapusPermintaanLabPK(context.Background(), "PK01"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected sql.ErrNoRows for PK delete, got %v", err)
	}

	if err := repo.UpdatePermintaanLabPA(context.Background(), "PA01", SimpanPermintaanLabPARequest{PermintaanLabHeaderRequest: hdr}, []string{"PA1"}); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected sql.ErrNoRows for PA update, got %v", err)
	}
	if err := repo.HapusPermintaanLabPA(context.Background(), "PA01"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected sql.ErrNoRows for PA delete, got %v", err)
	}

	if err := repo.UpdatePermintaanLabMB(context.Background(), "MB01", SimpanPermintaanLabMBRequest{PermintaanLabHeaderRequest: hdr}, []string{"MB1"}, nil); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected sql.ErrNoRows for MB update, got %v", err)
	}
	if err := repo.HapusPermintaanLabMB(context.Background(), "MB01"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected sql.ErrNoRows for MB delete, got %v", err)
	}

	if len(drv.queries) != 6 || drv.rollbacks.Load() != 3 {
		t.Fatalf("expected 6 guarded queries (3 updates rolled back + 3 single-stmt deletes), got queries=%d rollbacks=%d", len(drv.queries), drv.rollbacks.Load())
	}
	for _, q := range drv.queries {
		if strings.Contains(strings.ToUpper(q), "FOR UPDATE") || !strings.Contains(q, "stts_bayar = 'Sudah'") {
			t.Fatalf("expected stts_bayar guard without FOR UPDATE, got: %s", q)
		}
	}
}

func TestRepository_PermintaanLabByRM_OutOfRangePageReturnsNonNilSlice(t *testing.T) {
	ctx := context.Background()
	filter := FilterRiwayatLab{Page: 5, Limit: 10}

	db := newStubLabDB(t, func(query string, _ []driver.NamedValue) ([]string, [][]driver.Value, error) {
		if strings.Contains(query, "COUNT(") {
			return []string{"total"}, [][]driver.Value{{int64(2)}}, nil
		}
		if strings.Contains(query, "permintaan_labpa") {
			return []string{
				"no_permintaan", "no_rawat", "tgl_permintaan", "jam_permintaan",
				"tgl_sampel", "jam_sampel", "tgl_hasil", "jam_hasil",
				"dokter_perujuk", "nama_dokter_perujuk", "status", "informasi_tambahan",
				"diagnosa_klinis", "pengambilan_bahan", "diperoleh_dengan", "lokasi_jaringan",
				"diawetkan_dengan", "pernah_dilakukan_di", "tanggal_pa_sebelumnya",
				"nomor_pa_sebelumnya", "diagnosa_pa_sebelumnya",
			}, nil, nil
		}
		return []string{
			"no_permintaan", "no_rawat", "tgl_permintaan", "jam_permintaan",
			"tgl_sampel", "jam_sampel", "tgl_hasil", "jam_hasil",
			"dokter_perujuk", "nama_dokter_perujuk", "status", "informasi_tambahan",
			"diagnosa_klinis",
		}, nil, nil
	})
	repo := NewRepository(db)

	pkList, pkTotal, err := repo.DaftarPermintaanLabPKByRM(ctx, "000001", shared.StatusLanjutRawatJalan, filter)
	if err != nil || pkTotal != 2 || pkList == nil || len(pkList) != 0 {
		t.Fatalf("expected non-nil empty PK list with total=2, got nil=%v len=%d total=%d err=%v", pkList == nil, len(pkList), pkTotal, err)
	}
	paList, paTotal, err := repo.DaftarPermintaanLabPAByRM(ctx, "000001", shared.StatusLanjutRawatJalan, filter)
	if err != nil || paTotal != 2 || paList == nil || len(paList) != 0 {
		t.Fatalf("expected non-nil empty PA list with total=2, got nil=%v len=%d total=%d err=%v", paList == nil, len(paList), paTotal, err)
	}
	mbList, mbTotal, err := repo.DaftarPermintaanLabMBByRM(ctx, "000001", shared.StatusLanjutRawatJalan, filter)
	if err != nil || mbTotal != 2 || mbList == nil || len(mbList) != 0 {
		t.Fatalf("expected non-nil empty MB list with total=2, got nil=%v len=%d total=%d err=%v", mbList == nil, len(mbList), mbTotal, err)
	}
}

func TestPilihNilaiRujukan_AndDetailPermintaanLabPKMB(t *testing.T) {
	t.Run("pilihNilaiRujukan memilih LD/LA/PD/PA sesuai gender, usia, dan fallback", func(t *testing.T) {
		cases := []struct {
			name                          string
			jk, tglLahir, tglAcuan        string
			umurDaftar                    int
			sttsUmur                      string
			ld, la, pd, pa, expectedValue string
		}{
			{"Laki dewasa", "L", "1990-05-01", "2026-12-28", 36, "Th", "13-17", "11-15", "12-16", "10-14", "13-17"},
			{"Laki anak via tgl_lahir", "L", "2018-05-01", "2026-12-28", 8, "Th", "13-17", "11-15", "12-16", "10-14", "11-15"},
			{"Perempuan dewasa", "P", "1995-05-01", "2026-12-28", 31, "Th", "13-17", "11-15", "12-16", "10-14", "12-16"},
			{"Perempuan anak via sttsumur Bl (tgl_lahir kosong)", "P", "0000-00-00", "2026-12-28", 6, "Bl", "13-17", "11-15", "12-16", "10-14", "10-14"},
			{"Perempuan anak fallback ke PD jika PA kosong", "P", "2020-01-01", "2026-12-28", 6, "Th", "13-17", "", "12-16", "", "12-16"},
			{"Perempuan dewasa fallback ke LD jika PD kosong", "P", "1990-01-01", "2026-12-28", 36, "Th", "70-110", "", "", "", "70-110"},
			{"Semua kolom kosong mengembalikan string kosong", "P", "1990-01-01", "2026-12-28", 36, "Th", "", "", "", "", ""},
		}
		for _, tc := range cases {
			got := pilihNilaiRujukan(tc.jk, tc.tglLahir, tc.tglAcuan, tc.umurDaftar, tc.sttsUmur, tc.ld, tc.la, tc.pd, tc.pa)
			if got != tc.expectedValue {
				t.Errorf("%s: expected %q, got %q", tc.name, tc.expectedValue, got)
			}
		}
	})

	t.Run("DetailPermintaanLabPK dan MB memilih nilai_rujukan sesuai pasien", func(t *testing.T) {
		ctx := context.Background()
		headerCols := []string{
			"no_permintaan", "no_rawat", "tgl_permintaan", "jam_permintaan",
			"tgl_sampel", "jam_sampel", "tgl_hasil", "jam_hasil",
			"dokter_perujuk", "nama_dokter_perujuk", "status", "informasi_tambahan",
			"diagnosa_klinis",
		}
		detailCols := []string{
			"kode_tindakan", "nama_tindakan", "status_bayar", "id_template",
			"nama_pemeriksaan", "satuan", "nilai_rujukan_ld", "nilai_rujukan_la",
			"nilai_rujukan_pd", "nilai_rujukan_pa", "jk", "tgl_lahir",
			"umurdaftar", "sttsumur", "status_bayar_template",
		}

		db := newStubLabDB(t, func(query string, _ []driver.NamedValue) ([]string, [][]driver.Value, error) {
			if strings.Contains(query, "FROM permintaan_pemeriksaan_lab") {
				return detailCols, [][]driver.Value{
					{
						"LAB01", "Darah Rutin", "Belum", int64(10),
						"Hemoglobin", "g/dL", "13-17", "11-15",
						"12-16", "10-14", "P", "1995-03-10",
						int64(31), "Th", "Belum",
					},
				}, nil
			}
			return headerCols, [][]driver.Value{
				{
					"PK202612280001", "2026/12/28/000001", "2026-12-28", "09:00:00",
					"", "00:00:00", "", "00:00:00",
					"DR01", "dr. Budi", "ralan", "-", "Anemia",
				},
			}, nil
		})
		repo := NewRepository(db)

		detailPK, err := repo.DetailPermintaanLabPK(ctx, "PK202612280001")
		if err != nil {
			t.Fatalf("DetailPermintaanLabPK unexpected error: %v", err)
		}
		if len(detailPK.Pemeriksaan) != 1 || len(detailPK.Pemeriksaan[0].DetailTemplate) != 1 {
			t.Fatalf("unexpected PK detail structure: %+v", detailPK)
		}
		if got := detailPK.Pemeriksaan[0].DetailTemplate[0].NilaiRujukan; got != "12-16" {
			t.Fatalf("expected PK NilaiRujukan '12-16' (PD), got %q", got)
		}

		detailMB, err := repo.DetailPermintaanLabMB(ctx, "MB202612280001")
		if err != nil {
			t.Fatalf("DetailPermintaanLabMB unexpected error: %v", err)
		}
		if len(detailMB.Pemeriksaan) != 1 || len(detailMB.Pemeriksaan[0].DetailTemplate) != 1 {
			t.Fatalf("unexpected MB detail structure: %+v", detailMB)
		}
		if got := detailMB.Pemeriksaan[0].DetailTemplate[0].NilaiRujukan; got != "12-16" {
			t.Fatalf("expected MB NilaiRujukan '12-16' (PD), got %q", got)
		}
	})
}

func TestRepository_Laboratorium_Batch4(t *testing.T) {
	ctx := context.Background()

	t.Run("GetTemplateIDsByTindakan mengembalikan id_template terurut urut ASC, id_template ASC", func(t *testing.T) {
		var capturedSQL string
		db := newStubLabDB(t, func(query string, args []driver.NamedValue) ([]string, [][]driver.Value, error) {
			capturedSQL = query
			return []string{"kd_jenis_prw", "id_template"}, [][]driver.Value{
				{"LAB01", int64(101)},
				{"LAB01", int64(102)},
			}, nil
		})
		repo := NewRepository(db)
		res, err := repo.GetTemplateIDsByTindakan(ctx, []string{"LAB01", "MB_NO_TMPL"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !strings.Contains(capturedSQL, "ORDER BY kd_jenis_prw ASC, urut ASC, id_template ASC") {
			t.Fatalf("expected ordering by urut ASC, id_template ASC, got: %s", capturedSQL)
		}
		if len(res["LAB01"]) != 2 || res["LAB01"][0] != 101 || res["LAB01"][1] != 102 {
			t.Fatalf("expected [101 102] for LAB01, got %v", res["LAB01"])
		}
		if len(res["MB_NO_TMPL"]) != 0 {
			t.Fatalf("expected 0 templates for MB_NO_TMPL, got %v", res["MB_NO_TMPL"])
		}
	})

	t.Run("DetailHasilLab PK/PA/MB memfilter AND pl.status = ? dan menormalisasi kolom status", func(t *testing.T) {
		cases := []struct {
			name   string
			call   func(repo Repository) error
			status string
		}{
			{
				name: "PK Ralan",
				call: func(repo Repository) error {
					_, err := repo.DetailHasilLabPK(ctx, "2026/09/04/000001", shared.StatusLanjutRawatJalan, "J01", "2026-09-04", "10:00:00")
					return err
				},
				status: "Ralan",
			},
			{
				name: "PA Ranap",
				call: func(repo Repository) error {
					_, err := repo.DetailHasilLabPA(ctx, "2026/09/04/000001", shared.StatusLanjutRawatInap, "PA01", "2026-09-04", "10:00:00")
					return err
				},
				status: "Ranap",
			},
			{
				name: "MB Ralan",
				call: func(repo Repository) error {
					_, err := repo.DetailHasilLabMB(ctx, "2026/09/04/000001", shared.StatusLanjutRawatJalan, "MB01", "2026-09-04", "10:00:00")
					return err
				},
				status: "Ralan",
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				var capturedSQL string
				var capturedArgs []driver.NamedValue
				db := newStubLabDB(t, func(query string, args []driver.NamedValue) ([]string, [][]driver.Value, error) {
					capturedSQL = query
					capturedArgs = args
					return []string{
						"no_rawat", "kode_tindakan", "nama_tindakan", "kategori", "status",
						"tgl_periksa", "jam_periksa", "kd_dokter_perujuk", "nm_dokter_perujuk",
						"kd_dokter_pj", "nm_dokter_pj", "nip_petugas", "nama_petugas",
					}, nil, nil
				})
				repo := NewRepository(db)
				err := tc.call(repo)
				if !errors.Is(err, sql.ErrNoRows) {
					t.Fatalf("expected sql.ErrNoRows, got %v", err)
				}
				if !strings.Contains(capturedSQL, "AND pl.status = ?") {
					t.Errorf("expected AND pl.status = ? in SQL: %s", capturedSQL)
				}
				if !strings.Contains(capturedSQL, "WHEN LOWER(COALESCE(pl.status, '')) = 'ralan' THEN 'Ralan'") {
					t.Errorf("expected normalized status CASE in SQL: %s", capturedSQL)
				}
				if len(capturedArgs) != 5 || capturedArgs[4].Value != tc.status {
					t.Errorf("expected 5th arg %q, got %+v", tc.status, capturedArgs)
				}
			})
		}
	})

	t.Run("SimpanPermintaanLabPA menyimpan string kosong '' bukan NULL untuk field teks opsional dan '0000-00-00' untuk tanggal PA kosong", func(t *testing.T) {
		var capturedInsertArgs []driver.NamedValue
		drv := &labTxDriver{
			queryFn: func(_ int, _ string, _ []driver.NamedValue) ([]string, [][]driver.Value, error) {
				return []string{"max_seq"}, [][]driver.Value{{int64(0)}}, nil
			},
			execFn: func(_ int, query string, args []driver.NamedValue) error {
				if strings.Contains(query, "INSERT INTO permintaan_labpa") {
					capturedInsertArgs = append([]driver.NamedValue(nil), args...)
				}
				return nil
			},
		}
		db := sql.OpenDB(drv)
		defer db.Close()

		repo := NewRepository(db)
		req := SimpanPermintaanLabPARequest{
			PermintaanLabHeaderRequest: PermintaanLabHeaderRequest{
				NoRawat:           "2026/09/04/000001",
				TanggalPermintaan: "2026-09-04",
				JamPermintaan:     "09:00:00",
				DiagnosaKlinis:    "Tumor",
				InformasiTambahan: "-",
			},
			DataKlinisJaringanPA: DataKlinisJaringanPA{},
		}
		_, err := repo.SimpanPermintaanLabPA(ctx, req.NoRawat, "DR01", shared.StatusLanjutRawatJalan, req, []string{"PA01"})
		if err != nil {
			t.Fatalf("SimpanPermintaanLabPA unexpected error: %v", err)
		}
		if len(capturedInsertArgs) != 16 {
			t.Fatalf("expected 16 args for permintaan_labpa insert, got %d", len(capturedInsertArgs))
		}
		// args[8]=pengambilan_bahan, [9..12]=text, [13]=tanggal_pa_sebelumnya, [14..15]=text
		if capturedInsertArgs[8].Value != "2026-09-04" {
			t.Errorf("expected pengambilan_bahan fallback to '2026-09-04', got %#v", capturedInsertArgs[8].Value)
		}
		for _, idx := range []int{9, 10, 11, 12, 14, 15} {
			v, ok := capturedInsertArgs[idx].Value.(string)
			if !ok || v != "" {
				t.Errorf("arg[%d] expected empty string '' (not nil) for Java Khanza compatibility, got %#v", idx, capturedInsertArgs[idx].Value)
			}
		}
		if capturedInsertArgs[13].Value != "0000-00-00" {
			t.Errorf("expected tanggal_pa_sebelumnya '0000-00-00', got %#v", capturedInsertArgs[13].Value)
		}
	})
}

