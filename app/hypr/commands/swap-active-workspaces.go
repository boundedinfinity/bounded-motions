package commands

import (
	"fmt"
	"go-motions/hypr/model"
)

// /////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &SwapActiveWorkspaces{}

type SwapActiveWorkspaces struct {
	Monitor1 model.MonitorId
	Monitor2 model.MonitorId
}

func (this SwapActiveWorkspaces) String() string {
	text := fmt.Sprintf("dispatch swapactiveworkspaces %s %s", this.Monitor1, this.Monitor2)
	return text
}

func (_ SwapActiveWorkspaces) hyprCommand() HyprCommandType {
	return HyprCommandTypes.SwapActiveWorkspaces
}
