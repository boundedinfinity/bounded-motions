package main

import (
	"fmt"
	"go-motions/config"

	"github.com/spf13/cobra"
)

var rootCommand = &cobra.Command{
	Use: "bounded-motions",
	// Every command can rely on the application's XDG directories existing.
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		_, err := config.EnsureAppDirs()
		return err
	},
}

func main() {
	if err := rootCommand.Execute(); err != nil {
		fmt.Println(err.Error())
	}
}
