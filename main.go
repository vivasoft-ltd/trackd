package main

import (
	"fmt"
	"os"

	"github.com/vivasoft-ltd/trackd/cmd"

	"github.com/spf13/cobra"
)

// Set at build time with -ldflags "-X main.Version=... -X main.Commit=...".
var (
	Version = "dev"
	Commit  = "unknown"
)

func main() {
	root := &cobra.Command{
		Use:          "trackd",
		Short:        "trackd location tracking server",
		Version:      fmt.Sprintf("%s (commit %s)", Version, Commit),
		SilenceUsage: true,
	}
	root.AddCommand(cmd.NewMigrateCommand(), cmd.NewServeCommand(), cmd.NewHealthcheckCommand())

	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}
