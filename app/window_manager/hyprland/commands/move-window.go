package commands

import (
	"errors"
	"go-motions/window_manager/hyprland/model"
)

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &MoveWindow{}

type MoveWindow struct {
	Direction HyprDirection
	Monitor   model.MonitorId
	Silent    bool
}

func (this MoveWindow) String() string {
	text := "dispatch movewindow "

	switch {
	case this.Monitor == nil && this.Direction != HyprDirections.None:
		text += this.Direction.String()
	case this.Monitor != nil && this.Direction == HyprDirections.None:
		text += this.Monitor.String()
	default:
		panic(errors.New("TODO"))
	}

	if this.Silent {
		text += " silent"
	}

	return text
}

func (_ MoveWindow) hyprCommand() HyprCommandType {
	return HyprCommandTypes.MoveWindow
}
