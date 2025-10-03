package events

import (
	"fmt"
)

var _ HyprEvent = &HyprEventUnhandled{}

type HyprEventUnhandled struct {
	Line string
}

func (this HyprEventUnhandled) String() string {
	return fmt.Sprintf("HyperEvent[Unhandled]: %s", this.Line)
}

func (_ HyprEventUnhandled) hyprEvent() {}

var _ HyprEvent = &HyprEventError{}

// /////////////////////////////////////////////////////////////////////////////

type HyprEventError struct {
	Text string
	Err  error
}

func (this HyprEventError) Error() string {
	return this.Err.Error()
}

func (this HyprEventError) String() string {
	return fmt.Sprintf("HyperEvent[Error]: %s", this.Err.Error())
}

func (_ HyprEventError) hyprEvent() {}

// /////////////////////////////////////////////////////////////////////////////

var _ HyprEvent = &ConfigReloaded{}

type ConfigReloaded struct {
}

func (_ ConfigReloaded) hyprEvent() {}

func (this ConfigReloaded) String() string {
	return fmt.Sprintf("HyperEvent[ConfigReloaded]")
}

// /////////////////////////////////////////////////////////////////////////////

var _ HyprEvent = &Submap{}

type Submap struct {
	Name string
}

func (_ Submap) hyprEvent() {}

func (this Submap) String() string {
	return fmt.Sprintf("HyperEvent[Submap]: %s", this.Name)
}
