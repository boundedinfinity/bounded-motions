package commands

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &CenterWindow{}

type CenterWindow struct {
	RespectMonitorReservedArea bool
}

func (this CenterWindow) String() string {
	text := "dispatch centerwindow"

	if this.RespectMonitorReservedArea {
		text += " 1"
	}

	return text
}

func (_ CenterWindow) hyprCommand() HyprCommandType {
	return HyprCommandTypes.CenterWindow
}
