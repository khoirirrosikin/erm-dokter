package obat

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strings"

	"erm-dokter/internal/shared"
)

type Repository interface {
	DaftarObat(ctx context.Context, filter FilterDaftarObat) ([]Obat, int64, error)
	DetailObat(ctx context.Context, kodeObat string) (*Obat, error)
	DaftarJenis(ctx context.Context) ([]JenisObat, error)
	DaftarGolongan(ctx context.Context) ([]GolonganObat, error)
	DaftarKategori(ctx context.Context) ([]KategoriObat, error)
	CekKeberadaanObat(ctx context.Context, listKodeObat []string) (map[string]bool, error)
}

type repository struct {
	db       *sql.DB
	kodeDepo []string
}

func NewRepository(db *sql.DB, kodeDepo ...string) Repository {
	normalized := make([]string, 0, len(kodeDepo))
	seen := make(map[string]struct{}, len(kodeDepo))
	for _, k := range kodeDepo {
		if trimmed := strings.TrimSpace(k); trimmed != "" {
			if _, exists := seen[trimmed]; !exists {
				seen[trimmed] = struct{}{}
				normalized = append(normalized, trimmed)
			}
		}
	}
	return &repository{
		db:       db,
		kodeDepo: normalized,
	}
}

func buildOrderClause(orderBy, sortOrder string, hasDepo bool) string {
	switch orderBy {
	case "stok":
		return fmt.Sprintf("stok %s, dtb.nama_brng ASC, dtb.kode_brng ASC", sortOrder)
	case "nama_depo":
		if hasDepo {
			return fmt.Sprintf("bg.nm_bangsal %s, dtb.nama_brng ASC, dtb.kode_brng ASC", sortOrder)
		}
		return fmt.Sprintf("dtb.nama_brng %s, dtb.kode_brng ASC", sortOrder)
	case "nama_jenis":
		return fmt.Sprintf("jn.nama %s, dtb.nama_brng ASC, dtb.kode_brng ASC", sortOrder)
	case "nama_golongan":
		return fmt.Sprintf("gb.nama %s, dtb.nama_brng ASC, dtb.kode_brng ASC", sortOrder)
	case "nama_kategori":
		return fmt.Sprintf("kb.nama %s, dtb.nama_brng ASC, dtb.kode_brng ASC", sortOrder)
	default:
		return fmt.Sprintf("dtb.nama_brng %s, dtb.kode_brng ASC", sortOrder)
	}
}

func (r *repository) resolveTargetDepo(ctx context.Context, requestedDepo string) (string, string, bool, error) {
	trimmed := strings.TrimSpace(requestedDepo)
	if trimmed == "" {
		return "", "", false, nil
	}

	if len(r.kodeDepo) > 0 {
		matched := ""
		for _, kd := range r.kodeDepo {
			if strings.EqualFold(kd, trimmed) {
				matched = kd
				break
			}
		}
		if matched == "" {
			return "", "", false, nil
		}
		trimmed = matched
	}

	var kdBangsal, nmBangsal string
	err := r.db.QueryRowContext(
		ctx,
		"SELECT kd_bangsal, COALESCE(nm_bangsal, '') FROM bangsal WHERE kd_bangsal = ? AND status = '1'",
		trimmed,
	).Scan(&kdBangsal, &nmBangsal)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", false, nil
	}
	if err != nil {
		return "", "", false, err
	}
	return strings.TrimSpace(kdBangsal), nmBangsal, true, nil
}

