package database

import (
	"context"
	"database/sql/driver"
	"errors"
)

type trackerDriver struct {
	base driver.Driver
	hook *TrackerHook
}

func wrapDriverWithTracker(base driver.Driver, hook *TrackerHook) driver.Driver {
	return &trackerDriver{
		base: base,
		hook: hook,
	}
}

func (d *trackerDriver) Open(name string) (driver.Conn, error) {
	conn, err := d.base.Open(name)
	if err != nil {
		return nil, err
	}
	return &trackerConn{
		raw:  conn,
		hook: d.hook,
	}, nil
}

func (d *trackerDriver) OpenConnector(name string) (driver.Connector, error) {
	if dc, ok := d.base.(driver.DriverContext); ok {
		rc, err := dc.OpenConnector(name)
		if err != nil {
			return nil, err
		}
		return &trackerConnector{
			raw: rc,
			drv: d,
		}, nil
	}
	return &dsnConnector{
		dsn: name,
		drv: d,
	}, nil
}

type trackerConnector struct {
	raw driver.Connector
	drv *trackerDriver
}

func (c *trackerConnector) Connect(ctx context.Context) (driver.Conn, error) {
	conn, err := c.raw.Connect(ctx)
	if err != nil {
		return nil, err
	}
	return &trackerConn{
		raw:  conn,
		hook: c.drv.hook,
	}, nil
}

func (c *trackerConnector) Driver() driver.Driver {
	return c.drv
}

type dsnConnector struct {
	dsn string
	drv *trackerDriver
}

func (c *dsnConnector) Connect(_ context.Context) (driver.Conn, error) {
	return c.drv.Open(c.dsn)
}

func (c *dsnConnector) Driver() driver.Driver {
	return c.drv
}

type trackerConn struct {
	raw       driver.Conn
	hook      *TrackerHook
	inTx      bool
	txEntries []trackerEntry
}

func (c *trackerConn) recordExec(ctx context.Context, query string, args []any) {
	if c.hook == nil {
		return
	}
	sqle, isCUD := FormatTrackerSQL(query, args)
	if !isCUD {
		return
	}
	entry := trackerEntry{
		tanggal: nowWIB(),
		sqle:    sqle,
		usere:   GetUserFromContext(ctx),
	}
	if c.inTx {
		c.txEntries = append(c.txEntries, entry)
		return
	}
	c.hook.recordEntries([]trackerEntry{entry})
}

func (c *trackerConn) Prepare(query string) (driver.Stmt, error) {
	stmt, err := c.raw.Prepare(query)
	if err != nil {
		return nil, err
	}
	return &trackerStmt{
		raw:   stmt,
		conn:  c,
		query: query,
	}, nil
}

func (c *trackerConn) PrepareContext(ctx context.Context, query string) (driver.Stmt, error) {
	if pc, ok := c.raw.(driver.ConnPrepareContext); ok {
		stmt, err := pc.PrepareContext(ctx, query)
		if err != nil {
			return nil, err
		}
		return &trackerStmt{
			raw:   stmt,
			conn:  c,
			query: query,
		}, nil
	}
	return c.Prepare(query)
}

func (c *trackerConn) Close() error {
	c.inTx = false
	c.txEntries = nil
	return c.raw.Close()
}

func (c *trackerConn) Begin() (driver.Tx, error) {
	return c.BeginTx(context.Background(), driver.TxOptions{})
}

func (c *trackerConn) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	bt, ok := c.raw.(driver.ConnBeginTx)
	if !ok {
		return nil, errors.New("driver does not implement driver.ConnBeginTx")
	}
	tx, err := bt.BeginTx(ctx, opts)
	if err != nil {
		return nil, err
	}
	c.inTx = true
	c.txEntries = nil
	return &trackerTx{
		raw:  tx,
		conn: c,
	}, nil
}

