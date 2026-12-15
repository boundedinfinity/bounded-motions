package commands

import (
	"fmt"
)

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &MoveActive{}

type MoveActive struct {
	Params ResizeParam
}

func (this MoveActive) String() string {
	text := fmt.Sprintf("dispatch moveactive  %s", this.Params)
	return text
}

func (_ MoveActive) hyprCommand() HyprCommandType {
	return HyprCommandTypes.MoveActive
}
