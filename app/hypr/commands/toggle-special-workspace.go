package commands

import (
	"fmt"
	"go-motions/hypr/model"
)

// /////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &ToggleSpecialWorkspace{}

type ToggleSpecialWorkspace struct {
	Workspace model.HyprWorkspaceId
}

func (this ToggleSpecialWorkspace) String() string {
	text := fmt.Sprintf("dispatch togglespecialworkspace %s", model.Workspaces.AppendIf(this.Workspace))

	return text
}

func (_ ToggleSpecialWorkspace) hyprCommand() HyprCommandType {
	return HyprCommandTypes.ToggleSpecialWorkspace
}
