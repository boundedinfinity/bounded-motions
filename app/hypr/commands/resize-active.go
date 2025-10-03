package commands

import (
	"fmt"
	"go-motions/hypr/model"
)

// /////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &ResizeActive{}

type ResizeActive struct {
	Params model.ResizeParam
}

func (this ResizeActive) String() string {
	text := fmt.Sprintf("dispatch resizeactive  %s", this.Params)
	return text
}

func (_ ResizeActive) hyprCommand() HyprCommandType {
	return HyprCommandTypes.ResizeActive
}
