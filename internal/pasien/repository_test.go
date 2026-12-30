package pasien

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

type stubPasienDriver struct {
	queries []string
	handler func(query string) (driver.Rows, error)
}

func (d *stubPasienDriver) Open(_ string) (driver.Conn, error) {
	return &stubPasienConn{drv: d}, nil
}

type stubPasienConn struct {
	drv *stubPasienDriver
}

func (c *stubPasienConn) Prepare(_ string) (driver.Stmt, error) { return nil, driver.ErrSkip }
func (c *stubPasienConn) Close() error                          { return nil }
func (c *stubPasienConn) Begin() (driver.Tx, error)             { return nil, driver.ErrSkip }

func (c *stubPasienConn) QueryContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Rows, error) {
	c.drv.queries = append(c.drv.queries, query)
	return c.drv.handler(query)
}

type stubPasienRows struct {
	cols []string
	data [][]driver.Value
	idx  int
}

func (r *stubPasienRows) Columns() []string { return r.cols }
func (r *stubPasienRows) Close() error      { return nil }
func (r *stubPasienRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.data) {
		return io.EOF
	}
	copy(dest, r.data[r.idx])
	r.idx++
	return nil
}

var pasienDriverSeq atomic.Uint64

func TestPasienRepository_CoalesceAndCastLamaInap(t *testing.T) {
	drv := &stubPasienDriver{
		handler: func(query string) (driver.Rows, error) {
			switch {
			case strings.Contains(query, "FROM pasien"):
				return &stubPasienRows{
					cols: []string{"no_rkm_medis", "nm_pasien", "no_ktp", "no_peserta", "jk", "tgl_lahir", "tmp_lahir", "alamat", "no_tlp"},
					data: [][]driver.Value{{"000001", "BUDI", "", "", "L", "1990-01-01", "", "", ""}},
				}, nil
			case strings.Contains(query, "SELECT COUNT(rp.no_rawat)"):
				return &stubPasienRows{
					cols: []string{"total"},
					data: [][]driver.Value{{int64(1)}},
				}, nil
			case strings.Contains(query, "FROM kamar_inap ki"):
				return &stubPasienRows{
					cols: []string{
						"no_rawat", "kd_kamar", "nama_bangsal", "kelas",
						"tanggal_masuk", "jam_masuk", "tanggal_keluar", "jam_keluar",
						"status_pulang", "lama_inap", "diagnosa_awal", "diagnosa_akhir",
					},
					data: [][]driver.Value{{
						"2026/06/01/000001", "K01", "Melati", "Kelas 1",
						"2026-06-01", "08:00:00", "2026-06-03", "10:00:00",
						"Sehat", int64(2), "Demam", "DBD",
					}},
				}, nil
			default:
				return &stubPasienRows{
					cols: []string{
						"no_rawat", "no_registrasi", "tanggal_registrasi", "jam_registrasi",
						"no_rkm_medis", "nama_pasien", "status_lanjut", "status_bayar",
						"kode_penjamin", "nama_penjamin", "kode_dokter", "nama_dokter",
						"kode_poli", "nama_poli", "status_periksa", "dpjp",
					},
					data: [][]driver.Value{{
						"2026/06/01/000001", "001", "2026-06-01", "07:30:00",
						"000001", "BUDI", "Ranap", "Belum Bayar",
						"UMU", "Umum", "DK001", "dr. Andi",
						"IGDK", "IGD", "Dirawat", "dr. Andi",
					}},
				}, nil
			}
		},
	}

	name := fmt.Sprintf("pasien_stub_%d", pasienDriverSeq.Add(1))
	sql.Register(name, drv)
	db, err := sql.Open(name, "")
	if err != nil {
		t.Fatalf("failed to open stub db: %v", err)
	}
	defer db.Close()

	repo := NewRepository(db)
	p, err := repo.CariByNoRM(context.Background(), "000001")
	if err != nil || p == nil {
		t.Fatalf("CariByNoRM failed: p=%+v err=%v", p, err)
	}

	filter := FilterRiwayatKunjungan{Page: 1, Limit: 10}
	riwayat, total, err := repo.RiwayatKunjunganPasien(context.Background(), "000001", filter)
	if err != nil || total != 1 || len(riwayat) != 1 {
		t.Fatalf("RiwayatKunjunganPasien failed: total=%d len=%d err=%v", total, len(riwayat), err)
	}
	if riwayat[0].KamarInap == nil || len(riwayat[0].KamarInap.Kamar) != 1 || riwayat[0].KamarInap.Kamar[0].LamaInap != 2 {
		t.Fatalf("unexpected KamarInap: %+v", riwayat[0].KamarInap)
	}

	var foundPasienCoalesce, foundCastLama bool
	for _, q := range drv.queries {
		if strings.Contains(q, "COALESCE(no_peserta, '')") {
			foundPasienCoalesce = true
		}
		if strings.Contains(q, "CAST(ROUND(COALESCE(ki.lama, 0)) AS SIGNED) AS lama_inap") {
			foundCastLama = true
		}
	}
	if !foundPasienCoalesce {
		t.Error("expected COALESCE(no_peserta, '') in selectPasien")
	}
	if !foundCastLama {
		t.Error("expected CAST(ROUND(COALESCE(ki.lama, 0)) AS SIGNED) AS lama_inap in kamar_inap query")
	}
	if riwayat[0].RujukanInternal == nil {
		t.Error("expected initialized non-nil empty slice for RujukanInternal")
	}

	var foundCountInnerJoin, foundCoalesceStts bool
	for _, q := range drv.queries {
		if strings.Contains(q, "SELECT COUNT(rp.no_rawat)") {
			if strings.Contains(q, "INNER JOIN pasien p ON rp.no_rkm_medis = p.no_rkm_medis") {
				foundCountInnerJoin = true
			}
			if strings.Contains(q, "COALESCE(rp.stts, '') <> 'Batal'") {
				foundCoalesceStts = true
			}
		}
	}
	if !foundCountInnerJoin {
		t.Error("expected countRiwayat to include INNER JOIN pasien p")
	}
	if !foundCoalesceStts {
		t.Error("expected COALESCE(rp.stts, '') <> 'Batal' in countRiwayat")
	}
}

