package commands

import (
	"fmt"
)

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &MoveWindowOrGroup{}

type MoveWindowOrGroup struct {
	Direction HyprDirection
}

func (this MoveWindowOrGroup) String() string {
	text := fmt.Sprintf("dispatch movewindoworgroup %s", this.Direction)
	return text
}

func (_ MoveWindowOrGroup) hyprCommand() HyprCommandType {
	return HyprCommandTypes.MoveWindowOrGroup
}
