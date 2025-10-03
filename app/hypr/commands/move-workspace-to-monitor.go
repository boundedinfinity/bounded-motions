package commands

import (
	"fmt"
	"go-motions/hypr/model"
)

// /////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &MoveWorkspaceToMonitor{}

type MoveWorkspaceToMonitor struct {
	Workspace model.HyprWorkspaceId
	Monitor   model.MonitorId
}

func (this MoveWorkspaceToMonitor) String() string {
	text := fmt.Sprintf("dispatch moveworkspacetomonitor %s %s", this.Workspace, this.Monitor)
	return text
}

func (_ MoveWorkspaceToMonitor) hyprCommand() HyprCommandType {
	return HyprCommandTypes.MoveWorkspaceToMonitor
}
