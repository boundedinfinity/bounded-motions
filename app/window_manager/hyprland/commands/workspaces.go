package commands

import (
	"fmt"
	"go-motions/window_manager/hyprland/model"
	"regexp"
	"strings"
)

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
// https://wiki.hypr.land/Configuring/Using-hyprctl/#info

var _ HyprCommand = &Monitors{}

type Workspaces struct{}

func (this Workspaces) String() string {
	return "workspaces"
}

func (_ Workspaces) hyprCommand() HyprCommandType {
	return HyprCommandTypes.Workspaces
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommandResult = &WorkspacesResult{}

type WorkspacesResult []*WorkspaceResult

func (this WorkspacesResult) String() string {
	var result []string

	for _, workspace := range this {
		result = append(result, workspace.Id)
	}

	return "workspaces: [" + strings.Join(result, ", ") + "]"
}

func (_ WorkspacesResult) hyprCommandResult() {}

type WorkspaceResult struct {
	Id              string
	MonitorName     string
	MonitorId       string
	WindowCount     int
	HasFullScreen   int
	LastWindow      string
	LastWindowTitle string
	IsPersistent    bool
}

var (
	workspacesLineRe       = regexp.MustCompile(`\((\d+)\) on monitor (.+):`)
	workspacesMonitorRe    = regexp.MustCompile(`monitorID:(.*)\n`)
	workspacesWindowsRe    = regexp.MustCompile(`windows:(.*)\n`)
	workspacesFullscreenRe = regexp.MustCompile(`hasfullscreen:(.*)\n`)
	workspacesLastWindowRe = regexp.MustCompile(`lastwindow:(.*)\n`)
	workspacesLastTitleRe  = regexp.MustCompile(`lastwindowtitle:(.*)\n`)
	workspacesPersistentRe = regexp.MustCompile(`ispersistent:(.*)\n`)
)

func parseWorkspaces(input string) (WorkspacesResult, error) {
	var results WorkspacesResult
	var err error

	workspacesMatch := workspacesLineRe.FindAllStringSubmatch(input, -1)
	monitorIdMatch := workspacesMonitorRe.FindAllStringSubmatch(input, -1)
	windowsMatch := workspacesWindowsRe.FindAllStringSubmatch(input, -1)
	fullscreenMatch := workspacesFullscreenRe.FindAllStringSubmatch(input, -1)
	lastWindowMatch := workspacesLastWindowRe.FindAllStringSubmatch(input, -1)
	lastTitleMatch := workspacesLastTitleRe.FindAllStringSubmatch(input, -1)
	persistentMatch := workspacesPersistentRe.FindAllStringSubmatch(input, -1)

	for i := range workspacesMatch {
		var result WorkspaceResult

		result.Id = getSubmatch(workspacesMatch[i], 1)
		result.MonitorName = getSubmatch(workspacesMatch[i], 2)
		result.MonitorId = getSubmatch(monitorIdMatch[i], 1)
		result.WindowCount = getSubmatchInt(windowsMatch[i], 1)
		result.HasFullScreen = getSubmatchInt(fullscreenMatch[i], 1)
		result.LastWindow = getSubmatch(lastWindowMatch[i], 1)
		result.LastWindowTitle = getSubmatch(lastTitleMatch[i], 1)
		result.IsPersistent = getSubmatchBool(persistentMatch[i], 1)

		results = append(results, &result)
	}

	return results, err
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &Workspace{}

type Workspace struct {
	Workspace model.HyprWorkspaceId
}

func (this Workspace) String() string {
	return fmt.Sprintf("dispatch workspace %s", this.Workspace)
}

func (_ Workspace) hyprCommand() HyprCommandType {
	return HyprCommandTypes.Workspace
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &MoveWorkspaceToMonitor{}

type MoveWorkspaceToMonitor struct {
	Workspace model.HyprWorkspaceId
	Monitor   model.MonitorId
}

func (this MoveWorkspaceToMonitor) String() string {
	text := fmt.Sprintf("dispatch moveworkspacetomonitor %s %s", this.Workspace, this.Monitor)
	return text
}

func (_ MoveWorkspaceToMonitor) hyprCommand() HyprCommandType {
	return HyprCommandTypes.MoveWorkspaceToMonitor
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &SwapActiveWorkspaces{}

type SwapActiveWorkspaces struct {
	Monitor1 model.MonitorId
	Monitor2 model.MonitorId
}

func (this SwapActiveWorkspaces) String() string {
	text := fmt.Sprintf("dispatch swapactiveworkspaces %s %s", this.Monitor1, this.Monitor2)
	return text
}

func (_ SwapActiveWorkspaces) hyprCommand() HyprCommandType {
	return HyprCommandTypes.SwapActiveWorkspaces
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &ToggleSpecialWorkspace{}

type ToggleSpecialWorkspace struct {
	Workspace model.HyprWorkspaceId
}

func (this ToggleSpecialWorkspace) String() string {
	text := fmt.Sprintf("dispatch togglespecialworkspace %s", model.Workspaces.AppendIf(this.Workspace))

	return text
}

func (_ ToggleSpecialWorkspace) hyprCommand() HyprCommandType {
	return HyprCommandTypes.ToggleSpecialWorkspace
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &FocusWorkspaceOnCurrentMonitor{}

type FocusWorkspaceOnCurrentMonitor struct {
	Workspace model.HyprWorkspaceId
}

func (this FocusWorkspaceOnCurrentMonitor) String() string {
	text := fmt.Sprintf("dispatch focusworkspaceoncurrentmonitor %s", this.Workspace)
	return text
}

func (_ FocusWorkspaceOnCurrentMonitor) hyprCommand() HyprCommandType {
	return HyprCommandTypes.FocusWorkspaceOnCurrentMonitor
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &MoveCurrentWorkspaceToMonitor{}

type MoveCurrentWorkspaceToMonitor struct {
	Monitor model.MonitorId
}

func (this MoveCurrentWorkspaceToMonitor) String() string {
	text := fmt.Sprintf("dispatch movecurrentworkspacetomonitor %s", this.Monitor)
	return text
}

func (_ MoveCurrentWorkspaceToMonitor) hyprCommand() HyprCommandType {
	return HyprCommandTypes.MoveCurrentWorkspaceToMonitor
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
// https://wiki.hypr.land/Configuring/Using-hyprctl/#info

var _ HyprCommand = &WorkspaceRules{}

type WorkspaceRules struct{}

func (this WorkspaceRules) String() string {
	return "workspacerules"
}

func (_ WorkspaceRules) hyprCommand() HyprCommandType {
	return HyprCommandTypes.WorkspaceRules
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &MoveToWorkspaceSilent{}

type MoveToWorkspaceSilent struct {
	Workspace model.HyprWorkspaceId
	Window    model.HyprWindowId
}

func (this MoveToWorkspaceSilent) String() string {
	if this.Window != nil {
		return fmt.Sprintf("dispatch movetoworkspacesilent %s,%s", this.Workspace, this.Workspace)
	}

	return fmt.Sprintf("dispatch movetoworkspacesilent %s", this.Workspace)
}

func (_ MoveToWorkspaceSilent) hyprCommand() HyprCommandType {
	return HyprCommandTypes.MoveToWorkspaceSilent
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &MoveToWorkspace{}

type MoveToWorkspace struct {
	Workspace model.HyprWorkspaceId
	Window    model.HyprWindowId
}

func (this MoveToWorkspace) String() string {
	if this.Window != nil {
		return fmt.Sprintf("dispatch movetoworkspace %s,%s", this.Workspace, this.Workspace)
	}

	return fmt.Sprintf("dispatch movetoworkspace %s", this.Workspace)
}

func (_ MoveToWorkspace) hyprCommand() HyprCommandType {
	return HyprCommandTypes.MoveToWorkspace
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &RenameWorkspace{}

type RenameWorkspace struct {
	Workspace model.HyprWorkspaceId
	Name      string
}

func (this RenameWorkspace) String() string {
	text := fmt.Sprintf("dispatch renameworkspace %s %s", this.Workspace, this.Name)
	return text
}

func (_ RenameWorkspace) hyprCommand() HyprCommandType {
	return HyprCommandTypes.RenameWorkspace
}
