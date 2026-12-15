package events

import (
	"fmt"
	"go-motions/window_manager/hyprland/model"
)

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
var _ HyprEvent = &ActiveWindow{}

type ActiveWindow struct {
	Class model.HyprWindowId
	Title model.HyprWindowId
}

func (_ ActiveWindow) hyprEvent() {}

func (this ActiveWindow) String() string {
	return fmt.Sprintf("HyprEvent[ActiveWindow]: %s", this.Title)
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprEvent = &ActiveWindowV2{}

type ActiveWindowV2 struct {
	Address model.HyprWindowId
}

func (_ ActiveWindowV2) hyprEvent() {}

func (this ActiveWindowV2) String() string {
	return fmt.Sprintf("HyprEvent[ActiveWindowV2]: %s", this.Address)
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprEvent = &WindowActive{}

type WindowActive struct {
	Address string
	Title   string
	Class   string
}

func (_ WindowActive) hyprEvent() {}

func (this WindowActive) IsReady() bool {
	return this.Address != "" && this.Title != "" && this.Class != ""
}

func (this WindowActive) String() string {
	return fmt.Sprintf("HyprEvent[WindowActive]: %s", this.Title)
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprEvent = &OpenWindow{}

type OpenWindow struct {
	Address       model.HyprWindowId
	WorkspaceName string
	Class         model.HyprWindowId
	Title         model.HyprWindowId
}

func (_ OpenWindow) hyprEvent() {}

func (this OpenWindow) String() string {
	return fmt.Sprintf("HyprEvent[OpenWindow]: %s", this.Title)
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprEvent = &CloseWindow{}

type CloseWindow struct {
	Address string
}

func (_ CloseWindow) hyprEvent() {}

func (this CloseWindow) String() string {
	return fmt.Sprintf("HyprEvent[CloseWindow]: %s", this.Address)
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprEvent = &WindowUrgent{}

type WindowUrgent struct {
	Address string
}

func (_ WindowUrgent) hyprEvent() {}

func (this WindowUrgent) String() string {
	return fmt.Sprintf("HyprEvent[WindowUrgent]: %s", this.Address)
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprEvent = &MoveWindow{}

type MoveWindow struct {
	Address       string
	WorkspaceId   string
	WorkspaceName string
}

func (_ MoveWindow) hyprEvent() {}

func (this MoveWindow) String() string {
	return fmt.Sprintf("HyprEvent[MoveWindow]: %s", this.Address)
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprEvent = &ChangeFloatingMode{}

type ChangeFloatingMode struct {
	Address    string
	IsFloating bool
}

func (_ ChangeFloatingMode) hyprEvent() {}

func (this ChangeFloatingMode) String() string {
	return fmt.Sprintf("HyprEvent[ChangeFloatingMode]: %s", this.Address)
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprEvent = &WindowTitle{}

type WindowTitle struct {
	Address string
	Title   string
}

func (_ WindowTitle) hyprEvent() {}

func (this WindowTitle) String() string {
	return fmt.Sprintf("HyprEvent[WindowTitle]: %s", this.Address)
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprEvent = &Pin{}

type Pin struct {
	Address  string
	IsPinned bool
}

func (_ Pin) hyprEvent() {}

func (this Pin) String() string {
	return fmt.Sprintf("HyprEvent[Pin]: %s", this.Address)
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprEvent = &Minimized{}

type Minimized struct {
	Address     string
	IsMinimized bool
}

func (_ Minimized) hyprEvent() {}

func (this Minimized) String() string {
	return fmt.Sprintf("HyprEvent[Minimized]: %s", this.Address)
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprEvent = &Bell{}

type Bell struct {
	Address string
}

func (_ Bell) hyprEvent() {}

func (this Bell) String() string {
	return fmt.Sprintf("HyprEvent[Bell]: %s", this.Address)
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprEvent = &ActiveSpecial{}

type ActiveSpecial struct {
	WorkspaceName string
	MonitorName   string
}

func (_ ActiveSpecial) hyprEvent() {}

func (this ActiveSpecial) String() string {
	return fmt.Sprintf("HyprEvent[ActiveSpecial]: %s", this.WorkspaceName)
}
