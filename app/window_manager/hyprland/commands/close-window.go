package commands

import (
	"fmt"
	"go-motions/window_manager/hyprland/model"
)

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &CloseWindow{}

type CloseWindow struct {
	Window model.HyprWindowId
}

func (this CloseWindow) String() string {
	return fmt.Sprintf("dispatch closewindow %s", this.Window)
}

func (_ CloseWindow) hyprCommand() HyprCommandType {
	return HyprCommandTypes.CloseWindow
}
