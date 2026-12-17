package database

import (
	"io/fs"
	"testing"

	"github.com/wahyudi-komite/idx-swing/backend/migrations"
)

func TestSplitSQLStatements(t *testing.T) {
	input := `
-- Comment line with ; semicolon
CREATE TABLE foo (id INT, note VARCHAR(32) DEFAULT 'a;b');
ALTER TABLE foo ADD COLUMN bar INT;
`
	stmts := splitSQLStatements(input)
	if len(stmts) != 2 {
		t.Fatalf("expected 2 statements, got %d: %#v", len(stmts), stmts)
	}
	if stmts[0] != "CREATE TABLE foo (id INT, note VARCHAR(32) DEFAULT 'a;b')" {
		t.Fatalf("unexpected stmt[0]: %s", stmts[0])
	}
	if stmts[1] != "ALTER TABLE foo ADD COLUMN bar INT" {
		t.Fatalf("unexpected stmt[1]: %s", stmts[1])
	}
}

func TestEmbeddedMigrationsAreParseable(t *testing.T) {
	entries, err := fs.ReadDir(migrations.FS, ".")
	if err != nil {
		t.Fatalf("ReadDir embedded migrations: %v", err)
	}
	var sqlFiles int
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		raw, err := fs.ReadFile(migrations.FS, e.Name())
		if err != nil {
			t.Fatalf("ReadFile %s: %v", e.Name(), err)
		}
		stmts := splitSQLStatements(string(raw))
		if len(stmts) == 0 {
			t.Fatalf("migration %s produced 0 statements", e.Name())
		}
		sqlFiles++
	}
	if sqlFiles < 2 {
		t.Fatalf("expected at least 2 embedded SQL migrations, got %d", sqlFiles)
	}
}
