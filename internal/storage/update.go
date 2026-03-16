package storage

import (
	"encoding/json"
	"time"

	"github.com/rexdavinci/snip/internal/model"
)

// UpdateSnippet updates title, tags, language, and updated_at.
// Body editing will be added later.
func (db *DB) UpdateSnippet(s *model.Snippet) error {
	tagsJSON, _ := json.Marshal(s.Tags)

	_, err := db.conn.Exec(`
        UPDATE snippets
        SET title = ?, tags = ?, language = ?, updated_at = ?
        WHERE id = ?
    `,
		s.Title,
		string(tagsJSON),
		s.Language,
		time.Now().Format(time.RFC3339),
		s.ID,
	)

	return err
}
