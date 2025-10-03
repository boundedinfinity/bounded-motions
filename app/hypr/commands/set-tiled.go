package commands

import (
	"fmt"
	"go-motions/hypr/model"
)

// /////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &SetTiled{}

type SetTiled struct {
	Window model.HyprWindowId
}

func (this SetTiled) String() string {
	if this.Window != nil {
		return fmt.Sprintf("dispatch settiled %s", this.Window)
	}

	return "dispatch settiled"
}

func (_ SetTiled) hyprCommand() HyprCommandType {
	return HyprCommandTypes.SetTiled
}