func (r *repository) DaftarObat(ctx context.Context, filter FilterDaftarObat) ([]Obat, int64, error) {
	orderBy := strings.ToLower(strings.TrimSpace(filter.OrderBy))
	if orderBy == "" {
		orderBy = "nama_obat"
	}
	sortOrder := "ASC"
	if strings.EqualFold(strings.TrimSpace(filter.SortOrder), "DESC") {
		sortOrder = "DESC"
	}

	page := filter.Page
	if page <= 0 {
		page = 1
	}
	limit := filter.Limit
	if limit <= 0 {
		limit = 20
	}

	trimmedDepo := strings.TrimSpace(filter.Depo)
	hasDepo := trimmedDepo != ""
	var targetKodeDepo, targetNamaDepo string
	if hasDepo {
		var ok bool
		var err error
		targetKodeDepo, targetNamaDepo, ok, err = r.resolveTargetDepo(ctx, trimmedDepo)
		if err != nil {
			return nil, 0, err
		}
		if !ok {
			return make([]Obat, 0), 0, nil
		}
	}

	baseFrom := `FROM databarang dtb 
		INNER JOIN kategori_barang kb ON dtb.kode_kategori = kb.kode 
		INNER JOIN golongan_barang gb ON dtb.kode_golongan = gb.kode 
		INNER JOIN jenis jn ON dtb.kdjns = jn.kdjns`
	baseWhere := "\n\t\tWHERE dtb.status = '1'"

	var conditions []string
	var filterArgs []any

	if hasDepo {
		conditions = append(conditions, "EXISTS (SELECT 1 FROM gudangbarang gdb WHERE gdb.kode_brng = dtb.kode_brng AND gdb.kd_bangsal = ?)")
		filterArgs = append(filterArgs, targetKodeDepo)
	}
	if jenis := strings.TrimSpace(filter.Jenis); jenis != "" {
		conditions = append(conditions, "dtb.kdjns = ?")
		filterArgs = append(filterArgs, jenis)
	}
	if golongan := strings.TrimSpace(filter.Golongan); golongan != "" {
		conditions = append(conditions, "dtb.kode_golongan = ?")
		filterArgs = append(filterArgs, golongan)
	}
	if kategori := strings.TrimSpace(filter.Kategori); kategori != "" {
		conditions = append(conditions, "dtb.kode_kategori = ?")
		filterArgs = append(filterArgs, kategori)
	}
	if keyword := strings.TrimSpace(filter.Keyword); keyword != "" {
		keywordPattern := "%" + keyword + "%"
		conditions = append(conditions, "(dtb.nama_brng LIKE ? OR dtb.kode_brng LIKE ? OR dtb.letak_barang LIKE ?)")
		filterArgs = append(filterArgs, keywordPattern, keywordPattern, keywordPattern)
	}

	whereClause := baseWhere
	if len(conditions) > 0 {
		whereClause += " AND " + strings.Join(conditions, " AND ")
	}

	countQuery := "SELECT COUNT(*) " + baseFrom + whereClause
	var total int64
	if err := r.db.QueryRowContext(ctx, countQuery, filterArgs...).Scan(&total); err != nil {
		return nil, 0, err
	}

	var offset64 int64
	if page > 1 {
		p := int64(page - 1)
		l := int64(limit)
		if p > math.MaxInt64/l {
			offset64 = math.MaxInt64
		} else {
			offset64 = p * l
		}
	}
	if total == 0 || offset64 >= total {
		return make([]Obat, 0), total, nil
	}

	stokExpr := "0 AS stok"
	var selectPrefixArgs []any
	var extraJoins string
	var extraJoinArgs []any
	if orderBy == "stok" {
		if hasDepo {
			stokExpr = "COALESCE(gs.total_stok, 0) AS stok"
			extraJoins += "\n\t\tINNER JOIN (SELECT kode_brng, SUM(stok) AS total_stok FROM gudangbarang WHERE kd_bangsal IN (?) GROUP BY kode_brng) gs ON gs.kode_brng = dtb.kode_brng"
			extraJoinArgs = append(extraJoinArgs, targetKodeDepo)
		} else if len(r.kodeDepo) > 0 {
			depoPlaceholders := shared.CreateInPlaceholders(len(r.kodeDepo))
			stokExpr = "COALESCE(gs.total_stok, 0) AS stok"
			extraJoins += fmt.Sprintf(
				"\n\t\tLEFT JOIN (SELECT gdb.kode_brng, SUM(gdb.stok) AS total_stok FROM gudangbarang gdb INNER JOIN bangsal bg ON gdb.kd_bangsal = bg.kd_bangsal WHERE bg.status = '1' AND gdb.kd_bangsal IN (%s) GROUP BY gdb.kode_brng) gs ON gs.kode_brng = dtb.kode_brng",
				depoPlaceholders,
			)
			for _, kd := range r.kodeDepo {
				extraJoinArgs = append(extraJoinArgs, kd)
			}
		}
	}
	if hasDepo && orderBy == "nama_depo" {
		extraJoins += "\n\t\tINNER JOIN bangsal bg ON bg.kd_bangsal = ?"
		extraJoinArgs = append(extraJoinArgs, targetKodeDepo)
	}

	depoCols := "'' AS kode_depo,\n\t\t\t'' AS nama_depo,"
	if hasDepo {
		depoCols = "? AS kode_depo,\n\t\t\t? AS nama_depo,"
		selectPrefixArgs = append(selectPrefixArgs, targetKodeDepo, targetNamaDepo)
	}

	selectCols := fmt.Sprintf(`SELECT 
			dtb.kode_brng AS kode_obat,
			COALESCE(dtb.nama_brng, '') AS nama_obat,
			COALESCE(dtb.letak_barang, '') AS komposisi,
			COALESCE(dtb.ralan, 0) AS harga,
			COALESCE(dtb.kode_sat, '') AS satuan,
			%s,
			dtb.kapasitas,
			%s
			COALESCE(dtb.kdjns, '') AS kode_jenis,
			jn.nama AS nama_jenis,
			COALESCE(dtb.kode_golongan, '') AS kode_golongan,
			COALESCE(gb.nama, '') AS nama_golongan,
			COALESCE(dtb.kode_kategori, '') AS kode_kategori,
			COALESCE(kb.nama, '') AS nama_kategori `, stokExpr, depoCols)

	orderClause := " ORDER BY " + buildOrderClause(orderBy, sortOrder, hasDepo)
	selectQuery := selectCols + baseFrom + extraJoins + whereClause + orderClause + " LIMIT ? OFFSET ?"
	dataArgs := make([]any, 0, len(selectPrefixArgs)+len(extraJoinArgs)+len(filterArgs)+2)
	dataArgs = append(dataArgs, selectPrefixArgs...)
	dataArgs = append(dataArgs, extraJoinArgs...)
	dataArgs = append(dataArgs, filterArgs...)
	dataArgs = append(dataArgs, limit, int(offset64))

	rows, err := r.db.QueryContext(ctx, selectQuery, dataArgs...)
	if err != nil {
		return nil, 0, err
	}

	listObat := make([]Obat, 0, limit)
	for rows.Next() {
		var o Obat
		if err := rows.Scan(
			&o.KodeObat,
			&o.NamaObat,
			&o.Komposisi,
			&o.Harga,
			&o.Satuan,
			&o.Stok,
			&o.Kapasitas,
			&o.KodeDepo,
			&o.NamaDepo,
			&o.KodeJenis,
			&o.NamaJenis,
			&o.KodeGolongan,
			&o.NamaGolongan,
			&o.KodeKategori,
			&o.NamaKategori,
		); err != nil {
			_ = rows.Close()
			return nil, 0, err
		}
		listObat = append(listObat, o)
	}

	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, 0, err
	}
	if err := rows.Close(); err != nil {
		return nil, 0, err
	}

	if orderBy != "stok" && len(listObat) > 0 {
		if err := r.hydrateStok(ctx, listObat, targetKodeDepo); err != nil {
			return nil, 0, err
		}
	}

	return listObat, total, nil
}

