package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/rexdavinci/snip/internal/model"
)

// -----------------------------
// Time helpers
// -----------------------------

// parseTime converts a stored string into time.Time.
// If parsing fails, it returns zero time.
func parseTime(s string) time.Time {
	if s == "" {
		return time.Time{}
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return time.Time{}
	}
	return t
}

// formatTime converts time.Time into RFC3339 string.
// If zero time, return empty string.
func formatTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format(time.RFC3339)
}

// -----------------------------
// Search
// -----------------------------

// SearchSnippets performs a simple SQL LIKE search across title, tags, language, and body.
func (db *DB) SearchSnippets(q string, limit, offset int) ([]model.Snippet, error) {
	like := "%" + q + "%"

	rows, err := db.conn.Query(`
        SELECT id, title, tags, language, body, encrypted, created_at, updated_at
        FROM snippets
        WHERE title LIKE ? OR tags LIKE ? OR language LIKE ? OR body LIKE ?
        ORDER BY updated_at DESC
        LIMIT ? OFFSET ?
    `, like, like, like, like, limit, offset)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.Snippet

	for rows.Next() {
		var s model.Snippet
		var tagsStr string
		var encrypted int
		var createdStr, updatedStr string

		err := rows.Scan(
			&s.ID,
			&s.Title,
			&tagsStr,
			&s.Language,
			&s.Body,
			&encrypted,
			&createdStr,
			&updatedStr,
		)
		if err != nil {
			return nil, err
		}

		json.Unmarshal([]byte(tagsStr), &s.Tags)
		s.Encrypted = encrypted == 1
		s.CreatedAt = parseTime(createdStr)
		s.UpdatedAt = parseTime(updatedStr)

		out = append(out, s)
	}

	return out, nil
}

// -----------------------------
// Export
// -----------------------------

// ExportSnippets writes all snippets to a JSON file.
func (db *DB) ExportSnippets(path string) error {
	rows, err := db.conn.Query(`
        SELECT id, title, tags, language, body, encrypted, created_at, updated_at
        FROM snippets
        ORDER BY id ASC
    `)
	if err != nil {
		return err
	}
	defer rows.Close()

	var out []model.Snippet

	for rows.Next() {
		var s model.Snippet
		var tagsStr string
		var encrypted int
		var createdStr, updatedStr string

		err := rows.Scan(
			&s.ID,
			&s.Title,
			&tagsStr,
			&s.Language,
			&s.Body,
			&encrypted,
			&createdStr,
			&updatedStr,
		)
		if err != nil {
			return err
		}

		json.Unmarshal([]byte(tagsStr), &s.Tags)
		s.Encrypted = encrypted == 1
		s.CreatedAt = parseTime(createdStr)
		s.UpdatedAt = parseTime(updatedStr)

		out = append(out, s)
	}

	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}

// -----------------------------
// Import
// -----------------------------

// ImportSnippets reads snippets from a JSON file and inserts them.
// Returns number imported.
func (db *DB) ImportSnippets(path string) (int, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()

	var items []model.Snippet
	if err := json.NewDecoder(f).Decode(&items); err != nil {
		return 0, err
	}

	tx, err := db.conn.Begin()
	if err != nil {
		return 0, err
	}

	stmt, err := tx.Prepare(`
        INSERT INTO snippets (title, tags, language, body, encrypted, created_at, updated_at)
        VALUES (?, ?, ?, ?, ?, ?, ?)
    `)
	if err != nil {
		tx.Rollback()
		return 0, err
	}
	defer stmt.Close()

	count := 0

	for _, s := range items {
		tagsJSON, _ := json.Marshal(s.Tags)

		_, err := stmt.Exec(
			s.Title,
			string(tagsJSON),
			s.Language,
			s.Body,
			boolToInt(s.Encrypted),
			formatTime(s.CreatedAt),
			formatTime(s.UpdatedAt),
		)
		if err != nil {
			tx.Rollback()
			return count, fmt.Errorf("insert error: %w", err)
		}

		count++
	}

	if err := tx.Commit(); err != nil {
		return count, err
	}

	return count, nil
}
