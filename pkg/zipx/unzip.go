package zipx

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ErrTooLarge is returned when the archive, compressed or expanded, exceeds maxSize.
var ErrTooLarge = errors.New("zip: archive exceeds maxSize")

// DefaultClient is used by UnzipFromURL. Override it to change timeouts, proxies, auth.
var DefaultClient = &http.Client{Timeout: 5 * time.Minute}

// UnzipFromLocal extracts path into destDir. maxSize bounds both the size of the
// archive on disk and the total bytes written out; 0 means unlimited.
//
// Canceling ctx stops extraction at the next entry or copy chunk; the returned
// error wraps ctx.Err().
func UnzipFromLocal(ctx context.Context, path, destDir string, maxSize int64) error {
	if maxSize < 0 {
		return fmt.Errorf("zip: maxSize must be non-negative, got %d", maxSize)
	}

	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	st, err := f.Stat()
	if err != nil {
		return err
	}
	if st.Size() > maxSize && maxSize > 0 {
		return fmt.Errorf("%w: file is %d bytes", ErrTooLarge, st.Size())
	}

	// os.File is an io.ReaderAt, so no spooling is needed here.
	return extract(ctx, f, st.Size(), destDir, maxSize)
}

// UnzipFromURL downloads url and extracts it into destDir. The response body is
// spooled to a temp file (ZIP needs random access) and capped at maxSize, where
// 0 means unlimited.
//
// Canceling ctx aborts the download and, if extraction has started, stops it at
// the next entry; the returned error wraps ctx.Err().
func UnzipFromURL(ctx context.Context, rawURL, destDir string, maxSize int64, client *http.Client) error {
	if maxSize < 0 {
		return fmt.Errorf("zip: maxSize must be non-negative, got %d", maxSize)
	}

	u, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("zip: bad url: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("zip: unsupported scheme %q", u.Scheme)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/zip, application/octet-stream;q=0.9, */*;q=0.1")

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("zip: GET %s: %s", rawURL, resp.Status)
	}
	// Fast rejection when the server declares a length we would refuse anyway.
	if maxSize > 0 && resp.ContentLength > maxSize {
		return fmt.Errorf("%w: content-length %d", ErrTooLarge, resp.ContentLength)
	}

	tmp, err := os.CreateTemp("", "zip-download-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()

	var body io.Reader = ctxReader{ctx, resp.Body}
	if maxSize > 0 {
		// Read one byte past the limit so an oversized body is detectable.
		body = io.LimitReader(body, maxSize+1)
	}
	n, err := io.Copy(tmp, body)
	if err != nil {
		return fmt.Errorf("zip: download: %w", err)
	}
	if maxSize > 0 && n > maxSize {
		return fmt.Errorf("%w: body is larger than %d bytes", ErrTooLarge, maxSize)
	}

	return extract(ctx, tmp, n, destDir, maxSize)
}

// ctxReader fails reads once ctx is canceled, so long-running copies observe
// cancellation promptly instead of only at the next natural boundary.
type ctxReader struct {
	ctx context.Context
	r   io.Reader
}

func (c ctxReader) Read(p []byte) (int, error) {
	if err := c.ctx.Err(); err != nil {
		return 0, err
	}
	return c.r.Read(p)
}

// extract unzips an io.ReaderAt of the given size into destDir, writing at most
// maxOut bytes in total (0 = unlimited). It returns ctx.Err() (wrapped) once ctx
// is canceled.
func extract(ctx context.Context, r io.ReaderAt, size int64, destDir string, maxOut int64) error {
	zr, err := zip.NewReader(r, size)
	if err != nil {
		return fmt.Errorf("zip: %w", err)
	}

	destAbs, err := filepath.Abs(destDir)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(destAbs, 0o755); err != nil {
		return err
	}

	var used int64
	for _, f := range zr.File {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("zip: extract: %w", err)
		}

		target := filepath.Join(destAbs, filepath.FromSlash(f.Name))

		// Zip-Slip: reject entries that escape destDir.
		if !within(destAbs, target) {
			return fmt.Errorf("zip: illegal file path %q", f.Name)
		}

		mode := f.Mode()
		switch {
		case mode.IsDir():
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
			continue
		case mode&os.ModeSymlink != 0:
			// Symlinks can point anywhere on disk; do not materialize them.
			continue
		case !mode.IsRegular():
			continue // sockets, devices, ... have no meaning here
		}

		// Reject early on the declared size, then enforce again while copying,
		// because the header can lie.
		declared := int64(f.UncompressedSize64)
		budget := int64(0) // 0 = unlimited
		if maxOut > 0 {
			budget = maxOut - used
			if declared > budget {
				return fmt.Errorf("%w: entry %q declares %d bytes", ErrTooLarge, f.Name, declared)
			}
		}

		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := writeEntry(ctx, f, target, budget); err != nil {
			return err
		}
		used += declared
	}
	return nil
}

// writeEntry copies one file out of the archive, never writing more than budget
// bytes (budget 0 = unlimited), and stops early if ctx is canceled.
func writeEntry(ctx context.Context, f *zip.File, target string, budget int64) error {
	rc, err := f.Open()
	if err != nil {
		return fmt.Errorf("zip: open %q: %w", f.Name, err)
	}
	defer rc.Close()

	perm := f.Mode().Perm()
	if perm == 0 {
		perm = 0o644
	}

	out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, perm)
	if err != nil {
		return err
	}
	defer out.Close()

	var body io.Reader = ctxReader{ctx, rc}
	if budget > 0 {
		// budget+1 lets us notice a body that overshot its declared size.
		body = io.LimitReader(body, budget+1)
	}
	n, err := io.Copy(out, body)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return fmt.Errorf("zip: extract %q: %w", f.Name, ctxErr)
		}
		return fmt.Errorf("zip: extract %q: %w", f.Name, err)
	}
	if budget > 0 && n > budget {
		return fmt.Errorf("%w: entry %q expands past the limit", ErrTooLarge, f.Name)
	}
	return out.Sync()
}

// within reports whether target is destDir itself or lives underneath it.
func within(destDir, target string) bool {
	rel, err := filepath.Rel(destDir, target)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator))
}
