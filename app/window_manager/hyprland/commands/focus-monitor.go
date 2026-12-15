package commands

import (
	"fmt"
	"go-motions/window_manager/hyprland/model"
)

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &FocusMonitor{}

type FocusMonitor struct {
	Monitor model.MonitorId
}

func (this FocusMonitor) String() string {
	text := fmt.Sprintf("dispatch focusmonitor %s", this.Monitor)

	return text
}

func (_ FocusMonitor) hyprCommand() HyprCommandType {
	return HyprCommandTypes.FocusMonitor
}
