package commands

import (
	"fmt"
)

// /////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &DenyWindowFromGroup{}

type DenyWindowFromGroup struct {
	Target DenyWindowFromGroupTarget
}

func (this DenyWindowFromGroup) String() string {
	text := fmt.Sprintf("dispatch denywindowfromgroup %s", this.Target)
	return text
}

func (_ DenyWindowFromGroup) hyprCommand() HyprCommandType {
	return HyprCommandTypes.DenyWindowFromGroup
}

type DenyWindowFromGroupTarget interface {
	String() string
	denyWindowFromGroupTarget()
}

type denyWindowFromGroupTarget struct {
	value string
}

func (this denyWindowFromGroupTarget) String() string {
	return string(this.value)
}

func (_ denyWindowFromGroupTarget) denyWindowFromGroupTarget() {}

var DenyWindowFromGroupTargets = denyWindowFromGroupTargets{
	On:     &denyWindowFromGroupTarget{value: "on"},
	Off:    &denyWindowFromGroupTarget{value: "off"},
	Toggle: &denyWindowFromGroupTarget{value: "toggle"},
}

type denyWindowFromGroupTargets struct {
	On     DenyWindowFromGroupTarget
	Off    DenyWindowFromGroupTarget
	Toggle DenyWindowFromGroupTarget
}