func (r *repository) hydrateStok(ctx context.Context, listObat []Obat, targetKodeDepo string) error {
	if len(listObat) == 0 {
		return nil
	}
	if targetKodeDepo == "" && len(r.kodeDepo) == 0 {
		return nil
	}

	kodeList := make([]string, len(listObat))
	for i, o := range listObat {
		kodeList[i] = o.KodeObat
	}

	kodePlaceholders := shared.CreateInPlaceholders(len(kodeList))
	var query string
	var args []any

	if targetKodeDepo != "" {
		query = fmt.Sprintf(`SELECT gdb.kode_brng, COALESCE(SUM(gdb.stok), 0) AS total_stok 
			FROM gudangbarang gdb
			WHERE gdb.kode_brng IN (%s) AND gdb.kd_bangsal = ? 
			GROUP BY gdb.kode_brng`, kodePlaceholders)
		args = make([]any, 0, len(kodeList)+1)
		for _, k := range kodeList {
			args = append(args, k)
		}
		args = append(args, targetKodeDepo)
	} else {
		depoPlaceholders := shared.CreateInPlaceholders(len(r.kodeDepo))
		query = fmt.Sprintf(`SELECT gdb.kode_brng, COALESCE(SUM(gdb.stok), 0) AS total_stok 
			FROM gudangbarang gdb
			INNER JOIN bangsal bg ON gdb.kd_bangsal = bg.kd_bangsal
			WHERE gdb.kode_brng IN (%s) AND bg.status = '1' AND gdb.kd_bangsal IN (%s) 
			GROUP BY gdb.kode_brng`, kodePlaceholders, depoPlaceholders)
		args = make([]any, 0, len(kodeList)+len(r.kodeDepo))
		for _, k := range kodeList {
			args = append(args, k)
		}
		for _, kd := range r.kodeDepo {
			args = append(args, kd)
		}
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return err
	}
	defer rows.Close()

	stokMap := make(map[string]float64)
	for rows.Next() {
		var kode string
		var totalStok float64
		if err := rows.Scan(&kode, &totalStok); err != nil {
			return err
		}
		stokMap[kode] = totalStok
	}

	if err := rows.Err(); err != nil {
		return err
	}

	for i := range listObat {
		if stok, ok := stokMap[listObat[i].KodeObat]; ok {
			listObat[i].Stok = stok
		}
	}

	return nil
}

