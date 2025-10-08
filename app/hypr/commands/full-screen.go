package commands

import (
	"fmt"
	"strconv"
)

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &FullScreen{}

type FullScreen struct {
	Mode FullScreenMode
}

func (this FullScreen) String() string {
	return fmt.Sprintf("dispatch fullscreen %d", this.Mode)
}

func (_ FullScreen) hyprCommand() HyprCommandType {
	return HyprCommandTypes.Fullscreen
}

type FullScreenMode int

func (this FullScreenMode) String() string {
	return strconv.Itoa(int(this))
}

var FullScreenModes = fullscreenModes{
	FullScreen: 0,
	Maximize:   1,
}

type fullscreenModes struct {
	FullScreen FullScreenMode
	Maximize   FullScreenMode
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &FullScreenState{}

type FullScreenState struct {
	State FullscreenState2
}

func (this FullScreenState) String() string {
	return fmt.Sprintf("dispatch fullscreenstate %d", this.State)
}

func (_ FullScreenState) hyprCommand() HyprCommandType {
	return HyprCommandTypes.FullscreenState
}

type FullscreenState2 int

func (this FullscreenState2) String() string {
	return strconv.Itoa(int(this))
}

var FullScreenStates = fullscreenStates{
	Current:               -1,
	None:                  0,
	Maximize:              1,
	Fullscreen:            2,
	MaximizeAndFullscreen: 3,
}

type fullscreenStates struct {
	Current               FullscreenState2
	None                  FullscreenState2
	Maximize              FullscreenState2
	Fullscreen            FullscreenState2
	MaximizeAndFullscreen FullscreenState2
}
