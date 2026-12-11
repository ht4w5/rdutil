package zipx

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// listZip returns the entry names in a zip archive.
func listZip(t *testing.T, data []byte) []string {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, f := range zr.File {
		names = append(names, f.Name)
	}
	return names
}

func hasName(names []string, want string) bool {
	for _, n := range names {
		if n == want {
			return true
		}
	}
	return false
}

func matchAll(fs.DirEntry) bool { return true }

func TestZipToLocal(t *testing.T) {
	src := t.TempDir()
	writeFile(t, src, "top.txt", []byte("top"))
	writeFile(t, src, "notes.md", []byte("notes"))
	if err := os.Mkdir(filepath.Join(src, "dir"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, src, filepath.Join("dir", "a.txt"), []byte("hello"))

	dest := filepath.Join(t.TempDir(), "out.zip")
	if err := ZipToLocal(context.Background(), src, matchAll, dest, 1<<20); err != nil {
		t.Fatalf("ZipToLocal: %v", err)
	}

	data, err := os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	names := listZip(t, data)
	for _, want := range []string{"top.txt", "notes.md"} {
		if !hasName(names, want) {
			t.Errorf("archive missing %q, got %v", want, names)
		}
	}
	// No recursion into subdirectories and no directory entries.
	for _, name := range names {
		if name == "dir/" || strings.HasPrefix(name, "dir/") {
			t.Errorf("archive contains %q, want top-level regular files only", name)
		}
	}

	// Round-trips through UnzipFromLocal.
	extractDir := t.TempDir()
	if err := UnzipFromLocal(context.Background(), dest, extractDir, 1<<20); err != nil {
		t.Fatalf("UnzipFromLocal: %v", err)
	}
	if got := read(t, filepath.Join(extractDir, "top.txt")); got != "top" {
		t.Errorf("top.txt = %q, want %q", got, "top")
	}
	if _, statErr := os.Stat(filepath.Join(extractDir, "dir")); !errors.Is(statErr, os.ErrNotExist) {
		t.Errorf("subdirectory was archived")
	}
}

func TestZipToLocalMatchFilter(t *testing.T) {
	src := t.TempDir()
	writeFile(t, src, "a.txt", []byte("hello"))
	writeFile(t, src, "b.md", []byte("world"))

	dest := filepath.Join(t.TempDir(), "out.zip")
	match := func(d fs.DirEntry) bool { return strings.HasSuffix(d.Name(), ".txt") }
	if err := ZipToLocal(context.Background(), src, match, dest, 1<<20); err != nil {
		t.Fatalf("ZipToLocal: %v", err)
	}

	data, err := os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	names := listZip(t, data)
	if !hasName(names, "a.txt") {
		t.Errorf("archive missing a.txt, got %v", names)
	}
	if hasName(names, "b.md") {
		t.Errorf("archive contains unmatched b.md, got %v", names)
	}
}

func TestZipToLocalNilMatch(t *testing.T) {
	src := t.TempDir()
	writeFile(t, src, "a.txt", []byte("hello"))

	dest := filepath.Join(t.TempDir(), "out.zip")
	if err := ZipToLocal(context.Background(), src, nil, dest, 1<<20); err != nil {
		t.Fatalf("ZipToLocal with nil match: %v", err)
	}
}

func TestZipToLocalSingleFile(t *testing.T) {
	src := t.TempDir()
	file := writeFile(t, src, "one.txt", []byte("solo"))

	dest := filepath.Join(t.TempDir(), "out.zip")
	if err := ZipToLocal(context.Background(), file, matchAll, dest, 1<<20); err != nil {
		t.Fatalf("ZipToLocal: %v", err)
	}

	data, err := os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	if len(zr.File) != 1 {
		t.Fatalf("archive has %d entries, want 1", len(zr.File))
	}
	if zr.File[0].Name != "one.txt" {
		t.Errorf("entry name = %q, want %q", zr.File[0].Name, "one.txt")
	}
	rc, err := zr.File[0].Open()
	if err != nil {
		t.Fatal(err)
	}
	defer rc.Close()
	got, err := io.ReadAll(rc)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "solo" {
		t.Errorf("entry = %q, want %q", got, "solo")
	}
}

func TestZipToLocalUnlimitedMaxSize(t *testing.T) {
	src := t.TempDir()
	writeFile(t, src, "a.txt", []byte("hello"))

	dest := filepath.Join(t.TempDir(), "out.zip")
	if err := ZipToLocal(context.Background(), src, matchAll, dest, 0); err != nil {
		t.Fatalf("ZipToLocal with maxSize 0: %v", err)
	}
}

func TestZipToLocalRejectsOversizedSource(t *testing.T) {
	src := t.TempDir()
	writeFile(t, src, "a.txt", []byte("hello world, this is far too big"))

	dest := filepath.Join(t.TempDir(), "out.zip")
	err := ZipToLocal(context.Background(), src, matchAll, dest, 8)
	if !errors.Is(err, ErrTooLarge) {
		t.Fatalf("err = %v, want ErrTooLarge", err)
	}
	if _, statErr := os.Stat(dest); !errors.Is(statErr, os.ErrNotExist) {
		t.Errorf("partial archive was left at %s", dest)
	}
}

func TestZipToLocalCanceledBeforeStart(t *testing.T) {
	src := t.TempDir()
	writeFile(t, src, "a.txt", []byte("hello"))

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	dest := filepath.Join(t.TempDir(), "out.zip")
	err := ZipToLocal(ctx, src, matchAll, dest, 1<<20)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	if _, statErr := os.Stat(dest); !errors.Is(statErr, os.ErrNotExist) {
		t.Errorf("partial archive was left at %s", dest)
	}
}

func TestZipToLocalRejectsNegativeMaxSize(t *testing.T) {
	src := t.TempDir()
	dest := filepath.Join(t.TempDir(), "out.zip")
	if err := ZipToLocal(context.Background(), src, matchAll, dest, -1); err == nil {
		t.Fatal("ZipToLocal with negative maxSize: want error, got nil")
	}
}

func TestZipToLocalRejectsMissingSource(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "out.zip")
	if err := ZipToLocal(context.Background(), filepath.Join(t.TempDir(), "nope"), matchAll, dest, 1<<20); err == nil {
		t.Fatal("ZipToLocal with missing source: want error, got nil")
	}
}

