package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

var rootCommand = &cobra.Command{
	Use: "bounded-motions",
}

func main() {
	if err := rootCommand.Execute(); err != nil {
		fmt.Println(err.Error())
	}
}
