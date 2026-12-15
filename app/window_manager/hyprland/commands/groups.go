package commands

import (
	"fmt"
	"go-motions/window_manager/hyprland/model"
	"strconv"
)

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &ChangeGroupActive{}

type ChangeGroupActive struct {
	Target ChangeGroupActiveTarget
}

func (this ChangeGroupActive) String() string {
	text := fmt.Sprintf("dispatch changegroupactive %s", this.Target)
	return text
}

func (_ ChangeGroupActive) hyprCommand() HyprCommandType {
	return HyprCommandTypes.ChangeGroupActive
}

type ChangeGroupActiveTarget interface {
	String() string
	changeGroupActiveTarget()
}

type changeGroupActiveTarget struct {
	value string
}

func (this changeGroupActiveTarget) String() string {
	return string(this.value)
}

func (_ changeGroupActiveTarget) changeGroupActiveTarget() {}

var ChangeGroupActiveTargets = changeGroupActiveTargets{
	Back:    &changeGroupActiveTarget{value: "b"},
	Forword: &changeGroupActiveTarget{value: "f"},
	Index:   func(index int) ChangeGroupActiveTarget { return &changeGroupActiveTarget{value: strconv.Itoa(index)} },
}

type changeGroupActiveTargets struct {
	Back    ChangeGroupActiveTarget
	Forword ChangeGroupActiveTarget
	Index   func(int) ChangeGroupActiveTarget
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &LockActiveGroup{}

type LockActiveGroup struct {
	Target ChangeGroupActiveTarget
}

func (this LockActiveGroup) String() string {
	text := fmt.Sprintf("dispatch lockactivegroup %s", this.Target)
	return text
}

func (_ LockActiveGroup) hyprCommand() HyprCommandType {
	return HyprCommandTypes.LockActiveGroup
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &LockGroups{}

type LockGroups struct {
	Target LockGroupsTarget
}

func (this LockGroups) String() string {
	text := fmt.Sprintf("dispatch lockgroups %s", this.Target)
	return text
}

func (_ LockGroups) hyprCommand() HyprCommandType {
	return HyprCommandTypes.LockGroups
}

type LockGroupsTarget interface {
	String() string
	lockGroupsTarget()
}

type lockGroupsTarget struct {
	value string
}

func (this lockGroupsTarget) String() string {
	return string(this.value)
}

func (_ lockGroupsTarget) lockGroupsTarget() {}

var LockGroupsTargets = lockGroupsTargets{
	Lock:   &lockGroupsTarget{value: "lock"},
	Unlock: &lockGroupsTarget{value: "unlock"},
	Toggle: &lockGroupsTarget{value: "toggle"},
}

type lockGroupsTargets struct {
	Lock   LockGroupsTarget
	Unlock LockGroupsTarget
	Toggle LockGroupsTarget
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &MoveGroupWindow{}

type MoveGroupWindow struct {
	Target MoveGroupWindowTarget
}

func (this MoveGroupWindow) String() string {
	text := fmt.Sprintf("dispatch movegroupwindow %s", this.Target)
	return text
}

func (_ MoveGroupWindow) hyprCommand() HyprCommandType {
	return HyprCommandTypes.MoveGroupWindow
}

type MoveGroupWindowTarget interface {
	String() string
	moveGroupWindowTarget()
}

type moveGroupWindowTarget struct {
	value string
}

func (this moveGroupWindowTarget) String() string {
	return string(this.value)
}

func (_ moveGroupWindowTarget) moveGroupWindowTarget() {}

var MoveGroupWindowTargets = moveGroupWindowTargets{
	Back:    &moveGroupWindowTarget{value: "b"},
	Forword: &moveGroupWindowTarget{value: "f"},
}

type moveGroupWindowTargets struct {
	Back    MoveGroupWindowTarget
	Forword MoveGroupWindowTarget
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &ToggleGroup{}

type ToggleGroup struct{}

func (this ToggleGroup) String() string {
	return "dispatch togglegroup"
}

func (_ ToggleGroup) hyprCommand() HyprCommandType {
	return HyprCommandTypes.ToggleGroup
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &MoveIntoGroup{}

type MoveIntoGroup struct {
	Direction HyprDirection
}

func (this MoveIntoGroup) String() string {
	text := fmt.Sprintf("dispatch moveintogroup %s", this.Direction)
	return text
}

func (_ MoveIntoGroup) hyprCommand() HyprCommandType {
	return HyprCommandTypes.MoveIntoGroup
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &MoveOutOfGroup{}

type MoveOutOfGroup struct {
	Window model.HyprWindowId
}

func (this MoveOutOfGroup) String() string {
	text := fmt.Sprintf("dispatch moveoutofgroup %s", model.Windows.AppendIf(this.Window))
	return text
}

func (_ MoveOutOfGroup) hyprCommand() HyprCommandType {
	return HyprCommandTypes.MoveOutOfGroup
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &DenyWindowFromGroup{}

type DenyWindowFromGroup struct {
	Target DenyWindowFromGroupTarget
}

func (this DenyWindowFromGroup) String() string {
	text := fmt.Sprintf("dispatch denywindowfromgroup %s", this.Target)
	return text
}

func (_ DenyWindowFromGroup) hyprCommand() HyprCommandType {
	return HyprCommandTypes.DenyWindowFromGroup
}

type DenyWindowFromGroupTarget interface {
	String() string
	denyWindowFromGroupTarget()
}

type denyWindowFromGroupTarget struct {
	value string
}

func (this denyWindowFromGroupTarget) String() string {
	return string(this.value)
}

func (_ denyWindowFromGroupTarget) denyWindowFromGroupTarget() {}

var DenyWindowFromGroupTargets = denyWindowFromGroupTargets{
	On:     &denyWindowFromGroupTarget{value: "on"},
	Off:    &denyWindowFromGroupTarget{value: "off"},
	Toggle: &denyWindowFromGroupTarget{value: "toggle"},
}

type denyWindowFromGroupTargets struct {
	On     DenyWindowFromGroupTarget
	Off    DenyWindowFromGroupTarget
	Toggle DenyWindowFromGroupTarget
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &SetIgnoreGroupLock{}

type SetIgnoreGroupLock struct {
	Target DenyWindowFromGroupTarget
}

func (this SetIgnoreGroupLock) String() string {
	text := fmt.Sprintf("dispatch setignoregrouplock %s", this.Target)
	return text
}

func (_ SetIgnoreGroupLock) hyprCommand() HyprCommandType {
	return HyprCommandTypes.SetIgnoreGroupLock
}
