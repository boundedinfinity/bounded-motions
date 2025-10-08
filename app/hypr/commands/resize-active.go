package commands

import (
	"fmt"
)

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &ResizeActive{}

type ResizeActive struct {
	Params ResizeParam
}

func (this ResizeActive) String() string {
	text := fmt.Sprintf("dispatch resizeactive  %s", this.Params)
	return text
}

func (_ ResizeActive) hyprCommand() HyprCommandType {
	return HyprCommandTypes.ResizeActive
}
