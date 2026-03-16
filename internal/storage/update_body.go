package storage

import (
	"time"
)

// UpdateSnippetBody updates only the snippet body and updated_at timestamp.
func (db *DB) UpdateSnippetBody(id int64, newBody string) error {
	_, err := db.conn.Exec(`
        UPDATE snippets
        SET body = ?, updated_at = ?
        WHERE id = ?
    `,
		newBody,
		time.Now().Format(time.RFC3339),
		id,
	)
	return err
}
