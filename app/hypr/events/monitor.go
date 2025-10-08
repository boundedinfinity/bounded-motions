package events

import "fmt"

var _ HyprEvent = &MonitorAdded{}

type MonitorAdded struct {
	Id          string
	Name        string
	Description string
}

func (_ MonitorAdded) hyprEvent() {}

func (this MonitorAdded) String() string {
	return fmt.Sprintf("HyprEvent[MonitorAdded]: %s", this.Name)
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprEvent = &MonitorRemoved{}

type MonitorRemoved struct {
	Id          string
	Name        string
	Description string
}

func (_ MonitorRemoved) hyprEvent() {}

func (this MonitorRemoved) String() string {
	return fmt.Sprintf("HyprEvent[MonitorRemoved]: %s", this.Name)
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprEvent = &MonitorFocused{}

type MonitorFocused struct {
	Name          string
	WorkspaceName string
}

func (_ MonitorFocused) hyprEvent() {}

func (this MonitorFocused) String() string {
	return fmt.Sprintf("HyprEvent[MonitorFocused]: %s", this.Name)
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprEvent = &MonitorFocusedV2{}

type MonitorFocusedV2 struct {
	Name        string
	WorkspaceId string
}

func (_ MonitorFocusedV2) hyprEvent() {}

func (this MonitorFocusedV2) String() string {
	return fmt.Sprintf("HyprEvent[MonitorFocusedV2]: %s", this.Name)
}
