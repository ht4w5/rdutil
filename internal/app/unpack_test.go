package app

import (
	"os"
	"path/filepath"
	"testing"
)

// The level directory is created by initLevelDirectory and then written into by
// zipx. Directories without the execute bit reject entry creation, so the
// initialized dir must be usable, not just listable.
func TestInitLevelDirectoryCreatesUsableDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "level")
	if err := initLevelDirectory(dir); err != nil {
		t.Fatalf("initLevelDirectory: %v", err)
	}

	if err := os.WriteFile(filepath.Join(dir, "くるりんご,GUMI - とある一家の御茶会議.ogg"), []byte("x"), 0o644); err != nil {
		t.Fatalf("cannot create file inside initialized dir: %v", err)
	}
}

// A dir left behind by an older build may lack +x entirely; initializing it
// must repair it rather than leave it unusable.
func TestInitLevelDirectoryRepairsExistingDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "level")
	if err := os.Mkdir(dir, 0o640); err != nil {
		t.Fatal(err)
	}

	if err := initLevelDirectory(dir); err != nil {
		t.Fatalf("initLevelDirectory: %v", err)
	}

	if err := os.WriteFile(filepath.Join(dir, "x.txt"), []byte("x"), 0o644); err != nil {
		t.Fatalf("cannot create file inside initialized dir: %v", err)
	}
}

func TestInitLevelDirectoryRejectsNonEmptyDir(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "existing.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := initLevelDirectory(dir); err == nil {
		t.Fatal("want error for non-empty dir, got nil")
	}
}
