package app

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/ht4w5/rdutil/pkg/zipx"
	"github.com/spf13/pflag"
)

func Unpack(ctx context.Context) error {
	var dir string
	var file string
	var url string
	var maxSize int64

	pflag.StringVarP(&dir, "dir", "d", ".", "directory to unpack rdzip file into")
	pflag.StringVarP(&file, "file", "f", "", "path to rdzip file to unpack")
	pflag.StringVarP(&url, "url", "u", "", "url of rdzip file to unpack")
	pflag.Int64VarP(&maxSize, "max-size", "m", 104857600, "max size limit of the rdzip file; 0 = unlimited")
	pflag.Parse()

	if file != "" && url != "" {
		return errors.New("file and url both specified")
	}

	// Check if dir is empty.
	if err := initLevelDirectory(dir); err != nil {
		return fmt.Errorf("init level directory: %w", err)
	}

	if file != "" {
		return zipx.UnzipFromLocal(ctx, file, dir, maxSize)
	}
	if url != "" {
		return zipx.UnzipFromURL(ctx, url, dir, maxSize, zipx.DefaultClient)
	}
	return errors.New("neither file nor url specified")
}

// initLevelDirectory prepares dir to receive level content: it must be absent
// or empty, and ends up mode 0o750. The execute bit is not optional: a
// directory without it rejects every entry creation inside it.
func initLevelDirectory(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if !os.IsNotExist(err) {
			return fmt.Errorf("readdir: %w", err)
		}

		if err := os.MkdirAll(dir, 0o750); err != nil {
			return fmt.Errorf("mkdir: %w", err)
		}
	} else {
		if len(entries) != 0 {
			return fmt.Errorf("dir not empty")
		}
		// Repair a dir left behind by an older build (e.g. 0o640, no +x).
		if err := os.Chmod(dir, 0o750); err != nil {
			return fmt.Errorf("chmod: %w", err)
		}
	}
	return nil
}
