package commands

import (
	"fmt"
	"go-motions/hypr/model"
)

// /////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &MoveOutOfGroup{}

type MoveOutOfGroup struct {
	Window model.HyprWindowId
}

func (this MoveOutOfGroup) String() string {
	text := fmt.Sprintf("dispatch moveoutofgroup %s", model.Windows.AppendIf(this.Window))
	return text
}

func (_ MoveOutOfGroup) hyprCommand() HyprCommandType {
	return HyprCommandTypes.MoveOutOfGroup
}