func TestZipToLocalSkipsSymlinks(t *testing.T) {
	src := t.TempDir()
	writeFile(t, src, "real.txt", []byte("real"))
	if err := os.Symlink("real.txt", filepath.Join(src, "link.txt")); err != nil {
		t.Skipf("symlinks unsupported: %v", err)
	}

	dest := filepath.Join(t.TempDir(), "out.zip")
	if err := ZipToLocal(context.Background(), src, matchAll, dest, 1<<20); err != nil {
		t.Fatalf("ZipToLocal: %v", err)
	}

	data, err := os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	names := listZip(t, data)
	if !hasName(names, "real.txt") {
		t.Errorf("archive missing real.txt, got %v", names)
	}
	if hasName(names, "link.txt") {
		t.Errorf("archive contains symlink link.txt, got %v", names)
	}
}

func TestZipToLocalExcludesDestArchive(t *testing.T) {
	src := t.TempDir()
	writeFile(t, src, "a.txt", []byte("hello"))

	// The destination lives inside the tree being archived.
	dest := filepath.Join(src, "out.zip")
	if err := ZipToLocal(context.Background(), src, matchAll, dest, 1<<20); err != nil {
		t.Fatalf("ZipToLocal: %v", err)
	}

	data, err := os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	if names := listZip(t, data); hasName(names, "out.zip") {
		t.Errorf("archive contains itself, got %v", names)
	}
}
