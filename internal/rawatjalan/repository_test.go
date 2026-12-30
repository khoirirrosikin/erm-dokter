package rawatjalan

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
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

type stubExecHandler func(query string, args []driver.NamedValue) (driver.Result, error)

type stubDriver struct {
	mu          sync.Mutex
	calls       []stubQueryCall
	handler     stubQueryHandler
	execHandler stubExecHandler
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

func (c *stubConn) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	c.drv.record(query, args)
	if c.drv.execHandler != nil {
		return c.drv.execHandler(query, args)
	}
	return driver.RowsAffected(1), nil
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

var rjDriverSeq atomic.Uint64

func openStubRawatJalanDB(t *testing.T, handler stubQueryHandler) (*sql.DB, *stubDriver) {
	t.Helper()
	drv := &stubDriver{handler: handler}
	name := fmt.Sprintf("rawatjalan_stub_%d", rjDriverSeq.Add(1))
	sql.Register(name, drv)
	db, err := sql.Open(name, "")
	if err != nil {
		t.Fatalf("failed to open stub db: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db, drv
}

var kunjunganColumns = []string{
	"no_rawat", "no_registrasi", "tanggal_registrasi", "jam_registrasi",
	"no_rekam_medis", "nama_pasien", "jenis_kelamin", "tanggal_lahir", "alamat",
	"kode_poli_asal", "nama_poli_asal", "kode_dokter_asal", "nama_dokter_asal",
	"kode_poli_rujukan", "nama_poli_rujukan", "kode_dokter_rujukan", "nama_dokter_rujukan",
	"kode_penjamin", "nama_penjamin", "status_pemeriksaan", "status_lanjut", "status_bayar",
	"jenis_antrean", "golongan_darah", "agama", "no_telepon", "no_peserta", "no_ktp",
	"penanggung_jawab", "hubungan_penanggung_jawab", "alamat_penanggung_jawab",
}

func sampleKunjunganRow(
	noRawat, tgl, jam, namaPasien, namaPenjamin, jenisAntrean, kdPoliRujukan, kdDokterRujukan string,
) []driver.Value {
	return []driver.Value{
		noRawat, "001", tgl, jam,
		"000123", namaPasien, "L", "1990-05-10", "Jl. Mawar 1",
		"INT", "Poli Dalam", "DR001", "dr. Budi",
		kdPoliRujukan, "Poli Paru", kdDokterRujukan, "dr. Andy, Sp.P",
		"BPJ", namaPenjamin, "Belum", "Ralan", "Sudah Bayar",
		jenisAntrean, "O", "ISLAM", "08123456789", "0001", "357901",
		"Keluarga", "SAUDARA", "Jl. Mawar 1",
	}
}

func TestBuildNoRawatBounds(t *testing.T) {
	lower, upper, ok := buildNoRawatBounds("2026-04-22", "2026-04-22")
	if !ok {
		t.Fatal("expected valid bounds")
	}
	if lower != "2026/01/22/" {
		t.Errorf("expected lower bound 2026/01/22/, got %q", lower)
	}
	if upper != "2026/07/23/" {
		t.Errorf("expected upper bound 2026/07/23/, got %q", upper)
	}
}

func TestDaftarAntreanDokter_ServiceKey_MergesRujukanAndAppliesPKWindow(t *testing.T) {
	db, drv := openStubRawatJalanDB(t, func(query string, _ []driver.NamedValue) (driver.Rows, error) {
		switch {
		case strings.HasPrefix(query, "SELECT COUNT(*) FROM reg_periksa r"):
			return &stubRows{cols: []string{"count"}, data: [][]driver.Value{{int64(1)}}}, nil
		case strings.HasPrefix(query, "SELECT COUNT(*) FROM rujukan_internal_poli rip"):
			return &stubRows{cols: []string{"count"}, data: [][]driver.Value{{int64(1)}}}, nil
		case strings.Contains(query, "ON page_r.no_rawat = r.no_rawat"):
			return &stubRows{
				cols: kunjunganColumns,
				data: [][]driver.Value{
					sampleKunjunganRow("2026/04/22/000002", "2026-04-22", "08:30:00", "Siti", "BPJS", "Bukan Rujukan", "", ""),
				},
			}, nil
		case strings.Contains(query, "ON page_rip.no_rawat = rip.no_rawat"):
			return &stubRows{
				cols: kunjunganColumns,
				data: [][]driver.Value{
					sampleKunjunganRow("2026/04/22/000001", "2026-04-22", "08:00:00", "Budi", "BPJS", "Rujukan", "PAR", "DRANDY"),
				},
			}, nil
		default:
			t.Errorf("unexpected query: %s", query)
			return &stubRows{cols: kunjunganColumns}, nil
		}
	})

	repo := NewRepository(db)
	filter := FilterAntreanDokter{
		Tanggal:   "2026-04-22,2026-04-22",
		OrderBy:   "waktu_registrasi",
		SortOrder: "ASC",
		Page:      1,
		Limit:     20,
	}

	items, total, err := repo.DaftarAntreanDokter(context.Background(), "", filter)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if total != 2 || len(items) != 2 {
		t.Fatalf("expected total=2 len=2, got total=%d len=%d", total, len(items))
	}
	if items[0].JenisAntrean != JenisAntreanRujukan || items[0].KodeDokterRujukan != "DRANDY" {
		t.Errorf("expected first item to be Rujukan (08:00:00), got %+v", items[0])
	}
	if items[0].JenisKelamin != "L" {
		t.Errorf("expected raw jenis_kelamin 'L', got %q", items[0].JenisKelamin)
	}
	if items[1].JenisAntrean != JenisAntreanTidakRujukan {
		t.Errorf("expected second item to be Bukan Rujukan (08:30:00), got %+v", items[1])
	}

	for _, c := range drv.getCalls() {
		if !strings.Contains(c.query, "CONVERT(? USING latin1)") {
			t.Errorf("expected PK no_rawat window with CONVERT(? USING latin1) in service mode, got: %s", c.query)
		}
		if len(c.args) < 2 || c.args[0].Value != "2026/01/22/" || c.args[1].Value != "2026/07/23/" {
			t.Errorf("expected ±3 months bounds in args, got: %+v", c.args)
		}
	}
}

func TestDaftarAntreanDokter_ServiceKey_OrderByPenjaminAndNamaPasien_JoinsRequiredTables(t *testing.T) {
	for _, orderCol := range []struct {
		orderBy      string
		expectedJoin string
		expectedSort string
	}{
		{
			orderBy:      "penjamin",
			expectedJoin: "INNER JOIN penjab pj ON r.kd_pj = pj.kd_pj",
			expectedSort: "ORDER BY pj.png_jawab DESC",
		},
		{
			orderBy:      "nama_pasien",
			expectedJoin: "INNER JOIN pasien p ON r.no_rkm_medis = p.no_rkm_medis",
			expectedSort: "ORDER BY p.nm_pasien DESC",
		},
	} {
		t.Run(orderCol.orderBy, func(t *testing.T) {
			db, drv := openStubRawatJalanDB(t, func(query string, _ []driver.NamedValue) (driver.Rows, error) {
				switch {
				case strings.HasPrefix(query, "SELECT COUNT(*) FROM reg_periksa r"):
					return &stubRows{cols: []string{"count"}, data: [][]driver.Value{{int64(1)}}}, nil
				case strings.HasPrefix(query, "SELECT COUNT(*) FROM rujukan_internal_poli rip"):
					return &stubRows{cols: []string{"count"}, data: [][]driver.Value{{int64(0)}}}, nil
				default:
					return &stubRows{
						cols: kunjunganColumns,
						data: [][]driver.Value{
							sampleKunjunganRow("2026/04/22/000001", "2026-04-22", "08:00:00", "Andi", "UMUM", "Bukan Rujukan", "", ""),
						},
					}, nil
				}
			})

			repo := NewRepository(db)
			filter := FilterAntreanDokter{
				Tanggal:   "2026-04-22,2026-04-22",
				OrderBy:   orderCol.orderBy,
				SortOrder: "DESC",
				Page:      1,
				Limit:     20,
			}

			items, total, err := repo.DaftarAntreanDokter(context.Background(), "", filter)
			if err != nil {
				t.Fatalf("unexpected error for order_by=%s: %v", orderCol.orderBy, err)
			}
			if total != 1 || len(items) != 1 {
				t.Fatalf("expected 1 item, got total=%d len=%d", total, len(items))
			}

			var checkedSubquery bool
			for _, c := range drv.getCalls() {
				if strings.Contains(c.query, ") AS page_r") {
					checkedSubquery = true
					subPart := strings.Split(c.query, ") AS page_r")[0]
					if !strings.Contains(subPart, orderCol.expectedJoin) {
						t.Errorf("inner subquery missing %q for order_by=%s: %s", orderCol.expectedJoin, orderCol.orderBy, subPart)
					}
					if !strings.Contains(subPart, orderCol.expectedSort) {
						t.Errorf("inner subquery missing %q: %s", orderCol.expectedSort, subPart)
					}
				}
			}
			if !checkedSubquery {
				t.Error("expected deferred join page_r query to be executed")
			}
		})
	}
}

func TestDaftarAntreanDokter_DoctorLogin_DoesNotApplyNoRawatWindow(t *testing.T) {
	db, drv := openStubRawatJalanDB(t, func(query string, _ []driver.NamedValue) (driver.Rows, error) {
		if strings.HasPrefix(query, "SELECT COUNT(*)") {
			return &stubRows{cols: []string{"count"}, data: [][]driver.Value{{int64(1)}}}, nil
		}
		return &stubRows{
			cols: kunjunganColumns,
			data: [][]driver.Value{
				sampleKunjunganRow("2025/01/10/000001", "2026-04-22", "09:00:00", "Rina", "BPJS", "Bukan Rujukan", "", ""),
			},
		}, nil
	})

	repo := NewRepository(db)
	filter := FilterAntreanDokter{
		Tanggal:      "2026-04-22,2026-04-22",
		JenisAntrean: JenisAntreanTidakRujukan,
		OrderBy:      "waktu_registrasi",
		SortOrder:    "ASC",
		Page:         1,
		Limit:        20,
	}

	items, total, err := repo.DaftarAntreanDokter(context.Background(), "DR001", filter)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if total != 1 || len(items) != 1 {
		t.Fatalf("expected 1 item, got total=%d len=%d", total, len(items))
	}

	for _, c := range drv.getCalls() {
		if strings.Contains(c.query, "CONVERT(? USING latin1)") {
			t.Errorf("doctor login mode should use kd_dokter index without no_rawat window, got: %s", c.query)
		}
		if !strings.Contains(c.query, "r.kd_dokter = ?") {
			t.Errorf("expected r.kd_dokter = ? filter, got: %s", c.query)
		}
	}
}

func TestDaftarAntreanDokter_MultiRujukanSameNoRawat_PreservesCompositePK(t *testing.T) {
	db, drv := openStubRawatJalanDB(t, func(query string, _ []driver.NamedValue) (driver.Rows, error) {
		if strings.HasPrefix(query, "SELECT COUNT(*)") {
			return &stubRows{cols: []string{"count"}, data: [][]driver.Value{{int64(2)}}}, nil
		}
		return &stubRows{
			cols: kunjunganColumns,
			data: [][]driver.Value{
				sampleKunjunganRow("2026/04/22/000005", "2026-04-22", "10:00:00", "Tono", "BPJS", "Rujukan", "JTG", "DRJTG"),
				sampleKunjunganRow("2026/04/22/000005", "2026-04-22", "10:00:00", "Tono", "BPJS", "Rujukan", "PAR", "DRPAR"),
			},
		}, nil
	})

	repo := NewRepository(db)
	filter := FilterAntreanDokter{
		Tanggal:      "2026-04-22,2026-04-22",
		JenisAntrean: JenisAntreanRujukan,
		Page:         1,
		Limit:        20,
	}

	items, total, err := repo.DaftarAntreanDokter(context.Background(), "", filter)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if total != 2 || len(items) != 2 {
		t.Fatalf("expected 2 referrals on same no_rawat, got total=%d len=%d", total, len(items))
	}

	var verifiedCompositeJoin bool
	for _, c := range drv.getCalls() {
		if strings.Contains(c.query, ") AS page_rip") {
			verifiedCompositeJoin = true
			if !strings.Contains(c.query, "ON page_rip.no_rawat = rip.no_rawat AND page_rip.kd_dokter = rip.kd_dokter") {
				t.Errorf("expected composite PK join on page_rip, got: %s", c.query)
			}
		}
	}
	if !verifiedCompositeJoin {
		t.Error("expected deferred join page_rip query to be executed")
	}
}

func TestSortAntrean_DeterministicTieBreaker(t *testing.T) {
	items := []KunjunganRawatJalan{
		{
			NoRawat:           "2026/04/22/000002",
			TanggalRegistrasi: "2026-04-22",
			JamRegistrasi:     "09:00:00",
			StatusPemeriksaan: StatusBelum,
			JenisAntrean:      JenisAntreanTidakRujukan,
		},
		{
			NoRawat:           "2026/04/22/000001",
			TanggalRegistrasi: "2026-04-22",
			JamRegistrasi:     "08:00:00",
			StatusPemeriksaan: StatusBelum,
			JenisAntrean:      JenisAntreanRujukan,
			KodeDokterRujukan: "DRANDY",
		},
		{
			NoRawat:           "2026/04/22/000003",
			TanggalRegistrasi: "2026-04-22",
			JamRegistrasi:     "07:30:00",
			StatusPemeriksaan: StatusSudah,
			JenisAntrean:      JenisAntreanTidakRujukan,
		},
	}

	sortAntrean(items, "status_pemeriksaan", "DESC")

	if items[0].NoRawat != "2026/04/22/000003" {
		t.Errorf("expected Sudah item first, got %s", items[0].NoRawat)
	}
	if items[1].NoRawat != "2026/04/22/000001" || items[2].NoRawat != "2026/04/22/000002" {
		t.Errorf("expected tied Belum items ordered by earliest registration time, got %s then %s", items[1].NoRawat, items[2].NoRawat)
	}
}

func TestGetInfoRegistrasi_ScansExtendedVisitMetadata(t *testing.T) {
	db, _ := openStubRawatJalanDB(t, func(_ string, _ []driver.NamedValue) (driver.Rows, error) {
		return &stubRows{
			cols: []string{"tgl_registrasi", "jam_reg", "kd_pj", "status_bayar", "kd_dokter", "stts", "status_lanjut"},
			data: [][]driver.Value{
				{"2026-11-12", "08:30:00", "BPJ", "Belum Bayar", "DR001", "Belum", "Ranap"},
			},
		}, nil
	})

	repo := NewRepository(db)
	info, err := repo.GetInfoRegistrasi(context.Background(), "2026/11/12/000001")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info == nil || info.KodeDokter != "DR001" || info.StatusPemeriksaan != "Belum" || info.StatusLanjut != "Ranap" {
		t.Fatalf("unexpected InfoRegistrasiPasien: %+v", info)
	}
}

func TestDetailKunjunganAndRiwayat_PushesPredicatesIntoUnionBranches(t *testing.T) {
	t.Run("DetailKunjungan in service mode pushes r.no_rawat and rip.no_rawat into each UNION ALL branch", func(t *testing.T) {
		db, drv := openStubRawatJalanDB(t, func(_ string, _ []driver.NamedValue) (driver.Rows, error) {
			return &stubRows{
				cols: kunjunganColumns,
				data: [][]driver.Value{
					sampleKunjunganRow("2026/04/22/000010", "2026-04-22", "08:00:00", "Siti", "BPJS", "Bukan Rujukan", "", ""),
				},
			}, nil
		})

		repo := NewRepository(db)
		got, err := repo.DetailKunjungan(context.Background(), "2026/04/22/000010", "")
		if err != nil || got == nil || got.NoRawat != "2026/04/22/000010" {
			t.Fatalf("unexpected DetailKunjungan result: got=%+v err=%v", got, err)
		}

		calls := drv.getCalls()
		if len(calls) != 1 {
			t.Fatalf("expected 1 query, got %d", len(calls))
		}
		q := calls[0].query
		parts := strings.Split(q, "UNION ALL")
		if len(parts) != 2 {
			t.Fatalf("expected 2 UNION ALL branches, got:\n%s", q)
		}
		if !strings.Contains(parts[0], "WHERE r.no_rawat = ?") {
			t.Errorf("branch 1 missing pushed no_rawat predicate:\n%s", parts[0])
		}
		if !strings.Contains(parts[1], "WHERE rip.no_rawat = ?") {
			t.Errorf("branch 2 missing pushed rip.no_rawat predicate:\n%s", parts[1])
		}
		if strings.Contains(q, "r.stts <> 'Batal'") {
			t.Errorf("DetailKunjungan must allow loading 'Batal' visits so doctor can revert status:\n%s", q)
		}
		if len(calls[0].args) != 2 {
			t.Errorf("expected 2 args in service mode, got %d", len(calls[0].args))
		}
	})

	t.Run("DetailKunjungan in doctor mode pushes both no_rawat and kd_dokter into each UNION ALL branch", func(t *testing.T) {
		db, drv := openStubRawatJalanDB(t, func(_ string, _ []driver.NamedValue) (driver.Rows, error) {
			return &stubRows{cols: kunjunganColumns}, nil
		})

		repo := NewRepository(db)
		got, err := repo.DetailKunjungan(context.Background(), "2026/04/22/000010", "DR001")
		if err != nil || got != nil {
			t.Fatalf("expected nil,nil on empty rows, got=%+v err=%v", got, err)
		}

		calls := drv.getCalls()
		parts := strings.Split(calls[0].query, "UNION ALL")
		if !strings.Contains(parts[0], "AND r.kd_dokter = ?") || !strings.Contains(parts[1], "AND rip.kd_dokter = ?") {
			t.Errorf("expected doctor predicates in both branches:\n%s", calls[0].query)
		}
		if len(calls[0].args) != 4 {
			t.Errorf("expected 4 args in doctor mode, got %d", len(calls[0].args))
		}
	})

	t.Run("RiwayatKunjunganPasien queries reg_periksa directly without duplicate UNION ALL", func(t *testing.T) {
		db, drv := openStubRawatJalanDB(t, func(_ string, _ []driver.NamedValue) (driver.Rows, error) {
			return &stubRows{
				cols: kunjunganColumns,
				data: [][]driver.Value{
					sampleKunjunganRow("2026/04/22/000010", "2026-04-22", "08:00:00", "Siti", "BPJS", "Bukan Rujukan", "", ""),
				},
			}, nil
		})

		repo := NewRepository(db)
		list, err := repo.RiwayatKunjunganPasien(context.Background(), "000123")
		if err != nil || len(list) != 1 {
			t.Fatalf("unexpected RiwayatKunjunganPasien result: len=%d err=%v", len(list), err)
		}

		calls := drv.getCalls()
		if len(calls) != 1 {
			t.Fatalf("expected 1 query, got %d", len(calls))
		}
		q := calls[0].query
		if strings.Contains(q, "UNION ALL") {
			t.Errorf("expected RiwayatKunjunganPasien to query reg_periksa directly without UNION ALL:\n%s", q)
		}
		if !strings.Contains(q, "WHERE COALESCE(r.stts, '') <> 'Batal' AND r.no_rkm_medis = ?") {
			t.Errorf("expected COALESCE(r.stts, '') <> 'Batal' AND r.no_rkm_medis = ?:\n%s", q)
		}
		if !strings.Contains(q, "COALESCE(NULLIF(p.alamat, ''), r.almt_pj, '') AS alamat") {
			t.Errorf("expected alamat fallback expression:\n%s", q)
		}
		if len(calls[0].args) != 1 || calls[0].args[0].Value != "000123" {
			t.Errorf("unexpected args: %+v", calls[0].args)
		}
	})
}

func TestGetInfoPanggilAntrean_SinglePKLookupWithReferralJoin(t *testing.T) {
	db, drv := openStubRawatJalanDB(t, func(_ string, _ []driver.NamedValue) (driver.Rows, error) {
		return &stubRows{
			cols: []string{"tgl_registrasi", "jam_reg", "stts", "kd_dokter_asal", "kd_poli_asal", "kd_dokter_rujukan", "kd_poli_rujukan"},
			data: [][]driver.Value{{"2026-11-16", "09:15:00", "Belum", "D001", "U0001", "D002", "U0005"}},
		}, nil
	})

	repo := NewRepository(db)
	info, err := repo.GetInfoPanggilAntrean(context.Background(), "2026/11/16/000001", " D002 ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info == nil || info.KodeDokterRujukan != "D002" || info.KodePoliRujukan != "U0005" || info.KodePoliAsal != "U0001" {
		t.Fatalf("unexpected info: %+v", info)
	}

	calls := drv.getCalls()
	if len(calls) != 1 {
		t.Fatalf("expected 1 DB query, got %d", len(calls))
	}
	if !strings.Contains(calls[0].query, "LEFT JOIN rujukan_internal_poli rip ON rip.no_rawat = r.no_rawat AND rip.kd_dokter = ?") {
		t.Errorf("unexpected query: %s", calls[0].query)
	}
	if len(calls[0].args) != 2 || calls[0].args[0].Value != "D002" || calls[0].args[1].Value != "2026/11/16/000001" {
		t.Errorf("unexpected args: %+v", calls[0].args)
	}
}

func TestCekAksesKunjungan_FailClosedAndSinglePKQuery(t *testing.T) {
	t.Run("Fail-closed when kodeDokter is empty while still verifying visit existence", func(t *testing.T) {
		db, drv := openStubRawatJalanDB(t, func(_ string, _ []driver.NamedValue) (driver.Rows, error) {
			return &stubRows{
				cols: []string{"1"},
				data: [][]driver.Value{{int64(1)}},
			}, nil
		})
		repo := NewRepository(db)

		exists, authorized, err := repo.CekAksesKunjungan(context.Background(), "2026/11/26/000001", "   ")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !exists {
			t.Fatal("expected exists=true")
		}
		if authorized {
			t.Fatal("expected authorized=false (fail-closed) when kodeDokter is empty")
		}
		if len(drv.getCalls()) != 1 {
			t.Fatalf("expected 1 PK query, got %d", len(drv.getCalls()))
		}
	})

	t.Run("Single PK query with EXISTS(rujukan_internal_poli) authorizes consultant doctor", func(t *testing.T) {
		db, drv := openStubRawatJalanDB(t, func(_ string, _ []driver.NamedValue) (driver.Rows, error) {
			return &stubRows{
				cols: []string{"kd_dokter", "is_rujukan"},
				data: [][]driver.Value{{"D001", int64(1)}},
			}, nil
		})
		repo := NewRepository(db)

		exists, authorized, err := repo.CekAksesKunjungan(context.Background(), "2026/11/26/000001", "D002")
		if err != nil || !exists || !authorized {
			t.Fatalf("expected exists=true authorized=true err=nil, got exists=%v authorized=%v err=%v", exists, authorized, err)
		}
		calls := drv.getCalls()
		if len(calls) != 1 {
			t.Fatalf("expected 1 DB query, got %d", len(calls))
		}
		if !strings.Contains(calls[0].query, "FROM rujukan_internal_poli rip") {
			t.Errorf("expected EXISTS rujukan_internal_poli in single query, got: %s", calls[0].query)
		}
	})
}

func TestUpdateStatusPemeriksaan_AtomicGuardOnBatal(t *testing.T) {
	t.Run("Non-Batal status runs simple PK update without transaction subqueries", func(t *testing.T) {
		db, drv := openStubRawatJalanDB(t, nil)
		repo := NewRepository(db)

		if err := repo.UpdateStatusPemeriksaan(context.Background(), "2026/11/26/000001", StatusSudah); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		calls := drv.getCalls()
		if len(calls) != 1 {
			t.Fatalf("expected 1 exec call, got %d", len(calls))
		}
		if strings.Contains(calls[0].query, "NOT EXISTS") {
			t.Errorf("did not expect NOT EXISTS guard on non-Batal update: %s", calls[0].query)
		}
	})

	t.Run("Batal status enforces atomic Ranap, Sudah Bayar, and active transaction NOT EXISTS guards", func(t *testing.T) {
		db, drv := openStubRawatJalanDB(t, nil)
		drv.execHandler = func(_ string, _ []driver.NamedValue) (driver.Result, error) {
			return driver.RowsAffected(0), nil
		}
		repo := NewRepository(db)

		err := repo.UpdateStatusPemeriksaan(context.Background(), "2026/11/26/000001", StatusBatal)
		if err == nil || err != sql.ErrNoRows {
			t.Fatalf("expected sql.ErrNoRows when atomic guard rejects Batal, got %v", err)
		}
		calls := drv.getCalls()
		if len(calls) != 1 {
			t.Fatalf("expected 1 exec call, got %d", len(calls))
		}
		q := calls[0].query
		for _, fragment := range []string{
			"status_lanjut <> 'Ranap'",
			"status_bayar <> 'Sudah Bayar'",
			"FROM kamar_inap ki",
			"FROM rujukan_internal_poli rip",
			"FROM resep_obat ro",
			"FROM permintaan_radiologi pr",
			"FROM periksa_radiologi pxr",
			"FROM permintaan_lab pl",
			"FROM permintaan_labpa plpa",
			"FROM permintaan_labmb plmb",
			"FROM periksa_lab pxl",
		} {
			if !strings.Contains(q, fragment) {
				t.Errorf("missing atomic guard fragment %q in query:\n%s", fragment, q)
			}
		}
	})
}

func TestDaftarAntreanDokter_OutOfBoundsShortCircuitAndLimitClamp(t *testing.T) {
	t.Run("Short-circuits without row query when offset >= totalData", func(t *testing.T) {
		db, drv := openStubRawatJalanDB(t, func(query string, _ []driver.NamedValue) (driver.Rows, error) {
			switch {
			case strings.HasPrefix(query, "SELECT COUNT(*) FROM reg_periksa r"):
				return &stubRows{cols: []string{"count"}, data: [][]driver.Value{{int64(3)}}}, nil
			case strings.HasPrefix(query, "SELECT COUNT(*) FROM rujukan_internal_poli rip"):
				return &stubRows{cols: []string{"count"}, data: [][]driver.Value{{int64(2)}}}, nil
			default:
				t.Errorf("should not execute row query when offset >= totalData, got: %s", query)
				return &stubRows{cols: kunjunganColumns}, nil
			}
		})

		repo := NewRepository(db)
		filter := FilterAntreanDokter{
			Tanggal: "2026-04-22,2026-04-22",
			Page:    5,
			Limit:   20,
		}
		items, total, err := repo.DaftarAntreanDokter(context.Background(), "DR001", filter)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if total != 5 || items == nil || len(items) != 0 {
			t.Fatalf("expected empty non-nil slice and total=5, got len=%d total=%d nil=%v", len(items), total, items == nil)
		}
		if len(drv.getCalls()) != 2 {
			t.Fatalf("expected only 2 COUNT queries, got %d calls", len(drv.getCalls()))
		}
	})

	t.Run("Clamps branch innerLimit to branch counts <= totalData", func(t *testing.T) {
		var nonRujukanLimit, rujukanLimit int64
		db, _ := openStubRawatJalanDB(t, func(query string, args []driver.NamedValue) (driver.Rows, error) {
			switch {
			case strings.HasPrefix(query, "SELECT COUNT(*) FROM reg_periksa r"):
				return &stubRows{cols: []string{"count"}, data: [][]driver.Value{{int64(3)}}}, nil
			case strings.HasPrefix(query, "SELECT COUNT(*) FROM rujukan_internal_poli rip"):
				return &stubRows{cols: []string{"count"}, data: [][]driver.Value{{int64(2)}}}, nil
			case strings.Contains(query, "ON page_r.no_rawat = r.no_rawat"):
				nonRujukanLimit, _ = args[len(args)-2].Value.(int64)
				return &stubRows{
					cols: kunjunganColumns,
					data: [][]driver.Value{
						sampleKunjunganRow("2026/04/22/000001", "2026-04-22", "08:00:00", "A", "BPJS", "Bukan Rujukan", "", ""),
					},
				}, nil
			case strings.Contains(query, "ON page_rip.no_rawat = rip.no_rawat"):
				rujukanLimit, _ = args[len(args)-2].Value.(int64)
				return &stubRows{
					cols: kunjunganColumns,
					data: [][]driver.Value{
						sampleKunjunganRow("2026/04/22/000002", "2026-04-22", "08:10:00", "B", "BPJS", "Rujukan", "INT", "DR001"),
					},
				}, nil
			default:
				return &stubRows{cols: kunjunganColumns}, nil
			}
		})

		repo := NewRepository(db)
		filter := FilterAntreanDokter{
			Tanggal: "2026-04-22,2026-04-22",
			Page:    1,
			Limit:   20,
		}
		if _, total, err := repo.DaftarAntreanDokter(context.Background(), "DR001", filter); err != nil || total != 5 {
			t.Fatalf("unexpected result: total=%d err=%v", total, err)
		}
		if nonRujukanLimit != 3 || rujukanLimit != 2 {
			t.Errorf("expected clamped limits (nonRujukan=3, rujukan=2), got (%d, %d)", nonRujukanLimit, rujukanLimit)
		}
	})

	t.Run("Uses CAST AS CHAR for enum sort, status_bayar filter, consistent INNER JOIN pasien and LEFT JOIN rujukan", func(t *testing.T) {
		db, drv := openStubRawatJalanDB(t, func(query string, _ []driver.NamedValue) (driver.Rows, error) {
			switch {
			case strings.HasPrefix(query, "SELECT COUNT(*)"):
				return &stubRows{cols: []string{"count"}, data: [][]driver.Value{{int64(1)}}}, nil
			default:
				return &stubRows{
					cols: kunjunganColumns,
					data: [][]driver.Value{
						sampleKunjunganRow("2026/04/22/000001", "2026-04-22", "08:00:00", "A", "BPJS", "Rujukan", "INT", "DR001"),
					},
				}, nil
			}
		})
		repo := NewRepository(db)
		filter := FilterAntreanDokter{
			Tanggal:     "2026-04-22,2026-04-22",
			StatusBayar: StatusBayarSudah,
			OrderBy:     "status_pemeriksaan",
			SortOrder:   "ASC",
			Page:        1,
			Limit:       20,
		}
		if _, _, err := repo.DaftarAntreanDokter(context.Background(), "DR001", filter); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		var sawCountBukan, sawCountRujukan, sawPageBukan, sawPageRujukan bool
		for _, c := range drv.getCalls() {
			if !strings.Contains(c.query, "r.status_bayar = ?") {
				t.Errorf("expected status_bayar filter in query: %s", c.query)
			}
			if !strings.Contains(c.query, "INNER JOIN pasien p ON r.no_rkm_medis = p.no_rkm_medis") {
				t.Errorf("expected INNER JOIN pasien in query: %s", c.query)
			}
			if strings.HasPrefix(c.query, "SELECT COUNT(*) FROM reg_periksa r") {
				sawCountBukan = true
			}
			if strings.HasPrefix(c.query, "SELECT COUNT(*) FROM rujukan_internal_poli rip") {
				sawCountRujukan = true
			}
			if strings.Contains(c.query, ") AS page_r") {
				sawPageBukan = true
				if !strings.Contains(c.query, "CAST(r.stts AS CHAR) ASC") {
					t.Errorf("expected CAST(r.stts AS CHAR) in ORDER BY: %s", c.query)
				}
			}
			if strings.Contains(c.query, ") AS page_rip") {
				sawPageRujukan = true
				if !strings.Contains(c.query, "LEFT JOIN poliklinik pol_rip ON rip.kd_poli = pol_rip.kd_poli") ||
					!strings.Contains(c.query, "LEFT JOIN dokter d_rip ON rip.kd_dokter = d_rip.kd_dokter") {
					t.Errorf("expected LEFT JOIN pol_rip and d_rip in rujukan query: %s", c.query)
				}
			}
		}
		if !sawCountBukan || !sawCountRujukan || !sawPageBukan || !sawPageRujukan {
			t.Errorf("missing expected queries: countBukan=%v countRujukan=%v pageBukan=%v pageRujukan=%v",
				sawCountBukan, sawCountRujukan, sawPageBukan, sawPageRujukan)
		}

		if got := buildAntreanOrderClause("status_bayar", "DESC", false); !strings.Contains(got, "CAST(r.status_bayar AS CHAR) DESC") {
			t.Errorf("expected CAST(r.status_bayar AS CHAR) DESC, got %s", got)
		}
	})

	t.Run("Guards merge branch against excessive innerLimit OOM", func(t *testing.T) {
		db, _ := openStubRawatJalanDB(t, func(query string, _ []driver.NamedValue) (driver.Rows, error) {
			if strings.HasPrefix(query, "SELECT COUNT(*)") {
				return &stubRows{cols: []string{"count"}, data: [][]driver.Value{{int64(50000)}}}, nil
			}
			t.Errorf("should not execute row query when innerLimit exceeds safe cap")
			return &stubRows{cols: kunjunganColumns}, nil
		})
		repo := NewRepository(db)
		filter := FilterAntreanDokter{
			Tanggal: "2026-04-22,2026-04-22",
			Page:    50,
			Limit:   1000,
		}
		if _, _, err := repo.DaftarAntreanDokter(context.Background(), "", filter); err == nil {
			t.Fatal("expected error when unsanitized filter requests excessive merge window")
		}
	})
}

func TestGetWaktuSelesaiLayananRalan(t *testing.T) {
	ctx := context.Background()

	t.Run("Prioritas 1: mengembalikan waktu dari detail_pemberian_obat status Ralan tanpa query fallback", func(t *testing.T) {
		db, drv := openStubRawatJalanDB(t, func(query string, _ []driver.NamedValue) (driver.Rows, error) {
			if strings.Contains(query, "FROM detail_pemberian_obat") {
				return &stubRows{
					cols: []string{"tgl", "jam"},
					data: [][]driver.Value{{"2026-04-22", "10:15:30"}},
				}, nil
			}
			t.Errorf("tidak seharusnya query fallback ketika DPO Ralan ditemukan: %s", query)
			return &stubRows{cols: []string{"tgl", "jam"}}, nil
		})

		repo := NewRepository(db)
		tgl, jam, sumber, err := repo.GetWaktuSelesaiLayananRalan(ctx, "2026/04/22/000001", "2026-04-22")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if tgl != "2026-04-22" || jam != "10:15:30" || sumber != "pemberian_obat" {
			t.Fatalf("unexpected result: tgl=%q jam=%q sumber=%q", tgl, jam, sumber)
		}

		calls := drv.getCalls()
		if len(calls) != 1 {
			t.Fatalf("expected 1 query call, got %d", len(calls))
		}
		q := calls[0].query
		for _, fragment := range []string{
			"FROM detail_pemberian_obat",
			"WHERE no_rawat = ? AND status = 'Ralan' AND tgl_perawatan >= ?",
			"ORDER BY tgl_perawatan ASC, jam ASC",
			"LIMIT 1",
		} {
			if !strings.Contains(q, fragment) {
				t.Errorf("missing expected query fragment %q in:\n%s", fragment, q)
			}
		}
		if strings.Contains(strings.ToUpper(q), "FOR UPDATE") {
			t.Errorf("query must be read-only without FOR UPDATE:\n%s", q)
		}
		if len(calls[0].args) != 2 || calls[0].args[0].Value != "2026/04/22/000001" || calls[0].args[1].Value != "2026-04-22" {
			t.Errorf("unexpected args: %+v", calls[0].args)
		}
	})

	t.Run("Prioritas 2: fallback ke pemeriksaan_ralan saat DPO kosong", func(t *testing.T) {
		db, drv := openStubRawatJalanDB(t, func(query string, _ []driver.NamedValue) (driver.Rows, error) {
			switch {
			case strings.Contains(query, "FROM detail_pemberian_obat"):
				return &stubRows{cols: []string{"tgl", "jam"}}, nil
			case strings.Contains(query, "FROM pemeriksaan_ralan"):
				return &stubRows{
					cols: []string{"tgl", "jam"},
					data: [][]driver.Value{{"2026-04-22", "09:45:00"}},
				}, nil
			default:
				t.Errorf("unexpected query: %s", query)
				return &stubRows{cols: []string{"tgl", "jam"}}, nil
			}
		})

		repo := NewRepository(db)
		tgl, jam, sumber, err := repo.GetWaktuSelesaiLayananRalan(ctx, "2026/04/22/000002", "2026-04-22")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if tgl != "2026-04-22" || jam != "09:45:00" || sumber != "pemeriksaan_ralan" {
			t.Fatalf("unexpected result: tgl=%q jam=%q sumber=%q", tgl, jam, sumber)
		}

		calls := drv.getCalls()
		if len(calls) != 2 {
			t.Fatalf("expected 2 query calls, got %d", len(calls))
		}
		q2 := calls[1].query
		for _, fragment := range []string{
			"FROM pemeriksaan_ralan",
			"WHERE no_rawat = ? AND tgl_perawatan >= ?",
			"ORDER BY tgl_perawatan ASC, jam_rawat ASC",
			"LIMIT 1",
		} {
			if !strings.Contains(q2, fragment) {
				t.Errorf("missing expected query fragment %q in:\n%s", fragment, q2)
			}
		}
		if strings.Contains(strings.ToUpper(q2), "FOR UPDATE") {
			t.Errorf("query must be read-only without FOR UPDATE:\n%s", q2)
		}
		if len(calls[1].args) != 2 || calls[1].args[0].Value != "2026/04/22/000002" || calls[1].args[1].Value != "2026-04-22" {
			t.Errorf("unexpected args: %+v", calls[1].args)
		}
	})

	t.Run("DPO tanggal korup 0000-00-00 diabaikan dan fallback ke pemeriksaan_ralan", func(t *testing.T) {
		db, drv := openStubRawatJalanDB(t, func(query string, _ []driver.NamedValue) (driver.Rows, error) {
			if strings.Contains(query, "FROM detail_pemberian_obat") {
				return &stubRows{
					cols: []string{"tgl", "jam"},
					data: [][]driver.Value{{"0000-00-00", "00:00:00"}},
				}, nil
			}
			return &stubRows{
				cols: []string{"tgl", "jam"},
				data: [][]driver.Value{{"2026-04-22", "11:00:00"}},
			}, nil
		})

		repo := NewRepository(db)
		tgl, jam, sumber, err := repo.GetWaktuSelesaiLayananRalan(ctx, "2026/04/22/000003", "2026-04-22")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if tgl != "2026-04-22" || jam != "11:00:00" || sumber != "pemeriksaan_ralan" {
			t.Fatalf("expected fallback to pemeriksaan_ralan, got tgl=%q jam=%q sumber=%q", tgl, jam, sumber)
		}
		if len(drv.getCalls()) != 2 {
			t.Fatalf("expected 2 queries, got %d", len(drv.getCalls()))
		}
	})

	t.Run("Tidak ada data di kedua tabel mengembalikan string kosong dan nil error", func(t *testing.T) {
		db, drv := openStubRawatJalanDB(t, func(_ string, _ []driver.NamedValue) (driver.Rows, error) {
			return &stubRows{cols: []string{"tgl", "jam"}}, nil
		})

		repo := NewRepository(db)
		tgl, jam, sumber, err := repo.GetWaktuSelesaiLayananRalan(ctx, "2026/04/22/000004", "2026-04-22")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if tgl != "" || jam != "" || sumber != "" {
			t.Fatalf("expected empty result, got tgl=%q jam=%q sumber=%q", tgl, jam, sumber)
		}
		if len(drv.getCalls()) != 2 {
			t.Fatalf("expected 2 queries, got %d", len(drv.getCalls()))
		}
	})

	t.Run("tglRegistrasi kosong atau korup fallback ke 2000-01-01", func(t *testing.T) {
		for _, inputTgl := range []string{"", "   ", "0000-00-00", "0001-01-10"} {
			db, drv := openStubRawatJalanDB(t, func(_ string, _ []driver.NamedValue) (driver.Rows, error) {
				return &stubRows{cols: []string{"tgl", "jam"}}, nil
			})

			repo := NewRepository(db)
			if _, _, _, err := repo.GetWaktuSelesaiLayananRalan(ctx, "2026/04/22/000005", inputTgl); err != nil {
				t.Fatalf("unexpected error for input %q: %v", inputTgl, err)
			}
			calls := drv.getCalls()
			if len(calls) != 2 {
				t.Fatalf("expected 2 queries for input %q, got %d", inputTgl, len(calls))
			}
			for idx, c := range calls {
				if len(c.args) != 2 || c.args[1].Value != "2000-01-01" {
					t.Errorf("query %d for input %q expected fallback arg 2000-01-01, got %+v", idx, inputTgl, c.args)
				}
			}
		}
	})

	t.Run("Error DB pada detail_pemberian_obat langsung dikembalikan tanpa fallback", func(t *testing.T) {
		dbErr := errors.New("connection lost")
		db, drv := openStubRawatJalanDB(t, func(_ string, _ []driver.NamedValue) (driver.Rows, error) {
			return nil, dbErr
		})

		repo := NewRepository(db)
		_, _, _, err := repo.GetWaktuSelesaiLayananRalan(ctx, "2026/04/22/000006", "2026-04-22")
		if !errors.Is(err, dbErr) {
			t.Fatalf("expected wrapped dbErr, got %v", err)
		}
		if len(drv.getCalls()) != 1 {
			t.Fatalf("expected 1 query on DPO error, got %d", len(drv.getCalls()))
		}
	})

	t.Run("Error DB pada pemeriksaan_ralan dikembalikan", func(t *testing.T) {
		dbErr := errors.New("timeout pemeriksaan_ralan")
		db, drv := openStubRawatJalanDB(t, func(query string, _ []driver.NamedValue) (driver.Rows, error) {
			if strings.Contains(query, "FROM detail_pemberian_obat") {
				return &stubRows{cols: []string{"tgl", "jam"}}, nil
			}
			return nil, dbErr
		})

		repo := NewRepository(db)
		_, _, _, err := repo.GetWaktuSelesaiLayananRalan(ctx, "2026/04/22/000007", "2026-04-22")
		if !errors.Is(err, dbErr) {
			t.Fatalf("expected wrapped dbErr, got %v", err)
		}
		if len(drv.getCalls()) != 2 {
			t.Fatalf("expected 2 queries, got %d", len(drv.getCalls()))
		}
	})
}
