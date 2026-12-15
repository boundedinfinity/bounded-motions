package commands

import (
	"fmt"
)

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &MoveFocus{}

type MoveFocus struct {
	Direction HyprDirection
}

func (this MoveFocus) String() string {
	return fmt.Sprintf("dispatch movefocus %s", this.Direction)
}

func (_ MoveFocus) hyprCommand() HyprCommandType {
	return HyprCommandTypes.MoveFocus
}
