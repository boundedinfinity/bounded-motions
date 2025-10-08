package events

import "fmt"

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprEvent = &ToggleGroup{}

type ToggleGroup struct {
	IsDestroyed     bool
	WindowAddresses []string
}

func (_ ToggleGroup) hyprEvent() {}

func (this ToggleGroup) String() string {
	return fmt.Sprintf("HyprEvent[ToggleGroup]: %s", this.WindowAddresses)
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprEvent = &MoveIntoGroup{}

type MoveIntoGroup struct {
	WindowAddress string
}

func (_ MoveIntoGroup) hyprEvent() {}

func (this MoveIntoGroup) String() string {
	return fmt.Sprintf("HyprEvent[MoveIntoGroup]: %s", this.WindowAddress)
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprEvent = &MoveOutOfGroup{}

type MoveOutOfGroup struct {
	WindowAddress string
}

func (_ MoveOutOfGroup) hyprEvent() {}

func (this MoveOutOfGroup) String() string {
	return fmt.Sprintf("HyprEvent[MoveOutOfGroup]: %s", this.WindowAddress)
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprEvent = &IgnoreGroupLock{}

type IgnoreGroupLock struct {
	Ignored bool
}

func (_ IgnoreGroupLock) hyprEvent() {}

func (this IgnoreGroupLock) String() string {
	return fmt.Sprintf("HyprEvent[IgnoreGroupLock]: %s", this.Ignored)
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprEvent = &LockGroups{}

type LockGroups struct {
	IsLocked bool
}

func (_ LockGroups) hyprEvent() {}

func (this LockGroups) String() string {
	return fmt.Sprintf("HyprEvent[LockGroups]: %s", this.IsLocked)
}
