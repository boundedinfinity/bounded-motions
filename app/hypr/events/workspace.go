package events

import (
	"fmt"
)

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprEvent = &Workspace{}

type Workspace struct {
	Name string
}

func (this Workspace) String() string {
	return fmt.Sprintf("HyprEvent[Workspace]: %s", this.Name)
}

func (_ Workspace) hyprEvent() {}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprEvent = &WorkspaceV2{}

type WorkspaceV2 struct {
	Id   string
	Name string
}

func (this WorkspaceV2) String() string {
	return fmt.Sprintf("HyprEvent[WorkspaceV2]: %s", this.Name)
}

func (_ WorkspaceV2) hyprEvent() {}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprEvent = &MoveWorkspace{}

type MoveWorkspace struct {
	Name        string
	MonitorName string
}

func (_ MoveWorkspace) hyprEvent() {}

func (this MoveWorkspace) String() string {
	return fmt.Sprintf("HyprEvent[MoveWorkspace]: %s", this.Name)
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprEvent = &MoveWorkspaceV2{}

type MoveWorkspaceV2 struct {
	Id          string
	Name        string
	MonitorName string
}

func (_ MoveWorkspaceV2) hyprEvent() {}

func (this MoveWorkspaceV2) String() string {
	return fmt.Sprintf("HyprEvent[MoveWorkspaceV2]: %s", this.Name)
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprEvent = &RenameWorkspace{}

type RenameWorkspace struct {
	Id      string
	NewName string
}

func (_ RenameWorkspace) hyprEvent() {}

func (this RenameWorkspace) String() string {
	return fmt.Sprintf("HyprEvent[RenameWorkspace]: %s -> %s", this.Id, this.NewName)
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprEvent = &CreateWorkspace{}

type CreateWorkspace struct {
	Name string
}

func (_ CreateWorkspace) hyprEvent() {}

func (this CreateWorkspace) String() string {
	return fmt.Sprintf("HyprEvent[CreateWorkspace]: %s", this.Name)
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprEvent = &CreateWorkspaceV2{}

type CreateWorkspaceV2 struct {
	Id   string
	Name string
}

func (_ CreateWorkspaceV2) hyprEvent() {}

func (this CreateWorkspaceV2) String() string {
	return fmt.Sprintf("HyprEvent[CreateWorkspaceV2]: %s", this.Name)
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprEvent = &DestroyWorkspace{}

type DestroyWorkspace struct {
	Name string
}

func (_ DestroyWorkspace) hyprEvent() {}

func (this DestroyWorkspace) String() string {
	return fmt.Sprintf("HyprEvent[DestroyWorkspace]: %s", this.Name)
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprEvent = &DestroyWorkspaceV2{}

type DestroyWorkspaceV2 struct {
	Id   string
	Name string
}

func (_ DestroyWorkspaceV2) hyprEvent() {}

func (this DestroyWorkspaceV2) String() string {
	return fmt.Sprintf("HyprEvent[DestroyWorkspaceV2]: %s", this.Name)
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprEvent = &ActiveSpecialV2{}

type ActiveSpecialV2 struct {
	WorkspaceId   string
	WorkspaceName string
	MonitorName   string
}

func (_ ActiveSpecialV2) hyprEvent() {}

func (this ActiveSpecialV2) String() string {
	return fmt.Sprintf("HyprEvent[ActiveSpecialV2]: %s", this.WorkspaceName)
}
