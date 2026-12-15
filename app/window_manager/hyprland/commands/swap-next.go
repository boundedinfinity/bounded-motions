package commands

import (
	"fmt"
)

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &SwapNext{}

type SwapNext struct {
	Target SwapNextTarget
}

func (this SwapNext) String() string {
	text := fmt.Sprintf("dispatch swapnext  %s", this.Target)
	return text
}

func (_ SwapNext) hyprCommand() HyprCommandType {
	return HyprCommandTypes.SwapNext
}

type SwapNextTarget string

func (this SwapNextTarget) String() string {
	return string(this)
}

var SwapNextTargets = swapNextTargets{
	Next: "",
	Prev: "prev",
}

type swapNextTargets struct {
	Next SwapNextTarget
	Prev SwapNextTarget
}
