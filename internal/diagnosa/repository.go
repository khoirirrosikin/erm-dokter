package diagnosa

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"erm-dokter/internal/pkg/database"
	"erm-dokter/internal/shared"
)

const maxRetryTxAttempts = 3

var (
	ErrReorderTidakLengkap    = errors.New("urutan item tidak mencakup seluruh data pada kunjungan")
	ErrReorderBerubahParalel  = errors.New("data diagnosa/prosedur berubah secara bersamaan")
	ErrBatasPrioritasMaksimal = errors.New("jumlah urutan prioritas telah mencapai batas maksimal (127)")
	ErrDuplikasiKode          = errors.New("kode sudah diinput pada kunjungan ini")
)

type Repository interface {
	GetDiagnosaByNoRawat(ctx context.Context, noRawat string, status shared.StatusLanjut) ([]DiagnosaPasien, error)
	GetProsedurByNoRawat(ctx context.Context, noRawat string, status shared.StatusLanjut) ([]ProsedurPasien, error)
	GetRiwayatDiagnosaByListNoRawat(ctx context.Context, listNoRawat []string, status shared.StatusLanjut) ([]DiagnosaPasien, error)
	GetRiwayatProsedurByListNoRawat(ctx context.Context, listNoRawat []string, status shared.StatusLanjut) ([]ProsedurPasien, error)
	CekRiwayatPenyakit(ctx context.Context, listPastNoRawat []string, kodePenyakit string) (bool, error)
	CountDiagnosa(ctx context.Context, noRawat string, status shared.StatusLanjut) (int, error)
	CountProsedur(ctx context.Context, noRawat string, status shared.StatusLanjut) (int, error)
	GetMaxPrioritasDiagnosa(ctx context.Context, noRawat string, status shared.StatusLanjut) (int, error)
	GetMaxPrioritasProsedur(ctx context.Context, noRawat string, status shared.StatusLanjut) (int, error)
	CekDuplikasiDiagnosa(ctx context.Context, noRawat string, kodePenyakit string, status shared.StatusLanjut) (bool, error)
	CekDuplikasiProsedur(ctx context.Context, noRawat string, kodeProsedur string, status shared.StatusLanjut) (bool, error)
	TambahDiagnosa(ctx context.Context, diagnosa DiagnosaPasien) error
	TambahProsedur(ctx context.Context, prosedur ProsedurPasien) error
	UpdateDiagnosa(ctx context.Context, noRawat, kode string, status shared.StatusLanjut, prioritas *int, statusPenyakit string) error
	UpdateProsedur(ctx context.Context, noRawat, kode string, status shared.StatusLanjut, prioritas int) error
	HapusDiagnosa(ctx context.Context, noRawat, kode string, status shared.StatusLanjut) error
	HapusProsedur(ctx context.Context, noRawat, kode string, status shared.StatusLanjut) error
	ReorderDiagnosa(ctx context.Context, noRawat string, status shared.StatusLanjut, items []ReorderItemRequest) error
	ReorderProsedur(ctx context.Context, noRawat string, status shared.StatusLanjut, items []ReorderItemRequest) error
}

type repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &repository{db: db}
}

