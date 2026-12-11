package osx

import (
	"bytes"
	"errors"
	"io"
	"os"
)

var ErrTooLarge = errors.New("file too large")

func ReadFileLimited(path string, maxSize int64) ([]byte, error) {
	if maxSize < 0 {
		return nil, errors.New("maxSize must be >= 0")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	// Hint only: pre-allocate to the file's real size when we know it.
	var hint int64
	if st, err := f.Stat(); err == nil && st.Mode().IsRegular() {
		hint = st.Size()
	}
	if hint > maxSize {
		hint = maxSize
	}

	buf := bytes.NewBuffer(make([]byte, 0, hint))
	// Read at most maxSize+1 bytes so we can detect "too large" without
	// ever materializing maxSize+1 bytes in the common OK case.
	n, err := io.Copy(buf, io.LimitReader(f, maxSize+1))
	if err != nil {
		return nil, err
	}
	if n > maxSize {
		return nil, ErrTooLarge
	}
	return buf.Bytes(), nil
}
