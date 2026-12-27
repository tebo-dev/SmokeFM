package db

import (
	"database/sql"
	_ "embed"
	"fmt"
	"net/url"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schemaSQL string

func OpenPooled(appName string) (*sql.DB, error) {

	dbPath, err := DBPath(appName)
	if err != nil {
		return nil, fmt.Errorf("resolve db path: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		return nil, fmt.Errorf("create db dir: %w", err)
	}

	uriValues := url.Values{}
	uriValues.Add("_pragma", "foreign_keys(ON)")
	uriValues.Add("_pragma", "busy_timeout(5000)")
	uriValues.Add("_pragma", "journal_mode(WAL)")
	uriValues.Add("_pragma", "synchronous(NORMAL)")

	dsn := fmt.Sprintf("file:%s?%s", filepath.ToSlash(dbPath), uriValues.Encode())

	conn, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite %w", err)
	}

	conn.SetMaxOpenConns(3)
	conn.SetMaxIdleConns(3)

	if _, err := conn.Exec(schemaSQL); err != nil {
		conn.Close()
		return nil, fmt.Errorf("apply schema: %w", err)
	}

	if err := conn.Ping(); err != nil {
		conn.Close()
		return nil, fmt.Errorf("ping db: %w", err)
	}

	return conn, nil
}
