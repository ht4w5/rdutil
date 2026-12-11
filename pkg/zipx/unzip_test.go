package zipx

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// buildZip returns a zip archive. Entries are name->content; a name ending in
// "/" is created as a directory entry.
func buildZip(t *testing.T, entries map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for name, content := range entries {
		if strings.HasSuffix(name, "/") {
			if _, err := w.Create(name); err != nil {
				t.Fatal(err)
			}
			continue
		}
		f, err := w.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func writeFile(t *testing.T, dir, name string, data []byte) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestUnzipFromLocal(t *testing.T) {
	src := t.TempDir()
	dest := t.TempDir()

	archive := writeFile(t, src, "a.zip", buildZip(t, map[string]string{
		"dir/":      "",
		"dir/a.txt": "hello",
		"dir/b.txt": "world",
		"top.txt":   "top",
	}))

	if err := UnzipFromLocal(context.Background(), archive, dest, 1<<20); err != nil {
		t.Fatalf("UnzipFromLocal: %v", err)
	}

	if got := read(t, filepath.Join(dest, "dir", "a.txt")); got != "hello" {
		t.Errorf("dir/a.txt = %q, want %q", got, "hello")
	}
	if got := read(t, filepath.Join(dest, "top.txt")); got != "top" {
		t.Errorf("top.txt = %q, want %q", got, "top")
	}
}

func TestUnzipFromLocalRejectsOversizedArchive(t *testing.T) {
	src := t.TempDir()
	archive := writeFile(t, src, "a.zip", buildZip(t, map[string]string{"x.txt": "1234567890"}))

	err := UnzipFromLocal(context.Background(), archive, t.TempDir(), 4)
	if !errors.Is(err, ErrTooLarge) {
		t.Fatalf("err = %v, want ErrTooLarge", err)
	}
}

func TestUnzipFromLocalRejectsOversizedExpansion(t *testing.T) {
	src := t.TempDir()
	// Small compressed, large expanded: the classic zip bomb shape.
	archive := writeFile(t, src, "a.zip", buildZip(t, map[string]string{
		"bomb.txt": strings.Repeat("A", 100_000),
	}))

	err := UnzipFromLocal(context.Background(), archive, t.TempDir(), 50_000)
	if !errors.Is(err, ErrTooLarge) {
		t.Fatalf("err = %v, want ErrTooLarge", err)
	}
}

func TestUnzipRejectsZipSlip(t *testing.T) {
	src := t.TempDir()
	dest := t.TempDir()

	archive := writeFile(t, src, "evil.zip", buildZip(t, map[string]string{
		"../escape.txt": "pwned",
	}))

	err := UnzipFromLocal(context.Background(), archive, dest, 1<<20)
	if err == nil {
		t.Fatal("want error for path traversal, got nil")
	}
	if !strings.Contains(err.Error(), "illegal file path") {
		t.Errorf("err = %v, want illegal file path", err)
	}
	if _, statErr := os.Stat(filepath.Join(dest, "..", "escape.txt")); !os.IsNotExist(statErr) {
		t.Error("file escaped the destination directory")
	}
}

func TestUnzipSkipsSymlinks(t *testing.T) {
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	hdr := &zip.FileHeader{Name: "link", Method: zip.Deflate}
	hdr.SetMode(os.ModeSymlink | 0o777)
	f, err := w.CreateHeader(hdr)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Write([]byte("/etc/passwd")); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}

	src := t.TempDir()
	dest := t.TempDir()
	if err := UnzipFromLocal(context.Background(), writeFile(t, src, "s.zip", buf.Bytes()), dest, 1<<20); err != nil {
		t.Fatalf("UnzipFromLocal: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(dest, "link")); !os.IsNotExist(err) {
		t.Error("symlink was materialized")
	}
}

func TestUnzipFromURL(t *testing.T) {
	body := buildZip(t, map[string]string{"from-url.txt": "served"})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/zip")
		w.Write(body)
	}))
	defer srv.Close()

	dest := t.TempDir()
	if err := UnzipFromURL(context.Background(), srv.URL+"/a.zip", dest, 1<<20, DefaultClient); err != nil {
		t.Fatalf("UnzipFromURL: %v", err)
	}
	if got := read(t, filepath.Join(dest, "from-url.txt")); got != "served" {
		t.Errorf("from-url.txt = %q, want %q", got, "served")
	}
}

func TestUnzipFromURLRejectsOversizedBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// No Content-Length: forces the streaming guard to do the work.
		w.Write(buildZip(t, map[string]string{"big.txt": strings.Repeat("A", 5000)}))
	}))
	defer srv.Close()

	err := UnzipFromURL(context.Background(), srv.URL, t.TempDir(), 1024, DefaultClient)
	if !errors.Is(err, ErrTooLarge) {
		t.Fatalf("err = %v, want ErrTooLarge", err)
	}
}

func TestUnzipFromURLRejectsContentLength(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(strings.Repeat("A", 4096)))
	}))
	defer srv.Close()

	err := UnzipFromURL(context.Background(), srv.URL, t.TempDir(), 128, DefaultClient)
	if !errors.Is(err, ErrTooLarge) {
		t.Fatalf("err = %v, want ErrTooLarge", err)
	}
}

func TestUnzipFromURLBadStatus(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()

	if err := UnzipFromURL(context.Background(), srv.URL, t.TempDir(), 1<<20, DefaultClient); err == nil {
		t.Fatal("want error for 404, got nil")
	}
}

func TestUnzipFromURLCanceled(t *testing.T) {
	started := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		// Stream forever until the client goes away.
		for {
			if _, err := w.Write([]byte("x")); err != nil {
				return
			}
			w.(http.Flusher).Flush()
		}
	}))
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		<-started
		cancel()
	}()

	dest := t.TempDir()
	err := UnzipFromURL(ctx, srv.URL, dest, 1<<20, DefaultClient)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
}

func TestUnzipFromURLCanceledBeforeStart(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := UnzipFromURL(ctx, "http://127.0.0.1:1/a.zip", t.TempDir(), 1<<20, DefaultClient)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
}

func TestUnzipRejectsNonZip(t *testing.T) {
	src := t.TempDir()
	archive := writeFile(t, src, "not-a.zip", []byte("this is not a zip file at all"))
	err := UnzipFromLocal(context.Background(), archive, t.TempDir(), 1<<20)
	if err == nil {
		t.Fatal("want error for non-zip input, got nil")
	}
}

func TestUnzipRejectsBadScheme(t *testing.T) {
	err := UnzipFromURL(context.Background(), "ftp://example.com/a.zip", t.TempDir(), 1<<20, DefaultClient)
	if err == nil {
		t.Fatal("want error for ftp scheme, got nil")
	}
}

func TestUnzipFromLocalUnlimitedMaxSize(t *testing.T) {
	src := t.TempDir()
	dest := t.TempDir()
	archive := writeFile(t, src, "a.zip", buildZip(t, map[string]string{
		"big.txt": strings.Repeat("A", 100_000),
	}))

	if err := UnzipFromLocal(context.Background(), archive, dest, 0); err != nil {
		t.Fatalf("UnzipFromLocal with maxSize 0: %v", err)
	}
	if got := read(t, filepath.Join(dest, "big.txt")); got != strings.Repeat("A", 100_000) {
		t.Errorf("big.txt is %d bytes, want 100000", len(got))
	}
}

func TestUnzipFromURLUnlimitedMaxSize(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(buildZip(t, map[string]string{"big.txt": strings.Repeat("A", 100_000)}))
	}))
	defer srv.Close()

	dest := t.TempDir()
	if err := UnzipFromURL(context.Background(), srv.URL, dest, 0, DefaultClient); err != nil {
		t.Fatalf("UnzipFromURL with maxSize 0: %v", err)
	}
	if got := read(t, filepath.Join(dest, "big.txt")); got != strings.Repeat("A", 100_000) {
		t.Errorf("big.txt is %d bytes, want 100000", len(got))
	}
}

func TestUnzipRejectsNegativeMaxSize(t *testing.T) {
	if err := UnzipFromLocal(context.Background(), "unused.zip", t.TempDir(), -1); err == nil {
		t.Error("UnzipFromLocal: want error for negative maxSize, got nil")
	}
	if err := UnzipFromURL(context.Background(), "http://example.com/a.zip", t.TempDir(), -1, DefaultClient); err == nil {
		t.Error("UnzipFromURL: want error for negative maxSize, got nil")
	}
}
