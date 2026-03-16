package storage

import (
	"database/sql"

	_ "github.com/mattn/go-sqlite3"
)

// openWithPath opens a sqlite DB at the provided path (used by tests).
func openWithPath(path string) (*sql.DB, error) {
	conn, err := sql.Open("sqlite3", path+"?_foreign_keys=on")
	if err != nil {
		return nil, err
	}
	return conn, nil
}
