package commands

import (
	"fmt"
	"go-motions/window_manager/hyprland/model"
)

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &SetFloating{}

type SetFloating struct {
	Window model.HyprWindowId
}

func (this SetFloating) String() string {
	if this.Window != nil {
		return fmt.Sprintf("dispatch setfloating %s", this.Window)
	}

	return "dispatch setfloating"
}

func (_ SetFloating) hyprCommand() HyprCommandType {
	return HyprCommandTypes.SetFloating
}
