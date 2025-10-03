package commands

import (
	"fmt"
)

// /////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &SetIgnoreGroupLock{}

type SetIgnoreGroupLock struct {
	Target DenyWindowFromGroupTarget
}

func (this SetIgnoreGroupLock) String() string {
	text := fmt.Sprintf("dispatch setignoregrouplock %s", this.Target)
	return text
}

func (_ SetIgnoreGroupLock) hyprCommand() HyprCommandType {
	return HyprCommandTypes.SetIgnoreGroupLock
}