func (r *repository) DetailObat(ctx context.Context, kodeObat string) (*Obat, error) {
	stokExpr := "0 AS stok"
	detailArgs := make([]any, 0, len(r.kodeDepo)+1)
	if len(r.kodeDepo) > 0 {
		depoPlaceholders := shared.CreateInPlaceholders(len(r.kodeDepo))
		stokExpr = fmt.Sprintf(
			"COALESCE((SELECT SUM(gdb.stok) FROM gudangbarang gdb INNER JOIN bangsal bg ON gdb.kd_bangsal = bg.kd_bangsal WHERE gdb.kode_brng = dtb.kode_brng AND bg.status = '1' AND gdb.kd_bangsal IN (%s)), 0) AS stok",
			depoPlaceholders,
		)
		for _, kd := range r.kodeDepo {
			detailArgs = append(detailArgs, kd)
		}
	}
	detailArgs = append(detailArgs, kodeObat)

	query := fmt.Sprintf(`SELECT 
		dtb.kode_brng AS kode_obat,
		COALESCE(dtb.nama_brng, '') AS nama_obat,
		COALESCE(dtb.letak_barang, '') AS komposisi,
		COALESCE(dtb.ralan, 0) AS harga,
		COALESCE(dtb.kode_sat, '') AS satuan,
		%s,
		dtb.kapasitas,
		COALESCE(dtb.kdjns, '') AS kode_jenis,
		jn.nama AS nama_jenis,
		COALESCE(dtb.kode_golongan, '') AS kode_golongan,
		COALESCE(gb.nama, '') AS nama_golongan,
		COALESCE(dtb.kode_kategori, '') AS kode_kategori,
		COALESCE(kb.nama, '') AS nama_kategori
	FROM databarang dtb
	INNER JOIN kategori_barang kb ON dtb.kode_kategori = kb.kode 
	INNER JOIN golongan_barang gb ON dtb.kode_golongan = gb.kode 
	INNER JOIN jenis jn ON dtb.kdjns = jn.kdjns
	WHERE dtb.kode_brng = ? AND dtb.status = '1'`, stokExpr)

	var o Obat
	err := r.db.QueryRowContext(ctx, query, detailArgs...).Scan(
		&o.KodeObat,
		&o.NamaObat,
		&o.Komposisi,
		&o.Harga,
		&o.Satuan,
		&o.Stok,
		&o.Kapasitas,
		&o.KodeJenis,
		&o.NamaJenis,
		&o.KodeGolongan,
		&o.NamaGolongan,
		&o.KodeKategori,
		&o.NamaKategori,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	o.StokDepo = make([]StokDepo, 0)
	if len(r.kodeDepo) == 0 {
		return &o, nil
	}

	depoPlaceholders := shared.CreateInPlaceholders(len(r.kodeDepo))
	stokArgs := make([]any, 0, len(r.kodeDepo)+1)
	stokArgs = append(stokArgs, kodeObat)
	for _, kd := range r.kodeDepo {
		stokArgs = append(stokArgs, kd)
	}

	queryStok := fmt.Sprintf(`SELECT 
		gdb.kd_bangsal AS kode_depo,
		COALESCE(bg.nm_bangsal, '') AS nama_depo,
		COALESCE(SUM(gdb.stok), 0) AS stok
	FROM gudangbarang gdb
	INNER JOIN bangsal bg ON gdb.kd_bangsal = bg.kd_bangsal
	WHERE gdb.kode_brng = ? AND bg.status = '1' AND gdb.kd_bangsal IN (%s)
	GROUP BY gdb.kd_bangsal, bg.nm_bangsal
	ORDER BY bg.nm_bangsal DESC, gdb.kd_bangsal ASC`, depoPlaceholders)

	rows, err := r.db.QueryContext(ctx, queryStok, stokArgs...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var s StokDepo
		if err := rows.Scan(&s.KodeDepo, &s.NamaDepo, &s.Stok); err != nil {
			return nil, err
		}
		o.StokDepo = append(o.StokDepo, s)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return &o, nil
}

func (r *repository) DaftarJenis(ctx context.Context) ([]JenisObat, error) {
	query := `SELECT kdjns AS kode, nama FROM jenis ORDER BY nama ASC`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]JenisObat, 0)
	for rows.Next() {
		var j JenisObat
		if err := rows.Scan(&j.Kode, &j.Nama); err != nil {
			return nil, err
		}
		list = append(list, j)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return list, nil
}

func (r *repository) DaftarGolongan(ctx context.Context) ([]GolonganObat, error) {
	query := `SELECT kode, COALESCE(nama, '') AS nama FROM golongan_barang ORDER BY nama ASC`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]GolonganObat, 0)
	for rows.Next() {
		var g GolonganObat
		if err := rows.Scan(&g.Kode, &g.Nama); err != nil {
			return nil, err
		}
		list = append(list, g)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return list, nil
}

