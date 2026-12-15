package commands

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &ForceKillActive{}

type ForceKillActive struct {
}

func (this ForceKillActive) String() string {
	return "dispatch killactive"
}

func (_ ForceKillActive) hyprCommand() HyprCommandType {
	return HyprCommandTypes.ForceKillActive
}
