package commands

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &ToggleSwallow{}

type ToggleSwallow struct{}

func (this ToggleSwallow) String() string {
	return "dispatch toggleswallow"
}

func (_ ToggleSwallow) hyprCommand() HyprCommandType {
	return HyprCommandTypes.ToggleSwallow
}
