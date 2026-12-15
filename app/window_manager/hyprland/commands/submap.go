package commands

import (
	"fmt"
)

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &DispatchSubmap{}

type DispatchSubmap struct {
	Target DenyWindowFromGroupTarget
}

func (this DispatchSubmap) String() string {
	text := fmt.Sprintf("dispatch submap %s", this.Target)
	return text
}

func (_ DispatchSubmap) hyprCommand() HyprCommandType {
	return HyprCommandTypes.Submap
}

type DispatchSubmapTarget interface {
	String() string
	submapTarget()
}

type dispatchSubmapTarget struct {
	value string
}

func (this dispatchSubmapTarget) String() string {
	return string(this.value)
}

func (_ dispatchSubmapTarget) submapTarget() {}

var DispatchSubmapTargets = dispatchSubmapTargets{
	Reset: &dispatchSubmapTarget{value: "reset"},
	Name:  func(name string) DispatchSubmapTarget { return &dispatchSubmapTarget{value: name} },
}

type dispatchSubmapTargets struct {
	Reset DispatchSubmapTarget
	Name  func(string) DispatchSubmapTarget
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &Submap{}

type Submap struct{}

func (this Submap) String() string {
	return "submap"
}

func (_ Submap) hyprCommand() HyprCommandType {
	return HyprCommandTypes.Submap
}
