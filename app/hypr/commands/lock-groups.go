package commands

import (
	"fmt"
)

// /////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &LockGroups{}

type LockGroups struct {
	Target LockGroupsTarget
}

func (this LockGroups) String() string {
	text := fmt.Sprintf("dispatch lockgroups %s", this.Target)
	return text
}

func (_ LockGroups) hyprCommand() HyprCommandType {
	return HyprCommandTypes.LockGroups
}

type LockGroupsTarget interface {
	String() string
	lockGroupsTarget()
}

type lockGroupsTarget struct {
	value string
}

func (this lockGroupsTarget) String() string {
	return string(this.value)
}

func (_ lockGroupsTarget) lockGroupsTarget() {}

var LockGroupsTargets = lockGroupsTargets{
	Lock:   &lockGroupsTarget{value: "lock"},
	Unlock: &lockGroupsTarget{value: "unlock"},
	Toggle: &lockGroupsTarget{value: "toggle"},
}

type lockGroupsTargets struct {
	Lock   LockGroupsTarget
	Unlock LockGroupsTarget
	Toggle LockGroupsTarget
}
