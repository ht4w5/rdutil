package app

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/pflag"
)

func Run(ctx context.Context) error {
	if len(os.Args) < 2 {
		Usage()
		return fmt.Errorf("no command specified")
	}

	pflag.Usage = func() {
		pflag.PrintDefaults()
	}

	switch os.Args[1] {
	case "usage":
		Usage()
		return nil
	case "version":
		Version()
		return nil
	case "unpack":
		return Unpack(ctx)
	case "pack":
		return Pack(ctx)
	case "inject":
		return Inject(ctx)
	default:
		return fmt.Errorf("unknown command: %s", os.Args[1])
	}
}
