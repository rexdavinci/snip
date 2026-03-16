package storage

import (
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"github.com/rexdavinci/snip/internal/model"
)

const dbFileName = "snip.db"

type DB struct {
	conn *sql.DB
}

func OpenDefault() (*DB, error) {
	dir, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	path := filepath.Join(dir, ".snip", dbFileName)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, err
	}
	conn, err := sql.Open("sqlite3", path+"?_foreign_keys=on")
	if err != nil {
		return nil, err
	}
	db := &DB{conn: conn}
	if err := db.migrate(); err != nil {
		return nil, err
	}
	return db, nil
}

func (db *DB) migrate() error {
	_, err := db.conn.Exec(`
    CREATE TABLE IF NOT EXISTS snippets (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        title TEXT,
        tags TEXT,
        language TEXT,
        body TEXT,
        encrypted INTEGER,
        created_at DATETIME,
        updated_at DATETIME
    );`)
	return err
}

func (db *DB) InsertSnippet(s *model.Snippet) (int64, error) {
	tags, _ := json.Marshal(s.Tags)
	res, err := db.conn.Exec(`INSERT INTO snippets (title,tags,language,body,encrypted,created_at,updated_at) VALUES (?,?,?,?,?,?,?)`,
		s.Title, string(tags), s.Language, s.Body, boolToInt(s.Encrypted), s.CreatedAt, s.UpdatedAt)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (db *DB) ListSnippets(limit, offset int) ([]model.Snippet, error) {
	rows, err := db.conn.Query(`SELECT id,title,tags,language,created_at,updated_at FROM snippets ORDER BY updated_at DESC LIMIT ? OFFSET ?`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Snippet
	for rows.Next() {
		var s model.Snippet
		var tagsStr string
		var created, updated string
		if err := rows.Scan(&s.ID, &s.Title, &tagsStr, &s.Language, &created, &updated); err != nil {
			return nil, err
		}
		json.Unmarshal([]byte(tagsStr), &s.Tags)
		s.CreatedAt, _ = time.Parse(time.RFC3339, created)
		s.UpdatedAt, _ = time.Parse(time.RFC3339, updated)
		out = append(out, s)
	}
	return out, nil
}

func (db *DB) GetSnippet(id int64) (*model.Snippet, error) {
	row := db.conn.QueryRow(`SELECT id,title,tags,language,body,encrypted,created_at,updated_at FROM snippets WHERE id = ?`, id)
	var s model.Snippet
	var tagsStr string
	var encrypted int
	var created, updated string
	if err := row.Scan(&s.ID, &s.Title, &tagsStr, &s.Language, &s.Body, &encrypted, &created, &updated); err != nil {
		return nil, errors.New("not found")
	}
	json.Unmarshal([]byte(tagsStr), &s.Tags)
	s.Encrypted = encrypted == 1
	s.CreatedAt, _ = time.Parse(time.RFC3339, created)
	s.UpdatedAt, _ = time.Parse(time.RFC3339, updated)
	return &s, nil
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
