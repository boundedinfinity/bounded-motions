package model

import (
	"fmt"
	"strconv"
)

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
// Window ID
// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var Windows = windows{}

type windows struct {
	Id windowIds
}

type windowIds struct{}

func (_ windowIds) Class(regex string) HyprWindowId {
	return &windowId{line: fmt.Sprintf("class:%s", regex)}
}

func (_ windowIds) InitialClass(regex string) HyprWindowId {
	return &windowId{line: fmt.Sprintf("initialclass:%s", regex)}
}

func (_ windowIds) Title(regex string) HyprWindowId {
	return &windowId{line: fmt.Sprintf("title:%s", regex)}
}

func (_ windowIds) InitialTitle(regex string) HyprWindowId {
	return &windowId{line: fmt.Sprintf("initialtitle:%s", regex)}
}

func (_ windowIds) Tag(regex string) HyprWindowId {
	return &windowId{line: fmt.Sprintf("tag:%s", regex)}
}

func (_ windowIds) Pid(pid int64) HyprWindowId {
	return &windowId{line: fmt.Sprintf("pid:%d", pid)}
}

func (_ windowIds) Address(address string) HyprWindowId {
	return &windowId{line: fmt.Sprintf("address:%s", address)}
}

func (_ windowIds) ActiveWindow(address string) HyprWindowId {
	return &windowId{line: "activewindow"}
}

func (_ windowIds) Floating(address string) HyprWindowId {
	return &windowId{line: "floating"}
}

func (_ windowIds) Tiled(address string) HyprWindowId {
	return &windowId{line: "tiled"}
}

func (_ windows) AppendIf(window HyprWindowId) string {
	if window == nil {
		return ""
	}

	return " " + window.String()
}

type HyprWindowId interface {
	String() string
	windowId() // discriminator
}

type windowId struct {
	line string
}

func (this windowId) String() string {
	return this.line
}

func (_ windowId) windowId() {}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
//  Monitor ID
// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

type MonitorId interface {
	String() string
	monitorId()
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
//  Workspace ID
// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var Workspaces = workspaces{}

type workspaces struct {
	Id workspaceIds
}

func (_ workspaces) AppendIf(workspace HyprWorkspaceId) string {
	if workspace != nil {
		return " " + workspace.String()
	}
	return ""
}

type workspaceIds struct{}

func (this workspaceIds) Id(id int) HyprWorkspaceId {
	return &hyprWorkSpaceId{line: strconv.Itoa(id)}
}

func (this workspaceIds) Name(name string) HyprWorkspaceId {
	return &hyprWorkSpaceId{line: fmt.Sprintf("name:%s", name)}
}

func (this workspaceIds) Special(name string) HyprWorkspaceId {
	return &hyprWorkSpaceId{line: fmt.Sprintf("special:%s", name)}
}

type HyprWorkspaceId interface {
	String() string
	workspaceId() // discriminator
}

type hyprWorkSpaceId struct {
	line string
}

func (this hyprWorkSpaceId) String() string {
	return this.line
}

func (_ hyprWorkSpaceId) workspaceId() {}
