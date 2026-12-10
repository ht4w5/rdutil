package app

import (
	"fmt"

	"github.com/ht4w5/rdutil/internal/identity"
)

func Version() {
	fmt.Println(identity.Summary())
}
