// Command namux is a small CLI for generating brandable business and domain
// names. It currently uses the free Namelix service (https://namelix.com) as
// one backend adapter — Namux is an independent open-source tool, not an
// official Namelix product.
package main

import (
	"os"

	"github.com/aenawi/namux/internal/cli"
)

func main() {
	os.Exit(cli.NewApp().Run())
}
