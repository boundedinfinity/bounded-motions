package events

import "fmt"

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprEvent = &Screencast{}

type Screencast struct {
	IsCast         bool
	IsMonitorShare bool
	IsWindowShare  bool
}

func (_ Screencast) hyprEvent() {}

func (this Screencast) String() string {
	return fmt.Sprintf("Hyprvent[Screencast]: %s", this.IsCast)
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprEvent = &Fullscreen{}

type Fullscreen struct {
	IsFullScreen bool
}

func (_ Fullscreen) hyprEvent() {}

func (this Fullscreen) String() string {
	return fmt.Sprintf("HyprEvent[Fullscreen]: %s", this.IsFullScreen)
}
