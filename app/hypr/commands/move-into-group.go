package commands

import (
	"fmt"
	"go-motions/hypr/model"
)

// /////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &MoveIntoGroup{}

type MoveIntoGroup struct {
	Direction model.HyprDirection
}

func (this MoveIntoGroup) String() string {
	text := fmt.Sprintf("dispatch moveintogroup %s", this.Direction)
	return text
}

func (_ MoveIntoGroup) hyprCommand() HyprCommandType {
	return HyprCommandTypes.MoveIntoGroup
}
