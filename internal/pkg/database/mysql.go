package database

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"sync"
	"time"

	mysqlDriver "github.com/go-sql-driver/mysql"

	"erm-dokter/internal/pkg/logger"
)

const (
	DriverNameWithTracker = "mysql-tracker"
	mysqlKeepAliveNet     = "tcp-keepalive"
)

var (
	trackerHook  *TrackerHook
	registerOnce sync.Once
)

func dialTCPWithKeepAlive(ctx context.Context, addr string) (net.Conn, error) {
	dialer := &net.Dialer{
		Timeout: 5 * time.Second,
		KeepAliveConfig: net.KeepAliveConfig{
			Enable:   true,
			Idle:     15 * time.Second,
			Interval: 5 * time.Second,
			Count:    3,
		},
	}
	return dialer.DialContext(ctx, "tcp", addr)
}

func initDriver(log *logger.Logger) {
	registerOnce.Do(func() {
		mysqlDriver.RegisterDialContext(mysqlKeepAliveNet, dialTCPWithKeepAlive)
		trackerHook = NewTrackerHook(log)
		sql.Register(DriverNameWithTracker, wrapDriverWithTracker(&mysqlDriver.MySQLDriver{}, trackerHook))
	})
	if log != nil && trackerHook != nil {
		trackerHook.SetLogger(log)
	}
}

func GetTrackerHook() *TrackerHook {
	return trackerHook
}

func ShutdownTracker(ctx context.Context) error {
	if trackerHook == nil {
		return nil
	}
	return trackerHook.Shutdown(ctx)
}

func buildDSN(host, port, user, password, dbname string) string {
	cfg := mysqlDriver.NewConfig()
	cfg.User = user
	cfg.Passwd = password
	cfg.Net = mysqlKeepAliveNet
	cfg.Addr = net.JoinHostPort(host, port)
	cfg.DBName = dbname
	cfg.Timeout = 5 * time.Second
	cfg.ReadTimeout = 30 * time.Second
	cfg.WriteTimeout = 30 * time.Second
	cfg.ClientFoundRows = true
	cfg.InterpolateParams = true
	cfg.ParseTime = false
	cfg.Loc = time.Local
	return cfg.FormatDSN()
}

func InitMySQL(host, port, user, password, dbname string, loggers ...*logger.Logger) (*sql.DB, error) {
	var log *logger.Logger
	if len(loggers) > 0 {
		log = loggers[0]
	}

	initDriver(log)

	dsn := buildDSN(host, port, user, password, dbname)

	db, err := sql.Open(DriverNameWithTracker, dsn)
	if err != nil {
		return nil, fmt.Errorf("gagal membuka koneksi database: %w", err)
	}

	db.SetMaxOpenConns(40)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetConnMaxIdleTime(45 * time.Second)
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("gagal ping ke database MySQL: %w", err)
	}

	if trackerHook != nil {
		trackerHook.SetDB(db)
	}

	return db, nil
}

func CheckRowsAffected(res sql.Result) error {
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}
	return nil
}
