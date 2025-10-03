package commands

// /////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &ToggleGroup{}

type ToggleGroup struct{}

func (this ToggleGroup) String() string {
	return "dispatch togglegroup"
}

func (_ ToggleGroup) hyprCommand() HyprCommandType {
	return HyprCommandTypes.ToggleGroup
}
