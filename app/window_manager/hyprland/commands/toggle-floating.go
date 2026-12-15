package commands

import (
	"fmt"
	"go-motions/window_manager/hyprland/model"
)

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &ToggleFloating{}

type ToggleFloating struct {
	Window model.HyprWindowId
}

func (this ToggleFloating) String() string {
	if this.Window != nil {
		return fmt.Sprintf("dispatch togglefloating %s", this.Window)
	}

	return "dispatch togglefloating"
}

func (_ ToggleFloating) hyprCommand() HyprCommandType {
	return HyprCommandTypes.ToggleFloating
}
