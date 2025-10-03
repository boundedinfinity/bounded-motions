package commands

import (
	"fmt"
)

// /////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &LockActiveGroup{}

type LockActiveGroup struct {
	Target ChangeGroupActiveTarget
}

func (this LockActiveGroup) String() string {
	text := fmt.Sprintf("dispatch lockactivegroup %s", this.Target)
	return text
}

func (_ LockActiveGroup) hyprCommand() HyprCommandType {
	return HyprCommandTypes.LockActiveGroup
}
