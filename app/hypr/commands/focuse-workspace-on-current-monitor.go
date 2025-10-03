package commands

import (
	"fmt"
	"go-motions/hypr/model"
)

// /////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &FocusWorkspaceOnCurrentMonitor{}

type FocusWorkspaceOnCurrentMonitor struct {
	Workspace model.HyprWorkspaceId
}

func (this FocusWorkspaceOnCurrentMonitor) String() string {
	text := fmt.Sprintf("dispatch focusworkspaceoncurrentmonitor %s", this.Workspace)
	return text
}

func (_ FocusWorkspaceOnCurrentMonitor) hyprCommand() HyprCommandType {
	return HyprCommandTypes.FocusWorkspaceOnCurrentMonitor
}
