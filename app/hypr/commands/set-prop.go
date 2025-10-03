package commands

import (
	"fmt"
)

// /////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &SetProp{}

type SetProp struct {
	Prop string
}

func (this SetProp) String() string {
	text := fmt.Sprintf("dispatch setprop %s", this.Prop)
	return text
}

func (_ SetProp) hyprCommand() HyprCommandType {
	return HyprCommandTypes.SetProp
}
