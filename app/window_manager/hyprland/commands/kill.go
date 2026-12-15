package commands

import (
	"fmt"
	"go-motions/window_manager/hyprland/model"
)

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
// https://wiki.hypr.land/Configuring/Using-hyprctl/#kill

var _ HyprCommand = &Kill{}

type Kill struct {
	Command string
}

func (this Kill) String() string {
	return "kill"
}

func (_ Kill) hyprCommand() HyprCommandType {
	return HyprCommandTypes.Kill
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &KillWindow{}

type KillWindow struct {
	Window model.HyprWindowId
}

func (this KillWindow) String() string {
	return fmt.Sprintf("dispatch killwindow %s", this.Window)
}

func (_ KillWindow) hyprCommand() HyprCommandType {
	return HyprCommandTypes.KillWindow
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &KillActive{}

type KillActive struct {
}

func (this KillActive) String() string {
	return "dispatch killactive"
}

func (_ KillActive) hyprCommand() HyprCommandType {
	return HyprCommandTypes.KillActive
}