func TestPasienRepository_CariByNIKAndLeftJoinRujukan(t *testing.T) {
	drv := &stubPasienDriver{
		handler: func(query string) (driver.Rows, error) {
			switch {
			case strings.Contains(query, "WHERE no_ktp = ?"):
				return &stubPasienRows{
					cols: []string{"no_rkm_medis", "nm_pasien", "no_ktp", "no_peserta", "jk", "tgl_lahir", "tmp_lahir", "alamat", "no_tlp"},
					data: [][]driver.Value{{"000999", "BUDI", "3501234567890001", "", "L", "1990-01-01", "", "", ""}},
				}, nil
			case strings.Contains(query, "SELECT COUNT(rp.no_rawat)"):
				return &stubPasienRows{
					cols: []string{"total"},
					data: [][]driver.Value{{int64(1)}},
				}, nil
			case strings.Contains(query, "FROM rujukan_internal_poli rip"):
				return &stubPasienRows{
					cols: []string{"no_rawat", "kd_poli", "nama_poli", "kd_dokter", "nama_dokter"},
					data: [][]driver.Value{{"2026/06/01/000002", "POL1", "", "DR99", ""}},
				}, nil
			default:
				return &stubPasienRows{
					cols: []string{
						"no_rawat", "no_registrasi", "tanggal_registrasi", "jam_registrasi",
						"no_rkm_medis", "nama_pasien", "status_lanjut", "status_bayar",
						"kode_penjamin", "nama_penjamin", "kode_dokter", "nama_dokter",
						"kode_poli", "nama_poli", "status_periksa", "dpjp",
					},
					data: [][]driver.Value{{
						"2026/06/01/000002", "002", "2026-06-01", "08:30:00",
						"000999", "BUDI", "Ralan", "Belum Bayar",
						"UMU", "Umum", "DK001", "dr. Andi",
						"U001", "Poli Umum", "Belum", "",
					}},
				}, nil
			}
		},
	}

	name := fmt.Sprintf("pasien_stub_%d", pasienDriverSeq.Add(1))
	sql.Register(name, drv)
	db, err := sql.Open(name, "")
	if err != nil {
		t.Fatalf("failed to open stub db: %v", err)
	}
	defer db.Close()

	repo := NewRepository(db)
	p, err := repo.CariByNIK(context.Background(), "3501234567890001")
	if err != nil || p == nil || p.NoRM != "000999" {
		t.Fatalf("CariByNIK failed: p=%+v err=%v", p, err)
	}

	riwayat, total, err := repo.RiwayatKunjunganPasien(context.Background(), "000999", FilterRiwayatKunjungan{Page: 1, Limit: 3})
	if err != nil || total != 1 || len(riwayat) != 1 || len(riwayat[0].RujukanInternal) != 1 {
		t.Fatalf("RiwayatKunjunganPasien Ralan failed: total=%d len=%d err=%v", total, len(riwayat), err)
	}

	var sawOrderByNIK, sawLeftJoinRujukan bool
	for _, q := range drv.queries {
		if strings.Contains(q, "WHERE no_ktp = ? ORDER BY no_rkm_medis DESC LIMIT 1") {
			sawOrderByNIK = true
		}
		if strings.Contains(q, "FROM rujukan_internal_poli rip") &&
			strings.Contains(q, "LEFT JOIN poliklinik p ON rip.kd_poli = p.kd_poli") &&
			strings.Contains(q, "LEFT JOIN dokter d ON rip.kd_dokter = d.kd_dokter") {
			sawLeftJoinRujukan = true
		}
	}
	if !sawOrderByNIK {
		t.Error("expected ORDER BY no_rkm_medis DESC in CariByNIK")
	}
	if !sawLeftJoinRujukan {
		t.Error("expected LEFT JOIN poliklinik and dokter in getRiwayatRujukanInternalByNoRawats")
	}
}

