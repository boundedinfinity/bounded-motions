package commands

import (
	"fmt"
	"go-motions/hypr/model"
)

// /////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &MoveCurrentWorkspaceToMonitor{}

type MoveCurrentWorkspaceToMonitor struct {
	Monitor model.MonitorId
}

func (this MoveCurrentWorkspaceToMonitor) String() string {
	text := fmt.Sprintf("dispatch movecurrentworkspacetomonitor %s", this.Monitor)
	return text
}

func (_ MoveCurrentWorkspaceToMonitor) hyprCommand() HyprCommandType {
	return HyprCommandTypes.MoveCurrentWorkspaceToMonitor
}
