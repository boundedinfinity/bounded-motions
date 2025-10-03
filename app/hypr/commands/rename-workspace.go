package commands

import (
	"fmt"
	"go-motions/hypr/model"
)

// /////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &RenameWorkspace{}

type RenameWorkspace struct {
	Workspace model.HyprWorkspaceId
	Name      string
}

func (this RenameWorkspace) String() string {
	text := fmt.Sprintf("dispatch renameworkspace %s %s", this.Workspace, this.Name)
	return text
}

func (_ RenameWorkspace) hyprCommand() HyprCommandType {
	return HyprCommandTypes.RenameWorkspace
}