func (r *repository) DaftarKategori(ctx context.Context) ([]KategoriObat, error) {
	query := `SELECT kode, COALESCE(nama, '') AS nama FROM kategori_barang ORDER BY nama ASC`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]KategoriObat, 0)
	for rows.Next() {
		var k KategoriObat
		if err := rows.Scan(&k.Kode, &k.Nama); err != nil {
			return nil, err
		}
		list = append(list, k)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return list, nil
}

func (r *repository) CekKeberadaanObat(ctx context.Context, listKodeObat []string) (map[string]bool, error) {
	if len(listKodeObat) == 0 {
		return map[string]bool{}, nil
	}

	uniqueCodes := make([]string, 0, len(listKodeObat))
	seenUpper := make(map[string]bool)
	inputsByUpper := make(map[string][]string)
	for _, code := range listKodeObat {
		trimmed := strings.TrimSpace(code)
		if trimmed == "" {
			continue
		}
		upper := strings.ToUpper(trimmed)
		inputsByUpper[upper] = append(inputsByUpper[upper], trimmed)
		if !seenUpper[upper] {
			seenUpper[upper] = true
			uniqueCodes = append(uniqueCodes, trimmed)
		}
	}

	if len(uniqueCodes) == 0 {
		return map[string]bool{}, nil
	}

	inPlaceholders := shared.CreateInPlaceholders(len(uniqueCodes))
	args := make([]any, len(uniqueCodes))
	for i, c := range uniqueCodes {
		args[i] = c
	}

	query := fmt.Sprintf("SELECT kode_brng FROM databarang WHERE status = '1' AND kode_brng IN (%s)", inPlaceholders)
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	foundMap := make(map[string]bool)
	for rows.Next() {
		var kode string
		if err := rows.Scan(&kode); err != nil {
			return nil, err
		}
		trimmedDB := strings.TrimSpace(kode)
		upperDB := strings.ToUpper(trimmedDB)
		foundMap[trimmedDB] = true
		foundMap[upperDB] = true
		for _, orig := range inputsByUpper[upperDB] {
			foundMap[orig] = true
		}
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return foundMap, nil
}
