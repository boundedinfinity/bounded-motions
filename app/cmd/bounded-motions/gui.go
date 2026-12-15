package main

import (
	"fmt"
	"go-motions/gui"

	"github.com/spf13/cobra"
)

var guiCommand = &cobra.Command{
	Use:   "gui",
	Short: "Manage the Bounded Motions popup",
}

var guiInstallCommand = &cobra.Command{
	Use:   "install",
	Short: "Install the popup into the desktop UI toolkit",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		ui, err := newGui()
		if err != nil {
			return err
		}

		changed, err := ui.Install()
		if err != nil {
			return err
		}

		dir, err := ui.Location()
		if err != nil {
			return err
		}

		if changed {
			fmt.Printf("Installed the popup to %s\n", dir)
		} else {
			fmt.Printf("The popup is up to date in %s\n", dir)
		}

		return nil
	},
}

var guiOpenCommand = &cobra.Command{
	Use:   "open [payload-json]",
	Short: "Install the plugin if needed and show the popup",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		payload := ""
		if len(args) == 1 {
			payload = args[0]
		}

		ui, err := newGui()
		if err != nil {
			return err
		}

		return ui.Open(payload)
	},
}

var guiToggleCommand = &cobra.Command{
	Use:   "toggle",
	Short: "Show the popup when hidden, hide it when shown",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		ui, err := newGui()
		if err != nil {
			return err
		}

		return ui.Toggle()
	},
}

var guiCloseCommand = &cobra.Command{
	Use:   "close",
	Short: "Hide the popup",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		ui, err := newGui()
		if err != nil {
			return err
		}

		return ui.Close()
	},
}

func init() {
	guiCommand.AddCommand(guiInstallCommand, guiOpenCommand, guiToggleCommand, guiCloseCommand)
	rootCommand.AddCommand(guiCommand)
}

func newGui() (gui.Gui, error) {
	return gui.New(gui.Detect())
}
