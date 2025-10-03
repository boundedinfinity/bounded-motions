package commands

import (
	"fmt"
	"go-motions/hypr/model"
)

// /////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &MoveToWorkspaceSilent{}

type MoveToWorkspaceSilent struct {
	Workspace model.HyprWorkspaceId
	Window    model.HyprWindowId
}

func (this MoveToWorkspaceSilent) String() string {
	if this.Window != nil {
		return fmt.Sprintf("dispatch movetoworkspacesilent %s,%s", this.Workspace, this.Workspace)
	}

	return fmt.Sprintf("dispatch movetoworkspacesilent %s", this.Workspace)
}

func (_ MoveToWorkspaceSilent) hyprCommand() HyprCommandType {
	return HyprCommandTypes.MoveToWorkspaceSilent
}
