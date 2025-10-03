package commands

// /////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &Signal{}

type Signal struct{}

func (this Signal) String() string {
	return "dispatch signal"
}

func (_ Signal) hyprCommand() HyprCommandType {
	return HyprCommandTypes.Signal
}
