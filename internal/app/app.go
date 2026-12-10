package app

import (
	"context"
	"fmt"
	"os"
)

func Run(ctx context.Context) error {
	if len(os.Args) < 2 {
		Usage()
		return fmt.Errorf("no command specified")
	}

	switch os.Args[1] {
	case "usage":
		Usage()
		return nil
	case "version":
		Version()
		return nil
	default:
		return fmt.Errorf("unknown command: %s", os.Args[1])
	}
}
