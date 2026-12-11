package app

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-git/go-git/v6/plumbing/format/gitignore"
	"github.com/ht4w5/rdutil/pkg/zipx"
	"github.com/spf13/pflag"
)

const (
	ignoreFile = ".rdignore"
)

func Pack(ctx context.Context) error {
	var dir string
	var outFile string
	var noIgnore bool
	var maxSize int64

	pflag.StringVarP(&dir, "dir", "d", ".", "level directory")
	pflag.StringVarP(&outFile, "out-file", "o", "", "name of packed rdzip file")
	pflag.BoolVarP(&noIgnore, "no-ignore", "n", false, "don't respect ignore file")
	pflag.Int64VarP(&maxSize, "max-size", "m", 104857600, "max size limit for source files; 0 = unlimited")
	pflag.Parse()

	if outFile == "" {
		return errors.New("out file not specified")
	}

	patterns := make([]gitignore.Pattern, 0)
	if !noIgnore {
		f, err := os.Open(filepath.Join(dir, ignoreFile))
		if err == nil {
			defer f.Close()

			sc := bufio.NewScanner(f)
			for sc.Scan() {
				line := sc.Text()
				if strings.HasPrefix(line, "#") {
					continue
				}
				patterns = append(patterns, gitignore.ParsePattern(line, nil))
			}

			if err := sc.Err(); err != nil {
				fmt.Fprintf(os.Stderr, "scan %s: %v\n", ignoreFile, err)
			}
		} else {
			fmt.Fprintf(os.Stderr, "failed to open %s: %v; skipping ignore\n", ignoreFile, err)
		}
	}

	matcher := gitignore.NewMatcher(patterns)

	return zipx.ZipToLocal(ctx, dir, func(de fs.DirEntry) bool {
		if de.IsDir() {
			return false
		}
		if !de.Type().IsRegular() {
			return false
		}
		return !matcher.Match([]string{de.Name()}, false)
	}, outFile, maxSize)
}
