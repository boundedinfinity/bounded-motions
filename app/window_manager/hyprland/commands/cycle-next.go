package commands

import (
	"fmt"
)

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &CycleNext{}

type CycleNext struct {
	Target CycleNextTarget
}

func (this CycleNext) String() string {
	text := fmt.Sprintf("dispatch cyclenext  %s", this.Target)
	return text
}

func (_ CycleNext) hyprCommand() HyprCommandType {
	return HyprCommandTypes.CycleNext
}

type CycleNextTarget string

func (this CycleNextTarget) String() string {
	return string(this)
}

var CycleNextTargets = cycleNextTargets{
	Next:            "",
	Prev:            "prev",
	Titled:          "tiled",
	Floating:        "floating",
	PrevTiled:       "prev tilted",
	Visible:         "visible",
	VisblePrevTiled: "visible prev titled",
	Hist:            "hist",
}

type cycleNextTargets struct {
	Next            CycleNextTarget
	Prev            CycleNextTarget
	Titled          CycleNextTarget
	Floating        CycleNextTarget
	PrevTiled       CycleNextTarget
	Visible         CycleNextTarget
	VisblePrevTiled CycleNextTarget
	Hist            CycleNextTarget
}
