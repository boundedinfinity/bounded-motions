package commands

import (
	"fmt"
	"strconv"
)

// /////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &ChangeGroupActive{}

type ChangeGroupActive struct {
	Target ChangeGroupActiveTarget
}

func (this ChangeGroupActive) String() string {
	text := fmt.Sprintf("dispatch changegroupactive %s", this.Target)
	return text
}

func (_ ChangeGroupActive) hyprCommand() HyprCommandType {
	return HyprCommandTypes.ChangeGroupActive
}

type ChangeGroupActiveTarget interface {
	String() string
	changeGroupActiveTarget()
}

type changeGroupActiveTarget struct {
	value string
}

func (this changeGroupActiveTarget) String() string {
	return string(this.value)
}

func (_ changeGroupActiveTarget) changeGroupActiveTarget() {}

var ChangeGroupActiveTargets = changeGroupActiveTargets{
	Back:    &changeGroupActiveTarget{value: "b"},
	Forword: &changeGroupActiveTarget{value: "f"},
	Index:   func(index int) ChangeGroupActiveTarget { return &changeGroupActiveTarget{value: strconv.Itoa(index)} },
}

type changeGroupActiveTargets struct {
	Back    ChangeGroupActiveTarget
	Forword ChangeGroupActiveTarget
	Index   func(int) ChangeGroupActiveTarget
}