func (r *repository) GetDiagnosaByNoRawat(ctx context.Context, noRawat string, status shared.StatusLanjut) ([]DiagnosaPasien, error) {
	query := `
		SELECT dp.no_rawat, dp.kd_penyakit, COALESCE(p.nm_penyakit, '') AS nama,
		       dp.status, dp.prioritas, COALESCE(dp.status_penyakit, '') AS status_penyakit
		FROM diagnosa_pasien dp
		INNER JOIN penyakit p ON dp.kd_penyakit = p.kd_penyakit
		WHERE dp.no_rawat = ?
	`
	args := []any{noRawat}
	if status != "" && !strings.EqualFold(string(status), "semua") {
		query += " AND dp.status = ?"
		args = append(args, string(status))
	}
	query += " ORDER BY dp.prioritas ASC"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []DiagnosaPasien
	for rows.Next() {
		var item DiagnosaPasien
		var rawStatus string
		if err := rows.Scan(
			&item.NoRawat,
			&item.Kode,
			&item.Nama,
			&rawStatus,
			&item.Prioritas,
			&item.StatusPenyakit,
		); err != nil {
			return nil, err
		}
		item.Status = shared.StatusLanjut(rawStatus)
		result = append(result, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	if result == nil {
		result = make([]DiagnosaPasien, 0)
	}
	return result, nil
}

func (r *repository) GetProsedurByNoRawat(ctx context.Context, noRawat string, status shared.StatusLanjut) ([]ProsedurPasien, error) {
	query := `
		SELECT pp.no_rawat, pp.kode, COALESCE(i.deskripsi_panjang, '') AS nama,
		       pp.status, pp.prioritas
		FROM prosedur_pasien pp
		INNER JOIN icd9 i ON pp.kode = i.kode
		WHERE pp.no_rawat = ?
	`
	args := []any{noRawat}
	if status != "" && !strings.EqualFold(string(status), "semua") {
		query += " AND pp.status = ?"
		args = append(args, string(status))
	}
	query += " ORDER BY pp.prioritas ASC"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []ProsedurPasien
	for rows.Next() {
		var item ProsedurPasien
		var rawStatus string
		if err := rows.Scan(
			&item.NoRawat,
			&item.Kode,
			&item.Nama,
			&rawStatus,
			&item.Prioritas,
		); err != nil {
			return nil, err
		}
		item.Status = shared.StatusLanjut(rawStatus)
		result = append(result, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	if result == nil {
		result = make([]ProsedurPasien, 0)
	}
	return result, nil
}

func (r *repository) GetRiwayatDiagnosaByListNoRawat(ctx context.Context, listNoRawat []string, status shared.StatusLanjut) ([]DiagnosaPasien, error) {
	if len(listNoRawat) == 0 {
		return make([]DiagnosaPasien, 0), nil
	}

	placeholders := make([]string, len(listNoRawat))
	args := make([]any, len(listNoRawat))
	for i, nr := range listNoRawat {
		placeholders[i] = "?"
		args[i] = nr
	}

	query := fmt.Sprintf(`
		SELECT dp.no_rawat, dp.kd_penyakit, COALESCE(p.nm_penyakit, '') AS nama,
		       dp.status, dp.prioritas, COALESCE(dp.status_penyakit, '') AS status_penyakit
		FROM diagnosa_pasien dp
		INNER JOIN penyakit p ON dp.kd_penyakit = p.kd_penyakit
		WHERE dp.no_rawat IN (%s)
	`, strings.Join(placeholders, ","))

	if status != "" && !strings.EqualFold(string(status), "semua") {
		query += " AND dp.status = ?"
		args = append(args, string(status))
	}

	query += " ORDER BY dp.no_rawat DESC, dp.prioritas ASC"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []DiagnosaPasien
	for rows.Next() {
		var item DiagnosaPasien
		var rawStatus string
		if err := rows.Scan(
			&item.NoRawat,
			&item.Kode,
			&item.Nama,
			&rawStatus,
			&item.Prioritas,
			&item.StatusPenyakit,
		); err != nil {
			return nil, err
		}
		item.Status = shared.StatusLanjut(rawStatus)
		result = append(result, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	if result == nil {
		result = make([]DiagnosaPasien, 0)
	}
	return result, nil
}

func (r *repository) GetRiwayatProsedurByListNoRawat(ctx context.Context, listNoRawat []string, status shared.StatusLanjut) ([]ProsedurPasien, error) {
	if len(listNoRawat) == 0 {
		return make([]ProsedurPasien, 0), nil
	}

	placeholders := make([]string, len(listNoRawat))
	args := make([]any, len(listNoRawat))
	for i, nr := range listNoRawat {
		placeholders[i] = "?"
		args[i] = nr
	}

	query := fmt.Sprintf(`
		SELECT pp.no_rawat, pp.kode, COALESCE(i.deskripsi_panjang, '') AS nama,
		       pp.status, pp.prioritas
		FROM prosedur_pasien pp
		INNER JOIN icd9 i ON pp.kode = i.kode
		WHERE pp.no_rawat IN (%s)
	`, strings.Join(placeholders, ","))

	if status != "" && !strings.EqualFold(string(status), "semua") {
		query += " AND pp.status = ?"
		args = append(args, string(status))
	}

	query += " ORDER BY pp.no_rawat DESC, pp.prioritas ASC"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []ProsedurPasien
	for rows.Next() {
		var item ProsedurPasien
		var rawStatus string
		if err := rows.Scan(
			&item.NoRawat,
			&item.Kode,
			&item.Nama,
			&rawStatus,
			&item.Prioritas,
		); err != nil {
			return nil, err
		}
		item.Status = shared.StatusLanjut(rawStatus)
		result = append(result, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	if result == nil {
		result = make([]ProsedurPasien, 0)
	}
	return result, nil
}

func (r *repository) CekRiwayatPenyakit(ctx context.Context, listPastNoRawat []string, kodePenyakit string) (bool, error) {
	if len(listPastNoRawat) == 0 {
		return false, nil
	}

	placeholders := make([]string, len(listPastNoRawat))
	args := make([]any, len(listPastNoRawat)+1)
	for i, nr := range listPastNoRawat {
		placeholders[i] = "?"
		args[i] = nr
	}
	args[len(listPastNoRawat)] = kodePenyakit

	query := fmt.Sprintf(`
		SELECT 1 FROM diagnosa_pasien
		WHERE no_rawat IN (%s) AND kd_penyakit = ?
		LIMIT 1
	`, strings.Join(placeholders, ","))

	var exists int
	err := r.db.QueryRowContext(ctx, query, args...).Scan(&exists)
	if err != nil {
		if err == sql.ErrNoRows {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (r *repository) CountDiagnosa(ctx context.Context, noRawat string, status shared.StatusLanjut) (int, error) {
	query := "SELECT COUNT(*) FROM diagnosa_pasien WHERE no_rawat = ? AND status = ?"
	var total int
	if err := r.db.QueryRowContext(ctx, query, noRawat, string(status)).Scan(&total); err != nil {
		return 0, err
	}
	return total, nil
}

func (r *repository) CountProsedur(ctx context.Context, noRawat string, status shared.StatusLanjut) (int, error) {
	query := "SELECT COUNT(*) FROM prosedur_pasien WHERE no_rawat = ? AND status = ?"
	var total int
	if err := r.db.QueryRowContext(ctx, query, noRawat, string(status)).Scan(&total); err != nil {
		return 0, err
	}
	return total, nil
}

func (r *repository) GetMaxPrioritasDiagnosa(ctx context.Context, noRawat string, status shared.StatusLanjut) (int, error) {
	query := "SELECT COALESCE(MAX(prioritas), 0) FROM diagnosa_pasien WHERE no_rawat = ? AND status = ?"
	var maxPrio int
	err := r.db.QueryRowContext(ctx, query, noRawat, string(status)).Scan(&maxPrio)
	if err != nil {
		return 0, err
	}
	return maxPrio, nil
}

func (r *repository) GetMaxPrioritasProsedur(ctx context.Context, noRawat string, status shared.StatusLanjut) (int, error) {
	query := "SELECT COALESCE(MAX(prioritas), 0) FROM prosedur_pasien WHERE no_rawat = ? AND status = ?"
	var maxPrio int
	err := r.db.QueryRowContext(ctx, query, noRawat, string(status)).Scan(&maxPrio)
	if err != nil {
		return 0, err
	}
	return maxPrio, nil
}

func (r *repository) CekDuplikasiDiagnosa(ctx context.Context, noRawat string, kodePenyakit string, status shared.StatusLanjut) (bool, error) {
	query := "SELECT 1 FROM diagnosa_pasien WHERE no_rawat = ? AND kd_penyakit = ? AND status = ? LIMIT 1"
	var exists int
	err := r.db.QueryRowContext(ctx, query, noRawat, kodePenyakit, string(status)).Scan(&exists)
	if err != nil {
		if err == sql.ErrNoRows {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (r *repository) CekDuplikasiProsedur(ctx context.Context, noRawat string, kodeProsedur string, status shared.StatusLanjut) (bool, error) {
	query := "SELECT 1 FROM prosedur_pasien WHERE no_rawat = ? AND kode = ? AND status = ? LIMIT 1"
	var exists int
	err := r.db.QueryRowContext(ctx, query, noRawat, kodeProsedur, string(status)).Scan(&exists)
	if err != nil {
		if err == sql.ErrNoRows {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

type kodePrioritasRow struct {
	kode      string
	prioritas int
}

func loadOrderedKodeRows(ctx context.Context, tx *sql.Tx, table, codeCol, noRawat string, status shared.StatusLanjut) ([]kodePrioritasRow, error) {
	query := fmt.Sprintf("SELECT %s, prioritas FROM %s WHERE no_rawat = ? AND status = ? ORDER BY prioritas ASC, %s ASC", codeCol, table, codeCol)
	rows, err := tx.QueryContext(ctx, query, noRawat, string(status))
	if err != nil {
		return nil, err
	}
	var list []kodePrioritasRow
	for rows.Next() {
		var r kodePrioritasRow
		if scanErr := rows.Scan(&r.kode, &r.prioritas); scanErr != nil {
			_ = rows.Close()
			return nil, scanErr
		}
		list = append(list, r)
	}
	if rowsErr := rows.Err(); rowsErr != nil {
		_ = rows.Close()
		return nil, rowsErr
	}
	if closeErr := rows.Close(); closeErr != nil {
		return nil, closeErr
	}
	return list, nil
}

func checkContiguousPrioritas(ctx context.Context, tx *sql.Tx, table, noRawat string, status shared.StatusLanjut, expectedCount int) (bool, error) {
	query := fmt.Sprintf(
		"SELECT COUNT(*), COUNT(DISTINCT prioritas), COALESCE(MIN(prioritas), 0), COALESCE(MAX(prioritas), 0) FROM %s WHERE no_rawat = ? AND status = ?",
		table,
	)
	var total, distinctPrio, minPrio, maxPrio int
	if err := tx.QueryRowContext(ctx, query, noRawat, string(status)).Scan(&total, &distinctPrio, &minPrio, &maxPrio); err != nil {
		return false, err
	}
	if total == 0 && expectedCount == 0 {
		return true, nil
	}
	return total == expectedCount && distinctPrio == total && minPrio == 1 && maxPrio == total, nil
}

func normalizeOrderedKodeRows(ctx context.Context, tx *sql.Tx, table, codeCol, noRawat string, status shared.StatusLanjut) error {
	rows, err := loadOrderedKodeRows(ctx, tx, table, codeCol, noRawat, status)
	if err != nil {
		return err
	}
	updateQuery := fmt.Sprintf("UPDATE %s SET prioritas = ? WHERE no_rawat = ? AND %s = ? AND status = ?", table, codeCol)
	for i, row := range rows {
		desired := i + 1
		if row.prioritas == desired {
			continue
		}
		if _, err := tx.ExecContext(ctx, updateQuery, desired, noRawat, row.kode, string(status)); err != nil {
			return err
		}
	}
	return nil
}

func isRetryableMySQLError(err error) bool {
	return database.IsDeadlockOrLockTimeout(err) || database.IsDuplicateEntry(err)
}

func runTxWithRetry(ctx context.Context, fn func() error) error {
	var lastErr error
	for attempt := 1; attempt <= maxRetryTxAttempts; attempt++ {
		if attempt > 1 {
			backoff := time.Duration(10*attempt) * time.Millisecond
			timer := time.NewTimer(backoff)
			select {
			case <-ctx.Done():
				timer.Stop()
				return ctx.Err()
			case <-timer.C:
			}
		}

		err := fn()
		if err == nil {
			return nil
		}
		if !isRetryableMySQLError(err) {
			return err
		}
		lastErr = err
	}
	return lastErr
}

func (r *repository) TambahDiagnosa(ctx context.Context, diagnosa DiagnosaPasien) error {
	return runTxWithRetry(ctx, func() error {
		return r.tambahDiagnosaOnce(ctx, diagnosa)
	})
}

func (r *repository) tambahDiagnosaOnce(ctx context.Context, diagnosa DiagnosaPasien) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	existing, err := loadOrderedKodeRows(ctx, tx, "diagnosa_pasien", "kd_penyakit", diagnosa.NoRawat, diagnosa.Status)
	if err != nil {
		return err
	}
	for _, row := range existing {
		if strings.EqualFold(strings.TrimSpace(row.kode), strings.TrimSpace(diagnosa.Kode)) {
			return ErrDuplikasiKode
		}
	}
	if len(existing) >= 127 {
		return ErrBatasPrioritasMaksimal
	}

	targetPrio := len(existing) + 1
	if diagnosa.Prioritas >= 1 && diagnosa.Prioritas <= len(existing) {
		targetPrio = diagnosa.Prioritas
	}

	updateQuery := "UPDATE diagnosa_pasien SET prioritas = ? WHERE no_rawat = ? AND kd_penyakit = ? AND status = ?"
	for idx, row := range existing {
		desired := idx + 1
		if idx >= targetPrio-1 {
			desired = idx + 2
		}
		if row.prioritas != desired {
			if _, err := tx.ExecContext(ctx, updateQuery, desired, diagnosa.NoRawat, row.kode, string(diagnosa.Status)); err != nil {
				return err
			}
		}
	}

	insertQuery := `
		INSERT INTO diagnosa_pasien (no_rawat, kd_penyakit, status, prioritas, status_penyakit)
		VALUES (?, ?, ?, ?, ?)
	`
	if _, err := tx.ExecContext(ctx, insertQuery, diagnosa.NoRawat, diagnosa.Kode, string(diagnosa.Status), targetPrio, diagnosa.StatusPenyakit); err != nil {
		return err
	}

	ok, err := checkContiguousPrioritas(ctx, tx, "diagnosa_pasien", diagnosa.NoRawat, diagnosa.Status, len(existing)+1)
	if err != nil {
		return err
	}
	if !ok {
		if err := normalizeOrderedKodeRows(ctx, tx, "diagnosa_pasien", "kd_penyakit", diagnosa.NoRawat, diagnosa.Status); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *repository) TambahProsedur(ctx context.Context, prosedur ProsedurPasien) error {
	return runTxWithRetry(ctx, func() error {
		return r.tambahProsedurOnce(ctx, prosedur)
	})
}

func (r *repository) tambahProsedurOnce(ctx context.Context, prosedur ProsedurPasien) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	existing, err := loadOrderedKodeRows(ctx, tx, "prosedur_pasien", "kode", prosedur.NoRawat, prosedur.Status)
	if err != nil {
		return err
	}
	for _, row := range existing {
		if strings.EqualFold(strings.TrimSpace(row.kode), strings.TrimSpace(prosedur.Kode)) {
			return ErrDuplikasiKode
		}
	}
	if len(existing) >= 127 {
		return ErrBatasPrioritasMaksimal
	}

	targetPrio := len(existing) + 1
	if prosedur.Prioritas >= 1 && prosedur.Prioritas <= len(existing) {
		targetPrio = prosedur.Prioritas
	}

	updateQuery := "UPDATE prosedur_pasien SET prioritas = ? WHERE no_rawat = ? AND kode = ? AND status = ?"
	for idx, row := range existing {
		desired := idx + 1
		if idx >= targetPrio-1 {
			desired = idx + 2
		}
		if row.prioritas != desired {
			if _, err := tx.ExecContext(ctx, updateQuery, desired, prosedur.NoRawat, row.kode, string(prosedur.Status)); err != nil {
				return err
			}
		}
	}

	insertQuery := `
		INSERT INTO prosedur_pasien (no_rawat, kode, status, prioritas)
		VALUES (?, ?, ?, ?)
	`
	if _, err := tx.ExecContext(ctx, insertQuery, prosedur.NoRawat, prosedur.Kode, string(prosedur.Status), targetPrio); err != nil {
		return err
	}

	ok, err := checkContiguousPrioritas(ctx, tx, "prosedur_pasien", prosedur.NoRawat, prosedur.Status, len(existing)+1)
	if err != nil {
		return err
	}
	if !ok {
		if err := normalizeOrderedKodeRows(ctx, tx, "prosedur_pasien", "kode", prosedur.NoRawat, prosedur.Status); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func moveRowToPosition(existing []kodePrioritasRow, targetIdx, requestedPrio int) ([]kodePrioritasRow, int) {
	targetPos := requestedPrio
	if targetPos < 1 {
		targetPos = 1
	}
	if targetPos > len(existing) {
		targetPos = len(existing)
	}
	moved := existing[targetIdx]
	withoutTarget := make([]kodePrioritasRow, 0, len(existing)-1)
	withoutTarget = append(withoutTarget, existing[:targetIdx]...)
	withoutTarget = append(withoutTarget, existing[targetIdx+1:]...)

	finalOrder := make([]kodePrioritasRow, 0, len(existing))
	finalOrder = append(finalOrder, withoutTarget[:targetPos-1]...)
	finalOrder = append(finalOrder, moved)
	finalOrder = append(finalOrder, withoutTarget[targetPos-1:]...)
	return finalOrder, targetPos
}

func (r *repository) UpdateDiagnosa(ctx context.Context, noRawat, kode string, status shared.StatusLanjut, prioritas *int, statusPenyakit string) error {
	if prioritas == nil && statusPenyakit == "" {
		return nil
	}
	if prioritas == nil {
		return runTxWithRetry(ctx, func() error {
			res, err := r.db.ExecContext(
				ctx,
				"UPDATE diagnosa_pasien SET status_penyakit = ? WHERE no_rawat = ? AND kd_penyakit = ? AND status = ?",
				statusPenyakit,
				noRawat,
				kode,
				string(status),
			)
			if err != nil {
				return err
			}
			return database.CheckRowsAffected(res)
		})
	}

	return runTxWithRetry(ctx, func() error {
		return r.updateDiagnosaWithPrioritasOnce(ctx, noRawat, kode, status, *prioritas, statusPenyakit)
	})
}

func (r *repository) updateDiagnosaWithPrioritasOnce(ctx context.Context, noRawat, kode string, status shared.StatusLanjut, targetPrioritas int, statusPenyakit string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	existing, err := loadOrderedKodeRows(ctx, tx, "diagnosa_pasien", "kd_penyakit", noRawat, status)
	if err != nil {
		return err
	}
	targetIdx := -1
	for i, row := range existing {
		if strings.EqualFold(strings.TrimSpace(row.kode), strings.TrimSpace(kode)) {
			targetIdx = i
			break
		}
	}
	if targetIdx == -1 {
		return sql.ErrNoRows
	}

	finalOrder, targetPos := moveRowToPosition(existing, targetIdx, targetPrioritas)
	for i, row := range finalOrder {
		desired := i + 1
		if i == targetPos-1 {
			if statusPenyakit != "" {
				res, err := tx.ExecContext(
					ctx,
					"UPDATE diagnosa_pasien SET prioritas = ?, status_penyakit = ? WHERE no_rawat = ? AND kd_penyakit = ? AND status = ?",
					desired,
					statusPenyakit,
					noRawat,
					row.kode,
					string(status),
				)
				if err != nil {
					return err
				}
				if err := database.CheckRowsAffected(res); err != nil {
					return err
				}
			} else {
				res, err := tx.ExecContext(
					ctx,
					"UPDATE diagnosa_pasien SET prioritas = ? WHERE no_rawat = ? AND kd_penyakit = ? AND status = ?",
					desired,
					noRawat,
					row.kode,
					string(status),
				)
				if err != nil {
					return err
				}
				if err := database.CheckRowsAffected(res); err != nil {
					return err
				}
			}
			continue
		}
		if row.prioritas != desired {
			if _, err := tx.ExecContext(
				ctx,
				"UPDATE diagnosa_pasien SET prioritas = ? WHERE no_rawat = ? AND kd_penyakit = ? AND status = ?",
				desired,
				noRawat,
				row.kode,
				string(status),
			); err != nil {
				return err
			}
		}
	}

	ok, err := checkContiguousPrioritas(ctx, tx, "diagnosa_pasien", noRawat, status, len(finalOrder))
	if err != nil {
		return err
	}
	if !ok {
		if err := normalizeOrderedKodeRows(ctx, tx, "diagnosa_pasien", "kd_penyakit", noRawat, status); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *repository) UpdateProsedur(ctx context.Context, noRawat, kode string, status shared.StatusLanjut, prioritas int) error {
	return runTxWithRetry(ctx, func() error {
		return r.updateProsedurOnce(ctx, noRawat, kode, status, prioritas)
	})
}

func (r *repository) updateProsedurOnce(ctx context.Context, noRawat, kode string, status shared.StatusLanjut, prioritas int) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	existing, err := loadOrderedKodeRows(ctx, tx, "prosedur_pasien", "kode", noRawat, status)
	if err != nil {
		return err
	}
	targetIdx := -1
	for i, row := range existing {
		if strings.EqualFold(strings.TrimSpace(row.kode), strings.TrimSpace(kode)) {
			targetIdx = i
			break
		}
	}
	if targetIdx == -1 {
		return sql.ErrNoRows
	}

	finalOrder, targetPos := moveRowToPosition(existing, targetIdx, prioritas)
	for i, row := range finalOrder {
		desired := i + 1
		if i == targetPos-1 {
			res, err := tx.ExecContext(
				ctx,
				"UPDATE prosedur_pasien SET prioritas = ? WHERE no_rawat = ? AND kode = ? AND status = ?",
				desired,
				noRawat,
				row.kode,
				string(status),
			)
			if err != nil {
				return err
			}
			if err := database.CheckRowsAffected(res); err != nil {
				return err
			}
			continue
		}
		if row.prioritas != desired {
			if _, err := tx.ExecContext(
				ctx,
				"UPDATE prosedur_pasien SET prioritas = ? WHERE no_rawat = ? AND kode = ? AND status = ?",
				desired,
				noRawat,
				row.kode,
				string(status),
			); err != nil {
				return err
			}
		}
	}

	ok, err := checkContiguousPrioritas(ctx, tx, "prosedur_pasien", noRawat, status, len(finalOrder))
	if err != nil {
		return err
	}
	if !ok {
		if err := normalizeOrderedKodeRows(ctx, tx, "prosedur_pasien", "kode", noRawat, status); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *repository) HapusDiagnosa(ctx context.Context, noRawat, kode string, status shared.StatusLanjut) error {
	return runTxWithRetry(ctx, func() error {
		return r.hapusDiagnosaOnce(ctx, noRawat, kode, status)
	})
}

func (r *repository) hapusDiagnosaOnce(ctx context.Context, noRawat, kode string, status shared.StatusLanjut) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx, "DELETE FROM diagnosa_pasien WHERE no_rawat = ? AND kd_penyakit = ? AND status = ?", noRawat, kode, string(status))
	if err != nil {
		return err
	}
	if err := database.CheckRowsAffected(res); err != nil {
		return err
	}

	if err := normalizeOrderedKodeRows(ctx, tx, "diagnosa_pasien", "kd_penyakit", noRawat, status); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *repository) HapusProsedur(ctx context.Context, noRawat, kode string, status shared.StatusLanjut) error {
	return runTxWithRetry(ctx, func() error {
		return r.hapusProsedurOnce(ctx, noRawat, kode, status)
	})
}

func (r *repository) hapusProsedurOnce(ctx context.Context, noRawat, kode string, status shared.StatusLanjut) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx, "DELETE FROM prosedur_pasien WHERE no_rawat = ? AND kode = ? AND status = ?", noRawat, kode, string(status))
	if err != nil {
		return err
	}
	if err := database.CheckRowsAffected(res); err != nil {
		return err
	}

	if err := normalizeOrderedKodeRows(ctx, tx, "prosedur_pasien", "kode", noRawat, status); err != nil {
		return err
	}
	return tx.Commit()
}

func reorderTable(ctx context.Context, db *sql.DB, table, codeCol, noRawat string, status shared.StatusLanjut, items []ReorderItemRequest) error {
	return runTxWithRetry(ctx, func() error {
		return reorderTableOnce(ctx, db, table, codeCol, noRawat, status, items)
	})
}

func reorderTableOnce(ctx context.Context, db *sql.DB, table, codeCol, noRawat string, status shared.StatusLanjut, items []ReorderItemRequest) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	existing, err := loadOrderedKodeRows(ctx, tx, table, codeCol, noRawat, status)
	if err != nil {
		return err
	}

	existingMap := make(map[string]kodePrioritasRow, len(existing))
	for _, row := range existing {
		existingMap[strings.ToUpper(strings.TrimSpace(row.kode))] = row
	}

	for _, item := range items {
		norm := strings.ToUpper(strings.TrimSpace(item.Kode))
		if _, exists := existingMap[norm]; !exists {
			return sql.ErrNoRows
		}
	}
	if len(items) != len(existingMap) {
		return ErrReorderTidakLengkap
	}

	updateQuery := fmt.Sprintf("UPDATE %s SET prioritas = ? WHERE no_rawat = ? AND %s = ? AND status = ?", table, codeCol)
	for _, item := range items {
		row := existingMap[strings.ToUpper(strings.TrimSpace(item.Kode))]
		res, err := tx.ExecContext(ctx, updateQuery, item.Prioritas, noRawat, row.kode, string(status))
		if err != nil {
			return err
		}
		if err := database.CheckRowsAffected(res); err != nil {
			return err
		}
	}

	ok, err := checkContiguousPrioritas(ctx, tx, table, noRawat, status, len(items))
	if err != nil {
		return err
	}
	if !ok {
		return ErrReorderBerubahParalel
	}

	return tx.Commit()
}

func (r *repository) ReorderDiagnosa(ctx context.Context, noRawat string, status shared.StatusLanjut, items []ReorderItemRequest) error {
	return reorderTable(ctx, r.db, "diagnosa_pasien", "kd_penyakit", noRawat, status, items)
}

func (r *repository) ReorderProsedur(ctx context.Context, noRawat string, status shared.StatusLanjut, items []ReorderItemRequest) error {
	return reorderTable(ctx, r.db, "prosedur_pasien", "kode", noRawat, status, items)
}
