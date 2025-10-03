package commands

import (
	"fmt"
)

// /////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &MoveGroupWindow{}

type MoveGroupWindow struct {
	Target MoveGroupWindowTarget
}

func (this MoveGroupWindow) String() string {
	text := fmt.Sprintf("dispatch movegroupwindow %s", this.Target)
	return text
}

func (_ MoveGroupWindow) hyprCommand() HyprCommandType {
	return HyprCommandTypes.MoveGroupWindow
}

type MoveGroupWindowTarget interface {
	String() string
	moveGroupWindowTarget()
}

type moveGroupWindowTarget struct {
	value string
}

func (this moveGroupWindowTarget) String() string {
	return string(this.value)
}

func (_ moveGroupWindowTarget) moveGroupWindowTarget() {}

var MoveGroupWindowTargets = moveGroupWindowTargets{
	Back:    &moveGroupWindowTarget{value: "b"},
	Forword: &moveGroupWindowTarget{value: "f"},
}

type moveGroupWindowTargets struct {
	Back    MoveGroupWindowTarget
	Forword MoveGroupWindowTarget
}
