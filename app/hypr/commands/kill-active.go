package commands

// /////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &KillActive{}

type KillActive struct {
}

func (this KillActive) String() string {
	return "dispatch killactive"
}

func (_ KillActive) hyprCommand() HyprCommandType {
	return HyprCommandTypes.KillActive
}
