package app

import (
	"context"
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/ht4w5/rdutil/internal/domain"
	"github.com/ht4w5/rdutil/pkg/colorx"
	"github.com/ht4w5/rdutil/pkg/osx"
	"github.com/ht4w5/rdutil/pkg/syringe"
	"github.com/spf13/pflag"
)

const (
	syringeIcon            = "syringe.png"
	previewImage           = "preview.png"
	pinnedLevelVersion int = 68
)

func Inject(ctx context.Context) error {
	var dir string
	var levelFile string

	var noSyringe bool
	var noPreview bool
	var noColor bool
	var noRank bool

	var rankPreset string
	var colorStr string

	var maxSize int64

	pflag.StringVarP(&dir, "dir", "d", ".", "level directory")
	pflag.StringVarP(&levelFile, "level-file", "l", "main.rdlevel", "override level file name")
	pflag.StringVarP(&rankPreset, "rank-preset", "r", "mistakes", "rank description preset")
	pflag.StringVarP(&colorStr, "color", "c", "", "level color")

	pflag.BoolVar(&noSyringe, "no-syringe", false, "don't generate syringe icon")
	pflag.BoolVar(&noPreview, "no-preview", false, "don't generate preview image")
	pflag.BoolVar(&noColor, "no-color", false, "don't set colors")
	pflag.BoolVar(&noRank, "no-rank", false, "don't set rank descriptions")

	pflag.Int64VarP(&maxSize, "max-size", "m", 1048576, "max size limit for rdlevel file")

	pflag.Parse()

	var color color.Color
	if !noColor {
		var err error
		color, err = colorx.ParseColor(colorStr)
		if err != nil {
			return fmt.Errorf("invalid color: %s; aborting", colorStr)
		}
	}

	levelBytes, err := osx.ReadFileLimited(filepath.Join(dir, levelFile), maxSize)
	if err != nil {
		return fmt.Errorf("read level file: %w; aborting", err)
	}

	level, err := domain.NewLevel(levelBytes)
	if err != nil {
		return fmt.Errorf("parse level: %w; aborting", err)
	}

	// Validate level format version.
	version := level.GetVersion()
	if version == 0 {
		return fmt.Errorf("bad level version: %d; aborting", version)
	}

	if version < pinnedLevelVersion {
		return fmt.Errorf("level version (%d) lower than pinned (%d); aborting", version, pinnedLevelVersion)
	}

	if version > pinnedLevelVersion {
		fmt.Fprintf(os.Stderr, "warning: level version (%d) newer than pinned (%d)", version, pinnedLevelVersion)
	}

	// Set color.
	if !noColor {
		value, grayscale := domain.DeriveLevelColors(color)
		level.SetSongNameHue(value)
		level.SetSongLabelGrayscale(grayscale)
	}

	// Set rank descriptions.
	if !noRank {
		ok, preset := domain.GetRankPreset(rankPreset)
		if !ok {
			return fmt.Errorf("unknown rank preset: %s; aborting", rankPreset)
		}

		ranks, err := preset(level)
		if err != nil {
			return fmt.Errorf("rank preset: %w; aborting", err)
		}

		if err := level.SetRankDescriptions(ranks); err != nil {
			return fmt.Errorf("set level rank descriptions: %w; aborting", err)
		}
	}

	// Generate and set syringe icon.
	if !noSyringe {
		song := level.GetSong()
		if song == "" {
			return fmt.Errorf("empty song name; aborting")
		}

		f, err := os.Create(filepath.Join(dir, syringeIcon))
		if err != nil {
			return fmt.Errorf("open syringe icon: %w; aborting", err)
		}

		for _, r := range song {
			if err := syringe.WriteIconPNG(f, color, r); err != nil {
				return fmt.Errorf("write syringe icon png: %w; aborting", err)
			}
			break
		}

		level.SetSyringeIcon(syringeIcon)
	}

	// Generate and set preview image.
	if !noPreview {
		song := level.GetSong()
		artist := level.GetArtist()
		if song == "" {
			return fmt.Errorf("empty song name; aborting")
		}
		if artist == "" {
			return fmt.Errorf("empty artist name; aborting")
		}

		f, err := os.Create(filepath.Join(dir, previewImage))
		if err != nil {
			return fmt.Errorf("open preview image: %w; aborting", err)
		}

		if err := syringe.WritePreviewPNG(f, color, song, artist); err != nil {
			return fmt.Errorf("write preview png: %w; aborting", err)
		}

		level.SetPreviewImage(previewImage)
	}

	// Write level back to file.
	// Create backup first.
	if err := os.WriteFile(filepath.Join(dir, levelFile+"."+strconv.FormatInt(time.Now().Unix(), 10)+".bak"), levelBytes, 0644); err != nil {
		return fmt.Errorf("write bak file: %w; aborting", err)
	}

	// Overwrite level file.
	levelBytes = level.MarshalTo(levelBytes[:0])

	if err := os.WriteFile(filepath.Join(dir, levelFile), levelBytes, 0644); err != nil {
		return fmt.Errorf("write level file: %w; aborting", err)
	}

	return nil
}
