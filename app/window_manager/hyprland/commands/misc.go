package commands

import (
	"fmt"
	"go-motions/window_manager/hyprland/events"
	"go-motions/window_manager/hyprland/model"
	"strings"
)

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
// https://wiki.hypr.land/Configuring/Using-hyprctl/#info

var _ HyprCommand = &AlterZorder{}

type AlterZorder struct {
	Zheight Zheight
	Window  model.HyprWindowId
}

func (this AlterZorder) String() string {
	text := fmt.Sprintf("dispatch alterzorder %s%s", this.Zheight, model.Windows.AppendIf(this.Window))
	return text
}

func (_ AlterZorder) hyprCommand() HyprCommandType {
	return HyprCommandTypes.AlterZorder
}

type Zheight string

func (this Zheight) String() string {
	return string(this)
}

var Zheights = zheights{
	Top:    "top",
	Bottom: "bottom",
}

type zheights struct {
	Top    Zheight
	Bottom Zheight
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &Animations{}

type Animations struct{}

func (this Animations) String() string {
	return "animations"
}

func (_ Animations) hyprCommand() HyprCommandType {
	return HyprCommandTypes.Animations
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
// https://wiki.hypr.land/Configuring/Using-hyprctl/#info

var _ HyprCommand = &Binds{}

type Binds struct{}

func (this Binds) String() string {
	return "binds"
}

func (_ Binds) hyprCommand() HyprCommandType {
	return HyprCommandTypes.Binds
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &ConfigErrors{}

type ConfigErrors struct{}

func (this ConfigErrors) String() string {
	return "configerrors"
}

func (_ ConfigErrors) hyprCommand() HyprCommandType {
	return HyprCommandTypes.ConfigErrors
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &CursorPos{}

type CursorPos struct{}

func (this CursorPos) String() string {
	return "cursorpos"
}

func (_ CursorPos) hyprCommand() HyprCommandType {
	return HyprCommandTypes.CursorPos
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
// https://wiki.hypr.land/Configuring/Using-hyprctl/#info

var _ HyprCommand = &Decorations{}

type Decorations struct {
	Window model.HyprWindowId
}

func (this Decorations) String() string {
	return fmt.Sprintf("decorations %s", this.Window)
}

func (_ Decorations) hyprCommand() HyprCommandType {
	return HyprCommandTypes.Decorations
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &Descriptions{}

type Descriptions struct{}

func (this Descriptions) String() string {
	return "descriptions"
}

func (_ Descriptions) hyprCommand() HyprCommandType {
	return HyprCommandTypes.Descriptions
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &Devices{}

type Devices struct{}

func (this Devices) String() string {
	return "devices"
}

func (_ Devices) hyprCommand() HyprCommandType {
	return HyprCommandTypes.Devices
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &Dpms{}

type Dpms struct {
	Status DpmsStatus
}

func (this Dpms) String() string {
	return fmt.Sprintf("dispatch dpms %s", this.Status)
}

func (_ Dpms) hyprCommand() HyprCommandType {
	return HyprCommandTypes.Dpms
}

type DpmsStatus string

func (this DpmsStatus) String() string {
	return string(this)
}

var DpmsStatuses = dpmsStatuses{
	On:     "on",
	Off:    "off",
	Toggle: "toggle",
}

type dpmsStatuses struct {
	On     DpmsStatus
	Off    DpmsStatus
	Toggle DpmsStatus
}

func (this dpmsStatuses) Parse(input string) (DpmsStatus, error) {
	var found DpmsStatus
	var err error

	switch strings.ToLower(input) {
	case "on":
		found = this.On
	case "off":
		found = this.Off
	case "toggle":
		found = this.Toggle
	default:
		err = fmt.Errorf("%s is invalid DPMS status", input)
	}

	return found, err
}

func (this dpmsStatuses) All() []DpmsStatus {
	return []DpmsStatus{this.On, this.Off, this.Toggle}
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &Event{}

type Event struct {
	Event events.HyprEvent
}

func (this Event) String() string {
	text := fmt.Sprintf("dispatch event %s", this.Event)
	return text
}

func (_ Event) hyprCommand() HyprCommandType {
	return HyprCommandTypes.Event
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &Exit{}

type Exit struct {
	Workspace model.HyprWorkspaceId
	Name      string
}

func (this Exit) String() string {
	return "dispatch exit"
}

func (_ Exit) hyprCommand() HyprCommandType {
	return HyprCommandTypes.Exit
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &ForceRendererReload{}

type ForceRendererReload struct {
	Workspace model.HyprWorkspaceId
	Name      string
}

func (this ForceRendererReload) String() string {
	return "dispatch forcerendererreload"
}

func (_ ForceRendererReload) hyprCommand() HyprCommandType {
	return HyprCommandTypes.ForceRendererReload
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &Global{}

type Global struct {
	Name string
}

func (this Global) String() string {
	text := fmt.Sprintf("dispatch global %s", this.Name)

	return text
}

func (_ Global) hyprCommand() HyprCommandType {
	return HyprCommandTypes.Global
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &Locked{}

type Locked struct{}

func (this Locked) String() string {
	return "locked"
}

func (_ Locked) hyprCommand() HyprCommandType {
	return HyprCommandTypes.Locked
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &Pass{}

type Pass struct {
	Window model.HyprWindowId
}

func (this Pass) String() string {
	return fmt.Sprintf("dispatch pass %s", this.Window)
}

func (_ Pass) hyprCommand() HyprCommandType {
	return HyprCommandTypes.Pass
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &Pin{}

type Pin struct {
	Window model.HyprWindowId
}

func (this Pin) String() string {
	if this.Window != nil {
		return fmt.Sprintf("dispatch settiled %s", this.Window)
	}

	return "dispatch settiled"
}

func (_ Pin) hyprCommand() HyprCommandType {
	return HyprCommandTypes.Pin
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
// https://wiki.hypr.land/Configuring/Using-hyprctl/#reload

var _ HyprCommand = &Reload{}

type Reload struct {
	Command string
}

func (this Reload) String() string {
	return "reload"
}

func (_ Reload) hyprCommand() HyprCommandType {
	return HyprCommandTypes.Version
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &RollingLog{}

type RollingLog struct{}

func (this RollingLog) String() string {
	return "rollinglog"
}

func (_ RollingLog) hyprCommand() HyprCommandType {
	return HyprCommandTypes.RollingLog
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
// https://wiki.hypr.land/Configuring/Using-hyprctl/#seterror

var _ HyprCommand = &SetError{}

type SetError struct {
	Err     error
	Disable bool
}

func (this SetError) String() string {
	if this.Disable {
		return "seterror disabled"
	}

	return fmt.Sprintf("seterror %s", this.Err)
}

func (_ SetError) hyprCommand() HyprCommandType {
	return HyprCommandTypes.SetError
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &SendKeyState{}

type SendKeyState struct {
	Window model.HyprWindowId
	ModKey ModKey
	Key    string
	State  KeyState
}

func (this SendKeyState) String() string {
	return fmt.Sprintf("dispatch sendkeystate %s, %s, %s, %s", this.ModKey, this.Key, this.State, this.Window)
}

func (_ SendKeyState) hyprCommand() HyprCommandType {
	return HyprCommandTypes.SendKeyState
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &SendShortcut{}

type SendShortcut struct {
	Window model.HyprWindowId
}

func (this SendShortcut) String() string {
	return fmt.Sprintf("dispatch sendshortcut %s", this.Window)
}

func (_ SendShortcut) hyprCommand() HyprCommandType {
	return HyprCommandTypes.SendShortcut
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
// https://wiki.hypr.land/Configuring/Using-hyprctl/#setcursor

var _ HyprCommand = &SetCursor{}

type SetCursor struct {
	Fontname string
	Size     int
}

func (this SetCursor) String() string {
	return fmt.Sprintf("setcursor %s %d", this.Fontname, this.Size)
}

func (_ SetCursor) hyprCommand() HyprCommandType {
	return HyprCommandTypes.SetError
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &SetProp{}

type SetProp struct {
	Prop string
}

func (this SetProp) String() string {
	text := fmt.Sprintf("dispatch setprop %s", this.Prop)
	return text
}

func (_ SetProp) hyprCommand() HyprCommandType {
	return HyprCommandTypes.SetProp
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &SetTiled{}

type SetTiled struct {
	Window model.HyprWindowId
}

func (this SetTiled) String() string {
	if this.Window != nil {
		return fmt.Sprintf("dispatch settiled %s", this.Window)
	}

	return "dispatch settiled"
}

func (_ SetTiled) hyprCommand() HyprCommandType {
	return HyprCommandTypes.SetTiled
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
// https://wiki.hypr.land/Configuring/Using-hyprctl/#info

var _ HyprCommand = &Splash{}

type Splash struct{}

func (this Splash) String() string {
	return "splash"
}

func (_ Splash) hyprCommand() HyprCommandType {
	return HyprCommandTypes.Splash
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &SplitRatio{}

type SplitRatio struct {
	Ratio float32
}

func (this SplitRatio) String() string {
	text := fmt.Sprintf("dispatch splitratio %f", this.Ratio)

	return text
}

func (_ SplitRatio) hyprCommand() HyprCommandType {
	return HyprCommandTypes.SplitRatio
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
// https://wiki.hypr.land/Configuring/Using-hyprctl/#switchxkblayout

var _ HyprCommand = &SwitchXkbLayout{}

type SwitchXkbLayout struct {
	Device  string
	Command string
}

func (this SwitchXkbLayout) String() string {
	return fmt.Sprintf("switchxkblayout %s %s", this.Device, this.Command)
}

func (_ SwitchXkbLayout) hyprCommand() HyprCommandType {
	return HyprCommandTypes.SwitchXkbLayout
}
