package commands

import (
	"fmt"
	"go-motions/hypr/model"
)

// /////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &Workspace{}

type Workspace struct {
	Workspace model.HyprWorkspaceId
}

func (this Workspace) String() string {
	return fmt.Sprintf("dispatch workspace %s", this.Workspace)
}

func (_ Workspace) hyprCommand() HyprCommandType {
	return HyprCommandTypes.Workspace
}
