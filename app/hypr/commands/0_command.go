package commands

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
// https://wiki.hypr.land/Configuring/Using-hyprctl/

import (
	"fmt"
	"strconv"
	"strings"
)

type HyprCommand interface {
	String() string
	hyprCommand() HyprCommandType // discriminator
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

func ParseResult(cmd HyprCommand, input string) (HyprCommandResult, error) {
	var result HyprCommandResult
	var err error

	switch cmd.(type) {
	case *ActiveWindow:
		result, err = parseActiveWindow(input)
	case *ActiveWorkspace:
		result, err = parseActiveWorkspace(input)
	case *Clients:
		result, err = parseClients(input)
	case *Exec:
		result, err = parseExec(input, 0)
	case *Execr:
		result, err = parserExec(input, 0)
	case *Monitors:
		result, err = parseMonitors(input)
	case *Version:
		result, err = parseVersion(input)
	case *Workspaces:
		result, err = parseWorkspaces(input)
	case *Notify:
		result, err = parseNotify(input)
	default:
		err = fmt.Errorf("command result unsupported: %s[%s]", cmd, input)
	}

	return result, err
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

type HyprCommandResult interface {
	String() string
	hyprCommandResult() // discriminator
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

type HyprCommandType string

var HyprCommandTypes = hyprCommandTypes{
	NoOp:                           "noop",
	Error:                          "error",
	Unhandled:                      "unhandled",
	Version:                        "version",
	Monitors:                       "monitors",
	Workspaces:                     "workspaces",
	ActiveWorkspace:                "activieworkspace",
	WorkspaceRules:                 "workspacerules",
	Clients:                        "clients",
	Devices:                        "devices",
	Decorations:                    "decorations",
	Binds:                          "binds",
	ActiveWindow:                   "activewindow",
	Layers:                         "layers",
	Splash:                         "splash",
	GetOption:                      "getoption",
	CursorPos:                      "cursorpos",
	Animations:                     "animations",
	Instances:                      "instances",
	Layouts:                        "layouts",
	ConfigErrors:                   "configerrors",
	RollingLog:                     "rollinglog",
	Locked:                         "locked",
	Descriptions:                   "descriptions",
	Submap:                         "submap",
	Keyword:                        "keyword",
	Output:                         "output",
	SwitchXkbLayout:                "switchxkblayout",
	SetError:                       "seterror",
	GetProp:                        "getprop",
	Notify:                         "notify",
	DismissNotify:                  "dismissnotify",
	Kill:                           "kill",
	Exec:                           "dispatch exec",
	Execr:                          "dispatch execr",
	Pass:                           "dispatch pass",
	SendShortcut:                   "dispatch sendshortcut",
	SendKeyState:                   "dispatch sendkeystate",
	KillActive:                     "dispatch killactive",
	ForceKillActive:                "dispatch forcekillactive",
	CloseWindow:                    "dispatch closewindow",
	KillWindow:                     "dispatch killwindow",
	Signal:                         "dispatch signal",
	SignalWindow:                   "dispatch signalwindow",
	Workspace:                      "dispatch workspace",
	MoveToWorkspace:                "dispatch movetoworkspace",
	MoveToWorkspaceSilent:          "dispatch movetoworkspacesilent",
	ToggleFloating:                 "dispatch togglefloating",
	SetFloating:                    "dispatch setfloating",
	SetTiled:                       "dispatch settiled",
	Fullscreen:                     "dispatch fullscreen",
	FullscreenState:                "dispatch fullscreenstate",
	Dpms:                           "dispatch dpms",
	Pin:                            "dispatch pin",
	MoveFocus:                      "dispatch movefocus",
	MoveWindow:                     "dispatch movewindow",
	SwapWindow:                     "dispatch swapwindow",
	CenterWindow:                   "dispatch centerwindow",
	ResizeActive:                   "dispatch resizeactive",
	MoveActive:                     "dispatch moveactive",
	ResizeWindowPixel:              "dispatch resizewindowpixel",
	MoveWindowPixel:                "dispatch movewindowpixel",
	CycleNext:                      "dispatch cyclenext",
	SwapNext:                       "dispatch swapnext",
	TagWindow:                      "dispatch tagwindow",
	FocusWindow:                    "dispatch focuswindow",
	FocusMonitor:                   "dispatch focusmonitor",
	SplitRatio:                     "dispatch splitratio",
	MoveCursorToCorner:             "dispatch movecursortocorner",
	MoveCursor:                     "dispatch movecursor",
	RenameWorkspace:                "dispatch renameworkspace",
	Exit:                           "dispatch exit",
	ForceRendererReload:            "dispatch forcerendererreload",
	MoveCurrentWorkspaceToMonitor:  "dispatch movecurrentworkspacetomonitor",
	FocusWorkspaceOnCurrentMonitor: "dispatch focusworkspaceoncurrentmonitor",
	MoveWorkspaceToMonitor:         "dispatch moveworkspacetomonitor",
	SwapActiveWorkspaces:           "dispatch swapactiveworkspaces",
	BringActiveToTop:               "dispatch bringactivetotop",
	AlterZorder:                    "dispatch alterzorder",
	ToggleSpecialWorkspace:         "dispatch togglespecialworkspace",
	FocusUrgentOrLast:              "dispatch focusurgentorlast",
	ToggleGroup:                    "dispatch togglegroup",
	ChangeGroupActive:              "dispatch changegroupactive",
	FocusCurrentOrLast:             "dispatch focuscurrentorlast",
	LockGroups:                     "dispatch lockgroups",
	LockActiveGroup:                "dispatch lockactivegroup",
	MoveIntoGroup:                  "dispatch moveintogroup",
	MoveOutOfGroup:                 "dispatch moveoutofgroup",
	MoveWindowOrGroup:              "dispatch movewindoworgroup",
	MoveGroupWindow:                "dispatch movegroupwindow",
	DenyWindowFromGroup:            "dispatch denywindowfromgroup",
	SetIgnoreGroupLock:             "dispatch setignoregrouplock",
	Global:                         "dispatch global",
	submap:                         "dispatch submap",
	Event:                          "dispatch event",
	SetProp:                        "dispatch setprop",
	ToggleSwallow:                  "dispatch toggleswallow",
}

type hyprCommandTypes struct {
	commands                       []HyprCommandType
	NoOp                           HyprCommandType
	Error                          HyprCommandType
	Unhandled                      HyprCommandType
	Version                        HyprCommandType
	Monitors                       HyprCommandType
	Workspaces                     HyprCommandType
	ActiveWorkspace                HyprCommandType
	WorkspaceRules                 HyprCommandType
	Clients                        HyprCommandType
	Devices                        HyprCommandType
	Decorations                    HyprCommandType
	Binds                          HyprCommandType
	ActiveWindow                   HyprCommandType
	Layers                         HyprCommandType
	Splash                         HyprCommandType
	GetOption                      HyprCommandType
	CursorPos                      HyprCommandType
	Animations                     HyprCommandType
	Instances                      HyprCommandType
	Layouts                        HyprCommandType
	ConfigErrors                   HyprCommandType
	RollingLog                     HyprCommandType
	Locked                         HyprCommandType
	Descriptions                   HyprCommandType
	Submap                         HyprCommandType
	Keyword                        HyprCommandType
	Reload                         HyprCommandType
	Kill                           HyprCommandType
	SetCursor                      HyprCommandType
	Output                         HyprCommandType
	SwitchXkbLayout                HyprCommandType
	SetError                       HyprCommandType
	GetProp                        HyprCommandType
	Notify                         HyprCommandType
	DismissNotify                  HyprCommandType
	Exec                           HyprCommandType
	Execr                          HyprCommandType
	Pass                           HyprCommandType
	SendShortcut                   HyprCommandType
	SendKeyState                   HyprCommandType
	KillActive                     HyprCommandType
	ForceKillActive                HyprCommandType
	CloseWindow                    HyprCommandType
	KillWindow                     HyprCommandType
	Signal                         HyprCommandType
	SignalWindow                   HyprCommandType
	Workspace                      HyprCommandType
	MoveToWorkspace                HyprCommandType
	MoveToWorkspaceSilent          HyprCommandType
	ToggleFloating                 HyprCommandType
	SetFloating                    HyprCommandType
	SetTiled                       HyprCommandType
	Fullscreen                     HyprCommandType
	FullscreenState                HyprCommandType
	Dpms                           HyprCommandType
	Pin                            HyprCommandType
	MoveFocus                      HyprCommandType
	MoveWindow                     HyprCommandType
	SwapWindow                     HyprCommandType
	CenterWindow                   HyprCommandType
	ResizeActive                   HyprCommandType
	MoveActive                     HyprCommandType
	ResizeWindowPixel              HyprCommandType
	MoveWindowPixel                HyprCommandType
	CycleNext                      HyprCommandType
	SwapNext                       HyprCommandType
	TagWindow                      HyprCommandType
	FocusWindow                    HyprCommandType
	FocusMonitor                   HyprCommandType
	SplitRatio                     HyprCommandType
	MoveCursorToCorner             HyprCommandType
	MoveCursor                     HyprCommandType
	RenameWorkspace                HyprCommandType
	Exit                           HyprCommandType
	ForceRendererReload            HyprCommandType
	MoveCurrentWorkspaceToMonitor  HyprCommandType
	FocusWorkspaceOnCurrentMonitor HyprCommandType
	MoveWorkspaceToMonitor         HyprCommandType
	SwapActiveWorkspaces           HyprCommandType
	BringActiveToTop               HyprCommandType
	AlterZorder                    HyprCommandType
	ToggleSpecialWorkspace         HyprCommandType
	FocusUrgentOrLast              HyprCommandType
	ToggleGroup                    HyprCommandType
	ChangeGroupActive              HyprCommandType
	FocusCurrentOrLast             HyprCommandType
	LockGroups                     HyprCommandType
	LockActiveGroup                HyprCommandType
	MoveIntoGroup                  HyprCommandType
	MoveOutOfGroup                 HyprCommandType
	MoveWindowOrGroup              HyprCommandType
	MoveGroupWindow                HyprCommandType
	DenyWindowFromGroup            HyprCommandType
	SetIgnoreGroupLock             HyprCommandType
	Global                         HyprCommandType
	submap                         HyprCommandType
	Event                          HyprCommandType
	SetProp                        HyprCommandType
	ToggleSwallow                  HyprCommandType
}

func (this hyprCommandTypes) Find(name string) HyprCommandType {
	found := this.NoOp

	for _, command := range this.commands {
		if string(command) == name {
			found = command
			break
		}
	}

	return found
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

func init() {
	HyprCommandTypes.commands = []HyprCommandType{
		HyprCommandTypes.NoOp,
		HyprCommandTypes.Error,
		HyprCommandTypes.Unhandled,
		HyprCommandTypes.Version,
		HyprCommandTypes.Monitors,
		HyprCommandTypes.Workspaces,
		HyprCommandTypes.ActiveWorkspace,
		HyprCommandTypes.WorkspaceRules,
		HyprCommandTypes.Clients,
		HyprCommandTypes.Devices,
		HyprCommandTypes.Decorations,
		HyprCommandTypes.Binds,
		HyprCommandTypes.ActiveWindow,
		HyprCommandTypes.Layers,
		HyprCommandTypes.Splash,
		HyprCommandTypes.GetOption,
		HyprCommandTypes.CursorPos,
		HyprCommandTypes.Animations,
		HyprCommandTypes.Instances,
		HyprCommandTypes.Layouts,
		HyprCommandTypes.ConfigErrors,
		HyprCommandTypes.RollingLog,
		HyprCommandTypes.Locked,
		HyprCommandTypes.Descriptions,
		HyprCommandTypes.Submap,
		HyprCommandTypes.Keyword,
		HyprCommandTypes.Reload,
		HyprCommandTypes.Kill,
		HyprCommandTypes.SetCursor,
		HyprCommandTypes.Output,
		HyprCommandTypes.SwitchXkbLayout,
		HyprCommandTypes.SetError,
		HyprCommandTypes.GetProp,
		HyprCommandTypes.Notify,
		HyprCommandTypes.DismissNotify,
		HyprCommandTypes.Exec,
		HyprCommandTypes.Execr,
		HyprCommandTypes.Pass,
		HyprCommandTypes.SendShortcut,
		HyprCommandTypes.SendKeyState,
		HyprCommandTypes.KillActive,
		HyprCommandTypes.ForceKillActive,
		HyprCommandTypes.CloseWindow,
		HyprCommandTypes.KillWindow,
		HyprCommandTypes.Signal,
		HyprCommandTypes.SignalWindow,
		HyprCommandTypes.Workspace,
		HyprCommandTypes.MoveToWorkspace,
		HyprCommandTypes.MoveToWorkspaceSilent,
		HyprCommandTypes.ToggleFloating,
		HyprCommandTypes.SetFloating,
		HyprCommandTypes.SetTiled,
		HyprCommandTypes.Fullscreen,
		HyprCommandTypes.FullscreenState,
		HyprCommandTypes.Dpms,
		HyprCommandTypes.Pin,
		HyprCommandTypes.MoveFocus,
		HyprCommandTypes.MoveWindow,
		HyprCommandTypes.SwapWindow,
		HyprCommandTypes.CenterWindow,
		HyprCommandTypes.ResizeActive,
		HyprCommandTypes.MoveActive,
		HyprCommandTypes.ResizeWindowPixel,
		HyprCommandTypes.MoveWindowPixel,
		HyprCommandTypes.CycleNext,
		HyprCommandTypes.SwapNext,
		HyprCommandTypes.TagWindow,
		HyprCommandTypes.FocusWindow,
		HyprCommandTypes.FocusMonitor,
		HyprCommandTypes.SplitRatio,
		HyprCommandTypes.MoveCursorToCorner,
		HyprCommandTypes.MoveCursor,
		HyprCommandTypes.RenameWorkspace,
		HyprCommandTypes.Exit,
		HyprCommandTypes.ForceRendererReload,
		HyprCommandTypes.MoveCurrentWorkspaceToMonitor,
		HyprCommandTypes.FocusWorkspaceOnCurrentMonitor,
		HyprCommandTypes.MoveWorkspaceToMonitor,
		HyprCommandTypes.SwapActiveWorkspaces,
		HyprCommandTypes.BringActiveToTop,
		HyprCommandTypes.AlterZorder,
		HyprCommandTypes.ToggleSpecialWorkspace,
		HyprCommandTypes.FocusUrgentOrLast,
		HyprCommandTypes.ToggleGroup,
		HyprCommandTypes.ChangeGroupActive,
		HyprCommandTypes.FocusCurrentOrLast,
		HyprCommandTypes.LockGroups,
		HyprCommandTypes.LockActiveGroup,
		HyprCommandTypes.MoveIntoGroup,
		HyprCommandTypes.MoveOutOfGroup,
		HyprCommandTypes.MoveWindowOrGroup,
		HyprCommandTypes.MoveGroupWindow,
		HyprCommandTypes.DenyWindowFromGroup,
		HyprCommandTypes.SetIgnoreGroupLock,
		HyprCommandTypes.Global,
		HyprCommandTypes.submap,
		HyprCommandTypes.Event,
		HyprCommandTypes.SetProp,
		HyprCommandTypes.ToggleSwallow,
	}
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

func getSubmatch(subs []string, index int) string {
	var found string

	if len(subs) > index {
		found = subs[index]
	}

	return strings.TrimSpace(found)
}

func getSubmatchInt(subs []string, index int) int {
	found, _ := strconv.Atoi(getSubmatch(subs, index))
	return found
}

func getSubmatchBool(subs []string, index int) bool {
	var found bool
	text := getSubmatch(subs, index)

	switch text {
	case "1", "t", "true", "y", "yes":
		found = true
	case "0", "f", "false", "n", "no":
		found = false
	default:
		panic(fmt.Errorf("invalid bool value: %s", text))
	}

	return found
}
