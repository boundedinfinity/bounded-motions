package commands

import (
	"fmt"
	"go-motions/hypr/model"
)

// /////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &MoveFocus{}

type MoveFocus struct {
	Direction model.HyprDirection
}

func (this MoveFocus) String() string {
	return fmt.Sprintf("dispatch movefocus %s", this.Direction)
}

func (_ MoveFocus) hyprCommand() HyprCommandType {
	return HyprCommandTypes.MoveFocus
}
