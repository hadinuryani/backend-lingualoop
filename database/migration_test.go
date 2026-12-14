package database

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScanMigrationFiles_PairsAndLegacy(t *testing.T) {
	dir := t.TempDir()

	write := func(name, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatalf("failed writing %s: %v", name, err)
		}
	}

	write("001_create_users.sql", "CREATE TABLE users (id INT);")
	write("002_add_index.up.sql", "CREATE INDEX idx_u ON users(id);")
	write("002_add_index.down.sql", "DROP INDEX idx_u ON users;")

	migs, err := scanMigrationFiles(dir)
	if err != nil {
		t.Fatalf("scanMigrationFiles failed: %v", err)
	}
	if len(migs) != 2 {
		t.Fatalf("expected 2 migrations, got %d", len(migs))
	}
	if migs[0].Version != 1 || migs[0].DownFilePath != "" {
		t.Errorf("unexpected migs[0]: %+v", migs[0])
	}
	if migs[1].Version != 2 || migs[1].Name != "add_index" || migs[1].DownFilePath == "" {
		t.Errorf("unexpected migs[1]: %+v", migs[1])
	}
}

func TestScanMigrationFiles_ActualRepoMigrations(t *testing.T) {
	migs, err := scanMigrationFiles(filepath.Join("migrations"))
	if err != nil {
		t.Fatalf("failed scanning repo migrations: %v", err)
	}
	if len(migs) == 0 {
		t.Fatal("expected repo migrations, got 0")
	}
	last := migs[len(migs)-1]
	if last.Version == 45 && last.DownFilePath == "" {
		t.Errorf("expected migration 045 to have .down.sql paired, got empty DownFilePath")
	}
}

func TestScanMigrationFiles_RejectsOrphanDownAndDuplicates(t *testing.T) {
	t.Run("orphan down file", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "003_orphan.down.sql"), []byte("DROP TABLE x;"), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := scanMigrationFiles(dir); err == nil {
			t.Fatal("expected error for orphan .down.sql file")
		}
	})

	t.Run("duplicate up version", func(t *testing.T) {
		dir := t.TempDir()
		_ = os.WriteFile(filepath.Join(dir, "001_a.sql"), []byte("SELECT 1;"), 0o600)
		_ = os.WriteFile(filepath.Join(dir, "001_b.up.sql"), []byte("SELECT 2;"), 0o600)
		if _, err := scanMigrationFiles(dir); err == nil {
			t.Fatal("expected error for duplicate up version")
		}
	})
}
