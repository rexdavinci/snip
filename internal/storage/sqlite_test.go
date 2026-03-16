package storage

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/rexdavinci/snip/internal/model"
)

func TestInsertGetListSnippet(t *testing.T) {
	// create a temp dir for DB
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test_snip.db")

	// open DB directly using helper (we'll create a small helper for tests)
	conn, err := openWithPath(dbPath)
	if err != nil {
		t.Fatalf("openWithPath error: %v", err)
	}
	db := &DB{conn: conn}
	if err := db.migrate(); err != nil {
		t.Fatalf("migrate error: %v", err)
	}

	// create snippet
	now := time.Now()
	s := &model.Snippet{
		Title:     "test",
		Tags:      []string{"t1", "t2"},
		Language:  "bash",
		Body:      "echo test",
		Encrypted: false,
		CreatedAt: now,
		UpdatedAt: now,
	}

	id, err := db.InsertSnippet(s)
	if err != nil {
		t.Fatalf("InsertSnippet error: %v", err)
	}
	if id == 0 {
		t.Fatalf("expected non-zero id")
	}

	// get snippet
	got, err := db.GetSnippet(id)
	if err != nil {
		t.Fatalf("GetSnippet error: %v", err)
	}
	if got.Title != s.Title || got.Body != s.Body {
		t.Fatalf("mismatch got=%v want=%v", got, s)
	}

	// list snippets
	list, err := db.ListSnippets(10, 0)
	if err != nil {
		t.Fatalf("ListSnippets error: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 snippet, got %d", len(list))
	}
}
