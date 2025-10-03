package commands

import (
	"fmt"
	"go-motions/hypr/model"
)

// /////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &KillWindow{}

type KillWindow struct {
	Window model.HyprWindowId
}

func (this KillWindow) String() string {
	return fmt.Sprintf("dispatch killwindow %s", this.Window)
}

func (_ KillWindow) hyprCommand() HyprCommandType {
	return HyprCommandTypes.KillWindow
}
