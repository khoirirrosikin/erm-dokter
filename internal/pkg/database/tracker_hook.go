package database

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"erm-dokter/internal/middleware"
	"erm-dokter/internal/pkg/logger"
	"erm-dokter/internal/pkg/token"
)

const (
	trackerQueueCapacity = 1024
	trackerWorkerCount   = 2
	trackerWriteTimeout  = 5 * time.Second
	maxTrackerSQLBytes   = 65535
	maxTrackerUserRunes  = 100
)

var wibLocation = func() *time.Location {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return time.FixedZone("WIB", 7*3600)
	}
	return loc
}()

func nowWIB() time.Time {
	return time.Now().In(wibLocation)
}

func truncateUTF8Bytes(s string, maxBytes int) string {
	if maxBytes <= 0 {
		return ""
	}
	if len(s) <= maxBytes {
		return s
	}
	cut := maxBytes
	for cut > 0 && cut > maxBytes-utf8.UTFMax && !utf8.RuneStart(s[cut]) {
		cut--
	}
	if cut > 0 && !utf8.RuneStart(s[cut]) {
		return s[:maxBytes]
	}
	return s[:cut]
}

func truncateRunes(s string, maxRunes int) string {
	if maxRunes <= 0 {
		return ""
	}
	if utf8.RuneCountInString(s) <= maxRunes {
		return s
	}
	count := 0
	for i := range s {
		if count == maxRunes {
			return s[:i]
		}
		count++
	}
	return s
}

var (
	reUpdate     = regexp.MustCompile(`(?i)\bUPDATE\b`)
	reSet        = regexp.MustCompile(`(?i)\bSET\b`)
	reWhere      = regexp.MustCompile(`(?i)\bWHERE\b`)
	reDeleteFrom = regexp.MustCompile(`(?i)\bDELETE\s+FROM\b`)
	reAnd        = regexp.MustCompile(`(?i)\bAND\b`)
	reOr         = regexp.MustCompile(`(?i)\bOR\b`)
	reInsertInto = regexp.MustCompile("(?i)^\\s*insert\\s+into\\s+[`'\"]?([a-zA-Z0-9_]+)[`'\"]?")
)

type trackerEntry struct {
	tanggal time.Time
	sqle    string
	usere   string
}

type TrackerHook struct {
	mu      sync.RWMutex
	db      *sql.DB
	logger  *logger.Logger
	onTrack func(sqle, usere string)

	queueMu sync.RWMutex
	queue   chan []trackerEntry
	closed  bool
	wg      sync.WaitGroup
}

func NewTrackerHook(log *logger.Logger) *TrackerHook {
	h := &TrackerHook{
		logger: log,
		queue:  make(chan []trackerEntry, trackerQueueCapacity),
	}
	h.wg.Add(trackerWorkerCount)
	for i := 0; i < trackerWorkerCount; i++ {
		go h.runWorker()
	}
	return h
}

func (h *TrackerHook) runWorker() {
	defer h.wg.Done()
	for batch := range h.queue {
		h.flushBatch(batch)
	}
}

func (h *TrackerHook) flushBatch(batch []trackerEntry) {
	if len(batch) == 0 {
		return
	}

	h.mu.RLock()
	activeDB := h.db
	log := h.logger
	h.mu.RUnlock()

	if activeDB == nil {
		return
	}

	var sb strings.Builder
	sb.WriteString("INSERT INTO trackersql (tanggal, sqle, usere) VALUES ")
	args := make([]any, 0, len(batch)*3)
	for i, entry := range batch {
		if i > 0 {
			sb.WriteString(", ")
		}
		sb.WriteString("(?, ?, ?)")
		ts := entry.tanggal
		if ts.IsZero() {
			ts = nowWIB()
		} else {
			ts = ts.In(wibLocation)
		}
		sqle := truncateUTF8Bytes(entry.sqle, maxTrackerSQLBytes)
		usere := truncateRunes(entry.usere, maxTrackerUserRunes)
		args = append(args, ts.Format("2006-01-02 15:04:05"), sqle, usere)
	}

	ctxTracker, cancel := context.WithTimeout(context.Background(), trackerWriteTimeout)
	defer cancel()

	if _, err := activeDB.ExecContext(ctxTracker, sb.String(), args...); err != nil && log != nil {
		log.Warn("Gagal mencatat query tracker ke trackersql: %v", err)
	}
}

func (h *TrackerHook) SetDB(db *sql.DB) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.db = db
}

