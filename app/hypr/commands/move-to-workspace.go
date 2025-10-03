package commands

import (
	"fmt"
	"go-motions/hypr/model"
)

// /////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &MoveToWorkspace{}

type MoveToWorkspace struct {
	Workspace model.HyprWorkspaceId
	Window    model.HyprWindowId
}

func (this MoveToWorkspace) String() string {
	if this.Window != nil {
		return fmt.Sprintf("dispatch movetoworkspace %s,%s", this.Workspace, this.Workspace)
	}

	return fmt.Sprintf("dispatch movetoworkspace %s", this.Workspace)
}

func (_ MoveToWorkspace) hyprCommand() HyprCommandType {
	return HyprCommandTypes.MoveToWorkspace
}
