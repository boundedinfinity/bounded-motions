package commands

import (
	"fmt"
	"go-motions/window_manager/hyprland/model"
)

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &TagWindow{}

type TagWindow struct {
	Window model.HyprWindowId
	Tag    string
}

func (this TagWindow) String() string {
	text := fmt.Sprintf("dispatch tagwindow %s", this.Tag)

	if this.Window != nil {
		text += " " + this.Window.String()
	}

	return text
}

func (_ TagWindow) hyprCommand() HyprCommandType {
	return HyprCommandTypes.TagWindow
}