func (h *TrackerHook) SetLogger(log *logger.Logger) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.logger = log
}

func (h *TrackerHook) SetOnTrack(fn func(sqle, usere string)) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.onTrack = fn
}

func (h *TrackerHook) Shutdown(ctx context.Context) error {
	h.queueMu.Lock()
	if !h.closed {
		h.closed = true
		close(h.queue)
	}
	h.queueMu.Unlock()

	done := make(chan struct{})
	go func() {
		h.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (h *TrackerHook) recordEntries(entries []trackerEntry) {
	if len(entries) == 0 {
		return
	}

	h.mu.RLock()
	activeDB := h.db
	log := h.logger
	callback := h.onTrack
	h.mu.RUnlock()

	if callback != nil {
		for _, e := range entries {
			callback(e.sqle, e.usere)
		}
	}

	if activeDB == nil {
		return
	}

	batch := make([]trackerEntry, len(entries))
	copy(batch, entries)

	h.queueMu.RLock()
	defer h.queueMu.RUnlock()
	if h.closed {
		return
	}

	select {
	case h.queue <- batch:
	default:
		if log != nil {
			log.Warn("Antrean tracker SQL penuh (%d batch), melewatkan %d entri audit", trackerQueueCapacity, len(batch))
		}
	}
}

func (h *TrackerHook) Before(ctx context.Context, _ string, _ ...any) (context.Context, error) {
	return ctx, nil
}

func (h *TrackerHook) After(ctx context.Context, query string, args ...any) (context.Context, error) {
	sqle, isCUD := FormatTrackerSQL(query, args)
	if !isCUD {
		return ctx, nil
	}
	h.recordEntries([]trackerEntry{{
		tanggal: nowWIB(),
		sqle:    sqle,
		usere:   GetUserFromContext(ctx),
	}})
	return ctx, nil
}

func FormatTrackerSQL(query string, args []any) (string, bool) {
	trimmed := strings.TrimSpace(query)
	upper := strings.ToUpper(trimmed)
	if strings.Contains(strings.ToLower(trimmed), "trackersql") {
		return "", false
	}

	if strings.HasPrefix(upper, "INSERT") {
		matches := reInsertInto.FindStringSubmatch(trimmed)
		if len(matches) >= 2 {
			tableName := strings.ToLower(matches[1])
			if tuples, ok := extractInsertValuesTuples(trimmed); ok && len(tuples) > 0 {
				argIdx := 0
				formattedTuples := make([]string, 0, len(tuples))
				for _, tuple := range tuples {
					exprs := splitTopLevelCSV(tuple)
					vals := make([]string, len(exprs))
					for i, expr := range exprs {
						vals[i] = evalInsertValueExpr(expr, args, &argIdx)
					}
					formattedTuples = append(formattedTuples, fmt.Sprintf("(|%s)", strings.Join(vals, "|")))
				}
				return fmt.Sprintf("insert into %s values%s", tableName, strings.Join(formattedTuples, ", ")), true
			}
			formattedArgs := make([]string, len(args))
			for i, arg := range args {
				formattedArgs[i] = formatValue(arg)
			}
			return fmt.Sprintf("insert into %s values(|%s)", tableName, strings.Join(formattedArgs, "|")), true
		}
		return replacePlaceholders(normalizeSQLTemplate(trimmed), args), true
	}

	if strings.HasPrefix(upper, "UPDATE") {
		cleaned := normalizeSQLTemplate(trimmed)
		return replacePlaceholders(cleaned, args), true
	}

	if strings.HasPrefix(upper, "DELETE") {
		cleaned := normalizeSQLTemplate(trimmed)
		return replacePlaceholders(cleaned, args), true
	}

	return "", false
}

func extractInsertValuesTuples(sqlStr string) ([]string, bool) {
	valuesPos := findKeywordOutsideQuotes(sqlStr, "VALUES")
	if valuesPos < 0 {
		return nil, false
	}

	rest := sqlStr[valuesPos+len("VALUES"):]
	var tuples []string
	i := 0
	for i < len(rest) {
		for i < len(rest) && (rest[i] == ' ' || rest[i] == '\t' || rest[i] == '\n' || rest[i] == '\r' || rest[i] == ',') {
			i++
		}
		if i >= len(rest) || rest[i] != '(' {
			break
		}
		endIdx, ok := findMatchingParen(rest, i)
		if !ok {
			return nil, false
		}
		tuples = append(tuples, rest[i+1:endIdx])
		i = endIdx + 1
	}

	if len(tuples) == 0 {
		return nil, false
	}
	return tuples, true
}

func findKeywordOutsideQuotes(s string, keyword string) int {
	kwLen := len(keyword)
	inSingle := false
	inDouble := false
	inBacktick := false
	depth := 0

	for i := 0; i < len(s); i++ {
		ch := s[i]
		if inSingle {
			if ch == '\\' && i+1 < len(s) {
				i++
				continue
			}
			if ch == '\'' {
				if i+1 < len(s) && s[i+1] == '\'' {
					i++
					continue
				}
				inSingle = false
			}
			continue
		}
		if inDouble {
			if ch == '\\' && i+1 < len(s) {
				i++
				continue
			}
			if ch == '"' {
				inDouble = false
			}
			continue
		}
		if inBacktick {
			if ch == '`' {
				inBacktick = false
			}
			continue
		}

		switch ch {
		case '\'':
			inSingle = true
		case '"':
			inDouble = true
		case '`':
			inBacktick = true
		case '(':
			depth++
		case ')':
			if depth > 0 {
				depth--
			}
		default:
			if depth == 0 && i+kwLen <= len(s) && strings.EqualFold(s[i:i+kwLen], keyword) {
				prevBoundary := i == 0 || !isSQLIdentChar(s[i-1])
				nextBoundary := i+kwLen == len(s) || !isSQLIdentChar(s[i+kwLen])
				if prevBoundary && nextBoundary {
					return i
				}
			}
		}
	}
	return -1
}

func isSQLIdentChar(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') || b == '_'
}

func findMatchingParen(s string, openIdx int) (int, bool) {
	depth := 0
	inSingle := false
	inDouble := false

	for i := openIdx; i < len(s); i++ {
		ch := s[i]
		if inSingle {
			if ch == '\\' && i+1 < len(s) {
				i++
				continue
			}
			if ch == '\'' {
				if i+1 < len(s) && s[i+1] == '\'' {
					i++
					continue
				}
				inSingle = false
			}
			continue
		}
		if inDouble {
			if ch == '\\' && i+1 < len(s) {
				i++
				continue
			}
			if ch == '"' {
				inDouble = false
			}
			continue
		}

		switch ch {
		case '\'':
			inSingle = true
		case '"':
			inDouble = true
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return i, true
			}
		}
	}
	return -1, false
}

func splitTopLevelCSV(tuple string) []string {
	var parts []string
	start := 0
	depth := 0
	inSingle := false
	inDouble := false

	for i := 0; i < len(tuple); i++ {
		ch := tuple[i]
		if inSingle {
			if ch == '\\' && i+1 < len(tuple) {
				i++
				continue
			}
			if ch == '\'' {
				if i+1 < len(tuple) && tuple[i+1] == '\'' {
					i++
					continue
				}
				inSingle = false
			}
			continue
		}
		if inDouble {
			if ch == '\\' && i+1 < len(tuple) {
				i++
				continue
			}
			if ch == '"' {
				inDouble = false
			}
			continue
		}

		switch ch {
		case '\'':
			inSingle = true
		case '"':
			inDouble = true
		case '(':
			depth++
		case ')':
			if depth > 0 {
				depth--
			}
		case ',':
			if depth == 0 {
				parts = append(parts, strings.TrimSpace(tuple[start:i]))
				start = i + 1
			}
		}
	}
	parts = append(parts, strings.TrimSpace(tuple[start:]))
	return parts
}

func evalInsertValueExpr(expr string, args []any, argIdx *int) string {
	trimmed := strings.TrimSpace(expr)
	if trimmed == "?" {
		if *argIdx < len(args) {
			val := formatValue(args[*argIdx])
			*argIdx++
			return val
		}
		return "?"
	}
	if strings.EqualFold(trimmed, "NULL") {
		return ""
	}
	if len(trimmed) >= 2 && trimmed[0] == '\'' && trimmed[len(trimmed)-1] == '\'' {
		return unquoteSQLString(trimmed[1 : len(trimmed)-1])
	}
	if strings.Contains(trimmed, "?") {
		var sb strings.Builder
		inSingle := false
		for i := 0; i < len(trimmed); i++ {
			ch := trimmed[i]
			if inSingle {
				sb.WriteByte(ch)
				if ch == '\\' && i+1 < len(trimmed) {
					i++
					sb.WriteByte(trimmed[i])
					continue
				}
				if ch == '\'' {
					if i+1 < len(trimmed) && trimmed[i+1] == '\'' {
						i++
						sb.WriteByte(trimmed[i])
						continue
					}
					inSingle = false
				}
				continue
			}
			if ch == '\'' {
				inSingle = true
				sb.WriteByte(ch)
				continue
			}
			if ch == '?' && *argIdx < len(args) {
				sb.WriteString(formatValue(args[*argIdx]))
				*argIdx++
				continue
			}
			sb.WriteByte(ch)
		}
		return sb.String()
	}
	return trimmed
}

func unquoteSQLString(s string) string {
	var sb strings.Builder
	sb.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == '\'' && i+1 < len(s) && s[i+1] == '\'' {
			sb.WriteByte('\'')
			i++
			continue
		}
		if s[i] == '\\' && i+1 < len(s) {
			i++
			switch s[i] {
			case 'n':
				sb.WriteByte('\n')
			case 'r':
				sb.WriteByte('\r')
			case 't':
				sb.WriteByte('\t')
			default:
				sb.WriteByte(s[i])
			}
			continue
		}
		sb.WriteByte(s[i])
	}
	return sb.String()
}

