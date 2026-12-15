package commands

import (
	"fmt"
	"go-motions/window_manager/hyprland/model"
)

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &MoveWindowPixel{}

type MoveWindowPixel struct {
	Params ResizeParam
	Window model.HyprWindowId
}

func (this MoveWindowPixel) String() string {
	text := fmt.Sprintf("dispatch movewindowpixel  %s,%s", this.Params, this.Window)
	return text
}

func (_ MoveWindowPixel) hyprCommand() HyprCommandType {
	return HyprCommandTypes.MoveWindowPixel
}
