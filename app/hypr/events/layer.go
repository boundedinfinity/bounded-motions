package events

import "fmt"

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprEvent = &OpenLayer{}

type OpenLayer struct {
	Namespace string
}

func (_ OpenLayer) hyprEvent() {}

func (this OpenLayer) String() string {
	return fmt.Sprintf("HyprEvent[OpenLayer]: %s", this.Namespace)
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprEvent = &CloseLayer{}

type CloseLayer struct {
	Namespace string
}

func (_ CloseLayer) hyprEvent() {}

func (this CloseLayer) String() string {
	return fmt.Sprintf("HyprEvent[CloseLayer]: %s", this.Namespace)
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprEvent = &ActiveLayout{}

type ActiveLayout struct {
	KeyboardName string
	Name         string
}

func (_ ActiveLayout) hyprEvent() {}

func (this ActiveLayout) String() string {
	return fmt.Sprintf("HyprEvent[ActiveLayout]: %s", this.Name)
}