func (c *trackerConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	if execer, ok := c.raw.(driver.ExecerContext); ok {
		res, err := execer.ExecContext(ctx, query, args)
		if err == nil {
			c.recordExec(ctx, query, namedValuesToAny(args))
		}
		return res, err
	}
	return nil, driver.ErrSkip
}

func (c *trackerConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	if queryer, ok := c.raw.(driver.QueryerContext); ok {
		return queryer.QueryContext(ctx, query, args)
	}
	return nil, driver.ErrSkip
}

func (c *trackerConn) Ping(ctx context.Context) error {
	if p, ok := c.raw.(driver.Pinger); ok {
		return p.Ping(ctx)
	}
	return nil
}

func (c *trackerConn) ResetSession(ctx context.Context) error {
	c.inTx = false
	c.txEntries = nil
	if rs, ok := c.raw.(driver.SessionResetter); ok {
		return rs.ResetSession(ctx)
	}
	return nil
}

func (c *trackerConn) IsValid() bool {
	if v, ok := c.raw.(driver.Validator); ok {
		return v.IsValid()
	}
	return true
}

func (c *trackerConn) CheckNamedValue(nv *driver.NamedValue) error {
	if chk, ok := c.raw.(driver.NamedValueChecker); ok {
		return chk.CheckNamedValue(nv)
	}
	return driver.ErrSkip
}

type trackerTx struct {
	raw  driver.Tx
	conn *trackerConn
}

func (t *trackerTx) Commit() error {
	entries := t.conn.txEntries
	t.conn.inTx = false
	t.conn.txEntries = nil

	if err := t.raw.Commit(); err != nil {
		return err
	}
	if t.conn.hook != nil && len(entries) > 0 {
		t.conn.hook.recordEntries(entries)
	}
	return nil
}

func (t *trackerTx) Rollback() error {
	t.conn.inTx = false
	t.conn.txEntries = nil
	return t.raw.Rollback()
}

type trackerStmt struct {
	raw   driver.Stmt
	conn  *trackerConn
	query string
}

func (s *trackerStmt) Close() error {
	return s.raw.Close()
}

func (s *trackerStmt) NumInput() int {
	return s.raw.NumInput()
}

func (s *trackerStmt) Exec(args []driver.Value) (driver.Result, error) {
	return s.ExecContext(context.Background(), driverValuesToNamedValues(args))
}

func (s *trackerStmt) ExecContext(ctx context.Context, args []driver.NamedValue) (driver.Result, error) {
	se, ok := s.raw.(driver.StmtExecContext)
	if !ok {
		return nil, errors.New("stmt does not implement driver.StmtExecContext")
	}
	res, err := se.ExecContext(ctx, args)
	if err == nil {
		s.conn.recordExec(ctx, s.query, namedValuesToAny(args))
	}
	return res, err
}

func (s *trackerStmt) Query(args []driver.Value) (driver.Rows, error) {
	return s.QueryContext(context.Background(), driverValuesToNamedValues(args))
}

func (s *trackerStmt) QueryContext(ctx context.Context, args []driver.NamedValue) (driver.Rows, error) {
	sq, ok := s.raw.(driver.StmtQueryContext)
	if !ok {
		return nil, errors.New("stmt does not implement driver.StmtQueryContext")
	}
	return sq.QueryContext(ctx, args)
}

func (s *trackerStmt) CheckNamedValue(nv *driver.NamedValue) error {
	if chk, ok := s.raw.(driver.NamedValueChecker); ok {
		return chk.CheckNamedValue(nv)
	}
	return s.conn.CheckNamedValue(nv)
}

func namedValuesToAny(args []driver.NamedValue) []any {
	out := make([]any, len(args))
	for i, nv := range args {
		out[i] = nv.Value
	}
	return out
}

func driverValuesToNamedValues(args []driver.Value) []driver.NamedValue {
	out := make([]driver.NamedValue, len(args))
	for i, v := range args {
		out[i] = driver.NamedValue{
			Ordinal: i + 1,
			Value:   v,
		}
	}
	return out
}