func GetUserFromContext(ctx context.Context) string {
	if ctx == nil {
		return "-"
	}
	claims, ok := ctx.Value(middleware.UserClaimKey).(*token.Claims)
	if ok && claims != nil {
		if strings.TrimSpace(claims.KodeDokter) != "" {
			return strings.TrimSpace(claims.KodeDokter)
		}
		if strings.TrimSpace(claims.NamaUser) != "" {
			return strings.TrimSpace(claims.NamaUser)
		}
		if claims.Role != "" {
			return claims.Role
		}
	}
	return "-"
}

func formatValue(v any) string {
	if v == nil {
		return ""
	}
	if nv, ok := v.(driver.NamedValue); ok {
		v = nv.Value
	} else if pnv, ok := v.(*driver.NamedValue); ok && pnv != nil {
		v = pnv.Value
	}
	if valuer, ok := v.(driver.Valuer); ok {
		if val, err := valuer.Value(); err == nil {
			v = val
		}
	}
	if v == nil {
		return ""
	}
	switch val := v.(type) {
	case string:
		return val
	case []byte:
		return string(val)
	case int, int8, int16, int32, int64:
		return fmt.Sprintf("%d", val)
	case uint, uint8, uint16, uint32, uint64:
		return fmt.Sprintf("%d", val)
	case float32, float64:
		return fmt.Sprintf("%v", val)
	case bool:
		if val {
			return "1"
		}
		return "0"
	case time.Time:
		return val.Format("2006-01-02 15:04:05")
	default:
		return fmt.Sprintf("%v", val)
	}
}

