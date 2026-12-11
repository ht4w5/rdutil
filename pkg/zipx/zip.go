package zipx

import (
	"archive/zip"
	"context"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// ZipToLocal archives the entries of srcPath selected by match into the zip
// file at destZip. match is called with each top-level DirEntry; only matching
// regular files are archived. There is no recursion into subdirectories and no
// directory entries: every entry in the archive is a plain file named after its
// base name. A nil match accepts every entry. maxSize bounds both the total
// bytes read from srcPath and the size of the archive written to destZip; 0
// means unlimited.
//
// Canceling ctx stops at the next entry or copy chunk; the returned error
// wraps ctx.Err(). On failure the partial archive is removed.
func ZipToLocal(ctx context.Context, srcPath string, match func(fs.DirEntry) bool, destZip string, maxSize int64) (err error) {
	if maxSize < 0 {
		return fmt.Errorf("zip: maxSize must be non-negative, got %d", maxSize)
	}

	root, err := filepath.Abs(srcPath)
	if err != nil {
		return err
	}
	info, err := os.Lstat(root)
	if err != nil {
		return err
	}
	destAbs, err := filepath.Abs(destZip)
	if err != nil {
		return err
	}

	// A file root is treated as a single-entry listing; a directory root is
	// listed without recursion.
	type item struct {
		path string
		d    fs.DirEntry
	}
	var items []item
	if info.IsDir() {
		entries, err := os.ReadDir(root)
		if err != nil {
			return err
		}
		for _, d := range entries {
			items = append(items, item{filepath.Join(root, d.Name()), d})
		}
	} else {
		items = []item{{root, fs.FileInfoToDirEntry(info)}}
	}

	out, err := os.Create(destZip)
	if err != nil {
		return err
	}
	defer func() {
		out.Close()
		if err != nil {
			os.Remove(destZip)
		}
	}()

	// The counting writer rejects an archive that overshoots maxSize, including
	// the central directory written by zw.Close.
	cw := &countWriter{w: out, limit: maxSize}
	zw := zip.NewWriter(cw)

	var used int64
	for _, it := range items {
		d := it.d
		if cerr := ctx.Err(); cerr != nil {
			return fmt.Errorf("zip: archive: %w", cerr)
		}
		if it.path == destAbs {
			continue // never archive the archive being written
		}
		if match != nil && !match(d) {
			continue
		}
		if d.IsDir() {
			continue // no directory entries, no recursion
		}

		info, err := d.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			continue // symlinks, sockets, ... are not archived
		}
		name := d.Name()

		// Reject early on the declared size, then enforce again while copying,
		// because the file can grow while it is being read.
		budget := int64(0) // 0 = unlimited
		if maxSize > 0 {
			budget = maxSize - used
			if info.Size() > budget {
				return fmt.Errorf("%w: entry %q declares %d bytes", ErrTooLarge, name, info.Size())
			}
		}

		hdr, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}
		hdr.Name = name
		hdr.Method = zip.Deflate

		w, err := zw.CreateHeader(hdr)
		if err != nil {
			return err
		}

		f, err := os.Open(it.path)
		if err != nil {
			return err
		}

		var body io.Reader = ctxReader{ctx, f}
		if budget > 0 {
			// budget+1 lets us notice a file that grew past its declared size.
			body = io.LimitReader(body, budget+1)
		}
		n, err := io.Copy(w, body)
		f.Close()
		if err != nil {
			if cerr := ctx.Err(); cerr != nil {
				return fmt.Errorf("zip: archive %q: %w", name, cerr)
			}
			return fmt.Errorf("zip: archive %q: %w", name, err)
		}
		if budget > 0 && n > budget {
			return fmt.Errorf("%w: entry %q grew past the limit", ErrTooLarge, name)
		}
		used += n
	}
	if cerr := ctx.Err(); cerr != nil {
		return fmt.Errorf("zip: archive: %w", cerr)
	}
	if err := zw.Close(); err != nil {
		return err
	}
	return out.Sync()
}

// countWriter fails writes once limit bytes have been written (limit 0 =
// unlimited), so an oversized archive is rejected instead of filling the disk.
type countWriter struct {
	w     io.Writer
	limit int64
	n     int64
}

func (c *countWriter) Write(p []byte) (int, error) {
	if c.limit > 0 && c.n+int64(len(p)) > c.limit {
		return 0, fmt.Errorf("%w: archive is larger than %d bytes", ErrTooLarge, c.limit)
	}
	n, err := c.w.Write(p)
	c.n += int64(n)
	return n, err
}
