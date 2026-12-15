package commands

import (
	"fmt"
	"go-motions/window_manager/hyprland/model"
)

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &FocusWindow{}

type FocusWindow struct {
	Window model.HyprWindowId
}

func (this FocusWindow) String() string {
	text := fmt.Sprintf("dispatch focuswindow %s", this.Window)
	return text
}

func (_ FocusWindow) hyprCommand() HyprCommandType {
	return HyprCommandTypes.FocusWindow
}
