package commands

import (
	"fmt"
	"go-motions/window_manager/hyprland/model"
)

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &ResizeWindowPixel{}

type ResizeWindowPixel struct {
	Params ResizeParam
	Window model.HyprWindowId
}

func (this ResizeWindowPixel) String() string {
	text := fmt.Sprintf("dispatch resizewindowpixel  %s,%s", this.Params, this.Window)
	return text
}

func (_ ResizeWindowPixel) hyprCommand() HyprCommandType {
	return HyprCommandTypes.ResizeWindowPixel
}
