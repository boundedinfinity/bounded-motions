package commands

import (
	"fmt"
	"go-motions/hypr/model"
)

// /////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &SignalWindow{}

type SignalWindow struct {
	Window model.HyprWindowId
}

func (this SignalWindow) String() string {
	return fmt.Sprintf("dispatch signalwindow %s", this.Window)
}

func (_ SignalWindow) hyprCommand() HyprCommandType {
	return HyprCommandTypes.SignalWindow
}