func replacePlaceholders(query string, args []any) string {
	var sb strings.Builder
	argIdx := 0
	inSingle := false
	inDouble := false

	for i := 0; i < len(query); i++ {
		ch := query[i]
		if inSingle {
			sb.WriteByte(ch)
			if ch == '\\' && i+1 < len(query) {
				i++
				sb.WriteByte(query[i])
				continue
			}
			if ch == '\'' {
				if i+1 < len(query) && query[i+1] == '\'' {
					i++
					sb.WriteByte(query[i])
					continue
				}
				inSingle = false
			}
			continue
		}
		if inDouble {
			sb.WriteByte(ch)
			if ch == '\\' && i+1 < len(query) {
				i++
				sb.WriteByte(query[i])
				continue
			}
			if ch == '"' {
				inDouble = false
			}
			continue
		}

		if ch == '\'' {
			inSingle = true
			sb.WriteByte(ch)
			continue
		}
		if ch == '"' {
			inDouble = true
			sb.WriteByte(ch)
			continue
		}

		if ch == '?' && argIdx < len(args) {
			sb.WriteString("|")
			sb.WriteString(formatValue(args[argIdx]))
			sb.WriteString("|")
			argIdx++
		} else {
			sb.WriteByte(ch)
		}
	}
	return sb.String()
}

func cleanWhitespace(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func normalizeSQLTemplate(s string) string {
	s = cleanWhitespace(s)
	s = reUpdate.ReplaceAllString(s, "update")
	s = reSet.ReplaceAllString(s, "set")
	s = reWhere.ReplaceAllString(s, "where")
	s = reDeleteFrom.ReplaceAllString(s, "delete from")
	s = reAnd.ReplaceAllString(s, "and")
	s = reOr.ReplaceAllString(s, "or")
	return s
}
