package commands

import (
	"errors"
	"go-motions/hypr/model"
)

// /////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &SwapWindow{}

type SwapWindow struct {
	Direction model.HyprDirection
	Monitor   model.MonitorId
}

func (this SwapWindow) String() string {
	text := "dispatch swapwindow "

	switch {
	case this.Monitor == nil && this.Direction != model.HyprDirections.None:
		text += this.Direction.String()
	case this.Monitor != nil && this.Direction == model.HyprDirections.None:
		text += this.Monitor.String()
	default:
		panic(errors.New("TODO"))
	}

	return text
}

func (_ SwapWindow) hyprCommand() HyprCommandType {
	return HyprCommandTypes.SwapWindow
}
