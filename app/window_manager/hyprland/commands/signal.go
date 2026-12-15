package commands

import (
	"fmt"
	"go-motions/window_manager/hyprland/model"
)

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &Signal{}

type Signal struct{}

func (this Signal) String() string {
	return "dispatch signal"
}

func (_ Signal) hyprCommand() HyprCommandType {
	return HyprCommandTypes.Signal
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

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
